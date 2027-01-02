package p67

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p66"
	"unsafe"
)

func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gu, b, gv, gw, d, e, gx, aU, gy, gz, aV, v, gA, w, ak, gB int32
	var aW, aX, aY, gC, aZ, gD, gE, gF, gG, gH, gI, a0, gJ, gK, gL, a1 int32
	var gM, gN, gO, a2, gP, gQ, gR, a3, gS, gT, gU, a4, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, a5, g4, g5, g6, g7, g8, g9, ha, a6, a7, hb int32
	var hc, hd, a8, he, al, am, an, a9, i, hf, ba, ao, hg, hh, hi, hj int32
	var hk, bb, bc, ap, hl, hm, hn, ho, aq, hp, x, ar, hq, bd, be, bf int32
	var hr, hs, bg, bh, ht, y, hu, bi, bj, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, bk, hF, hG, hH, hI, hJ, hK, bl, hL, as, at, h, hM int32
	var bm, au, hN, hO, hP, hQ, hR, hS, bn, bo, av, hT, hU, hV, hW, z int32
	var hX, hY, hZ, bp, bq, h0, br, bs, h1, h2, h3, h4, h5, bt, h6, aw int32
	var ax, g, h7, bu, ay, h8, h9, ia, ib, ic, id, bv, bw, az, ie, ig int32
	var ih, ii, t, ij, ik, bx, by, il, bz, bA, im, in, io, ip, iq, ir int32
	var is, it, iu, bB, iv, iw, ix, iy, bC, bD, iz, iA, iB, iC, iD, iE int32
	var iF, iG, iH, bE, iI, iJ, iK, iL, iM, bF, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, bG, bH, iX, iY, iZ, i0, i1, bI, bJ, i2, i3, i4 int32
	var bK, i5, aA, aB, j, i6, bL, aC, i7, i8, i9, ja, jb, bM, bN, aD int32
	var jc, jd, je, jf, aE, jg, jh, bO, bP, ji, A, jj, bQ, bR, jk, jl int32
	var jm, bS, jn, jo, jp, jq, bT, B, jr, bU, js, jt, ju, jv, aF, jw int32
	var jx, jy, jz, jA, bV, jB, jC, jD, bW, bX, bY, bZ, jE, jF, jG, jH int32
	var jI, jJ, jK, b0, b1, jL, jM, jN, jO, jP, jQ, jR, jS, b2, C, jT int32
	var b3, jU, jV, jW, jX, aG, b4, b5, jY, jZ, b6, b7, j0, j1, j2, j3 int32
	var b8, D, j4, b9, j5, j6, j7, j8, aH, j9, ka, kb, kc, kd, ke, ca int32
	var cb, kf, kg, kh, ki, cc, cd, kj, E, kk, F, kl int32
	var c, ce, km, kn, ko, cf, kp, kq, kr, ks, kt, ku, kv, kw, kx, cg int64
	var ky, kz, kA, kB, kC, kD, kE, kF, ch, kG, kH, ci, kI, kJ, kK, kL int64
	var kM, kN, G, cj, kO, kP, kQ, ck, kR, kS, H, cl, kT, kU, kV, cm int64
	var kW, kX, I, cn, kY, kZ, k0, co, k1, k2, J, cp, k3, k4, k5, cq int64
	var k6, k7, K, cr, k8, k9, la, cs, lb, lc, ld, le, ct, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, cu int64
	var lx, ly, lz, lA, L, lB, cv, lC, lD, lE, lF, lG, lH, cw, lI, lJ int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int64
	var l5, l6, l7, cx, cy, N, l8, l9, ma, cz, mb, mc, md, me, cA, cB int64
	var mf, cC, mg, mh, mi, mj, mk, cD, k, cE, cF, cG, ml, cH, mm, cI int64
	var mn, mo, mp, mq, cJ, l, cK, cL, mr, ms, mt, cM, mu, mv, mw, mx int64
	var my, aI, aJ, mz, mA, mB, mC, mD, mE, cN, cO, mF, mG, O, mH, mI int64
	var mJ, cP, cQ, P, mK, mL, mM, cR, mN, mO, mP, mQ, mR, mS, mT, mU int64
	var mV, mW, mX, mY, mZ, m0, m1, cS, m2, m3, m4, m5, m6, m7, m8, m9 int64
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, cT, Q, nm, nn int64
	var no, cU, np, nq, u, cV, nr, ns, nt, nu, nv, nw, nx, ny, cW, cX int64
	var nz, cY, nA, nB, nC, nD, cZ, n, c0, c1, nE, nF, nG, nH, nI, nJ int64
	var nK, nL, c2, o, c3, c4, nM, nN, c5, c6, c7, c8, nO, nP, nQ, nR int64
	var c9, nS, nT, nU, nV, nW, nX, nY, da, db, nZ, n0, dc, dd, R, n1 int64
	var n2, n3, de, n4, n5, df, n6, n7, n8, n9, oa, ob, oc, od, dg, dh int64
	var oe, di, of, og, oh, oi, dj, p, dk, dl, oj, ok, ol, om, on, oo int64
	var op, dm, q, dn, do, oq, or, os, dp, ot, ou, ov, ow, ox, oy, oz int64
	var oA, oB, oC, oD, oE, dq, dr, oF, oG, ds, dt, S, oH, oI, oJ, du int64
	var oK, oL, oM, oN, aK, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	var oZ, o0, o1, o2, o3, o4, o5, dv, o6, o7, o8, o9, T, dw, pa, pb int64
	var pc, pd, pe, pf, dx, pg, ph, pi, pj, pk, dy, U, pl, pm, pn, dz int64
	var po, pp, pq, pr, dA, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC int64
	var pD, pE, pF, pG, pH, pI, pJ, dB, pK, pL, pM, pN, V, pO, dC, pP int64
	var pQ, pR, pS, pT, pU, dD, pV, pW, pX, pY, pZ, dE, W, p0, p1, p2 int64
	var dF, p3, p4, p5, p6, dG, p7, p8, p9, qa, dH, dI, dJ, dK, qb, qc int64
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, dL, qr int64
	var qs, dM, dN, X, qt, qu, qv, dO, qw, qx, qy, qz, qA, qB, qC, qD int64
	var qE, qF, qG, qH, qI, qJ, qK, qL, dP, dQ, Y, qM, qN, qO, dR, qP int64
	var qQ, qR, qS, dS, dT, qT, dU, qU, qV, qW, qX, dV, r, dW, dX, dY int64
	var qY, dZ, qZ, d0, q0, q1, q2, q3, d1, s, d2, d3, q4, q5, q6, d4 int64
	var q7, q8, q9, ra, d5, d6, rb, rc, rd, re, rf, rg, d7, d8, rh, ri int64
	var Z, rj, rk, rl, d9, ea, aa, rm, rn, ro, eb, rp, rq, rr, rs, rt int64
	var ab, ec, ed, ru, rv, rw, rx, ee, ry, rz, rA, rB, rC, rD, rE, rF int64
	var ef, rG, rH, rI, eg, eh, rJ, rK, rL, rM, rN, rO, ei, rP, rQ, aL int64
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int64
	var r7, r8, r9, sa, sb, ej, ac, sc, sd, se, ek, sf, sg, sh, si, el int64
	var sj, sk, em, sl, sm, sn, ad, so, sp, sq, sr, aM, ss, st, su, sv int64
	var sw, sx, sy, sz, sA, aN, sB, sC, sD, en, sE, sF, sG, ae, sH, sI int64
	var sJ, sK, sL, sM, aO, sN, sO, sP, sQ, sR, eo, ep, sS, sT, aP, sU int64
	var sV, sW, sX, sY, sZ, s0, s1, s2, eq, s3, s4, s5, er, es, s6, s7 int64
	var s8, s9, ta, tb, et, tc, td, te, tf, eu, ev, af, tg, th, ti, ew int64
	var tj, tk, ex, tl, tm, tn, ag, ey, ez, to, tp, tq, tr, eA, ts, tt int64
	var tu, tv, tw, tx, ty, tz, eB, tA, tB, tC, eC, eD, tD, tE, tF, tG int64
	var tH, tI, eE, tJ, tK, aQ, tL, tM, tN, tO, tP, eF, tQ, tR, tS, eG int64
	var tT, tU, eH, aR, tV, tW, tX, eI, eJ, tY, tZ, t0, eK, eL, t1, t2 int64
	var t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, eM, eN, ah, ud, ue, uf int64
	var ai, ug, uh, ui, aj, uj, uk, ul int64
	var um, eO, eP, un, uo, eQ, eR, eS, eT, f, up, eU, eV, uq, eW, eX float64
	var ur, eY, eZ, us, e0, e1, ut, e2, e3, e4, e5, e6, e7, uu, uv, uw float64
	var e8, e9, ux, uy, uz, fa, fb, uA, uB, fc, fd, uC, fe, ff, uD, fg float64
	var fh, uE, fi, fj, fk, uF, uG, uH, fl, fm, uI, fn, fo, uJ, fp, fq float64
	var uK, uL, fr, fs, uM, ft, fu, uN, fv, fw, aS, fx, fy, fz, fA, uO float64
	var uP, fB, fC, fD, fE, fF, fG, uQ, uR, uS, fH, fI, fJ, fK, fL, fM float64
	var uT, fN, fO, uU, fP, fQ, uV, uW, fR, fS, uX, fT, fU, uY, fV, fW float64
	var uZ, fX, fY, u0, fZ, f0, f1, f2, u1, f3, f4, aT, f5, f6, f7, u2 float64
	var f8, f9, ga, gb, u3, gc, gd, ge, gf, gg, u4, gh, gi, u5, gj, gk float64
	var u6, gl, gm, u7, gn, gp, gq, gr, u8, gs, gt, u9, va float64
	_ = hH
	gu = m.G0
	b = gu - 8720
	m.G0 = b
	if 33030144 <= uint32(b+6656) {
		goto T
	}
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gv-(b+6656)) < 131073 {
		goto T
	}
	Fn8678(m, b+6656)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
T:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = c
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = d + l1
	gx = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = d + gx
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+416)))
	um = *(*float64)(unsafe.Add(a, uint32(aU)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	kn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ko
	Fn9870(m, b+5824, b+4672, b+4656, b+4640)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(cf+-1) {
		goto a5
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) == 1 {
		goto U
	}
V:
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	gI = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = d + gI
	up = *(*float64)(unsafe.Add(a, uint32(a0)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = up
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = G
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = G
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = kQ
	Fn9870(m, b+5792, b+4480, b+4464, b+4448)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(ck+-1) {
		goto a6
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) != 1 {
		goto p
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = b + 8720
	return
a:
	return
U:
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ks
	aV = 0
	un = *(*float64)(unsafe.Add(a, uint32(l2)))
	kt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kt == 7 {
		goto a7
	}
	v = aV
a8:
	if v == 0 {
		w = aV
		goto a9
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = gA
a9:
	if w == 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[124])))
	if int32(uint32(ak)>>16) != w {
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	aW = d + gB
	aX = ak & 65535
	aY = aX << 3
	ku = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	aZ = aW + aY + ak&65528 + 8
	cg = ku
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cg
	uo = *(*float64)(unsafe.Add(a, uint32(aZ)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uo
	ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = kz
	Fn10157(m, b+6576, b+4592, 368, 3724224)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = kC
	Fn9870(m, b+6624, b+4576, b+4560, b+4544)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if 1 < uint64(ch+-1) {
		goto bb
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) != 1 {
		goto q
	}
bc:
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ci+-1) {
		goto bd
	}
	eS = *(*float64)(unsafe.Add(a, uint32(l4)))
	eT = float64(0)
	if base.F64_gt(eS, eT)|base.F64_lt(eS, eT) == 1 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
a5:
	if cf == 0 {
		goto V
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = kq
	gz = Fn10003(m, b+4624)
	a = m.M
	if gz == 0 {
		goto V
	}
	goto U
a7:
	v = base.I32_trunc_sat_f64_u(un)
	goto a8
W:
	kv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = kw
	Fn9162(m, b+8704, b+4608, 433120, 3724152)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	aZ = b + 8704
	cg = kx
	goto ba
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bb:
	if ch == 0 {
		goto q
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = kH
	gF = Fn10003(m, b+4528)
	a = m.M
	if gF != 0 {
		goto bc
	}
	goto q
X:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = kL
	Fn10157(m, b+6608, b+4496, 431160, 3724296)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kN
	goto b
bd:
	if ci == 0 {
		goto Y
	}
	kI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = kJ
	gG = Fn10003(m, b+4512)
	a = m.M
	if gG == 0 {
		goto Y
	}
	goto X
r:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	gU = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = d + gU
	ut = *(*float64)(unsafe.Add(a, uint32(a4)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ut
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = K
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = K
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = la
	Fn9870(m, b+5664, b+4224, b+4208, b+4192)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	if 1 < uint64(cs+-1) {
		goto be
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) == 1 {
		goto Z
	}
aa:
	cx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cx
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(a6)
	a7 = d + a6
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+528)))
	uw = *(*float64)(unsafe.Add(a, uint32(a7)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uw
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = N
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ma
	Fn9870(m, b+5616, b+3856, b+3840, b+3824)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	if 1 < uint64(cz+-1) {
		goto bf
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto ab
	}
ac:
	cP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cP
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(bi)
	bj = d + bi
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+544)))
	uC = *(*float64)(unsafe.Add(a, uint32(bj)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uC
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = P
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = mM
	Fn9870(m, b+5536, b+3584, b+3568, b+3552)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if 1 < uint64(cR+-1) {
		goto bg
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	ff = float64(0)
	if base.F64_gt(fe, ff)|base.F64_lt(fe, ff) == 1 {
		goto ad
	}
ae:
	hE = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = d + hE
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+560)))
	uE = *(*float64)(unsafe.Add(a, uint32(bk)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cT
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = no
	Fn9870(m, b+5504, b+3312, b+3296, b+3280)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if 1 < uint64(cU+-1) {
		goto bh
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	fj = float64(0)
	if base.F64_gt(fi, fj)|base.F64_lt(fi, fj) != 1 {
		goto s
	}
af:
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ny
	Fn10157(m, b+6416, b+3216, 130952, 3725304)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cX
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nz
	bl = 0
	cY = cX & 4294967295
	if cY == 72 {
		as = bl
		goto bi
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nB
	Fn9115(m, b+6384, b+3200)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = nD
	Fn10116(m, b+3184)
	a = m.M
	uF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	as = base.I32_trunc_sat_f64_u(uF)
bi:
	uG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	at = base.I32_trunc_sat_f64_u(uG)
	h = bl
t:
	if cY != 72 {
		goto bj
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d+at)))
	if hM <= h {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, _consts[103]))
	au = bm + at
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(hN) <= uint32(h) {
		goto bk
	}
	hO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(h) < uint32(hO) {
		goto bl
	}
bk:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cZ
e:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if hQ != 0 {
		goto bm
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(at)
	c1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c1
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = nE
	Fn9424(m, b+8704, b+3136, h)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nG
bm:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = nI
	z = h + 1
bn:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = c7
	c8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c8
	hX = Fn10154(m, b+3120, b+3104)
	a = m.M
	if hX != 0 {
		h = z
		goto t
	}
	nO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = nR
	Fn10155(m, b+8704, b+3088, 428672, 3725376, 1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	uI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uI
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c9
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nU = *(*int64)(unsafe.Add(a, uint32(l2)))
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = nT
	nX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = nY
	Fn9876(m, b+5424, b+3072, b+3056, b+3040, b+3024)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if 1 < uint64(da+-1) {
		goto bo
	}
	bp = 1
	fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) == bp {
		h = z
		goto t
	}
	F = bp
	aj = 2
v:
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if uj != 0 {
		goto bp
	}
	if as == 0 {
		goto bq
	}
bp:
	Fn10117(m)
	a = m.M
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ul
	Fn9116(m, b+8704, b+2992)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
bq:
	if F == 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
p:
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = d + gL
	uq = *(*float64)(unsafe.Add(a, uint32(a1)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uq
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = H
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = H
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = kV
	Fn9870(m, b+5760, b+4416, b+4400, b+4384)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if 1 < uint64(cm+-1) {
		goto bs
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) != 1 {
		goto w
	}
	goto c
a6:
	if ck == 0 {
		goto p
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = kS
	gK = Fn10003(m, b+4432)
	a = m.M
	if gK != 0 {
		goto c
	}
	goto p
w:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	gO = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = d + gO
	ur = *(*float64)(unsafe.Add(a, uint32(a2)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ur
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = I
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = I
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = k0
	Fn9870(m, b+5728, b+4352, b+4336, b+4320)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	if 1 < uint64(co+-1) {
		goto bt
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		goto x
	}
	goto c
bs:
	if cm == 0 {
		goto w
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = kX
	gN = Fn10003(m, b+4368)
	a = m.M
	if gN != 0 {
		goto c
	}
	goto w
x:
	gR = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = d + gR
	us = *(*float64)(unsafe.Add(a, uint32(a3)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = us
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = J
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+496)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = J
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = k5
	Fn9870(m, b+5696, b+4288, b+4272, b+4256)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if 1 < uint64(cq+-1) {
		goto bu
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto c
	}
	goto r
bt:
	if co == 0 {
		goto x
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = k2
	gQ = Fn10003(m, b+4304)
	a = m.M
	if gQ != 0 {
		goto c
	}
	goto x
bu:
	if cq == 0 {
		goto r
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = k7
	gT = Fn10003(m, b+4240)
	a = m.M
	if gT == 0 {
		goto r
	}
	goto c
Z:
	ld = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = le
	Fn10157(m, b+6544, b+4160, 145296, 3724368)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if 1 < uint64(ct+-1) {
		goto bv
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto ag
	}
f:
	lz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = lA
	Fn10157(m, b+8704, b+4016, 136208, 3724584)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = L
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lB
	if L == 0 {
		goto bw
	}
	uu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	a5 = base.I32_trunc_sat_f64_u(uu)
	if L != 7 {
		goto ah
	}
	if a5 != 0 {
		goto ah
	}
bw:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cv
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 0
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = cw
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if lI != cw {
		goto by
	}
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.F64_gt(uv, float64(0)) != 0 {
		goto ai
	}
bz:
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = lQ
	Fn10155(m, b+6528, b+3952, 428672, 3724656, 1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = lU
	Fn10157(m, b+6496, b+3936, 127048, 3724728)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = lX
	l6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = l7
	Fn9876(m, l0, b+3920, b+3904, b+3888, b+3872)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto b
be:
	if cs == 0 {
		goto aa
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = lc
	gW = Fn10003(m, b+4176)
	a = m.M
	if gW == 0 {
		goto aa
	}
	goto Z
ag:
	lh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = lk
	Fn10155(m, b+6512, b+4128, 428672, 3724440, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = lo
	Fn10157(m, b+6480, b+4112, 145296, 3724512)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ls = *(*int64)(unsafe.Add(a, uint32(l2)))
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = lr
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = lw
	Fn9876(m, b+5632, b+4096, b+4080, b+4064, b+4048)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	if 1 < uint64(cu+-1) {
		goto bA
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto f
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bv:
	if ct == 0 {
		goto f
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = lg
	gY = Fn10003(m, b+4144)
	a = m.M
	if gY == 0 {
		goto f
	}
	goto ag
bA:
	if cu == 0 {
		goto aj
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ly
	g2 = Fn10003(m, b+4032)
	a = m.M
	if g2 != 0 {
		goto f
	}
	goto aj
ah:
	if base.I32_wrap_i64(L) != 72 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(d+a5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(g4)
bC:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lH
	goto bx
bB:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = lD
	Fn9872(m, b+8704, b+4000)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lF
	goto bC
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
by:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = lM
	g6 = Fn10149(m, b+3984, b+3968)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 != 1 {
		goto bz
	}
	goto ai
ab:
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = me
	Fn10157(m, b+6496, b+3792, 127048, 3724800)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cB
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mf
	a8 = 0
	cC = cB & 4294967295
	if cC == 72 {
		al = a8
		goto bD
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = mh
	Fn9115(m, b+6464, b+3776)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mj
	Fn10116(m, b+3760)
	a = m.M
	ux = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	al = base.I32_trunc_sat_f64_u(ux)
bD:
	uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	am = base.I32_trunc_sat_f64_u(uy)
	uz = *(*float64)(unsafe.Add(a, uint32(l2)))
	mk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mk == 7 {
		goto bE
	}
	an = 0
bF:
	a9 = d + an
	i = a8
ak:
	if cC != 72 {
		goto bG
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d+am)))
	if hf <= i {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, _consts[103]))
	ao = ba + am
	hg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(hg) <= uint32(i) {
		goto bH
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(i) < uint32(hh) {
		goto bI
	}
bH:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cD
g:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.I32_wrap_i64(cF) != 0 {
		cI = cF
		goto bJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = base.F64_convert_i32_u(am)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cG
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ml
	Fn9424(m, b+8704, b+3712, i)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cH
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mm
	cI = cH
bJ:
	aq = i + 1
	cM = cI
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cM
	uA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uA
	mu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mv
	if an != 0 {
		goto bL
	}
	x = 0
bM:
	if x == 0 {
		goto al
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+3724872+x<<2&28)))
	if int32(uint32(ar)>>16) != x {
		goto al
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bd = d + hq
	be = ar & 65535
	bf = be << 3
	mw = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = mw
	uB = *(*float64)(unsafe.Add(a, uint32(bd+bf+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = uB
bN:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aI
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = mz
	mD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mE
	Fn9876(m, b+5552, b+3680, b+3664, b+3648, b+3632)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	if 1 < uint64(cN+-1) {
		goto bO
	}
	bg = 1
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) == bg {
		i = aq
		goto ak
	}
	y = bg
	O = 2
z:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if mH != 0 {
		goto bP
	}
	if al == 0 {
		goto bQ
	}
bP:
	Fn10117(m)
	a = m.M
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mJ
	Fn9116(m, b+8704, b+3600)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
bQ:
	if y == 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bf:
	if cz == 0 {
		goto ac
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = mc
	hc = Fn10003(m, b+3808)
	a = m.M
	if hc == 0 {
		goto ac
	}
	goto ab
bE:
	an = base.I32_trunc_sat_f64_u(uz)
	goto bF
y:
	y = 0
	O = 0
	goto z
bG:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = mo
	Fn9207(m, b+8704, b+3744)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mq
	bb = 2
	bc = *(*int32)(unsafe.Add(a, _consts[103]))
	ap = bc + al
	hl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(hl) <= uint32(bb) {
		goto bS
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(bb) < uint32(hm) {
		goto bT
	}
bS:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = cJ
h:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	if 1 < uint64(cL+-1) {
		goto bU
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) == 1 {
		goto y
	}
am:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	aq = i
	cM = mt
	goto bK
bI:
	hi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ba+hi+i<<3)))
	if k == 0 {
		cE = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cE
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
		goto g
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
		goto g
	}
	if k&4398046511104 != 0 {
		Fn9998(m, b+6432, k)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
bT:
	hn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	l = *(*int64)(unsafe.Add(a, uint32(bc+hn+16)))
	if l == 0 {
		cK = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = cK
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = cK
		goto h
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = l
		goto h
	}
	if l&4398046511104 != 0 {
		Fn9998(m, b+5568, l)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
bU:
	if cL == 0 {
		goto am
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ms
	ho = Fn10003(m, b+3728)
	a = m.M
	if ho != 0 {
		goto y
	}
	goto am
bL:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	x = hp
	goto bM
al:
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = my
	Fn9162(m, b+8704, b+3696, 428672, 3724872)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto bN
bO:
	bh = 1
	cO = 2
	if cN == 0 {
		y = bh
		O = cO
		goto z
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mG
	ht = Fn10003(m, b+3616)
	a = m.M
	if ht != 0 {
		i = aq
		goto ak
	}
	y = bh
	O = cO
	goto z
bR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ad:
	mP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = mQ
	Fn10155(m, b+8704, b+3520, 428672, 3724944, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mR
	uD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uD
	mS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mT
	Fn10157(m, b+6416, b+3504, 127160, 3725016)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mX = *(*int64)(unsafe.Add(a, uint32(l2)))
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = mW
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = m1
	Fn9876(m, b+6400, b+3488, b+3472, b+3456, b+3440)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if 1 < uint64(cS+-1) {
		goto bV
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	fh = float64(0)
	if base.F64_gt(fg, fh)|base.F64_lt(fg, fh) == 1 {
		goto an
	}
A:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nl
	goto b
bg:
	if cR == 0 {
		goto ae
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mO
	hw = Fn10003(m, b+3536)
	a = m.M
	if hw == 0 {
		goto ae
	}
	goto ad
an:
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = m5
	Fn10155(m, b+6368, b+3408, 428672, 3725088, 1)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = m9
	Fn10157(m, b+6336, b+3392, 131176, 3725160)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nc
	ng = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = nh
	Fn9876(m, b+8704, b+3376, b+3360, b+3344, b+3328)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nj
	goto A
bV:
	if cS == 0 {
		goto A
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = m3
	hA = Fn10003(m, b+3424)
	a = m.M
	if hA == 0 {
		goto A
	}
	goto an
u:
	F = 0
	aj = 0
	goto v
bW:
	dc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dc
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(br)
	bs = d + br
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+576)))
	uJ = *(*float64)(unsafe.Add(a, uint32(bs)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = uJ
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = R
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = n3
	Fn9870(m, b+5408, b+2976, b+2960, b+2944)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	if 1 < uint64(de+-1) {
		goto bX
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) != 1 {
		goto B
	}
ao:
	oc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = od
	Fn10157(m, b+6368, b+2880, 130624, 3725520)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dh
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oe
	bt = 0
	di = dh & 4294967295
	if di == 72 {
		aw = bt
		goto bY
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = og
	Fn9115(m, b+6336, b+2864)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = oi
	Fn10116(m, b+2848)
	a = m.M
	uK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	aw = base.I32_trunc_sat_f64_u(uK)
bY:
	uL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ax = base.I32_trunc_sat_f64_u(uL)
	g = bt
ap:
	if di != 72 {
		goto bZ
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d+ax)))
	if h7 <= g {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, _consts[103]))
	ay = bu + ax
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(h8) <= uint32(g) {
		goto b0
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(g) < uint32(h9) {
		goto b1
	}
b0:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dj
i:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if ib != 0 {
		goto b2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = base.F64_convert_i32_u(ax)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dl
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = oj
	Fn9424(m, b+8704, b+2800, g)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ol
b2:
	t = g + 1
D:
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = os
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dp
	ot = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ou
	uM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uM
	ov = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ow
	Fn10155(m, b+6272, b+2784, 428672, 3725592, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oA = *(*int64)(unsafe.Add(a, uint32(l2)))
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = oz
	oD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = oE
	Fn9876(m, b+5344, b+2768, b+2752, b+2736, b+2720)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if 1 < uint64(dq+-1) {
		goto b3
	}
	bx = 1
	ft = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == bx {
		g = t
		goto ap
	}
	E = bx
	ai = 2
E:
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if ug != 0 {
		goto b4
	}
	if aw == 0 {
		goto b5
	}
b4:
	Fn10117(m)
	a = m.M
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ui
	Fn9116(m, b+8704, b+2688)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
b5:
	if E == 0 {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
s:
	fk = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hH = base.B2i32(u == 0)
	if u == 0 {
		goto b7
	}
	if u != 7 {
		goto aq
	}
	if base.I32_trunc_sat_f64_u(fk) != 0 {
		goto aq
	}
b7:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cV
b8:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = nw
	hJ = Fn10129(m, b+3232, 101816, 15)
	a = m.M
	if hJ == 0 {
		goto bW
	}
	goto af
bh:
	if cU == 0 {
		goto s
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = nq
	hG = Fn10003(m, b+3264)
	a = m.M
	if hG != 0 {
		goto af
	}
	goto s
aq:
	nr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ns
	Fn10157(m, b+6400, b+3248, 97528, 3725232)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nu
	goto b8
bj:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = nK
	Fn9207(m, b+8704, b+3168)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	uH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	bn = 2
	bo = *(*int32)(unsafe.Add(a, _consts[103]))
	av = bo + as
	hT = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(hT) <= uint32(bn) {
		goto b9
	}
	hU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(bn) < uint32(hU) {
		goto ca
	}
b9:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c2
j:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	if 1 < uint64(c4+-1) {
		goto cb
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto u
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = nL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uH
	z = h
	goto bn
bl:
	hP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	n = *(*int64)(unsafe.Add(a, uint32(bm+hP+h<<3)))
	if n == 0 {
		c0 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c0
		goto e
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = n
		goto e
	}
	if n&4398046511104 != 0 {
		Fn9998(m, b+6336, n)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
ca:
	hV = *(*int32)(unsafe.Add(a, uint32(av)+4))
	o = *(*int64)(unsafe.Add(a, uint32(bo+hV+16)))
	if o == 0 {
		c3 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = c3
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c3
		goto j
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = o
		goto j
	}
	if o&4398046511104 != 0 {
		Fn9998(m, b+5456, o)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
cb:
	if c4 == 0 {
		goto ar
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nN
	hW = Fn10003(m, b+3152)
	a = m.M
	if hW != 0 {
		goto u
	}
	goto ar
bo:
	bq = 1
	db = 2
	if da == 0 {
		F = bq
		aj = db
		goto v
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = n0
	h0 = Fn10003(m, b+3008)
	a = m.M
	if h0 != 0 {
		h = z
		goto t
	}
	F = bq
	aj = db
	goto v
C:
	E = 0
	ai = 0
	goto E
cc:
	ds = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ds
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(bz)
	bA = d + bz
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+592)))
	uN = *(*float64)(unsafe.Add(a, uint32(bA)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uN
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = S
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = oJ
	Fn9870(m, b+5328, b+2672, b+2656, b+2640)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	if 1 < uint64(du+-1) {
		goto cd
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	fw = float64(0)
	if base.F64_gt(fv, fw)|base.F64_lt(fv, fw) == 1 {
		goto as
	}
at:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = d + bC
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(bD)+608)))
	uP = *(*float64)(unsafe.Add(a, uint32(bD)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dy
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = pn
	Fn9870(m, b+5280, b+2400, b+2384, b+2368)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	if 1 < uint64(dz+-1) {
		goto ce
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) == 1 {
		goto au
	}
av:
	dM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dM
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(bG)
	bH = d + bG
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+640)))
	uT = *(*float64)(unsafe.Add(a, uint32(bH)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uT
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = X
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = qv
	Fn9870(m, b+5168, b+1872, b+1856, b+1840)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	if 1 < uint64(dO+-1) {
		goto cf
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto aw
	}
ax:
	dP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = dP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = dP
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(bI)
	bJ = d + bI
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+176)))
	uU = *(*float64)(unsafe.Add(a, uint32(bJ)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = uU
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Y
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qO
	Fn9870(m, b+5136, b+1712, b+1696, b+1680)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if 1 < uint64(dR+-1) {
		goto cg
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto ay
	}
az:
	d9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d9
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(bQ)
	bR = d + bQ
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+656)))
	uY = *(*float64)(unsafe.Add(a, uint32(bR)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = uY
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aa
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ro
	Fn9870(m, b+5056, b+1440, b+1424, b+1408)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if 1 < uint64(eb+-1) {
		goto ch
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	fW = float64(0)
	if base.F64_gt(fV, fW)|base.F64_lt(fV, fW) == 1 {
		goto aA
	}
aB:
	jA = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = d + jA
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(bV)+688)))
	u1 = *(*float64)(unsafe.Add(a, uint32(bV)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = u1
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = se
	Fn9870(m, b+4944, b+1040, b+1024, b+1008)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	if 1 < uint64(ek+-1) {
		goto ci
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	f4 = float64(0)
	if base.F64_gt(f3, f4)|base.F64_lt(f3, f4) == 1 {
		goto aC
	}
aD:
	eu = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = eu
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(b4)
	b5 = d + b4
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(b5)+704)))
	u5 = *(*float64)(unsafe.Add(a, uint32(b5)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = u5
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ti
	Fn9870(m, b+4832, b+528, b+512, b+496)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	if 1 < uint64(ew+-1) {
		goto cj
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) == 1 {
		goto aE
	}
aF:
	eM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = eM
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(cc)
	cd = d + cc
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+720)))
	va = *(*float64)(unsafe.Add(a, uint32(cd)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = va
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = uf
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto b
B:
	if u == 0 {
		goto ck
	}
	if u != 7 {
		goto aG
	}
	if base.I32_trunc_sat_f64_u(fk) != 0 {
		goto aG
	}
ck:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = df
cl:
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ob
	h4 = Fn10129(m, b+2896, 101984, 16)
	a = m.M
	if h4 == 0 {
		goto cc
	}
	goto ao
bX:
	if de == 0 {
		goto B
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = n5
	h2 = Fn10003(m, b+2928)
	a = m.M
	if h2 != 0 {
		goto ao
	}
	goto B
aG:
	n6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = n7
	Fn10157(m, b+6352, b+2912, 97528, 3725448)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n9
	goto cl
bZ:
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = on
	Fn9207(m, b+8704, b+2832)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = op
	bv = 2
	bw = *(*int32)(unsafe.Add(a, _consts[103]))
	az = bw + aw
	ie = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(ie) <= uint32(bv) {
		goto cm
	}
	ig = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(bv) < uint32(ig) {
		goto cn
	}
cm:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = dm
k:
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	if 1 < uint64(do+-1) {
		goto co
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	fs = float64(0)
	if base.F64_gt(fr, fs)|base.F64_lt(fr, fs) == 1 {
		goto C
	}
	t = g
	goto D
b1:
	ia = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bu+ia+g<<3)))
	if p == 0 {
		dk = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dk
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dk
		goto i
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = p
		goto i
	}
	if p&4398046511104 != 0 {
		Fn9998(m, b+6304, p)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
cn:
	ih = *(*int32)(unsafe.Add(a, uint32(az)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bw+ih+16)))
	if q == 0 {
		dn = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = dn
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = dn
		goto k
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = q
		goto k
	}
	if q&4398046511104 != 0 {
		Fn9998(m, b+5360, q)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
co:
	if do == 0 {
		t = g
		goto D
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = or
	ii = Fn10003(m, b+2816)
	a = m.M
	if ii != 0 {
		goto C
	}
	t = g
	goto D
b3:
	by = 1
	dr = 2
	if dq == 0 {
		E = by
		ai = dr
		goto E
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = oG
	il = Fn10003(m, b+2704)
	a = m.M
	if il != 0 {
		g = t
		goto ap
	}
	E = by
	ai = dr
	goto E
as:
	oM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = oN
	Fn10157(m, b+8704, b+2608, 130528, 3725664)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aS
	if 1 < uint64(aK+-1) {
		goto cp
	}
	fx = float64(0)
	if base.F64_gt(aS, fx)|base.F64_lt(aS, fx) == 1 {
		goto aH
	}
l:
	o8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = o9
	Fn10157(m, b+8704, b+2464, 136208, 3725880)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = T
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = fA
	if T == 0 {
		goto cq
	}
	bB = base.I32_trunc_sat_f64_u(fA)
	if T != 7 {
		goto aI
	}
	if bB != 0 {
		goto aI
	}
cq:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dw
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 0
	dx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = dx
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if pg != dx {
		goto cs
	}
	uO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.F64_gt(uO, float64(0)) != 0 {
		goto aJ
	}
ct:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
cd:
	if du == 0 {
		goto at
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = oL
	in = Fn10003(m, b+2624)
	a = m.M
	if in == 0 {
		goto at
	}
	goto as
aH:
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = oT
	Fn10155(m, b+6304, b+2576, 428672, 3725736, 1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = oX
	Fn10157(m, b+6256, b+2560, 130592, 3725808)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = o0
	o4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = o5
	Fn9876(m, b+5296, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	if 1 < uint64(dv+-1) {
		goto cu
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	fz = float64(0)
	if base.F64_gt(fy, fz)|base.F64_lt(fy, fz) == 1 {
		goto l
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cp:
	if aK == 0 {
		goto l
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = oP
	ip = Fn10003(m, b+2592)
	a = m.M
	if ip == 0 {
		goto l
	}
	goto aH
cu:
	if dv == 0 {
		goto aK
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = o7
	it = Fn10003(m, b+2480)
	a = m.M
	if it != 0 {
		goto l
	}
	goto aK
aI:
	if base.I32_wrap_i64(T) != 72 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	iv = *(*int32)(unsafe.Add(a, uint32(d+bB)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(iv)
cw:
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pf
	goto cr
cv:
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = pb
	Fn9872(m, b+8704, b+2448)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pd
	goto cw
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cs:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = pk
	ix = Fn10149(m, b+2432, b+2416)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix != 1 {
		goto ct
	}
	goto aJ
au:
	pq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = pr
	Fn10157(m, b+6272, b+2336, 130528, 3725952)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(dA+-1) {
		goto cx
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto aL
	}
m:
	pM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pN
	Fn10157(m, b+8704, b+2192, 136208, 3726168)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = V
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pO
	if V == 0 {
		goto cy
	}
	uQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	bE = base.I32_trunc_sat_f64_u(uQ)
	if V != 7 {
		goto aM
	}
	if bE != 0 {
		goto aM
	}
cy:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = dC
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 0
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = dD
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if pV != dD {
		goto cA
	}
	uR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if base.F64_gt(uR, float64(0)) != 0 {
		goto aN
	}
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = d + iM
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+624)))
	uS = *(*float64)(unsafe.Add(a, uint32(bF)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uS
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = W
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = p2
	Fn9870(m, b+5232, b+2128, b+2112, b+2096)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	if 1 < uint64(dF+-1) {
		goto cC
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) != 1 {
		goto F
	}
G:
	p9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = qa
	Fn10157(m, b+8704, b+2032, 3152, 3726312)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = dI
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = dJ
	dK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dH
	iS = Fn10154(m, b+2016, b+2000)
	a = m.M
	if iS != 0 {
		goto d
	}
	qb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qe
	Fn10155(m, b+6176, b+1984, 428672, 3726384, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qi
	Fn10157(m, b+6144, b+1968, 3152, 3726456)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qm = *(*int64)(unsafe.Add(a, uint32(l2)))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ql
	qp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = qq
	Fn9876(m, b+5184, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	if 1 < uint64(dL+-1) {
		goto cD
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	fM = float64(0)
	if base.F64_gt(fL, fM)|base.F64_lt(fL, fM) == 1 {
		goto d
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ce:
	if dz == 0 {
		goto av
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = pp
	iA = Fn10003(m, b+2352)
	a = m.M
	if iA == 0 {
		goto av
	}
	goto au
aL:
	pu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = px
	Fn10155(m, b+6224, b+2304, 428672, 3726024, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = pB
	Fn10157(m, b+6192, b+2288, 130592, 3726096)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	pF = *(*int64)(unsafe.Add(a, uint32(l2)))
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = pE
	pI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = pJ
	Fn9876(m, b+5248, b+2272, b+2256, b+2240, b+2224)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	if 1 < uint64(dB+-1) {
		goto cE
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto m
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cx:
	if dA == 0 {
		goto m
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = pt
	iC = Fn10003(m, b+2320)
	a = m.M
	if iC == 0 {
		goto m
	}
	goto aL
cE:
	if dB == 0 {
		goto aP
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pL
	iG = Fn10003(m, b+2208)
	a = m.M
	if iG != 0 {
		goto m
	}
	goto aP
aM:
	if base.I32_wrap_i64(V) != 72 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	iI = *(*int32)(unsafe.Add(a, uint32(d+bE)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(iI)
cG:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = pU
	goto cz
cF:
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pQ
	Fn9872(m, b+8704, b+2176)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = pS
	goto cG
aN:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cA:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pZ
	iK = Fn10149(m, b+2160, b+2144)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK != 1 {
		goto cB
	}
	goto aN
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
F:
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = p6
	Fn10157(m, b+6208, b+2064, 124360, 3726240)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if 1 < uint64(dG+-1) {
		goto cH
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	fK = float64(0)
	if base.F64_gt(fJ, fK)|base.F64_lt(fJ, fK) == 1 {
		goto G
	}
	goto d
cC:
	if dF == 0 {
		goto F
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = p4
	iO = Fn10003(m, b+2080)
	a = m.M
	if iO != 0 {
		goto G
	}
	goto F
cH:
	if dG == 0 {
		goto d
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = p8
	iQ = Fn10003(m, b+2048)
	a = m.M
	if iQ == 0 {
		goto d
	}
	goto G
cD:
	if dL == 0 {
		goto aO
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = qs
	iW = Fn10003(m, b+1888)
	a = m.M
	if iW != 0 {
		goto d
	}
	goto aO
aw:
	qy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = qz
	Fn10155(m, b+8704, b+1808, 428672, 3726528, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = qD
	Fn10157(m, b+6160, b+1792, 141216, 3726600)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qH = *(*int64)(unsafe.Add(a, uint32(l2)))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = qG
	qK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qL
	Fn9876(m, l0, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto b
cf:
	if dO == 0 {
		goto ax
	}
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = qx
	iY = Fn10003(m, b+1824)
	a = m.M
	if iY == 0 {
		goto ax
	}
	goto aw
ay:
	qR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qS
	Fn10157(m, b+6160, b+1648, 127112, 3726672)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = dT
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = qT
	bK = 0
	dU = dT & 4294967295
	if dU == 72 {
		aA = bK
		goto cI
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qV
	Fn9115(m, b+6128, b+1632)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = qX
	Fn10116(m, b+1616)
	a = m.M
	uV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	aA = base.I32_trunc_sat_f64_u(uV)
cI:
	uW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	aB = base.I32_trunc_sat_f64_u(uW)
	j = bK
aQ:
	if dU != 72 {
		goto cJ
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	if i6 <= j {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, _consts[103]))
	aC = bL + aB
	i7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(i7) <= uint32(j) {
		goto cK
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(j) < uint32(i8) {
		goto cL
	}
cK:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dV
n:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.I32_wrap_i64(dX) != 0 {
		d0 = dX
		goto cM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = base.F64_convert_i32_u(aB)
	dY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dY
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qY
	Fn9424(m, b+8704, b+1568, j)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dZ
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = qZ
	d0 = dZ
cM:
	aE = j + 1
	d4 = d0
cN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d4
	uX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = uX
	q7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ra
	Fn10155(m, b+6080, b+1552, 428672, 3726744, 1)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d6
	rb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rc = *(*int64)(unsafe.Add(a, uint32(l2)))
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = rb
	rf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = rg
	Fn9876(m, b+5072, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	if 1 < uint64(d7+-1) {
		goto cO
	}
	bO = 1
	fT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == bO {
		j = aE
		goto aQ
	}
	A = bO
	Z = 2
I:
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if rj != 0 {
		goto cP
	}
	if aA == 0 {
		goto cQ
	}
cP:
	Fn10117(m)
	a = m.M
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = rl
	Fn9116(m, b+8704, b+1456)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
cQ:
	if A == 0 {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cg:
	if dR == 0 {
		goto az
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qQ
	i3 = Fn10003(m, b+1664)
	a = m.M
	if i3 == 0 {
		goto az
	}
	goto ay
H:
	A = 0
	Z = 0
	goto I
cJ:
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = q1
	Fn9207(m, b+8704, b+1600)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = q3
	bM = 2
	bN = *(*int32)(unsafe.Add(a, _consts[103]))
	aD = bN + aA
	jc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(jc) <= uint32(bM) {
		goto cS
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(bM) < uint32(jd) {
		goto cT
	}
cS:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = d1
o:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	if 1 < uint64(d3+-1) {
		goto cU
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto H
	}
aR:
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	aE = j
	d4 = q6
	goto cN
cL:
	i9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bL+i9+j<<3)))
	if r == 0 {
		dW = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dW
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dW
		goto n
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = r
		goto n
	}
	if r&4398046511104 != 0 {
		Fn9998(m, b+6112, r)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto n
cT:
	je = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bN+je+16)))
	if s == 0 {
		d2 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = d2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = d2
		goto o
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = s
		goto o
	}
	if s&4398046511104 != 0 {
		Fn9998(m, b+5088, s)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto o
cU:
	if d3 == 0 {
		goto aR
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = q5
	jf = Fn10003(m, b+1584)
	a = m.M
	if jf != 0 {
		goto H
	}
	goto aR
cO:
	bP = 1
	d8 = 2
	if d7 == 0 {
		A = bP
		Z = d8
		goto I
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ri
	ji = Fn10003(m, b+1472)
	a = m.M
	if ji != 0 {
		j = aE
		goto aQ
	}
	A = bP
	Z = d8
	goto I
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
aA:
	jm = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = d + jm
	rr = int64(*(*uint8)(unsafe.Add(a, uint32(bS)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = rr
	uZ = *(*float64)(unsafe.Add(a, uint32(bS)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = uZ
	rs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = rt
	Fn10157(m, b+6080, b+1376, 150880, 3726816)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = ab
	ec = 4691207372272566272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = ec
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ec
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = rx
	Fn9876(m, b+6064, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if 1 < uint64(ee+-1) {
		goto cV
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	fY = float64(0)
	if base.F64_gt(fX, fY)|base.F64_lt(fX, fY) == 1 {
		goto aS
	}
J:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aL
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = rR
	if 1 < uint64(aL+-1) {
		goto cW
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	f2 = float64(0)
	if base.F64_gt(f1, f2)|base.F64_lt(f1, f2) == 1 {
		goto aT
	}
K:
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sb
	goto b
ch:
	if eb == 0 {
		goto aB
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = rq
	jl = Fn10003(m, b+1392)
	a = m.M
	if jl == 0 {
		goto aB
	}
	goto aA
aS:
	rA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = rD
	Fn10155(m, b+6032, b+1280, 433872, 3726888, 1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = rF
	bT = 2
	Fn9120(m, b+6000, bT)
	a = m.M
	u0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	B = d + base.I32_trunc_sat_f64_u(u0)
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4607182418800017408
	jr = 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(jr)
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	if bU != 0 {
		goto cX
	}
	js = Fn10115(m, 434480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = base.F64_convert_i32_u(js)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ef
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = rI
	Fn9394(m, b+8704, b+1264, 2255136, b+1248)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
cY:
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = eg
	eh = 4676859570163810304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = eh
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eg
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = rL
	Fn9876(m, b+4976, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	if 1 < uint64(ei+-1) {
		goto cZ
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	f0 = float64(0)
	aF = base.F64_gt(fZ, f0) | base.F64_lt(fZ, f0) ^ 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(aF)
	goto J
cV:
	if ee == 0 {
		goto J
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = rz
	jp = Fn10003(m, b+1296)
	a = m.M
	if jp == 0 {
		goto J
	}
	goto aS
cX:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(bU)
	goto cY
cZ:
	if base.B2i32(ei == 0) != 0 {
		aF = 1
		goto aU
	}
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = rQ
	jv = Fn10003(m, b+1168)
	a = m.M
	aF = base.B2i32(jv == 0)
	goto aU
aT:
	rU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = rX
	Fn10155(m, b+6016, b+1136, 428672, 3726960, 1)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r1
	Fn10157(m, b+5984, b+1120, 150888, 3727032)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r4
	r8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r9
	Fn9876(m, b+6048, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto K
cW:
	if aL == 0 {
		goto K
	}
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = rT
	jw = Fn10003(m, b+1152)
	a = m.M
	if jw == 0 {
		goto K
	}
	goto aT
aC:
	sh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = si
	Fn10157(m, b+6080, b+976, 130528, 3727104)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if 1 < uint64(el+-1) {
		goto c0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 2
	aT = float64(0)
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	bW = base.F64_gt(f5, aT) | base.F64_lt(f5, aT)
	if bW != 0 {
		goto c1
	}
	f6 = float64(1)
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f6
	if bW == 0 {
		goto L
	}
aV:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aM
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = ss
	if 1 < uint64(aM+-1) {
		goto c3
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	f9 = float64(0)
	if base.F64_gt(f8, f9)|base.F64_lt(f8, f9) == 1 {
		goto aW
	}
M:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aN
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = sB
	if 1 < uint64(aN+-1) {
		goto c4
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	gb = float64(0)
	if base.F64_gt(ga, gb)|base.F64_lt(ga, gb) == 1 {
		goto aX
	}
N:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = aO
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sN
	if 1 < uint64(aO+-1) {
		goto c5
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	gd = float64(0)
	if base.F64_gt(gc, gd)|base.F64_lt(gc, gd) == 1 {
		goto aY
	}
O:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aP
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = sU
	if 1 < uint64(aP+-1) {
		goto c6
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) == 1 {
		goto aZ
	}
P:
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tf
	goto b
ci:
	if ek == 0 {
		goto aD
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = sg
	jC = Fn10003(m, b+992)
	a = m.M
	if jC == 0 {
		goto aD
	}
	goto aC
L:
	em = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = em
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = em
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(bY)
	bZ = d + bY
	sl = int64(*(*uint8)(unsafe.Add(a, uint32(bZ)+416)))
	u2 = *(*float64)(unsafe.Add(a, uint32(bZ)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = u2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = sn
	Fn10157(m, b+6000, b+944, 111656, 3727176)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = sr
	Fn9870(m, b+6064, b+928, b+912, b+896)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto aV
c0:
	if el != 0 {
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 4607182418800017408
	goto L
c1:
	f6 = aT
	goto c2
c7:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sk
	bX = Fn10003(m, b+960)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 2
	if bX != 0 {
		goto c8
	}
	f7 = float64(1)
c9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f7
	if bX != 0 {
		goto aV
	}
	goto L
c8:
	f7 = float64(0)
	goto c9
aW:
	sv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sw
	Fn10157(m, b+6032, b+864, 111656, 3727248)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sy
	Fn10157(m, b+6016, b+848, 368, 3727320)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = sA
	jJ = Fn10129(m, b+832, 48336, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.F64_convert_i32_s(jJ)
	goto M
c3:
	if aM == 0 {
		goto M
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = su
	jG = Fn10003(m, b+880)
	a = m.M
	if jG == 0 {
		goto M
	}
	goto aW
aX:
	en = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = en
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = en
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(b0)
	b1 = d + b0
	sE = int64(*(*uint8)(unsafe.Add(a, uint32(b1)+416)))
	u3 = *(*float64)(unsafe.Add(a, uint32(b1)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = sG
	Fn10157(m, b+5968, b+800, 111688, 3727392)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = sK
	Fn9870(m, b+8704, b+784, b+768, b+752)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = sM
	goto N
c4:
	if aN == 0 {
		goto N
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = sD
	jK = Fn10003(m, b+816)
	a = m.M
	if jK == 0 {
		goto N
	}
	goto aX
aY:
	sQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sR
	Fn10157(m, b+8704, b+720, 111688, 3727464)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eo
	Fn10157(m, b+5984, b+704, 368, 3727536)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = sT
	jQ = Fn10129(m, b+688, 123720, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 2
	if jQ != 0 {
		goto da
	}
	ge = float64(1)
db:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ge
	goto O
c5:
	if aO == 0 {
		goto O
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = sP
	jN = Fn10003(m, b+736)
	a = m.M
	if jN == 0 {
		goto O
	}
	goto aY
da:
	ge = float64(0)
	goto db
aZ:
	sX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s0
	Fn10155(m, b+8704, b+656, 433872, 3727608, 1)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = s2
	b2 = 2
	Fn9120(m, b+5936, b2)
	a = m.M
	u4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	C = d + base.I32_trunc_sat_f64_u(u4)
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 4607182418800017408
	jT = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(jT)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	if b3 != 0 {
		goto dc
	}
	jU = Fn10115(m, 434504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = base.F64_convert_i32_u(jU)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eq
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = s5
	Fn9394(m, b+8704, b+640, 2255208, b+624)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
dd:
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = er
	es = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = es
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = er
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tb
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s8
	Fn9876(m, b+4864, b+608, b+592, b+576, b+560)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if 1 < uint64(et+-1) {
		goto de
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	gi = float64(0)
	aG = base.F64_gt(gh, gi) | base.F64_lt(gh, gi) ^ 1
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(aG)
	goto P
c6:
	if aP == 0 {
		goto P
	}
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = sW
	jR = Fn10003(m, b+672)
	a = m.M
	if jR == 0 {
		goto P
	}
	goto aZ
dc:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(b3)
	goto dd
de:
	if base.B2i32(et == 0) != 0 {
		aG = 1
		goto a0
	}
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = td
	jX = Fn10003(m, b+544)
	a = m.M
	aG = base.B2i32(jX == 0)
	goto a0
aE:
	ex = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ex
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ex
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(b6)
	b7 = d + b6
	tl = int64(*(*uint8)(unsafe.Add(a, uint32(b7)+672)))
	u6 = *(*float64)(unsafe.Add(a, uint32(b7)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = tn
	Fn10157(m, b+5984, b+464, 129200, 3727680)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = ag
	ey = 4691208746662100992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = ey
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ey
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = tr
	Fn9876(m, b+5968, b+448, b+432, b+416, b+400)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	if 1 < uint64(eA+-1) {
		goto df
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) == 1 {
		goto a1
	}
Q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = aQ
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = tL
	if 1 < uint64(aQ+-1) {
		goto dg
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	gr = float64(0)
	if base.F64_gt(gq, gr)|base.F64_lt(gq, gr) == 1 {
		goto a2
	}
R:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = aR
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = tV
	if 1 < uint64(aR+-1) {
		goto dh
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	gt = float64(0)
	if base.F64_gt(gs, gt)|base.F64_lt(gs, gt) == 1 {
		goto a3
	}
S:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = uc
	goto b
cj:
	if ew == 0 {
		goto aF
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = tk
	jZ = Fn10003(m, b+480)
	a = m.M
	if jZ == 0 {
		goto aF
	}
	goto aE
a1:
	tu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = tx
	Fn10155(m, b+5936, b+368, 433872, 3727752, 1)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = tz
	b8 = 2
	Fn9120(m, b+5904, b8)
	a = m.M
	u7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	D = d + base.I32_trunc_sat_f64_u(u7)
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 4607182418800017408
	j4 = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(j4)
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	if b9 != 0 {
		goto di
	}
	j5 = Fn10115(m, 434544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = base.F64_convert_i32_u(j5)
	eB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tC
	Fn9394(m, b+8704, b+352, 2255280, b+336)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
dj:
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = eC
	eD = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = eD
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	tG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eC
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tF
	Fn9876(m, b+4752, b+320, b+304, b+288, b+272)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	if 1 < uint64(eE+-1) {
		goto dk
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	gp = float64(0)
	aH = base.F64_gt(gn, gp) | base.F64_lt(gn, gp) ^ 1
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(aH)
	goto Q
df:
	if eA == 0 {
		goto Q
	}
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tt
	j2 = Fn10003(m, b+384)
	a = m.M
	if j2 == 0 {
		goto Q
	}
	goto a1
di:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(b9)
	goto dj
dk:
	if base.B2i32(eE == 0) != 0 {
		aH = 1
		goto a4
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tK
	j8 = Fn10003(m, b+256)
	a = m.M
	aH = base.B2i32(j8 == 0)
	goto a4
a2:
	tO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tP
	Fn10157(m, b+8704, b+224, 124488, 3727824)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = eF
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = tQ
	if base.I32_wrap_i64(eF) != 72 {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 1
	u8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	kb = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(u8))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_u(kb)
dm:
	eG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = eG
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tU
	eH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	kd = Fn10154(m, b+192, b+176)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_s(kd)
	goto R
dg:
	if aQ == 0 {
		goto R
	}
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tN
	j9 = Fn10003(m, b+240)
	a = m.M
	if j9 == 0 {
		goto R
	}
	goto a2
dl:
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = tS
	Fn9872(m, b+5920, b+208)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto dm
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = f
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(ca)
	eI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = eI
	cb = d + ca
	u9 = *(*float64)(unsafe.Add(a, uint32(cb)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = u9
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eJ
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tY
	Fn10157(m, b+5872, b+144, 107440, 3727896)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t0
	Fn10157(m, b+5856, b+128, 124488, 3727968)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	eK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = eK
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eK
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t2
	Fn9878(m, b+5840, b+112, b+96)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t8
	Fn9870(m, b+8704, b+80, b+64, b+48)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ua
	goto S
dh:
	if aR == 0 {
		goto S
	}
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = tX
	ke = Fn10003(m, b+160)
	a = m.M
	if ke == 0 {
		goto S
	}
	goto a3
b6:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
br:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gp, b, gq, gr, bI, c, l, gs, n, at, gt, bJ, bK, bL, gu, gv int32
	var bM, o, gw, p, au, gx, bN, bO, bP, gy, gz, gA, bQ, bR, bS, bT int32
	var bU, q, bV, r, gB, s, av, gC, bW, bX, bY, gD, gE, gF, gG, gH int32
	var gI, gJ, bZ, t, gK, u, aw, gL, b0, b1, b2, gM, b3, v, gN, w int32
	var ax, gO, b4, b5, b6, gP, gQ, gR, b7, gS, gT, gU, h, gV, b8, x int32
	var gW, y, ay, gX, b9, ca, cb, cc, z, gY, A, az, gZ, cd, ce, cf int32
	var g0, g1, g2, g3, g4, cg, g5, g6, g7, ch, B, g8, C, aA, g9, ci int32
	var cj, ck, ha, cl, D, hb, E, aB, hc, cm, cn, co, hd, he, hf, hg int32
	var cp, hh, hi, hj, cq, F, hk, G, aC, hl, cr, cs, ct, hm, hn, ho int32
	var hp, cu, hq, hr, hs, cv, H, ht, I, aD, hu, cw, cx, cy, hv, hw int32
	var hx, hy, cz, hz, hA, hB, cA, J, hC, K, aE, hD, cB, cC, cD, hE int32
	var hF, hG, hH, cE, hI, hJ, hK, cF, L, hL, N, aF, hM, cG, cH, cI int32
	var hN, cJ, O, hO, P, aG, hP, cK, cL, cM, hQ, hR, hS, hT, hU, cN int32
	var Q, hV, R, aH, hW, cO, cP, cQ, hX, hY, hZ, h0, cR, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, S, T, cS, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, U, V, cT, iu int32
	var iv, iw, ix, iy, iz, iA, iB, iC, cU, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, cV, cW, cX, iN, iO, iP, iQ, iR, iS, cY, iT, iU, iV int32
	var iW, iX, iY, iZ, cZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, W, X, c0, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, c1, c2, c3, jq, jr, js, jt, ju, jv, c4, jw, jx, jy, jz int32
	var jA, jB, jC, c5, jD, jE, jF, jG, jH, jI, jJ, c6, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, Y, Z, c7, jW, jX, jY, c8, jZ int32
	var j0, j1, j2, c9, aa, j3, ab, aI, j4, da, db, dc, j5, j6, dd, ac int32
	var j7, ad, aJ, j8, de, df, dg, j9, ka, dh, ae, kb, af, aK, kc, di int32
	var dj, dk, kd, ke, dl, e, kf, kg, dm, kh, ki, dn, ag, kj, ah, aL int32
	var kk, do, dp, dq, kl, km, kn, ko, kp, kq, ai, aj, dr, kr, ks, kt int32
	var d, ku, kv, kw, kx, ds, dt, ky, kz, kA, kB, kC, kD, aM, kE, du int64
	var dv, kF, kG, kH, kI, kJ, kK, aN, kL, kM, kN, kO, kP, dw, dx, dy int64
	var dz, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4 int64
	var k5, k6, k7, dA, dB, k8, k9, la, lb, lc, f, ld, le, lf, lg, lh int64
	var li, dC, dD, dE, dF, lj, lk, ll, lm, dG, dH, ln, lo, lp, lq, lr int64
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, dI int64
	var dJ, dK, lH, dL, dM, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, dN, lR int64
	var lS, lT, lU, dO, dP, dQ, dR, aO, lV, lW, lX, dS, dT, lY, lZ, l3 int64
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, dU, dV, dW, dX, aP, dY int64
	var me, mf, dZ, d0, d1, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int64
	var mr, ms, mt, mu, mv, mw, mx, d2, d3, d4, d5, aQ, d6, my, mz, d7 int64
	var d8, d9, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, mR, ea, eb, mS, mT, mU, mV, ec, ed, mW, mX, mY, mZ int64
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, ee, ef, eg, nc int64
	var eh, ei, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, ej, ek, no int64
	var np, el, nq, nr, ns, nt, aR, aS, em, en, nu, nv, ak, eo, ep, nw int64
	var nx, ny, nz, aT, aU, nA, nB, nC, nD, aV, nE, nF, aW, aX, nG, nH int64
	var nI, nJ, nK, nL, nM, nN, eq, nO, nP, nQ, nR, nS, nT, nU, nV, nW int64
	var er, es, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, aY, aZ, et, eu int64
	var n7, n8, al, ev, ew, n9, oa, ob, oc, a0, a1, od, oe, of, og, a2 int64
	var oh, oi, a3, a4, oj, ok, ol, om, on, oo, ex, op, oq, or, os, ot int64
	var ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, ey, oI int64
	var oJ, oK, oL, oM, oN, ez, eA, a5, eB, oO, oP, eC, eD, eE, oQ, oR int64
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, eF, o4, o5, eG int64
	var o6, o7, a6, o8, o9, pa, pb, pc, a7, pd, eH, eI, pe, pf, pg, ph int64
	var pi, pj, pk, pl, eJ, eK, eL, eM, pm, pn, po, pp, a8, eN, eO, pq int64
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, eP, pB, pC, eQ, pD, pE int64
	var pF, pG, eR, eS, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, eT int64
	var pS, pT, eU, eV, pU, pV, eW, pW, pX, eX, eY, eZ, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, p6, p7, a9, ba, e0, e1, p8, p9, am, e2, e3, qa int64
	var qb, qc, qd, bb, bc, qe, qf, qg, qh, bd, e4, e5, e6, e7, qi, qj int64
	var qk, ql, qm, qn, qo, qp, e8, qq, qr, qs, qt, qu, qv, qw, qx, qy int64
	var e9, fa, qz, qA, qB, qC, qD, qE, fb, qF, qG, fc, qH, qI, be, qJ int64
	var qK, qL, qM, qN, bf, qO, fd, fe, qP, qQ, qR, qS, qT, qU, qV, qW int64
	var ff, fg, fh, fi, qX, qY, qZ, q0, an, fj, fk, q1, q2, q3, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, fl, rc, rd, fm, re, rf, rg, rh, fn, fo int64
	var ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, fp, rt, ru, fq, rv int64
	var rw, rx, ry, fr, fs, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ int64
	var ft, rK, rL, fu, rM, rN, rO, rP, bg, bh, fv, fw, rQ, rR, ao, fx int64
	var fy, rS, rT, rU, rV, bi, bj, rW, rX, rY, rZ, bk, fz, fA, fB, fC int64
	var r0, r1, r2, r3, r4, r5, r6, r7, fD, r8, r9, sa, sb, sc, sd, se int64
	var sf, sg, fE, fF, sh, si, sj, sk, sl, sm, bl, fG, sn, so, sp, sq int64
	var sr, ss, fH, st, su, sv, sw, sx, sy, sz, sA, sB, fI, fJ, sC, sD int64
	var sE, sF, sG, sH, sI, sJ, bm, bn, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, bo, bp, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5 int64
	var s6, s7, s8, bq, fK, s9, ta, tb, tc, td, te, tf, fL, fM, fN, tg int64
	var fO, fP, br, bs, th, ti, tj, tk, tl, tm, fQ, tn, to, tp, tq, tr int64
	var fR, fS, ts, tt, tu, tv, fT int64
	var tw, tx, ty, tz, tA, i, fU, bt, fV, fW, bu, bv, fX, tB, tC, tD float64
	var tE, tF, tG, tH, tI, tJ, bw, tK, g, tL, tM, tN, tO, tP, tQ, tR float64
	var tS, tT, tU, tV, bx, tW, fY, fZ, f0, tX, tY, tZ, t0, t1, t2, t3 float64
	var t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, by, ug, f1, f2 float64
	var ap, f3, f4, aq, f5, f6, f7, uh, ui, f8, f9, uj, j, ga, bz, gb float64
	var gc, bA, gd, uk, bB, ul, um, bC, un, uo, up, ge, ar, gf, gg, gh float64
	var uq, k, gi, bD, gj, gk, bE, gl, ur, bF, us, ut, bG, uu, uv, bH float64
	var uw, gm, as, gn, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI float64
	var uJ, uK, uL float64
	_, _, _ = gV, iQ, jt
	gp = m.G0
	b = gp - 7104
	m.G0 = b
	if 33030144 <= uint32(b+5040) {
		goto q
	}
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gq-(b+5040)) < 131073 {
		goto q
	}
	Fn8678(m, b+5040)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	bI = 0
	c = *(*int32)(unsafe.Add(a, _consts[103]))
	tw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ku == 7 {
		goto af
	}
	l = bI
ag:
	if l == 0 {
		n = bI
		goto ah
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = gs
ah:
	if n == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[328])))
	if int32(uint32(at)>>16) != n {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bJ = c + gt
	bK = at & 65535
	bL = bK << 3
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = kv
	tx = *(*float64)(unsafe.Add(a, uint32(bJ+bL+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tx
ai:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ds
	Fn10157(m, b+4992, b+4000, 125312, 3020424)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = kz
	bM = 0
	ty = *(*float64)(unsafe.Add(a, uint32(l2)))
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kA == 7 {
		goto aj
	}
	o = bM
ak:
	if o == 0 {
		p = bM
		goto al
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = gw
al:
	if p == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[331])))
	if int32(uint32(au)>>16) != p {
		goto s
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bN = c + gx
	bO = au & 65535
	bP = bO << 3
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = kB
	tz = *(*float64)(unsafe.Add(a, uint32(bN+bP+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tz
am:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = aM
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = kE
	if base.I32_wrap_i64(aM) != 4 {
		goto an
	}
	du = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = du
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dv
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dv
	Fn9070(m, b+7088, 6, b+3952, b+3936)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = kI
	tA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	bu = tA
ao:
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		aN = 7
		fX = bv
		goto ap
	}
	bT = 0
	bU = Fn10106(m, bT, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bU))) = bT
	aN = 72
	fX = base.F64_convert_i32_u(bU)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = aN
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = kL
	q = int32(*(*uint8)(unsafe.Add(a, _consts[332])))
b:
	bV = 0
	tB = *(*float64)(unsafe.Add(a, uint32(l2)))
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kM == 7 {
		goto aq
	}
	r = bV
ar:
	if r == 0 {
		s = bV
		goto as
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = gB
as:
	if s == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+3020568+s<<2&28)))
	if int32(uint32(av)>>16) != s {
		goto t
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bW = c + gC
	bX = av & 65535
	bY = bX << 3
	kN = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = kN
	tC = *(*float64)(unsafe.Add(a, uint32(bW+bY+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tC
at:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dw
	Fn10157(m, b+7088, b+3904, 125312, 3020640)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = dy
	gF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gF != 72 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 1
	tD = *(*float64)(unsafe.Add(a, uint32(l2)))
	gG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(tD))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = base.F64_convert_i32_u(gG)
av:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	if kS != 1 {
		goto u
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	if kT != 1 {
		goto u
	}
	tE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	tF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	if base.F64_lt(tE, tF) != 0 {
		goto v
	}
c:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	if bl == 0 {
		goto aw
	}
	ux = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	c8 = base.I32_trunc_sat_f64_u(ux)
	if bl != 7 {
		goto w
	}
	if c8 != 0 {
		goto w
	}
aw:
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = fG
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = 0
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = fH
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	if st != fH {
		goto ay
	}
	uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	if base.F64_gt(uy, float64(0)) != 0 {
		goto x
	}
f:
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	m.G0 = b + 7104
	return
a:
	return
af:
	l = base.I32_trunc_sat_f64_u(tw)
	goto ag
r:
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kx
	Fn9162(m, b+7088, b+4016, 245536, 3020352)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto ai
aj:
	o = base.I32_trunc_sat_f64_u(ty)
	goto ak
s:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = kD
	Fn9162(m, b+7088, b+3984, 244056, 3020496)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto am
an:
	if aM == 1 {
		bQ = b + 5008
		goto az
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = kK
	Fn9067(m, b+7088, b+3968)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	bQ = b + 7088
az:
	i = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 1
	fW = base.F64_convert_i32_u(bS & 4096)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = fW
	bu = fW
	goto ao
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bR = 0
		goto aC
	}
	fU = float64(4.294967296e+09)
	bt = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), fU)), i)
	if base.F64_lt(bt, float64(0)) != 0 {
		goto aD
	}
	fV = bt
aE:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fV))
aC:
	bS = bR
	goto aB
aD:
	fV = base.F64_add(bt, fU)
	goto aE
aq:
	r = base.I32_trunc_sat_f64_u(tB)
	goto ar
t:
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = kP
	Fn9162(m, b+7088, b+3920, 245536, 3020568)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto at
au:
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = kR
	Fn9872(m, b+4944, b+3888)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto av
v:
	bZ = 0
	tG = *(*float64)(unsafe.Add(a, uint32(l2)))
	kY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kY == 7 {
		goto aF
	}
	t = bZ
aG:
	if t == 0 {
		u = bZ
		goto aH
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = gK
aH:
	if u == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+3020712+u<<2&28)))
	if int32(uint32(aw)>>16) != u {
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	b0 = c + gL
	b1 = aw & 65535
	b2 = b1 << 3
	kZ = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = kZ
	tH = *(*float64)(unsafe.Add(a, uint32(b0+b2+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tH
aI:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = k3
	b3 = 0
	tI = *(*float64)(unsafe.Add(a, uint32(l2)))
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k4 == 7 {
		goto aJ
	}
	v = b3
aK:
	if v == 0 {
		w = b3
		goto aL
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = gN
aL:
	if w == 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+3020784+w<<2&28)))
	if int32(uint32(ax)>>16) != w {
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	b4 = c + gO
	b5 = ax & 65535
	b6 = b5 << 3
	k5 = int64(*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = k5
	tJ = *(*float64)(unsafe.Add(a, uint32(b4+b6+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tJ
aM:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dA
	Fn10157(m, b+4896, b+3808, 125312, 3020856)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if gR != 195 {
		goto g
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	if k8 != 1 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	if base.F64_ge(bw, float64(0)) == 0 {
		goto g
	}
	tK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	b7 = c + base.I32_trunc_sat_f64_u(tK)
	gS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if base.F64_lt(bw, base.F64_convert_i32_s(gS)) == 0 {
		goto g
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(bw))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = base.F64_convert_i32_u(gT)
aN:
	g = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	f = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if f != 1 {
		goto aO
	}
	if base.F64_eq(g, float64(32)) != 0 {
		goto e
	}
	if base.F64_eq(g, float64(160)) != 0 {
		goto e
	}
	if base.F64_eq(g, float64(9)) != 0 {
		goto e
	}
	if base.F64_eq(g, float64(13)) != 0 {
		goto A
	}
	if base.F64_eq(g, float64(10)) != 0 {
		goto d
	}
	if base.F64_eq(g, float64(8232)) != 0 {
		goto d
	}
	if base.F64_eq(g, float64(8233)) != 0 {
		goto d
	}
	if base.F64_eq(g, float64(47)) != 0 {
		goto B
	}
C:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = oH
	Fn2256(m, b+7088, b+3760)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if 1 < uint64(ey+-1) {
		goto aP
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	f7 = float64(0)
	if base.F64_gt(f6, f7)|base.F64_lt(f6, f7) == 1 {
		goto D
	}
E:
	eF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = eF
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = o5
	eG = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eF
	iH = Fn10154(m, b+3600, b+3584)
	a = m.M
	if iH == 0 {
		goto h
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = o7
	Fn10155(m, b+7088, b+3568, 261352, 3023160, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = a6
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = o8
	if 1 < uint64(a6+-1) {
		goto aQ
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	f9 = float64(0)
	if base.F64_gt(f8, f9)|base.F64_lt(f8, f9) == 1 {
		goto h
	}
F:
	pb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = pc
	Fn10155(m, b+7088, b+3536, 244056, 3023232, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = a7
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = pd
	if base.I32_wrap_i64(a7) != 4 {
		goto aR
	}
	eH = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = eH
	eI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = eI
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eI
	Fn9070(m, b+7088, 6, b+3504, b+3488)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = ph
	uj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	bA = uj
aS:
	gd = float64(0)
	if base.F64_gt(bA, gd)|base.F64_lt(bA, gd) != 1 {
		goto h
	}
	pk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = pl
	Fn10155(m, b+7088, b+3472, 245536, 3023304, 1)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = eJ
	Fn10157(m, b+7088, b+3456, 125312, 3023376)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = eL
	pm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = pn
	Fn10155(m, b+7088, b+3440, 45304, 3023448, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = pp
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	iQ = base.B2i32(a8 != 1)
	if a8 != 1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = 1
	uk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = base.F64_add(uk, float64(1))
aU:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if iS != 195 {
		goto i
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	if pu != 1 {
		goto i
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	if base.F64_ge(bB, float64(0)) == 0 {
		goto i
	}
	ul = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	cY = c + base.I32_trunc_sat_f64_u(ul)
	iT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if base.F64_lt(bB, base.F64_convert_i32_s(iT)) == 0 {
		goto i
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(cY+base.I32_trunc_sat_f64_u(bB))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = base.F64_convert_i32_u(iU)
aV:
	eP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = eP
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = pC
	eQ = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eP
	iW = Fn10154(m, b+3360, b+3344)
	a = m.M
	if iW == 0 {
		goto c
	}
	pD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = pE
	Fn10155(m, b+7088, b+3328, 45304, 3023520, 1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = pG
	if a8 != 1 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 1
	um = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = base.F64_add(um, float64(2))
aX:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if iZ != 195 {
		goto j
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if pL != 1 {
		goto j
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	if base.F64_ge(bC, float64(0)) == 0 {
		goto j
	}
	un = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	cZ = c + base.I32_trunc_sat_f64_u(un)
	i0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if base.F64_lt(bC, base.F64_convert_i32_s(i0)) == 0 {
		goto j
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(bC))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = base.F64_convert_i32_u(i1)
aY:
	eT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = eT
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = pT
	eU = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eT
	i3 = Fn10154(m, b+3248, b+3232)
	a = m.M
	if i3 == 0 {
		goto c
	}
	eV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = eV
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = pV
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eV
	i4 = Fn10154(m, b+3216, b+3200)
	a = m.M
	if i4 != 0 {
		goto G
	}
	pW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = pX
	Fn10155(m, b+7088, b+3184, 245536, 3023592, 1)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eX
	Fn10157(m, b+7088, b+3168, 125880, 3023664)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = eZ
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = pY
	if eZ != 1 {
		goto H
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	if pZ != 1 {
		goto H
	}
	uo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	up = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	if base.F64_gt(uo, up) == 0 {
		goto c
	}
G:
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = p7
	Fn10155(m, b+7088, b+3120, 265112, 3023736, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = ba
	e0 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = e0
	e1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a9
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = p8
	Fn9870(m, b+4704, b+3104, b+3088, b+3072)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = am
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = e2
	jb = Fn10154(m, b+3056, b+3040)
	a = m.M
	if jb != 0 {
		goto b
	}
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = qd
	Fn10155(m, b+7088, b+3024, 216944, 3023808, 1)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bb
	qe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = qh
	Fn9870(m, b+7088, b+3008, b+2992, b+2976)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	if base.B2i32(bd == 0) == 0 {
		goto aZ
	}
	ar = float64(1)
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = ar
	gf = float64(0)
	if base.F64_gt(ar, gf)|base.F64_lt(ar, gf) != 0 {
		goto b
	}
	if base.I32_wrap_i64(bd) != 72 {
		goto a1
	}
	je = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ge))+12))
	if je == 0 {
		goto a2
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e4
	Fn10157(m, b+7088, b+2896, 111680, 3023880)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = e6
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ql
	Fn9870(m, b+7088, b+2880, b+2864, b+2848)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = qn
a3:
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = qw
	goto b
u:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = kX
	gI = Fn10149(m, b+3872, b+3856)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI != -1 {
		goto c
	}
	goto v
aF:
	t = base.I32_trunc_sat_f64_u(tG)
	goto aG
y:
	k0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = k1
	Fn9162(m, b+7088, b+3840, 45304, 3020712)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto aI
aJ:
	v = base.I32_trunc_sat_f64_u(tI)
	goto aK
z:
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = k7
	Fn9162(m, b+7088, b+3824, 245536, 3020784)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto aM
g:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = lc
	Fn9869(m, b+4880, b+3792, b+3776)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto aN
I:
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n6
	Fn10155(m, b+7088, b+1024, 265032, 3022512, 1)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = aZ
	et = 4688299576333959168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = et
	eu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aY
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n7
	Fn9870(m, b+4752, b+1008, b+992, b+976)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ev
	io = Fn10154(m, b+960, b+944)
	a = m.M
	if io != 0 {
		goto b
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = oc
	Fn10155(m, b+7088, b+928, 216944, 3022584, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a0
	od = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = og
	Fn9870(m, b+7088, b+912, b+896, b+880)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	if base.B2i32(a2 == 0) == 0 {
		goto a4
	}
	aq = float64(1)
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = aq
	f5 = float64(0)
	if base.F64_gt(aq, f5)|base.F64_lt(aq, f5) != 0 {
		goto b
	}
	if base.I32_wrap_i64(a2) != 72 {
		goto a6
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f4))+12))
	if ir == 0 {
		goto a7
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oi
	Fn10157(m, b+7088, b+800, 111680, 3022656)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = om
	Fn9870(m, b+4800, b+784, b+768, b+752)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
a8:
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = ov
	goto b
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn10017(m, 42, 96824)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn10017(m, 42, 96824)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 42, 96824)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = m7
	cN = 0
	ud = *(*float64)(unsafe.Add(a, uint32(l2)))
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m8 == 7 {
		goto be
	}
	Q = cN
bf:
	if Q == 0 {
		R = cN
		goto bg
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = hV
bg:
	if R == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+3022368+R<<2&28)))
	if int32(uint32(aH)>>16) != R {
		goto K
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	cO = c + hW
	cP = aH & 65535
	cQ = cP << 3
	m9 = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = m9
	ue = *(*float64)(unsafe.Add(a, uint32(cO+cQ+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ue
bh:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	Fn10157(m, b+7088, b+1920, 125312, 3022440)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = eg
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = nc
	if eg != 1 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = 1
	uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = base.F64_add(uf, float64(1))
bj:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if h0 != 195 {
		goto k
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if nh != 1 {
		goto k
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	if base.F64_ge(by, float64(0)) == 0 {
		goto k
	}
	ug = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	cR = c + base.I32_trunc_sat_f64_u(ug)
	h1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if base.F64_lt(by, base.F64_convert_i32_s(h1)) == 0 {
		goto k
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(by))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = base.F64_convert_i32_u(h2)
bk:
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if ej != 1 {
		goto bl
	}
	if base.F64_ne(f1, float64(42)) != 0 {
		goto p
	}
	goto I
L:
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = m5
	Fn9162(m, b+7088, b+1952, 45304, 3022296)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto J
d:
	cv = 0
	t1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ma = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ma == 7 {
		goto bm
	}
	H = cv
bn:
	if H == 0 {
		I = cv
		goto bo
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = ht
bo:
	if I == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+3021576+I<<2&28)))
	if int32(uint32(aD)>>16) != I {
		goto M
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	cw = c + hu
	cx = aD & 65535
	cy = cx << 3
	mb = int64(*(*uint8)(unsafe.Add(a, uint32(cw+cx+cy&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = mb
	t2 = *(*float64)(unsafe.Add(a, uint32(cw+cy+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = t2
bp:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	Fn10157(m, b+7088, b+432, 125312, 3021648)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dW
	Fn9067(m, b+7088, b+416)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = aP
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = dY
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = aP
	if base.I32_wrap_i64(aP) != 4 {
		goto bq
	}
	dZ = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = dZ
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d0
	Fn9085(m, b+7088, b+400)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = d1
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = mg
	cz = base.B2i32(d1 == 1)
br:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if mh != 1 {
		goto N
	}
	if cz == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 1
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	t4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_add(t3, t4)
bs:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if hA == 0 {
		goto bb
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mr
	Fn9166(m, b+7088, b+352, 125312, b+336, 3021720, 1)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = mt
	cA = 0
	t5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mu == 7 {
		goto bt
	}
	J = cA
bu:
	if J == 0 {
		K = cA
		goto bv
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = hC
bv:
	if K == 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+3021792+K<<2&28)))
	if int32(uint32(aE)>>16) != K {
		goto O
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	cB = c + hD
	cC = aE & 65535
	cD = cC << 3
	mv = int64(*(*uint8)(unsafe.Add(a, uint32(cB+cC+cD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = mv
	t6 = *(*float64)(unsafe.Add(a, uint32(cB+cD+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = t6
bw:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d2
	Fn10157(m, b+7088, b+304, 125896, 3021864)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	Fn9067(m, b+7088, b+288)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = aQ
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = d6
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = aQ
	if base.I32_wrap_i64(aQ) != 4 {
		goto bx
	}
	d7 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d7
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	Fn9085(m, b+7088, b+272)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = d9
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = mA
	cE = base.B2i32(d9 == 1)
by:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if mB != 1 {
		goto P
	}
	if cE == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 1
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	t8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_add(t7, t8)
bz:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if hJ == 0 {
		goto ba
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mL
	Fn9166(m, b+7088, b+224, 125896, b+208, 3021936, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = mN
	cF = 0
	t9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mO == 7 {
		goto bA
	}
	L = cF
bB:
	if L == 0 {
		N = cF
		goto bC
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = hL
bC:
	if N == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+3022008+N<<2&28)))
	if int32(uint32(aF)>>16) != N {
		goto Q
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	cG = c + hM
	cH = aF & 65535
	cI = cH << 3
	mP = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = mP
	ua = *(*float64)(unsafe.Add(a, uint32(cG+cI+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ua
bD:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = ea
	cJ = 0
	ub = *(*float64)(unsafe.Add(a, uint32(l2)))
	mS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mS == 7 {
		goto bE
	}
	O = cJ
bF:
	if O == 0 {
		P = cJ
		goto bG
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = hO
bG:
	if P == 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+3022080+P<<2&28)))
	if int32(uint32(aG)>>16) != P {
		goto R
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	cK = c + hP
	cL = aG & 65535
	cM = cL << 3
	mT = int64(*(*uint8)(unsafe.Add(a, uint32(cK+cL+cM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = mT
	uc = *(*float64)(unsafe.Add(a, uint32(cK+cM+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = uc
bH:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ec
	Fn10157(m, b+7088, b+160, 125312, 3022152)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = mX
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	if hS == 0 {
		goto a9
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m1
	Fn9166(m, b+7088, b+144, 125880, b+128, 3022224, 1)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = m3
	goto b
A:
	ch = 0
	tR = *(*float64)(unsafe.Add(a, uint32(l2)))
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lx == 7 {
		goto bI
	}
	B = ch
bJ:
	if B == 0 {
		C = ch
		goto bK
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = g8
bK:
	if C == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+3021144+C<<2&28)))
	if int32(uint32(aA)>>16) != C {
		goto S
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	ci = c + g9
	cj = aA & 65535
	ck = cj << 3
	ly = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = ly
	tS = *(*float64)(unsafe.Add(a, uint32(ci+ck+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tS
bL:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = lC
	cl = 0
	tT = *(*float64)(unsafe.Add(a, uint32(l2)))
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lD == 7 {
		goto bM
	}
	D = cl
bN:
	if D == 0 {
		E = cl
		goto bO
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = hb
bO:
	if E == 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+3021216+E<<2&28)))
	if int32(uint32(aB)>>16) != E {
		goto T
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	cm = c + hc
	cn = aB & 65535
	co = cn << 3
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = lE
	tU = *(*float64)(unsafe.Add(a, uint32(cm+co+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tU
bP:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dI
	Fn10157(m, b+7088, b+656, 125312, 3021288)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = dK
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = lH
	if dK != 1 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = 1
	tV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = base.F64_add(tV, float64(1))
bR:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if hg != 195 {
		goto l
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if lM != 1 {
		goto l
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	if base.F64_ge(bx, float64(0)) == 0 {
		goto l
	}
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	cp = c + base.I32_trunc_sat_f64_u(tW)
	hh = *(*int32)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(bx, base.F64_convert_i32_s(hh)) == 0 {
		goto l
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(bx))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 1
	fY = base.F64_convert_i32_u(hi)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = fY
	f0 = fY
bS:
	if base.F64_eq(f0, float64(10)) != 0 {
		goto U
	}
	goto d
e:
	cc = 0
	tN = *(*float64)(unsafe.Add(a, uint32(l2)))
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lf == 7 {
		goto bT
	}
	z = cc
bU:
	if z == 0 {
		A = cc
		goto bV
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = gY
bV:
	if A == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+3020928+A<<2&28)))
	if int32(uint32(az)>>16) != A {
		goto V
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	cd = c + gZ
	ce = az & 65535
	cf = ce << 3
	lg = int64(*(*uint8)(unsafe.Add(a, uint32(cd+ce+cf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = lg
	tO = *(*float64)(unsafe.Add(a, uint32(cd+cf+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tO
bW:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	Fn10157(m, b+7088, b+96, 125312, 3021000)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dE
	Fn9067(m, b+4912, b+80)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = lm
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	if g3 != 4 {
		goto bX
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dG
	dH = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	Fn9085(m, b+4848, b+64)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	cg = base.B2i32(ln == 1)
bY:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if lo != 1 {
		goto W
	}
	if cg == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 1
	tP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	tQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_add(tP, tQ)
bZ:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if g6 == 0 {
		goto bd
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lw
	Fn9166(m, b+4816, b+16, 125312, b, 3021072, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto b
B:
	b8 = 0
	tL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ld == 7 {
		goto b0
	}
	x = b8
b1:
	if x == 0 {
		y = b8
		goto b2
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = gW
b2:
	if y == 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+3022296+y<<2&28)))
	if int32(uint32(ay)>>16) != y {
		goto L
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	b9 = c + gX
	ca = ay & 65535
	cb = ca << 3
	le = int64(*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = le
	tM = *(*float64)(unsafe.Add(a, uint32(b9+cb+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tM
	goto J
aO:
	h = base.I32_trunc_sat_f64_u(g)
	gV = base.B2i32(base.I32_wrap_i64(f) != 1)
	if base.I32_wrap_i64(f) != 1 {
		goto b3
	}
	if h == 32 {
		goto e
	}
b3:
	if base.I32_wrap_i64(f) != 1 {
		goto b4
	}
	if h == 160 {
		goto e
	}
b4:
	if base.I32_wrap_i64(f) != 1 {
		goto b5
	}
	if h == 9 {
		goto e
	}
b5:
	if base.I32_wrap_i64(f) != 1 {
		goto b6
	}
	if h == 13 {
		goto A
	}
b6:
	if base.I32_wrap_i64(f) != 1 {
		goto b7
	}
	if h == 10 {
		goto d
	}
b7:
	if base.I32_wrap_i64(f) != 1 {
		goto b8
	}
	if h == 8232 {
		goto d
	}
b8:
	if base.I32_wrap_i64(f) != 1 {
		goto b9
	}
	if h == 8233 {
		goto d
	}
b9:
	if base.I32_wrap_i64(f) != 1 {
		goto C
	}
	if h != 47 {
		goto C
	}
	goto B
b0:
	x = base.I32_trunc_sat_f64_u(tL)
	goto b1
bT:
	z = base.I32_trunc_sat_f64_u(tN)
	goto bU
V:
	lh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = li
	Fn9162(m, b+7088, b+112, 245536, 3020928)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto bW
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = 4607182418800017408
	cg = 1
	goto bY
W:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ls
	Fn9558(m, b+4832, b+48, b+32)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto bZ
bI:
	B = base.I32_trunc_sat_f64_u(tR)
	goto bJ
S:
	lz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lA
	Fn9162(m, b+7088, b+688, 45304, 3021144)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto bL
bM:
	D = base.I32_trunc_sat_f64_u(tT)
	goto bN
T:
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lG
	Fn9162(m, b+7088, b+672, 245536, 3021216)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto bP
bQ:
	dL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = dL
	dM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dM
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dM
	Fn9558(m, b+7088, b+640, b+624)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = lL
	goto bR
U:
	cq = 0
	tX = *(*float64)(unsafe.Add(a, uint32(l2)))
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lR == 7 {
		goto ca
	}
	F = cq
cb:
	if F == 0 {
		G = cq
		goto cc
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = hk
cc:
	if G == 0 {
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+3021360+G<<2&28)))
	if int32(uint32(aC)>>16) != G {
		goto X
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	cr = c + hl
	cs = aC & 65535
	ct = cs << 3
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(cr+cs+ct&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = lS
	tY = *(*float64)(unsafe.Add(a, uint32(cr+ct+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = tY
cd:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dO
	Fn10157(m, b+7088, b+560, 125312, 3021432)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dQ
	Fn9067(m, b+7088, b+544)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = aO
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = lX
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	if base.I32_wrap_i64(aO) != 4 {
		goto ce
	}
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dS
	dT = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dS
	Fn9085(m, b+4784, b+528)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	cu = base.B2i32(lY == 1)
cf:
	if aO != 1 {
		goto Y
	}
	if cu == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 1
	t0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = base.F64_add(tZ, t0)
cg:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	if hr == 0 {
		goto bc
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l9
	Fn9166(m, b+7088, b+480, 125312, b+464, 3021504, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto d
ch:
	if base.I32_wrap_i64(dN) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fZ) != 10 {
		goto d
	}
	goto U
l:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lQ
	Fn9869(m, b+4864, b+608, b+592)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if dN != 1 {
		goto ch
	}
	f0 = fZ
	goto bS
ca:
	F = base.I32_trunc_sat_f64_u(tX)
	goto cb
X:
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lU
	Fn9162(m, b+7088, b+576, 245536, 3021360)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto cd
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 4607182418800017408
	cu = 1
	goto cf
Y:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l5
	Fn9558(m, b+4768, b+512, b+496)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto cg
bm:
	H = base.I32_trunc_sat_f64_u(t1)
	goto bn
M:
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = md
	Fn9162(m, b+7088, b+448, 245536, 3021576)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = 4607182418800017408
	cz = 1
	goto br
N:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ml
	Fn9558(m, b+7088, b+384, b+368)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = mn
	goto bs
bt:
	J = base.I32_trunc_sat_f64_u(t5)
	goto bu
O:
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mx
	Fn9162(m, b+7088, b+320, 245536, 3021792)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = 4607182418800017408
	cE = 1
	goto by
P:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mF
	Fn9558(m, b+7088, b+256, b+240)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = mH
	goto bz
bA:
	L = base.I32_trunc_sat_f64_u(t9)
	goto bB
Q:
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mR
	Fn9162(m, b+7088, b+192, 245536, 3022008)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto bD
bE:
	O = base.I32_trunc_sat_f64_u(ub)
	goto bF
R:
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mV
	Fn9162(m, b+7088, b+176, 245536, 3022080)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto bH
be:
	Q = base.I32_trunc_sat_f64_u(ud)
	goto bf
K:
	na = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nb
	Fn9162(m, b+7088, b+1936, 245536, 3022368)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto bh
bi:
	eh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = eh
	ei = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ei
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ei
	Fn9558(m, b+7088, b+1904, b+1888)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = ng
	goto bj
k:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nl
	Fn9869(m, b+7088, b+1872, b+1856)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = nn
	goto bk
p:
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = ek
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = np
	el = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ek
	h4 = Fn10154(m, b+1840, b+1824)
	a = m.M
	if h4 == 0 {
		goto c
	}
	nq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = nt
	Fn10155(m, b+7088, b+1808, 265112, 3022728, 1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = aS
	em = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = em
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aR
	nu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = nu
	Fn9870(m, b+4736, b+1792, b+1776, b+1760)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ak
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eo
	h7 = Fn10154(m, b+1744, b+1728)
	a = m.M
	if h7 != 0 {
		goto b
	}
	nw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = nz
	Fn10155(m, b+7088, b+1712, 216944, 3022800, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aT
	nA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nD
	Fn9870(m, b+7088, b+1696, b+1680, b+1664)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	if base.B2i32(aV == 0) == 0 {
		goto ci
	}
	ap = float64(1)
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = ap
	f3 = float64(0)
	if base.F64_gt(ap, f3)|base.F64_lt(ap, f3) != 0 {
		goto b
	}
	if base.I32_wrap_i64(aV) != 72 {
		goto ck
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f2))+12))
	if ia == 0 {
		goto cl
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = nF
	Fn10157(m, b+7088, b+1584, 111680, 3022872)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aW
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nJ
	Fn9870(m, b+7088, b+1568, b+1552, b+1536)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = nL
cm:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = nU
	goto b
bl:
	if base.I32_wrap_i64(ej) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(f1) == 42 {
		goto I
	}
	goto p
ci:
	ap = base.F64_convert_i32_u(base.B2i32(aV == 7) & base.B2i32(base.I32_trunc_sat_f64_u(f2) == 0))
	goto cj
ck:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = nW
	Fn10157(m, b+7088, b+1648, 111680, 6199224)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = er
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = n0
	Fn9870(m, b+7088, b+1632, b+1616, b+1600)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = n2
	goto b
cl:
	S = Fn10049(m, q, 72)
	a = m.M
	T = c + S
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S + 16
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nN
	Fn10109(m, S, cS, b+1520)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_convert_i32_u(S)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eq
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nQ
	Fn9301(m, b+7088, b+1504, b+1488)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = nS
	goto cm
a4:
	aq = base.F64_convert_i32_u(base.B2i32(a2 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(f4) == 0))
	goto a5
a6:
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ox
	Fn10157(m, b+4640, b+864, 111680, 6199152)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = oD
	Fn9870(m, b+7088, b+848, b+832, b+816)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = oF
	goto b
a7:
	U = Fn10049(m, q, 72)
	a = m.M
	V = c + U
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U + 16
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = cT
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = oo
	Fn10109(m, U, cT, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(U)
	ex = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ex
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = or
	Fn9301(m, b+7088, b+720, b+704)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = ot
	goto a8
D:
	oK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = oL
	Fn10155(m, b+4928, b+3728, 245536, 3022944, 1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = oN
	Fn10157(m, b+7088, b+3712, 125312, 3023016)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ez
	Fn9067(m, b+7088, b+3696)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = a5
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = eB
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = a5
	if base.I32_wrap_i64(a5) != 4 {
		goto cn
	}
	eC = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = eC
	eD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = eD
	Fn9085(m, b+7088, b+3680)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = eE
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = oQ
	cU = base.B2i32(eE == 1)
co:
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if oR != 1 {
		goto Z
	}
	if cU == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 1
	uh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	ui = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_add(uh, ui)
cp:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if iE == 0 {
		goto cq
	}
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = o1
	Fn9166(m, b+7088, b+3632, 125312, b+3616, 3023088, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = o3
	goto b
aP:
	if ey == 0 {
		goto E
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = oJ
	iy = Fn10003(m, b+3744)
	a = m.M
	if iy == 0 {
		goto E
	}
	goto D
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = 4607182418800017408
	cU = 1
	goto co
Z:
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = oV
	Fn9558(m, b+7088, b+3664, b+3648)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = oX
	goto cp
cq:
	Fn10017(m, 42, 96824)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = fb
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = qG
	fc = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = fb
	jk = Fn10154(m, b+2784, b+2768)
	a = m.M
	if jk == 0 {
		goto c
	}
	qH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = qI
	Fn10155(m, b+7088, b+2752, 261352, 3023952, 1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = be
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = qJ
	if 1 < uint64(be+-1) {
		goto cr
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	gh = float64(0)
	if base.F64_gt(gg, gh)|base.F64_lt(gg, gh) == 1 {
		goto c
	}
aa:
	qM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = qN
	Fn10155(m, b+7088, b+2720, 244056, 3024024, 1)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = bf
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = qO
	if base.I32_wrap_i64(bf) != 4 {
		goto cs
	}
	fd = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fd
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = fe
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fe
	Fn9070(m, b+7088, 6, b+2688, b+2672)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = qS
	uq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	bE = uq
ct:
	gl = float64(0)
	if base.F64_gt(bE, gl)|base.F64_lt(bE, gl) != 1 {
		goto c
	}
	qV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = qW
	Fn10155(m, b+7088, b+2656, 245536, 3024096, 1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ff
	Fn10157(m, b+7088, b+2640, 125312, 3024168)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = fh
	qX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = qY
	Fn10155(m, b+7088, b+2624, 45304, 3024240, 1)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = q0
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	jt = base.B2i32(an != 1)
	if an != 1 {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = 1
	ur = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = base.F64_add(ur, float64(1))
cv:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if jv != 195 {
		goto m
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	if q5 != 1 {
		goto m
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	if base.F64_ge(bF, float64(0)) == 0 {
		goto m
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	c4 = c + base.I32_trunc_sat_f64_u(us)
	jw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if base.F64_lt(bF, base.F64_convert_i32_s(jw)) == 0 {
		goto m
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c4+base.I32_trunc_sat_f64_u(bF))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = base.F64_convert_i32_u(jx)
cw:
	fl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = fl
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = rd
	fm = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fl
	jz = Fn10154(m, b+2544, b+2528)
	a = m.M
	if jz == 0 {
		goto c
	}
	re = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = rf
	Fn10155(m, b+7088, b+2512, 45304, 3024312, 1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = rh
	if an != 1 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 1
	ut = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = base.F64_add(ut, float64(2))
cy:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if jC != 195 {
		goto n
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if rm != 1 {
		goto n
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	if base.F64_ge(bG, float64(0)) == 0 {
		goto n
	}
	uu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	c5 = c + base.I32_trunc_sat_f64_u(uu)
	jD = *(*int32)(unsafe.Add(a, uint32(c5)))
	if base.F64_lt(bG, base.F64_convert_i32_s(jD)) == 0 {
		goto n
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(bG))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = base.F64_convert_i32_u(jE)
cz:
	fp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fp
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ru
	fq = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fp
	jG = Fn10154(m, b+2432, b+2416)
	a = m.M
	if jG == 0 {
		goto c
	}
	rv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = rw
	Fn10155(m, b+7088, b+2400, 45304, 3024384, 1)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = ry
	if an != 1 {
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 1
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = base.F64_add(uv, float64(3))
cB:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if jJ != 195 {
		goto o
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	if rD != 1 {
		goto o
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	if base.F64_ge(bH, float64(0)) == 0 {
		goto o
	}
	uw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	c6 = c + base.I32_trunc_sat_f64_u(uw)
	jK = *(*int32)(unsafe.Add(a, uint32(c6)))
	if base.F64_lt(bH, base.F64_convert_i32_s(jK)) == 0 {
		goto o
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(bH))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = base.F64_convert_i32_u(jL)
cC:
	ft = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = ft
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = rL
	fu = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ft
	jN = Fn10154(m, b+2320, b+2304)
	a = m.M
	if jN == 0 {
		goto c
	}
	rM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = rP
	Fn10155(m, b+7088, b+2288, 265112, 3024456, 1)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = bh
	fv = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = fv
	fw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bg
	rQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = rQ
	Fn9870(m, b+4672, b+2272, b+2256, b+2240)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ao
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fx
	jQ = Fn10154(m, b+2224, b+2208)
	a = m.M
	if jQ != 0 {
		goto b
	}
	rS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = rV
	Fn10155(m, b+7088, b+2192, 216944, 3024528, 1)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	rW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = rZ
	Fn9870(m, b+7088, b+2176, b+2160, b+2144)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	if base.B2i32(bk == 0) == 0 {
		goto cD
	}
	as = float64(1)
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = as
	gn = float64(0)
	if base.F64_gt(as, gn)|base.F64_lt(as, gn) != 0 {
		goto b
	}
	if base.I32_wrap_i64(bk) != 72 {
		goto cF
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gm))+12))
	if jT == 0 {
		goto cG
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fz
	Fn10157(m, b+7088, b+2064, 111680, 3024600)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fB
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = r3
	Fn9870(m, b+7088, b+2048, b+2032, b+2016)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = r5
cH:
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = se
	goto b
aQ:
	if a6 == 0 {
		goto F
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = pa
	iJ = Fn10003(m, b+3552)
	a = m.M
	if iJ != 0 {
		goto h
	}
	goto F
aR:
	if a7 == 1 {
		cV = b + 4928
		goto cI
	}
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = pj
	Fn9067(m, b+7088, b+3520)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	cV = b + 7088
cI:
	j = *(*float64)(unsafe.Add(a, uint32(cV)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto cJ
	}
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = 1
	gc = base.F64_convert_i32_u(cX & 8192)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = gc
	bA = gc
	goto aS
cJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		cW = 0
		goto cL
	}
	ga = float64(4.294967296e+09)
	bz = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ga)), j)
	if base.F64_lt(bz, float64(0)) != 0 {
		goto cM
	}
	gb = bz
cN:
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gb))
cL:
	cX = cW
	goto cK
cM:
	gb = base.F64_add(bz, ga)
	goto cN
aT:
	eN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = eN
	eO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = eO
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eO
	Fn9558(m, b+7088, b+3424, b+3408)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = pt
	goto aU
i:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = py
	Fn9869(m, b+7088, b+3392, b+3376)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = pA
	goto aV
aW:
	eR = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = eR
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = eS
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eS
	Fn9558(m, b+7088, b+3312, b+3296)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = pK
	goto aX
j:
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = pP
	Fn9869(m, b+7088, b+3280, b+3264)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = pR
	goto aY
H:
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = p3
	i7 = Fn10149(m, b+3152, b+3136)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 1 {
		goto c
	}
	goto G
aZ:
	ar = base.F64_convert_i32_u(base.B2i32(bd == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ge) == 0))
	goto a0
a1:
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = qy
	Fn10157(m, b+7088, b+2960, 111680, 6199296)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e9
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qC
	Fn9870(m, b+7088, b+2944, b+2928, b+2912)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = qE
	goto b
a2:
	W = Fn10049(m, q, 72)
	a = m.M
	X = c + W
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W + 16
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = qp
	Fn10109(m, W, c0, b+2832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.F64_convert_i32_u(W)
	e8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e8
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = qs
	Fn9301(m, b+7088, b+2816, b+2800)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = qu
	goto a3
cr:
	if be == 0 {
		goto aa
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = qL
	jm = Fn10003(m, b+2736)
	a = m.M
	if jm != 0 {
		goto c
	}
	goto aa
cs:
	if bf == 1 {
		c1 = b + 4928
		goto cO
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = qU
	Fn9067(m, b+7088, b+2704)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	c1 = b + 7088
cO:
	k = *(*float64)(unsafe.Add(a, uint32(c1)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto cP
	}
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = 1
	gk = base.F64_convert_i32_u(c3 & 8192)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = gk
	bE = gk
	goto ct
cP:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		c2 = 0
		goto cR
	}
	gi = float64(4.294967296e+09)
	bD = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), gi)), k)
	if base.F64_lt(bD, float64(0)) != 0 {
		goto cS
	}
	gj = bD
cT:
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gj))
cR:
	c3 = c2
	goto cQ
cS:
	gj = base.F64_add(bD, gi)
	goto cT
cu:
	fj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fj
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = fk
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = q2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fk
	Fn9558(m, b+7088, b+2608, b+2592)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = q4
	goto cv
m:
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q9
	Fn9869(m, b+7088, b+2576, b+2560)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = rb
	goto cw
cx:
	fn = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = fn
	fo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = fo
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fo
	Fn9558(m, b+7088, b+2496, b+2480)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = rl
	goto cy
n:
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = rq
	Fn9869(m, b+7088, b+2464, b+2448)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = rs
	goto cz
cA:
	fr = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = fr
	fs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = fs
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fs
	Fn9558(m, b+7088, b+2384, b+2368)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = rC
	goto cB
o:
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = rH
	Fn9869(m, b+7088, b+2352, b+2336)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = rJ
	goto cC
cD:
	as = base.F64_convert_i32_u(base.B2i32(bk == 7) & base.B2i32(base.I32_trunc_sat_f64_u(gm) == 0))
	goto cE
cF:
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = sg
	Fn10157(m, b+7088, b+2128, 111680, 6199368)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fE
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = sk
	Fn9870(m, b+7088, b+2112, b+2096, b+2080)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = sm
	goto b
cG:
	Y = Fn10049(m, q, 72)
	a = m.M
	Z = c + Y
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y + 16
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = c7
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = r7
	Fn10109(m, Y, c7, b+2000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(Y)
	fD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fD
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = sa
	Fn9301(m, b+7088, b+1984, b+1968)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = sc
	goto cH
w:
	if base.I32_wrap_i64(bl) != 72 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(c+c8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = base.F64_convert_i32_u(jZ)
cV:
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = ss
	goto ax
cU:
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = so
	Fn9872(m, b+7088, b+1472)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = sq
	goto cV
x:
	c9 = 0
	uz = *(*float64)(unsafe.Add(a, uint32(l2)))
	sy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sy == 7 {
		goto cW
	}
	aa = c9
cX:
	if aa == 0 {
		ab = c9
		goto cY
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = j3
cY:
	if ab == 0 {
		goto ab
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[333])))
	if int32(uint32(aI)>>16) != ab {
		goto ab
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	da = c + j4
	db = aI & 65535
	dc = db << 3
	sz = int64(*(*uint8)(unsafe.Add(a, uint32(da+db+dc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = sz
	uA = *(*float64)(unsafe.Add(a, uint32(da+dc+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = uA
cZ:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fI
	Fn10157(m, b+4960, b+1408, 125312, 3024744)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = sF
	dd = 0
	uB = *(*float64)(unsafe.Add(a, uint32(l2)))
	sG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sG == 7 {
		goto c0
	}
	ac = dd
c1:
	if ac == 0 {
		ad = dd
		goto c2
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = j7
c2:
	if ad == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[334])))
	if int32(uint32(aJ)>>16) != ad {
		goto ac
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	de = c + j8
	df = aJ & 65535
	dg = df << 3
	sH = int64(*(*uint8)(unsafe.Add(a, uint32(de+df+dg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = sH
	uC = *(*float64)(unsafe.Add(a, uint32(de+dg+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = uC
c3:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bm
	sK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = sN
	Fn9870(m, b+7088, b+1376, b+1360, b+1344)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = sR
	dh = 0
	uD = *(*float64)(unsafe.Add(a, uint32(l2)))
	sS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sS == 7 {
		goto c4
	}
	ae = dh
c5:
	if ae == 0 {
		af = dh
		goto c6
	}
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = kb
c6:
	if af == 0 {
		goto ad
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[335])))
	if int32(uint32(aK)>>16) != af {
		goto ad
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	di = c + kc
	dj = aK & 65535
	dk = dj << 3
	sT = int64(*(*uint8)(unsafe.Add(a, uint32(di+dj+dk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = sT
	uE = *(*float64)(unsafe.Add(a, uint32(di+dk+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = uE
c7:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bo
	sW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = sZ
	Fn9870(m, b+7088, b+1312, b+1296, b+1280)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = s3
	dl = 6
	Fn9120(m, b+7088, dl)
	a = m.M
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = s5
	uF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	e = c + base.I32_trunc_sat_f64_u(uF)
	uG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = uG
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s6)
	uH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = uH
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(s7)
	uI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = uI
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(s8)
	kf = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(kf)
	kg = 1799
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(kg)
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bq
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336])))
	if dm != 0 {
		goto c8
	}
	kh = Fn10115(m, 265200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(kh)
	fK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fK
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = tb
	Fn9394(m, b+7088, b+1264, 2211648, b+1248)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
c9:
	dn = 0
	uJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	tc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if tc == 7 {
		goto da
	}
	ag = dn
db:
	if ag == 0 {
		ah = dn
		goto dc
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = kj
dc:
	if ah == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[337])))
	if int32(uint32(aL)>>16) != ah {
		goto ae
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	do = c + kk
	dp = aL & 65535
	dq = dp << 3
	td = int64(*(*uint8)(unsafe.Add(a, uint32(do+dp+dq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = td
	uK = *(*float64)(unsafe.Add(a, uint32(do+dq+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = uK
dd:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fL
	Fn10157(m, b+7088, b+1216, 262456, 3025032)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = fN
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = tg
	if base.I32_wrap_i64(fN) != 72 {
		goto de
	}
	uL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	kn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(uL))+12))
	if kn == 0 {
		goto df
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fO
	Fn10157(m, b+7088, b+1136, 111680, 3025104)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = br
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = tk
	Fn9870(m, b+7088, b+1120, b+1104, b+1088)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto f
ay:
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = sx
	j1 = Fn10149(m, b+1456, b+1440)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 1 {
		goto f
	}
	goto x
cW:
	aa = base.I32_trunc_sat_f64_u(uz)
	goto cX
ab:
	sA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = sB
	Fn9162(m, b+7088, b+1424, 245536, 3024672)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto cZ
c0:
	ac = base.I32_trunc_sat_f64_u(uB)
	goto c1
ac:
	sI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = sJ
	Fn9162(m, b+7088, b+1392, 262288, 3024816)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto c3
c4:
	ae = base.I32_trunc_sat_f64_u(uD)
	goto c5
ad:
	sU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = sV
	Fn9162(m, b+7088, b+1328, 262288, 3024888)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto c7
c8:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(dm)
	goto c9
da:
	ag = base.I32_trunc_sat_f64_u(uJ)
	goto db
ae:
	te = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = tf
	Fn9162(m, b+7088, b+1232, 245536, 3024960)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto dd
de:
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = tr
	Fn10157(m, b+7088, b+1200, 111680, 6199440)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fR
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = tv
	Fn9870(m, b+7088, b+1184, b+1168, b+1152)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto f
df:
	kq = int32(*(*uint8)(unsafe.Add(a, _consts[332])))
	ai = Fn10049(m, kq, 72)
	a = m.M
	aj = c + ai
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai + 16
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = dr
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = tm
	Fn10109(m, ai, dr, b+1072)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(ai)
	fQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fQ
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = tp
	Fn9301(m, b+7088, b+1056, b+1040)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ie, b, ig, ih, cd, c, r, ii, s, aY, ij, ce, cf, cg, ik, il int32
	var ch, t, im, u, aZ, in, ci, cj, ck, io, ip, iq, ir, cl, v, is int32
	var w, a0, it, cm, cn, co, iu, iv, cp, x, iw, y, a1, ix, cq, cr int32
	var cs, iy, iz, iA, iB, ct, iC, cu, cv, cw, iD, cx, z, iE, A, a2 int32
	var iF, cy, cz, cA, iG, cB, iH, iI, iJ, a3, cC, cD, iK, cE, B, iL int32
	var C, a4, iM, cF, cG, cH, iN, cI, D, iO, E, a5, iP, cJ, cK, cL int32
	var iQ, iR, iS, cM, F, iT, G, a6, iU, cN, cO, cP, iV, H, iW, iX int32
	var cQ, I, iY, J, a7, iZ, cR, cS, cT, i0, i1, i2, i3, i4, i5, cU int32
	var K, i6, L, a8, i7, cV, cW, cX, i8, i9, ja, jb, jc, jd, je, jf int32
	var jg, jh, a9, e, cY, N, ji, O, ba, jj, cZ, c0, c1, jk, c2, P int32
	var jl, Q, bb, jm, c3, c4, c5, jn, jo, jp, c6, jq, jr, js, c7, c8 int32
	var R, jt, S, bc, ju, c9, da, db, jv, jw, jx, jy, dc, jz, jA, jB int32
	var dd, T, jC, U, bd, jD, de, df, dg, jE, jF, dh, V, jG, W, be int32
	var jH, di, dj, dk, jI, dl, X, jJ, Y, bf, jK, dm, dn, do, jL, jM int32
	var jN, dp, jO, jP, jQ, Z, dq, jR, dr, ds, aa, jS, ab, bg, jT, dt int32
	var du, dv, jU, dw, dx, ac, jV, ad, bh, jW, dy, dz, dA, jX, jY, jZ int32
	var j0, dB, j1, j2, j3, dC, j4, j5, j6, dD, j7, dE, ae, j8, af, bi int32
	var j9, dF, dG, dH, ka, kb, kc, kd, dI, ke, kf, kg, dJ, ag, kh, ah int32
	var bj, ki, dK, dL, dM, kj, kk, kl, dN, ai, km, aj, bk, kn, dO, dP int32
	var dQ, ko, dR, kp, kq, dS, ak, kr, al, bl, ks, dT, dU, dV, kt, dW int32
	var am, ku, an, bm, kv, dX, dY, dZ, kw, kx, ky, d0, kz, kA, kB, kC int32
	var kD, kE, kF, ao, d1, ap, kG, aq, bn, kH, d2, d3, d4, kI, kJ, d5 int32
	var kK, d6, ar, kL, as, bo, kM, d7, d8, d9, kN, ea, kO, kP, eb, at int32
	var kQ, au, bp, kR, ec, ed, ee, kS, kT, kU, kV, ef, kW, kX, bq, kY int32
	var br, j, eg, eh, ei, av, kZ, aw, bs, k0, ej, ek, el, k1, em, ax int32
	var k2, ay, bt, k3, en, eo, ep, k4, k5, k6, k7, k8, eq, az, k9, aA int32
	var bu, la, er, es, et, lb, eu, lc, ld, ev, aB, le, aC, bv, lf, ew int32
	var ex, ey, lg, lh, li, lj, ez, lk, ll, eA, lm, k, l, aD, eB, aE int32
	var ln, aF, bw, lo, eC, eD, eE, lp, eF, aG, lq, aH, bx, lr, eG, eH int32
	var eI, ls, lt, lu, lv, lw, lx, ly, lz, eJ, aI, lA, aJ, by, lB, eK int32
	var eL, eM, lC, lD, lE, lF, eN, aK, lG, aL, bz, lH, eO, eP, eQ, lI int32
	var lJ, lK, lL, eR, aM, lM, aN, bA, lN, eS, eT, eU, lO, lP, eV, aO int32
	var lQ, aP, bB, lR, eW, eX, eY, lS, lT, lU, lV, eZ, aQ, lW, aR, bC int32
	var lX, e0, e1, e2, lY, lZ, l4, l5, l6, l7, l8, l9, ma int32
	var d, mb, mc, md, me, e3, e4, mf, mg, mh, mi, mj, mk, e5, e6, e7 int64
	var e8, ml, mm, e9, mn, mo, mp, mq, mr, ms, mt, mu, bD, bE, fa, fb int64
	var mv, mw, mx, my, mz, mA, mB, mC, fc, fd, bF, mD, bG, mE, mF, mG int64
	var mH, mI, mJ, mK, mL, fe, mM, mN, mO, mP, mQ, mR, mS, mT, mU, ff int64
	var mV, mW, mX, mY, mZ, fg, bH, m0, m1, m2, m3, m4, m5, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ne, fh, fi, nf, ng, nh, ni, nj, nk, nl, nm int64
	var nn, no, np, nq, fj, fk, fl, nr, fm, fn, ns, nt, nu, nv, nw, nx int64
	var ny, nz, nA, nB, fo, fp, bI, nC, nD, nE, fq, nF, nG, fr, fs, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, ft, fu, fv, nS, nT, nU int64
	var nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, fw, aS, fx, fy int64
	var fz, fA, n7, n8, fB, fC, bJ, bK, n9, oa, ob, oc, od, oe, of, og int64
	var oh, oi, oj, ok, fD, ol, om, on, oo, op, oq, or, os, ot, ou, ov int64
	var ow, fE, fF, ox, oy, oz, oA, oB, oC, oD, n, oE, fG, oF, oG, oH int64
	var oI, fH, fI, fJ, fK, bL, fL, oJ, oK, fM, fN, fO, oL, oM, oN, oO int64
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, bM, bN int64
	var fP, fQ, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, fR, fS int64
	var pf, pg, ph, pi, pj, pk, pl, fT, pm, bO, f, fU, fV, pn, po, pp int64
	var pq, o, fW, pr, ps, pt, pu, fX, fY, pv, pw, bP, fZ, px, py, f0 int64
	var f1, f2, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM int64
	var pN, pO, pP, aT, pQ, pR, pS, pT, f3, f4, f5, f6, bQ, f7, pU, pV int64
	var f8, f9, ga, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8 int64
	var p9, qa, qb, qc, qd, qe, qf, bR, bS, gb, gc, qg, qh, qi, qj, qk int64
	var ql, qm, qn, gd, ge, gf, qo, gg, gh, qp, qq, qr, qs, qt, qu, qv int64
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, gi, gj, qF, qG, qH, gk, qI int64
	var qJ, qK, qL, gl, qM, gm, g, qN, qO, qP, qQ, gn, gp, gq, gr, gs int64
	var qR, qS, qT, qU, qV, qW, qX, qY, gt, gu, gv, qZ, gw, gx, q0, q1 int64
	var q2, q3, q4, q5, q6, q7, q8, q9, gy, gz, gA, gB, bT, gC, ra, rb int64
	var gD, gE, gF, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro int64
	var rp, rq, rr, rs, rt, ru, rv, gG, gH, rw, rx, ry, rz, gI, gJ, gK int64
	var gL, rA, rB, gM, gN, gO, gP, rC, rD, rE, rF, gQ, rG, rH, rI, rJ int64
	var rK, rL, rM, rN, gR, gS, gT, rO, gU, gV, rP, rQ, rR, rS, rT, rU int64
	var rV, rW, rX, rY, gW, gX, gY, gZ, bU, g0, rZ, r0, g1, g2, g3, r1 int64
	var r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh int64
	var si, sj, sk, sl, g4, g5, sm, sn, so, sp, g6, g7, g8, g9, sq, sr int64
	var ss, st, ha, hb, aU, su, sv, hc, sw, sx, hd, sy, sz, he, sA, sB int64
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, bV, bW, hf, hg, sL, sM, sN int64
	var sO, sP, sQ, sR, sS, hh, hi, sT, sU, sV, sW, sX, sY, hj, aV, hk int64
	var hl, hm, hn, ho, sZ, s0, s1, s2, s3, s4, s5, s6, bX, bY, hp, hq int64
	var s7, s8, s9, ta, tb, tc, td, te, tf, tg, bZ, b0, hr, hs, th, ti int64
	var tj, tk, ht, tl, tm, hu, tn, to, tp, tq, tr, ts, tt, tu, tv, b1 int64
	var b2, hv, hw, tw, tx, ty, tz, hx, tA, tB, tC, tD, hy, hz, hA, tE int64
	var tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int64
	var tV, tW int64
	var tX, tY, tZ, t0, hB, hC, t1, t2, t3, t4, t5, t6, t7, hD, hE, t8 float64
	var t9, b3, ua, hF, hG, hH, hI, hJ, ub, uc, ud, ue, uf, ug, hK, uh float64
	var ui, uj, hL, hM, uk, ul, um, un, hN, hO, hP, hQ, uo, up, uq, ur float64
	var b4, us, hR, aW, b5, hS, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC float64
	var b6, uD, hT, uE, b7, b8, p, b9, q, aX, hU, hV, hW, hX, uF, uG float64
	var uH, uI, uJ, uK, uL, ca, hY, hZ, cb, uM, uN, uO, uP, uQ, uR, uS float64
	var uT, uU, uV, uW, uX, uY, uZ, cc, u0, h0, u1, h1, h2, h, i, u2 float64
	var u3, h3, h4, h5, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, h6 float64
	var h7, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, h8, h9, ia float64
	var ib, ic, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, id, vC, vD float64
	var vE float64
	_, _ = jR, j7
	ie = m.G0
	b = ie - 6304
	m.G0 = b
	if 33030144 <= uint32(b+4240) {
		goto w
	}
	ig = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ig-(b+4240)) < 131073 {
		goto w
	}
	Fn8678(m, b+4240)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
w:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = d
	cd = 0
	c = *(*int32)(unsafe.Add(a, _consts[103]))
	tX = *(*float64)(unsafe.Add(a, uint32(l2)))
	mb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mb == 7 {
		goto aG
	}
	r = cd
aH:
	if r == 0 {
		s = cd
		goto aI
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ii
aI:
	if s == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[338])))
	if int32(uint32(aY)>>16) != s {
		goto x
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ce = c + ij
	cf = aY & 65535
	cg = cf << 3
	mc = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mc
	tY = *(*float64)(unsafe.Add(a, uint32(ce+cg+aY&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = tY
aJ:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = e3
	Fn10157(m, b+4192, b+3392, 125312, 3053112)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = mg
	ch = 0
	tZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mh == 7 {
		goto aK
	}
	t = ch
aL:
	if t == 0 {
		u = ch
		goto aM
	}
	im = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = im
aM:
	if u == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[339])))
	if int32(uint32(aZ)>>16) != u {
		goto y
	}
	in = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ci = c + in
	cj = aZ & 65535
	ck = cj << 3
	mi = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mi
	t0 = *(*float64)(unsafe.Add(a, uint32(ci+ck+aZ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = t0
aN:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = e5
	Fn10157(m, b+6288, b+3360, 263688, 3053256)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = e7
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mm
	Fn9881(m, b+4176, b+3344, b+3328)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(e9+-1) {
		goto aO
	}
	hB = *(*float64)(unsafe.Add(a, uint32(l3)))
	hC = float64(0)
	if base.F64_gt(hB, hC)|base.F64_lt(hB, hC) == 1 {
		goto z
	}
A:
	mp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = mq
	cl = 0
	t1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mr == 7 {
		goto aP
	}
	v = cl
aQ:
	if v == 0 {
		w = cl
		goto aR
	}
	is = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = is
aR:
	if w == 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[340])))
	if int32(uint32(a0)>>16) != w {
		goto B
	}
	it = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	cm = c + it
	cn = a0 & 65535
	co = cn << 3
	ms = int64(*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ms
	t2 = *(*float64)(unsafe.Add(a, uint32(cm+co+a0&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = t2
aS:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = bD
	fa = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fa
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bD
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = mv
	Fn9870(m, b+4208, b+3280, b+3264, b+3248)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
aT:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = my
	cp = 0
	t3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mz == 7 {
		goto aU
	}
	x = cp
aV:
	if x == 0 {
		y = cp
		goto aW
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = iw
aW:
	if y == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[341])))
	if int32(uint32(a1)>>16) != y {
		goto C
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	cq = c + ix
	cr = a1 & 65535
	cs = cr << 3
	mA = int64(*(*uint8)(unsafe.Add(a, uint32(cq+cr+cs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mA
	t4 = *(*float64)(unsafe.Add(a, uint32(cq+cs+a1&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = t4
aX:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fc
	Fn10157(m, b+6288, b+3216, 125312, 3053472)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bF
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = mD
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	if base.I32_wrap_i64(bF) == 4 {
		goto aY
	}
	if bG&4294967295 != 4 {
		goto aZ
	}
aY:
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = mH
	Fn9070(m, b+4144, 1, b+3168, b+3152)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4611686018427387904
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fe
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	if mM != fe {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 2
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	cv = base.F64_ge(t7, float64(2))
	if cv != 0 {
		goto a2
	}
	hD = float64(0)
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hD
	if cv != 0 {
		goto D
	}
E:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = bH
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = m0
	if 1 < uint64(bH+-1) {
		goto a4
	}
	cC = 1
	hI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	hJ = float64(0)
	if base.F64_gt(hI, hJ)|base.F64_lt(hI, hJ) == cC {
		goto F
	}
	e = cC
k:
	cY = 0
	uo = *(*float64)(unsafe.Add(a, uint32(l2)))
	on = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if on == 7 {
		goto a5
	}
	N = cY
a6:
	if N == 0 {
		O = cY
		goto a7
	}
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = ji
a7:
	if O == 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[342])))
	if int32(uint32(ba)>>16) != O {
		goto G
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	cZ = c + jj
	c0 = ba & 65535
	c1 = c0 << 3
	oo = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+c0+c1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oo
	up = *(*float64)(unsafe.Add(a, uint32(cZ+c1+ba&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = up
a8:
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = os
	c2 = 0
	uq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ot = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ot == 7 {
		goto a9
	}
	P = c2
ba:
	if P == 0 {
		Q = c2
		goto bb
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = jl
bb:
	if Q == 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[343])))
	if int32(uint32(bb)>>16) != Q {
		goto H
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	c3 = c + jm
	c4 = bb & 65535
	c5 = c4 << 3
	ou = int64(*(*uint8)(unsafe.Add(a, uint32(c3+c4+c5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ou
	ur = *(*float64)(unsafe.Add(a, uint32(c3+c5+bb&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ur
bc:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fE
	Fn10157(m, b+6288, b+2400, 125312, 3054480)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = oy
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if jp != 195 {
		goto c
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	if oz != 1 {
		goto c
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	if base.F64_ge(b4, float64(0)) == 0 {
		goto c
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	c6 = c + base.I32_trunc_sat_f64_u(us)
	jq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if base.F64_lt(b4, base.F64_convert_i32_s(jq)) == 0 {
		goto c
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(b4))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 1
	hR = base.F64_convert_i32_u(jr)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hR
	b5 = hR
bd:
	c7 = base.F64_eq(b5, float64(46))
	fG = 1
	hS = b5
be:
	if c7&e != 1 {
		bO = fG
		b7 = hS
		b8 = float64(0)
		goto I
	}
	c8 = 0
	ut = *(*float64)(unsafe.Add(a, uint32(l2)))
	oF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oF == 7 {
		goto bf
	}
	R = c8
bg:
	if R == 0 {
		S = c8
		goto bh
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = jt
bh:
	if S == 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[344])))
	if int32(uint32(bc)>>16) != S {
		goto J
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	c9 = c + ju
	da = bc & 65535
	db = da << 3
	oG = int64(*(*uint8)(unsafe.Add(a, uint32(c9+da+db&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oG
	uu = *(*float64)(unsafe.Add(a, uint32(c9+db+bc&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uu
bi:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fH
	Fn10157(m, b+6288, b+2336, 125312, 3054624)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fJ
	Fn9067(m, b+6288, b+2320)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bL
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fL
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = bL
	if base.I32_wrap_i64(bL) != 4 {
		goto bj
	}
	fM = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = fM
	fN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fN
	Fn9085(m, b+6288, b+2304)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fO
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oL
	dc = base.B2i32(fO == 1)
bk:
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if oM != 1 {
		goto K
	}
	if dc == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	uw = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_add(uv, uw)
bl:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	if jA == 0 {
		goto bm
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = oU
	Fn9166(m, b+6288, b+2256, 125312, b+2240, 3054696, 1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = oY
	dd = 0
	ux = *(*float64)(unsafe.Add(a, uint32(l2)))
	oZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oZ == 7 {
		goto bn
	}
	T = dd
bo:
	if T == 0 {
		U = dd
		goto bp
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = jC
bp:
	if U == 0 {
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[345])))
	if int32(uint32(bd)>>16) != U {
		goto L
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	de = c + jD
	df = bd & 65535
	dg = df << 3
	o0 = int64(*(*uint8)(unsafe.Add(a, uint32(de+df+dg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = o0
	uy = *(*float64)(unsafe.Add(a, uint32(de+dg+bd&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uy
bq:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = bM
	fP = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fP
	fQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bN
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fP
	Fn9870(m, b+6288, b+2208, b+2192, b+2176)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	dh = 0
	uz = *(*float64)(unsafe.Add(a, uint32(l2)))
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o5 == 7 {
		goto br
	}
	V = dh
bs:
	if V == 0 {
		W = dh
		goto bt
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = jG
bt:
	if W == 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[346])))
	if int32(uint32(be)>>16) != W {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	di = c + jH
	dj = be & 65535
	dk = dj << 3
	o6 = int64(*(*uint8)(unsafe.Add(a, uint32(di+dj+dk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = o6
	uA = *(*float64)(unsafe.Add(a, uint32(di+dk+be&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uA
bu:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = pa
	dl = 0
	uB = *(*float64)(unsafe.Add(a, uint32(l2)))
	pb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pb == 7 {
		goto bv
	}
	X = dl
bw:
	if X == 0 {
		Y = dl
		goto bx
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = jJ
bx:
	if Y == 0 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[347])))
	if int32(uint32(bf)>>16) != Y {
		goto N
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	dm = c + jK
	dn = bf & 65535
	do = dn << 3
	pc = int64(*(*uint8)(unsafe.Add(a, uint32(dm+dn+do&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pc
	uC = *(*float64)(unsafe.Add(a, uint32(dm+do+bf&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uC
by:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fR
	Fn10157(m, b+6288, b+2128, 125312, 3054984)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = pg
	jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if jN != 195 {
		goto d
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	if ph != 1 {
		goto d
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	if base.F64_ge(b6, float64(0)) == 0 {
		goto d
	}
	uD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	dp = c + base.I32_trunc_sat_f64_u(uD)
	jO = *(*int32)(unsafe.Add(a, uint32(dp)))
	if base.F64_lt(b6, base.F64_convert_i32_s(jO)) == 0 {
		goto d
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(dp+base.I32_trunc_sat_f64_u(b6))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 1
	hT = base.F64_convert_i32_u(jP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hT
	p = hT
	b9 = float64(1)
bz:
	if base.F64_eq(p, float64(69)) != 0 {
		fV = 1
		hW = p
		hX = b9
		goto O
	}
	dr = base.F64_eq(p, float64(101))
	fU = 1
	hU = p
	hV = b9
bA:
	if dr&e != 0 {
		goto P
	}
	gm = fU
	h1 = hU
	h2 = hV
bB:
	ao = 1
	g = gm
	h = h1
	i = h2
l:
	d1 = 0
	u2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qN == 7 {
		goto bC
	}
	ap = d1
bD:
	if ap == 0 {
		aq = d1
		goto bE
	}
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(c+ap)+6)))
	aq = kG
bE:
	if aq == 0 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+aq<<2&28)+uint32(_consts[348])))
	if int32(uint32(bn)>>16) != aq {
		goto Q
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c+ap)+12))
	d2 = c + kH
	d3 = bn & 65535
	d4 = d3 << 3
	qO = int64(*(*uint8)(unsafe.Add(a, uint32(d2+d3+d4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qO
	u3 = *(*float64)(unsafe.Add(a, uint32(d2+d4+bn&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u3
bF:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gn
	Fn10157(m, b+6288, b+1520, 125312, 3056064)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = gq
	if g != 1 {
		goto bG
	}
	if base.F64_eq(h, float64(110)) != 0 {
		goto R
	}
	br = 0
bH:
	if base.F64_eq(h, float64(109)) != 0 {
		eh = br
		goto S
	}
	k = br
	l = 0
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = base.F64_convert_i32_u(l1)
	aD = c + l1
	sf = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = sf
	vm = *(*float64)(unsafe.Add(a, uint32(aD)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = vm
	sg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = sh
	eB = 0
	vn = *(*float64)(unsafe.Add(a, uint32(l2)))
	si = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if si == 7 {
		goto bI
	}
	aE = eB
bJ:
	if aE == 0 {
		aF = eB
		goto bK
	}
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(c+aE)+6)))
	aF = ln
bK:
	if aF == 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+aF<<2&28)+uint32(_consts[349])))
	if int32(uint32(bw)>>16) != aF {
		goto T
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c+aE)+12))
	eC = c + lo
	eD = bw & 65535
	eE = eD << 3
	sj = int64(*(*uint8)(unsafe.Add(a, uint32(eC+eD+eE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sj
	vo = *(*float64)(unsafe.Add(a, uint32(eC+eE+bw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vo
bL:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = g4
	eF = 0
	vp = *(*float64)(unsafe.Add(a, uint32(l2)))
	sm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sm == 7 {
		goto bM
	}
	aG = eF
bN:
	if aG == 0 {
		aH = eF
		goto bO
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(c+aG)+6)))
	aH = lq
bO:
	if aH == 0 {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+aH<<2&28)+uint32(_consts[350])))
	if int32(uint32(bx)>>16) != aH {
		goto U
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c+aG)+12))
	eG = c + lr
	eH = bx & 65535
	eI = eH << 3
	sn = int64(*(*uint8)(unsafe.Add(a, uint32(eG+eH+eI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sn
	vq = *(*float64)(unsafe.Add(a, uint32(eG+eI+bx&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vq
bP:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g6
	Fn10157(m, b+6288, b+848, 125312, 3057216)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = g9
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	st = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = st
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ss
	Fn9870(m, b+6288, b+832, b+816, b+800)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = hb
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aU
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sv
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ha
	Fn9870(m, b+3584, b+784, b+768, b+752)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(hc+-1) {
		goto bQ
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	h9 = float64(0)
	if base.F64_gt(h8, h9)|base.F64_lt(h8, h9) != 1 {
		goto n
	}
bR:
	tA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = tD
	Fn10155(m, b+6288, b+720, 245448, 3057288, 1)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = hy
	vE = *(*float64)(unsafe.Add(a, uint32(aD)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = vE
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = hA
	tE = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = tE
	Fn10157(m, b+3920, b+704, 236584, 3057360)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	tF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = tG
	Fn10155(m, b+3904, b+688, 245536, 3057432, 1)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	tH = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = tI
	Fn10157(m, b+3888, b+672, 263688, 3057504)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = tM
	Fn9881(m, b+3872, b+656, b+640)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	tQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	tR = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = tU
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tP
	Fn9876(m, b+3552, b+624, b+608, b+592, b+576)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	tV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = tW
	Fn10015(m, b+560)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
aG:
	r = base.I32_trunc_sat_f64_u(tX)
	goto aH
x:
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = me
	Fn9162(m, b+6288, b+3408, 245536, 3053040)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto aJ
aK:
	t = base.I32_trunc_sat_f64_u(tZ)
	goto aL
y:
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mk
	Fn9162(m, b+6288, b+3376, 245536, 3053184)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto aN
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 0
	goto aT
aO:
	if e9 == 0 {
		goto A
	}
	mn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mo
	ir = Fn10003(m, b+3312)
	a = m.M
	if ir == 0 {
		goto A
	}
	goto z
aP:
	v = base.I32_trunc_sat_f64_u(t1)
	goto aQ
B:
	mt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mu
	Fn9162(m, b+6288, b+3296, 266136, 3053328)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto aS
aU:
	x = base.I32_trunc_sat_f64_u(t3)
	goto aV
C:
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = mC
	Fn9162(m, b+6288, b+3232, 245536, 3053400)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto aX
aZ:
	if bF == 1 {
		ct = b + 4192
		goto bS
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = mJ
	Fn9067(m, b+6288, b+3200)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	ct = b + 6288
bS:
	t5 = *(*float64)(unsafe.Add(a, uint32(ct)))
	if bG == 1 {
		cu = b + 4224
		goto bT
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mL
	Fn9067(m, b+3808, b+3184)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	cu = b + 3808
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = 1
	t6 = *(*float64)(unsafe.Add(a, uint32(cu)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = base.F64_sub(t5, t6)
	goto a0
D:
	cx = 0
	t8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mR == 7 {
		goto bU
	}
	z = cx
bV:
	if z == 0 {
		A = cx
		goto bW
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = iE
bW:
	if A == 0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[351])))
	if int32(uint32(a2)>>16) != A {
		goto V
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	cy = c + iF
	cz = a2 & 65535
	cA = cz << 3
	mS = int64(*(*uint8)(unsafe.Add(a, uint32(cy+cz+cA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mS
	t9 = *(*float64)(unsafe.Add(a, uint32(cy+cA+a2&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = t9
bX:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = ff
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = mV
	if base.I32_wrap_i64(ff) != 195 {
		goto e
	}
	if bG != 1 {
		goto e
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if base.F64_ge(b3, float64(0)) == 0 {
		goto e
	}
	ua = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	cB = c + base.I32_trunc_sat_f64_u(ua)
	iH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if base.F64_lt(b3, base.F64_convert_i32_s(iH)) == 0 {
		goto e
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(cB+base.I32_trunc_sat_f64_u(b3))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	hF = base.F64_convert_i32_u(iI)
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = hF
	hH = hF
bY:
	a3 = base.F64_eq(hH, float64(48))
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(a3)
	goto E
a1:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = mQ
	cw = Fn10149(m, b+3136, b+3120)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 2
	if uint32(cw) < 2 {
		goto bZ
	}
	hE = float64(0)
b0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hE
	if 1 < uint32(cw) {
		goto E
	}
	goto D
a2:
	hD = float64(1)
	goto a3
bZ:
	hE = float64(1)
	goto b0
bU:
	z = base.I32_trunc_sat_f64_u(t8)
	goto bV
V:
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mU
	Fn9162(m, b+6288, b+3104, 45304, 3053544)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto bX
b1:
	if base.I32_wrap_i64(fg) != 1 {
		a3 = 0
		goto W
	}
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(hG) == 48)
	goto W
e:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mZ
	Fn9869(m, b+4080, b+3088, b+3072)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if fg != 1 {
		goto b1
	}
	hH = hG
	goto bY
F:
	cE = 0
	ub = *(*float64)(unsafe.Add(a, uint32(l2)))
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m3 == 7 {
		goto b2
	}
	B = cE
b3:
	if B == 0 {
		C = cE
		goto b4
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = iL
b4:
	if C == 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[352])))
	if int32(uint32(a4)>>16) != C {
		goto X
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	cF = c + iM
	cG = a4 & 65535
	cH = cG << 3
	m4 = int64(*(*uint8)(unsafe.Add(a, uint32(cF+cG+cH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = m4
	uc = *(*float64)(unsafe.Add(a, uint32(cF+cH+a4&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uc
b5:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = na
	cI = 0
	ud = *(*float64)(unsafe.Add(a, uint32(l2)))
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nb == 7 {
		goto b6
	}
	D = cI
b7:
	if D == 0 {
		E = cI
		goto b8
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = iO
b8:
	if E == 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[353])))
	if int32(uint32(a5)>>16) != E {
		goto Y
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	cJ = c + iP
	cK = a5 & 65535
	cL = cK << 3
	nc = int64(*(*uint8)(unsafe.Add(a, uint32(cJ+cK+cL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = nc
	ue = *(*float64)(unsafe.Add(a, uint32(cJ+cL+a5&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ue
b9:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fh
	Fn10157(m, b+4128, b+3008, 125312, 3053760)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = nk
	Fn9874(m, b+4064, b+2992, b+2976, b+2960)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = nm
	cM = 0
	uf = *(*float64)(unsafe.Add(a, uint32(l2)))
	nn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nn == 7 {
		goto ca
	}
	F = cM
cb:
	if F == 0 {
		G = cM
		goto cc
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = iT
cc:
	if G == 0 {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[354])))
	if int32(uint32(a6)>>16) != G {
		goto Z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	cN = c + iU
	cO = a6 & 65535
	cP = cO << 3
	no = int64(*(*uint8)(unsafe.Add(a, uint32(cN+cO+cP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = no
	ug = *(*float64)(unsafe.Add(a, uint32(cN+cP+a6&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ug
cd:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fk
	hK = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hK
	H = c + l1
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(H)+144)))
	uh = *(*float64)(unsafe.Add(a, uint32(H)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = uh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fl
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = nr
	Fn10157(m, b+6288, b+2928, 240312, 3053904)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = fn
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fm
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = nx
	Fn9876(m, b+6288, b+2912, b+2896, b+2880, b+2864)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	cQ = 0
	ui = *(*float64)(unsafe.Add(a, uint32(l2)))
	ny = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ny == 7 {
		goto ce
	}
	I = cQ
cf:
	if I == 0 {
		J = cQ
		goto cg
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = iY
cg:
	if J == 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[355])))
	if int32(uint32(a7)>>16) != J {
		goto aa
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	cR = c + iZ
	cS = a7 & 65535
	cT = cS << 3
	nz = int64(*(*uint8)(unsafe.Add(a, uint32(cR+cS+cT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = nz
	uj = *(*float64)(unsafe.Add(a, uint32(cR+cT+a7&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uj
ch:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fo
	Fn10157(m, b+6288, b+2832, 124552, 3054048)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bI
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = nC
	if 1 < uint64(bI+-1) {
		goto ci
	}
	hL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	hM = float64(0)
	if base.F64_gt(hL, hM)|base.F64_lt(hL, hM) != 1 {
		goto o
	}
f:
	fw = 4688316893642096640
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = fw
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aS
	fx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aS
	Fn9329(m, b+6288, b+2608, b+2592)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fy
	Fn8778(m, b+3744, b+2576)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if 1 < uint64(fA+-1) {
		goto cj
	}
	hN = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	hO = float64(0)
	if base.F64_gt(hN, hO)|base.F64_lt(hN, hO) == 1 {
		goto ab
	}
ac:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = oi
	Fn8800(m, b+6288, b+2480, b+2464)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = ok
ck:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if 1 < uint64(fD+-1) {
		goto cl
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	hQ = float64(0)
	a9 = base.F64_gt(hP, hQ) | base.F64_lt(hP, hQ) ^ 1
ad:
	e = a9 ^ 1
	goto k
a4:
	cD = 1
	if bH == 0 {
		e = cD
		goto k
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = m2
	iK = Fn10003(m, b+3056)
	a = m.M
	if iK == 0 {
		e = cD
		goto k
	}
	goto F
b2:
	B = base.I32_trunc_sat_f64_u(ub)
	goto b3
X:
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = m6
	Fn9162(m, b+6288, b+3040, 45304, 3053616)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto b5
b6:
	D = base.I32_trunc_sat_f64_u(ud)
	goto b7
Y:
	nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ne
	Fn9162(m, b+6288, b+3024, 245536, 3053688)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto b9
ca:
	F = base.I32_trunc_sat_f64_u(uf)
	goto cb
Z:
	np = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = nq
	Fn9162(m, b+6288, b+2944, 264344, 3053832)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto cd
ce:
	I = base.I32_trunc_sat_f64_u(ui)
	goto cf
aa:
	nA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = nB
	Fn9162(m, b+6288, b+2848, 245536, 3053976)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto ch
o:
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fq
	nF = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = nG
	fr = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fq
	Fn9879(m, b+4048, b+2800, b+2784)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 0
	fs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fs
	nH = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	if nH != fs {
		goto cm
	}
	uk = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.F64_gt(uk, float64(0)) != 0 {
		goto ae
	}
	goto f
ci:
	if bI == 0 {
		goto o
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nE
	i2 = Fn10003(m, b+2816)
	a = m.M
	if i2 != 0 {
		goto f
	}
	goto o
ae:
	nM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = nN
	cU = 0
	ul = *(*float64)(unsafe.Add(a, uint32(l2)))
	nO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nO == 7 {
		goto cn
	}
	K = cU
co:
	if K == 0 {
		L = cU
		goto cp
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = i6
cp:
	if L == 0 {
		goto af
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[356])))
	if int32(uint32(a8)>>16) != L {
		goto af
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	cV = c + i7
	cW = a8 & 65535
	cX = cW << 3
	nP = int64(*(*uint8)(unsafe.Add(a, uint32(cV+cW+cX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = nP
	um = *(*float64)(unsafe.Add(a, uint32(cV+cX+a8&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = um
cq:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = fu
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = hK
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(H)+144)))
	un = *(*float64)(unsafe.Add(a, uint32(H)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = un
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fv
	nS = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = nS
	Fn10157(m, b+4016, b+2720, 238504, 3054192)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = nY
	Fn5576(m, b+3984, l1, b+2704, b+2688)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = n1
	Fn9876(m, b+6288, b+2672, b+2656, b+2640, b+2624)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto f
cm:
	nI = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = nL
	i4 = Fn10149(m, b+2768, b+2752)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 != 1 {
		goto f
	}
	goto ae
cn:
	K = base.I32_trunc_sat_f64_u(ul)
	goto co
af:
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = nR
	Fn9162(m, b+6288, b+2736, 245448, 3054120)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	goto cq
ab:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fB
	Fn10157(m, b+6288, b+2544, 97168, 3054264)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bJ
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = oc
	Fn9870(m, b+6288, b+2528, b+2512, b+2496)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = oe
	goto ck
cj:
	if fA == 0 {
		goto ac
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = n8
	jd = Fn10003(m, b+2560)
	a = m.M
	if jd == 0 {
		goto ac
	}
	goto ab
cl:
	if base.B2i32(fD == 0) != 0 {
		a9 = 1
		goto ad
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = om
	jh = Fn10003(m, b+2448)
	a = m.M
	a9 = base.B2i32(jh == 0)
	goto ad
a5:
	N = base.I32_trunc_sat_f64_u(uo)
	goto a6
G:
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = oq
	Fn9162(m, b+6288, b+2432, 45304, 3054336)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto a8
a9:
	P = base.I32_trunc_sat_f64_u(uq)
	goto ba
H:
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ow
	Fn9162(m, b+6288, b+2416, 245536, 3054408)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto bc
cr:
	Fn10017(m, 42, 96824)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn10017(m, 42, 96824)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn10017(m, 42, 97192)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn10017(m, 42, 96824)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ds = 0
	uF = *(*float64)(unsafe.Add(a, uint32(l2)))
	pn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pn == 7 {
		goto ct
	}
	aa = ds
cu:
	if aa == 0 {
		ab = ds
		goto cv
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = jS
cv:
	if ab == 0 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[357])))
	if int32(uint32(bg)>>16) != ab {
		goto ah
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	dt = c + jT
	du = bg & 65535
	dv = du << 3
	po = int64(*(*uint8)(unsafe.Add(a, uint32(dt+du+dv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = po
	uG = *(*float64)(unsafe.Add(a, uint32(dt+dv+bg&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uG
cw:
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = o
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = o
	if o == 0 {
		goto ag
	}
	uH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	dw = base.I32_trunc_sat_f64_u(uH)
	if o != 7 {
		goto cx
	}
	if dw == 0 {
		goto ag
	}
cx:
	dx = 0
	uI = *(*float64)(unsafe.Add(a, uint32(l2)))
	pr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pr == 7 {
		goto cy
	}
	ac = dx
cz:
	if ac == 0 {
		ad = dx
		goto cA
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = jV
cA:
	if ad == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[358])))
	if int32(uint32(bh)>>16) != ad {
		goto ai
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	dy = c + jW
	dz = bh & 65535
	dA = dz << 3
	ps = int64(*(*uint8)(unsafe.Add(a, uint32(dy+dz+dA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ps
	uJ = *(*float64)(unsafe.Add(a, uint32(dy+dA+bh&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uJ
cB:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fX
	Fn10157(m, b+4096, b+2048, 125312, 3055200)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = pw
	Fn9067(m, b+6288, b+2032)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = bP
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = fZ
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = py
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bP
	if base.I32_wrap_i64(bP) != 4 {
		goto cC
	}
	f0 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = f0
	f1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f1
	Fn9085(m, b+6288, b+2016)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = f2
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pz
	dB = base.B2i32(f2 == 1)
cD:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if pA != 1 {
		goto aj
	}
	if dB == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	uK = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	uL = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_add(uK, uL)
cE:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+4088))
	if j2 == 0 {
		goto cs
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pI
	Fn9166(m, b+6288, b+1968, 125312, b+1952, 3055272, 1)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = pK
	if base.I32_wrap_i64(o) != 195 {
		goto g
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if pL != 1 {
		goto g
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.F64_ge(ca, float64(0)) == 0 {
		goto g
	}
	dC = c + dw
	j4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if base.F64_lt(ca, base.F64_convert_i32_s(j4)) == 0 {
		goto g
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(dC+base.I32_trunc_sat_f64_u(ca))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 1
	hY = base.F64_convert_i32_u(j5)
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = hY
	cb = hY
cF:
	if base.F64_eq(cb, float64(43)) != 0 {
		goto h
	}
	if base.F64_eq(cb, float64(45)) != 0 {
		goto h
	}
p:
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = qb
	dJ = 0
	uQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	qc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qc == 7 {
		goto cG
	}
	ag = dJ
cH:
	if ag == 0 {
		ah = dJ
		goto cI
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = kh
cI:
	if ah == 0 {
		goto ak
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[359])))
	if int32(uint32(bj)>>16) != ah {
		goto ak
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	dK = c + ki
	dL = bj & 65535
	dM = dL << 3
	qd = int64(*(*uint8)(unsafe.Add(a, uint32(dK+dL+dM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qd
	uR = *(*float64)(unsafe.Add(a, uint32(dK+dM+bj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uR
cJ:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = bR
	gb = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = gb
	gc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bR
	qg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qg
	Fn9870(m, b+3664, b+1760, b+1744, b+1728)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if kl != 7 {
		goto al
	}
	uS = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.I32_trunc_sat_f64_u(uS) != 0 {
		goto al
	}
	qi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = qj
	dN = 0
	uT = *(*float64)(unsafe.Add(a, uint32(l2)))
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qk == 7 {
		goto cK
	}
	ai = dN
cL:
	if ai == 0 {
		aj = dN
		goto cM
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	aj = km
cM:
	if aj == 0 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[360])))
	if int32(uint32(bk)>>16) != aj {
		goto am
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	dO = c + kn
	dP = bk & 65535
	dQ = dP << 3
	ql = int64(*(*uint8)(unsafe.Add(a, uint32(dO+dP+dQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ql
	uU = *(*float64)(unsafe.Add(a, uint32(dO+dQ+bk&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uU
cN:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ge
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(l1)
	dR = c + l1
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(dR)+144)))
	uV = *(*float64)(unsafe.Add(a, uint32(dR)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = uV
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gf
	qo = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = qo
	Fn10157(m, b+6288, b+1696, 235784, 3055704)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = gh
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qr
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qu
	Fn9876(m, b+6288, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
al:
	dS = 0
	uW = *(*float64)(unsafe.Add(a, uint32(l2)))
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qv == 7 {
		goto cO
	}
	ak = dS
cP:
	if ak == 0 {
		al = dS
		goto cQ
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	al = kr
cQ:
	if al == 0 {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[361])))
	if int32(uint32(bl)>>16) != al {
		goto an
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	dT = c + ks
	dU = bl & 65535
	dV = dU << 3
	qw = int64(*(*uint8)(unsafe.Add(a, uint32(dT+dU+dV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qw
	uX = *(*float64)(unsafe.Add(a, uint32(dT+dV+bl&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uX
cR:
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = qA
	dW = 0
	uY = *(*float64)(unsafe.Add(a, uint32(l2)))
	qB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qB == 7 {
		goto cS
	}
	am = dW
cT:
	if am == 0 {
		an = dW
		goto cU
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = ku
cU:
	if an == 0 {
		goto ao
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[362])))
	if int32(uint32(bm)>>16) != an {
		goto ao
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	dX = c + kv
	dY = bm & 65535
	dZ = dY << 3
	qC = int64(*(*uint8)(unsafe.Add(a, uint32(dX+dY+dZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qC
	uZ = *(*float64)(unsafe.Add(a, uint32(dX+dZ+bm&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uZ
cV:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gi
	Fn10157(m, b+6288, b+1584, 125312, 3055920)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = qG
	ky = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if ky != 195 {
		goto i
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	if qH != 1 {
		goto i
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	if base.F64_ge(cc, float64(0)) == 0 {
		goto i
	}
	u0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	d0 = c + base.I32_trunc_sat_f64_u(u0)
	kz = *(*int32)(unsafe.Add(a, uint32(d0)))
	if base.F64_lt(cc, base.F64_convert_i32_s(kz)) == 0 {
		goto i
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d0+base.I32_trunc_sat_f64_u(cc))+4)))
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = gk
	h0 = base.F64_convert_i32_u(kA)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = h0
	ao = 0
	g = gk
	h = h0
	i = float64(1)
	goto l
O:
	if e == 0 {
		gm = fV
		h1 = hW
		h2 = hX
		goto bB
	}
	goto P
ap:
	Z = 1
	dq = base.I32_trunc_sat_f64_u(q)
	jR = base.B2i32(base.I32_wrap_i64(f) != Z)
	if base.I32_wrap_i64(f) != Z {
		goto cW
	}
	if dq == 69 {
		fV = f
		hW = q
		hX = aX
		goto O
	}
cW:
	if base.I32_wrap_i64(f) != Z {
		ao = Z
		g = f
		h = q
		i = aX
		goto l
	}
	dr = base.B2i32(dq == 101)
	fU = f
	hU = q
	hV = aX
	goto bA
cX:
	if base.I32_wrap_i64(n) != 1 {
		f = n
		q = aW
		aX = float64(0)
		goto ap
	}
	c7 = base.B2i32(base.I32_trunc_sat_f64_u(aW) == 46)
	fG = n
	hS = aW
	goto be
c:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = oD
	Fn9869(m, b+6288, b+2384, b+2368)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = n
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = oE
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	if n != 1 {
		goto cX
	}
	b5 = aW
	goto bd
I:
	if bO != 1 {
		f = bO
		q = b7
		aX = b8
		goto ap
	}
	p = b7
	b9 = b8
	goto bz
bf:
	R = base.I32_trunc_sat_f64_u(ut)
	goto bg
J:
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = oI
	Fn9162(m, b+6288, b+2352, 245536, 3054552)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4607182418800017408
	dc = 1
	goto bk
K:
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = oQ
	Fn9558(m, b+4032, b+2288, b+2272)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto bl
bn:
	T = base.I32_trunc_sat_f64_u(ux)
	goto bo
L:
	o1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = o2
	Fn9162(m, b+6288, b+2224, 266136, 3054768)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto bq
br:
	V = base.I32_trunc_sat_f64_u(uz)
	goto bs
M:
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = o8
	Fn9162(m, b+6288, b+2160, 45304, 3054840)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto bu
bv:
	X = base.I32_trunc_sat_f64_u(uB)
	goto bw
N:
	pd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pe
	Fn9162(m, b+6288, b+2144, 245536, 3054912)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto by
d:
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = pl
	Fn9869(m, b+6288, b+2112, b+2096)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = fT
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = pm
	uE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	bO = fT
	b7 = uE
	b8 = float64(1)
	goto I
ct:
	aa = base.I32_trunc_sat_f64_u(uF)
	goto cu
ah:
	pp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = pq
	Fn9162(m, b+6288, b+2080, 45304, 3055056)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto cw
cy:
	ac = base.I32_trunc_sat_f64_u(uI)
	goto cz
ai:
	pt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = pu
	Fn9162(m, b+6288, b+2064, 245536, 3055128)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto cB
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = 4607182418800017408
	dB = 1
	goto cD
aj:
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = pE
	Fn9558(m, b+4000, b+2000, b+1984)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto cE
h:
	dE = 0
	uM = *(*float64)(unsafe.Add(a, uint32(l2)))
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pQ == 7 {
		goto cY
	}
	ae = dE
cZ:
	if ae == 0 {
		af = dE
		goto c0
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = j8
c0:
	if af == 0 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[363])))
	if int32(uint32(bi)>>16) != af {
		goto aq
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	dF = c + j9
	dG = bi & 65535
	dH = dG << 3
	pR = int64(*(*uint8)(unsafe.Add(a, uint32(dF+dG+dH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pR
	uN = *(*float64)(unsafe.Add(a, uint32(dF+dH+bi&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uN
c1:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f3
	Fn10157(m, b+6288, b+1888, 125312, 3055416)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f5
	Fn9067(m, b+6288, b+1872)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bQ
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = f7
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = bQ
	if base.I32_wrap_i64(bQ) != 4 {
		goto c2
	}
	f8 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = f8
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f9
	Fn9085(m, b+6288, b+1856)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ga
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = pW
	dI = base.B2i32(ga == 1)
c3:
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if pX != 1 {
		goto ar
	}
	if dI == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	uO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	uP = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_add(uO, uP)
c4:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	if kf == 0 {
		goto cr
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = p7
	Fn9166(m, b+6288, b+1808, 125312, b+1792, 3055488, 1)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = p9
	goto p
c5:
	dD = base.I32_trunc_sat_f64_u(hZ)
	j7 = base.B2i32(base.I32_wrap_i64(aT) != 1)
	if base.I32_wrap_i64(aT) != 1 {
		goto c6
	}
	if dD == 43 {
		goto h
	}
c6:
	if base.I32_wrap_i64(aT) != 1 {
		goto p
	}
	if dD != 45 {
		goto p
	}
	goto h
g:
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pP
	Fn9869(m, b+3968, b+1936, b+1920)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if aT != 1 {
		goto c5
	}
	cb = hZ
	goto cF
cY:
	ae = base.I32_trunc_sat_f64_u(uM)
	goto cZ
aq:
	pS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pT
	Fn9162(m, b+6288, b+1904, 245536, 3055344)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto c1
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4607182418800017408
	dI = 1
	goto c3
ar:
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = p1
	Fn9558(m, b+6288, b+1840, b+1824)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = p3
	goto c4
cG:
	ag = base.I32_trunc_sat_f64_u(uQ)
	goto cH
ak:
	qe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = qf
	Fn9162(m, b+6288, b+1776, 266136, 3055560)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto cJ
cK:
	ai = base.I32_trunc_sat_f64_u(uT)
	goto cL
am:
	qm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qn
	Fn9162(m, b+6288, b+1712, 245448, 3055632)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto cN
cO:
	ak = base.I32_trunc_sat_f64_u(uW)
	goto cP
an:
	qx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = qy
	Fn9162(m, b+6288, b+1616, 45304, 3055776)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto cR
cS:
	am = base.I32_trunc_sat_f64_u(uY)
	goto cT
ao:
	qD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = qE
	Fn9162(m, b+6288, b+1600, 245536, 3055848)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto cV
i:
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qL
	Fn9869(m, b+6288, b+1568, b+1552)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = gl
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = qM
	u1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	ao = 0
	g = gl
	h = u1
	i = float64(1)
	goto l
bC:
	ap = base.I32_trunc_sat_f64_u(u2)
	goto bD
Q:
	qP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = qQ
	Fn9162(m, b+6288, b+1536, 245536, 3055992)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto bF
j:
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
	m.G0 = b + 6304
	return
b:
	eN = 0
	vu = *(*float64)(unsafe.Add(a, uint32(l2)))
	sP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sP == 7 {
		goto c7
	}
	aK = eN
c8:
	if aK == 0 {
		aL = eN
		goto c9
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(c+aK)+6)))
	aL = lG
c9:
	if aL == 0 {
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+aL<<2&28)+uint32(_consts[364])))
	if int32(uint32(bz)>>16) != aL {
		goto as
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c+aK)+12))
	eO = c + lH
	eP = bz & 65535
	eQ = eP << 3
	sQ = int64(*(*uint8)(unsafe.Add(a, uint32(eO+eP+eQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sQ
	vv = *(*float64)(unsafe.Add(a, uint32(eO+eQ+bz&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vv
da:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hh
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sW
	Fn9874(m, b+6288, b+400, b+384, b+368)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = sY
	hj = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hj
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aV
	hk = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	Fn9329(m, b+6288, b+352, b+336)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = hm
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hn
	ho = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ho
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hl
	Fn9898(m, b+3856, b+320, b+304, b+288)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if k == 0 {
		goto db
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = s2
	eR = 0
	vw = *(*float64)(unsafe.Add(a, uint32(l2)))
	s3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s3 == 7 {
		goto dc
	}
	aM = eR
dd:
	if aM == 0 {
		aN = eR
		goto de
	}
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(c+aM)+6)))
	aN = lM
de:
	if aN == 0 {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+aN<<2&28)+uint32(_consts[365])))
	if int32(uint32(bA)>>16) != aN {
		goto at
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c+aM)+12))
	eS = c + lN
	eT = bA & 65535
	eU = eT << 3
	s4 = int64(*(*uint8)(unsafe.Add(a, uint32(eS+eT+eU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = s4
	vx = *(*float64)(unsafe.Add(a, uint32(eS+eU+bA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vx
df:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = bX
	hp = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hp
	hq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hp
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b))) = ta
	Fn9876(m, b+6288, b+48, b+32, b+16, b)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto j
dg:
	Fn10017(m, 42, 96824)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Fn10017(m, 42, 96824)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	rq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = rr
	ei = 0
	vb = *(*float64)(unsafe.Add(a, uint32(l2)))
	rs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rs == 7 {
		goto di
	}
	av = ei
dj:
	if av == 0 {
		aw = ei
		goto dk
	}
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+av)+6)))
	aw = kZ
dk:
	if aw == 0 {
		goto au
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+aw<<2&28)+uint32(_consts[366])))
	if int32(uint32(bs)>>16) != aw {
		goto au
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c+av)+12))
	ej = c + k0
	ek = bs & 65535
	el = ek << 3
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(ej+ek+el&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rt
	vc = *(*float64)(unsafe.Add(a, uint32(ej+el+bs&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vc
dl:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gG
	em = 0
	vd = *(*float64)(unsafe.Add(a, uint32(l2)))
	rw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rw == 7 {
		goto dm
	}
	ax = em
dn:
	if ax == 0 {
		ay = em
		goto do
	}
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ax)+6)))
	ay = k2
do:
	if ay == 0 {
		goto av
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+ay<<2&28)+uint32(_consts[367])))
	if int32(uint32(bt)>>16) != ay {
		goto av
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c+ax)+12))
	en = c + k3
	eo = bt & 65535
	ep = eo << 3
	rx = int64(*(*uint8)(unsafe.Add(a, uint32(en+eo+ep&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rx
	ve = *(*float64)(unsafe.Add(a, uint32(en+ep+bt&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ve
dp:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gI
	Fn10157(m, b+6288, b+1232, 263688, 3056640)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gK
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = rB
	Fn9881(m, b+6288, b+1216, b+1200)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = gN
	gO = 4687631210703224832
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gO
	gP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = gP
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gN
	Fn9876(m, b+6288, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if ao == 0 {
		goto q
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if 1 < uint64(gQ+-1) {
		goto dq
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	h7 = float64(0)
	if base.F64_gt(h6, h7)|base.F64_lt(h6, h7) == 1 {
		goto q
	}
r:
	ev = 0
	vi = *(*float64)(unsafe.Add(a, uint32(l2)))
	rV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rV == 7 {
		goto dr
	}
	aB = ev
ds:
	if aB == 0 {
		aC = ev
		goto dt
	}
	le = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB)+6)))
	aC = le
dt:
	if aC == 0 {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+aC<<2&28)+uint32(_consts[368])))
	if int32(uint32(bv)>>16) != aC {
		goto aw
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c+aB)+12))
	ew = c + lf
	ex = bv & 65535
	ey = ex << 3
	rW = int64(*(*uint8)(unsafe.Add(a, uint32(ew+ex+ey&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rW
	vj = *(*float64)(unsafe.Add(a, uint32(ew+ey+bv&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vj
du:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gW
	Fn10157(m, b+6288, b+992, 125312, 3056928)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gY
	Fn9067(m, b+6288, b+976)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bU
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = g0
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = bU
	if base.I32_wrap_i64(bU) != 4 {
		goto dv
	}
	g1 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = g1
	g2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g2
	Fn9085(m, b+6288, b+960)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = g3
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = r1
	ez = base.B2i32(g3 == 1)
dw:
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if r2 != 1 {
		goto ax
	}
	if ez == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	vk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	vl = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_add(vk, vl)
dx:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	if ll == 0 {
		goto dg
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = sc
	eA = 1
	Fn9166(m, b+6288, b+912, 125312, b+896, 3057000, eA)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = se
	k = eh
	l = eA
	goto m
s:
	eg = 0
	if base.I32_wrap_i64(g) != 1 {
		k = j
		l = eg
		goto m
	}
	if base.I32_trunc_sat_f64_u(h) != 109 {
		k = j
		l = eg
		goto m
	}
	eh = j
	goto S
R:
	h3 = float64(0)
	if base.F64_gt(i, h3)|base.F64_lt(i, h3) != 0 {
		goto t
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if 1 < uint64(gs+-1) {
		goto dy
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	h5 = float64(0)
	if base.F64_gt(h4, h5)|base.F64_lt(h4, h5) == 1 {
		goto t
	}
u:
	eb = 0
	u7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q6 == 7 {
		goto dz
	}
	at = eb
dA:
	if at == 0 {
		au = eb
		goto dB
	}
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+at)+6)))
	au = kQ
dB:
	if au == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+au<<2&28)+uint32(_consts[369])))
	if int32(uint32(bp)>>16) != au {
		goto ay
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c+at)+12))
	ec = c + kR
	ed = bp & 65535
	ee = ed << 3
	q7 = int64(*(*uint8)(unsafe.Add(a, uint32(ec+ed+ee&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = q7
	u8 = *(*float64)(unsafe.Add(a, uint32(ec+ee+bp&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u8
dC:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gy
	Fn10157(m, b+6288, b+1376, 125312, 3056352)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gA
	Fn9067(m, b+6288, b+1360)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bT
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gC
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = bT
	if base.I32_wrap_i64(bT) != 4 {
		goto dD
	}
	gD = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gD
	gE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gE
	Fn9085(m, b+6288, b+1344)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gF
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = rc
	ef = base.B2i32(gF == 1)
dE:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if rd != 1 {
		goto az
	}
	if ef == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	u9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	va = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_add(u9, va)
dF:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	if kX == 0 {
		goto dh
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = rn
	bq = 1
	Fn9166(m, b+6288, b+1296, 125312, b+1280, 3056424, bq)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = rp
	if g != 1 {
		j = bq
		goto s
	}
	br = bq
	goto bH
bG:
	d5 = 0
	if base.I32_wrap_i64(g) != 1 {
		j = d5
		goto s
	}
	if base.I32_trunc_sat_f64_u(h) != 110 {
		j = d5
		goto s
	}
	goto R
t:
	qT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = qU
	d6 = 0
	u4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	qV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qV == 7 {
		goto dG
	}
	ar = d6
dH:
	if ar == 0 {
		as = d6
		goto dI
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar)+6)))
	as = kL
dI:
	if as == 0 {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+as<<2&28)+uint32(_consts[370])))
	if int32(uint32(bo)>>16) != as {
		goto aA
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c+ar)+12))
	d7 = c + kM
	d8 = bo & 65535
	d9 = d8 << 3
	qW = int64(*(*uint8)(unsafe.Add(a, uint32(d7+d8+d9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qW
	u5 = *(*float64)(unsafe.Add(a, uint32(d7+d9+bo&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u5
dJ:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(l1)
	ea = c + l1
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(ea)+144)))
	u6 = *(*float64)(unsafe.Add(a, uint32(ea)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gv
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qZ
	Fn10157(m, b+6288, b+1472, 235432, 3056208)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = gx
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gw
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = q5
	Fn9876(m, b+6288, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto u
dy:
	if gs == 0 {
		goto u
	}
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qS
	kK = Fn10003(m, b+1504)
	a = m.M
	if kK == 0 {
		goto u
	}
	goto t
dG:
	ar = base.I32_trunc_sat_f64_u(u4)
	goto dH
aA:
	qX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qY
	Fn9162(m, b+6288, b+1488, 245448, 3056136)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto dJ
dz:
	at = base.I32_trunc_sat_f64_u(u7)
	goto dA
ay:
	q8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = q9
	Fn9162(m, b+6288, b+1392, 245536, 3056280)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto dC
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4607182418800017408
	ef = 1
	goto dE
az:
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = rh
	Fn9558(m, b+6288, b+1328, b+1312)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = rj
	goto dF
di:
	av = base.I32_trunc_sat_f64_u(vb)
	goto dj
au:
	ru = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = rv
	Fn9162(m, b+6288, b+1264, 265360, 3056496)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto dl
dm:
	ax = base.I32_trunc_sat_f64_u(vd)
	goto dn
av:
	ry = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = rz
	Fn9162(m, b+6288, b+1248, 245536, 3056568)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto dp
q:
	rI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = rJ
	eq = 0
	vf = *(*float64)(unsafe.Add(a, uint32(l2)))
	rK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rK == 7 {
		goto dK
	}
	az = eq
dL:
	if az == 0 {
		aA = eq
		goto dM
	}
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+az)+6)))
	aA = k9
dM:
	if aA == 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+aA<<2&28)+uint32(_consts[371])))
	if int32(uint32(bu)>>16) != aA {
		goto aB
	}
	la = *(*int32)(unsafe.Add(a, uint32(c+az)+12))
	er = c + la
	es = bu & 65535
	et = es << 3
	rL = int64(*(*uint8)(unsafe.Add(a, uint32(er+es+et&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rL
	vg = *(*float64)(unsafe.Add(a, uint32(er+et+bu&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vg
dN:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(l1)
	eu = c + l1
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(eu)+144)))
	vh = *(*float64)(unsafe.Add(a, uint32(eu)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gT
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = rO
	Fn10157(m, b+6288, b+1088, 235544, 3056784)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = gV
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gU
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = rU
	Fn9876(m, b+6288, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto r
dq:
	if gQ == 0 {
		goto r
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = rH
	k8 = Fn10003(m, b+1120)
	a = m.M
	if k8 == 0 {
		goto r
	}
	goto q
dK:
	az = base.I32_trunc_sat_f64_u(vf)
	goto dL
aB:
	rM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = rN
	Fn9162(m, b+6288, b+1104, 245448, 3056712)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto dN
dr:
	aB = base.I32_trunc_sat_f64_u(vi)
	goto ds
aw:
	rX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = rY
	Fn9162(m, b+6288, b+1008, 245536, 3056856)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto du
dv:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4607182418800017408
	ez = 1
	goto dw
ax:
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r6
	Fn9558(m, b+6288, b+944, b+928)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = r8
	goto dx
bI:
	aE = base.I32_trunc_sat_f64_u(vn)
	goto bJ
T:
	sk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = sl
	Fn9162(m, b+6288, b+880, 264936, 3057072)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	goto bL
bM:
	aG = base.I32_trunc_sat_f64_u(vp)
	goto bN
U:
	so = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sp
	Fn9162(m, b+6288, b+864, 245536, 3057144)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto bP
n:
	ia = float64(0)
	if base.F64_gt(i, ia)|base.F64_lt(i, ia)|k|l != 0 {
		goto b
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if 1 < uint64(hd+-1) {
		goto dO
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	ic = float64(0)
	if base.F64_gt(ib, ic)|base.F64_lt(ib, ic) != 1 {
		goto v
	}
	goto b
bQ:
	if hc == 0 {
		goto n
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = sx
	lw = Fn10003(m, b+736)
	a = m.M
	if lw != 0 {
		goto bR
	}
	goto n
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4845873199050653695
	he = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = he
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	if sA != he {
		goto dP
	}
	vr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	if base.F64_le(vr, float64(9.007199254740991e+15)) == 0 {
		goto b
	}
dQ:
	sF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = sG
	eJ = 0
	vs = *(*float64)(unsafe.Add(a, uint32(l2)))
	sH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sH == 7 {
		goto dR
	}
	aI = eJ
dS:
	if aI == 0 {
		aJ = eJ
		goto dT
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(c+aI)+6)))
	aJ = lA
dT:
	if aJ == 0 {
		goto aC
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+aJ<<2&28)+uint32(_consts[372])))
	if int32(uint32(by)>>16) != aJ {
		goto aC
	}
	lB = *(*int32)(unsafe.Add(a, uint32(c+aI)+12))
	eK = c + lB
	eL = by & 65535
	eM = eL << 3
	sI = int64(*(*uint8)(unsafe.Add(a, uint32(eK+eL+eM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sI
	vt = *(*float64)(unsafe.Add(a, uint32(eK+eM+by&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vt
dU:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = bV
	hf = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hf
	hg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	sL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hf
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sO
	Fn9876(m, b+6288, b+480, b+464, b+448, b+432)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto j
dO:
	if hd == 0 {
		goto v
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sz
	lx = Fn10003(m, b+544)
	a = m.M
	if lx != 0 {
		goto b
	}
	goto v
dP:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sE
	ly = Fn10149(m, b+528, b+512)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if 0 < ly {
		goto b
	}
	goto dQ
dR:
	aI = base.I32_trunc_sat_f64_u(vs)
	goto dS
aC:
	sJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sK
	Fn9162(m, b+6288, b+496, 264992, 3057576)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto dU
c7:
	aK = base.I32_trunc_sat_f64_u(vu)
	goto c8
as:
	sR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sS
	Fn9162(m, b+6288, b+416, 45304, 3057648)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto da
db:
	if l == 0 {
		goto dV
	}
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = tc
	eV = 0
	vy = *(*float64)(unsafe.Add(a, uint32(l2)))
	td = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if td == 7 {
		goto dW
	}
	aO = eV
dX:
	if aO == 0 {
		aP = eV
		goto dY
	}
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+aO)+6)))
	aP = lQ
dY:
	if aP == 0 {
		goto aD
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+aP<<2&28)+uint32(_consts[373])))
	if int32(uint32(bB)>>16) != aP {
		goto aD
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c+aO)+12))
	eW = c + lR
	eX = bB & 65535
	eY = eX << 3
	te = int64(*(*uint8)(unsafe.Add(a, uint32(eW+eX+eY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = te
	vz = *(*float64)(unsafe.Add(a, uint32(eW+eY+bB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vz
dZ:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = bZ
	hr = 4639059459912499200
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hr
	hs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	th = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ti
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hr
	tj = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tk
	Fn9876(m, b+6288, b+128, b+112, b+96, b+80)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto j
dc:
	aM = base.I32_trunc_sat_f64_u(vw)
	goto dd
at:
	s5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s6
	Fn9162(m, b+6288, b+64, 264992, 3057720)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto df
dV:
	if e != 0 {
		goto d0
	}
	ht = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ht
	tl = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tm
	hu = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ht
	vA = Fn9549(m, b+272, b+256)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	id = vA
d1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	tp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	tr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = tr
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = tq
	eZ = 0
	vC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ts = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ts == 7 {
		goto d2
	}
	aQ = eZ
d3:
	if aQ == 0 {
		aR = eZ
		goto d4
	}
	lW = int32(*(*uint16)(unsafe.Add(a, uint32(c+aQ)+6)))
	aR = lW
d4:
	if aR == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+aR<<2&28)+uint32(_consts[374])))
	if int32(uint32(bC)>>16) != aR {
		goto aE
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c+aQ)+12))
	e0 = c + lX
	e1 = bC & 65535
	e2 = e1 << 3
	tt = int64(*(*uint8)(unsafe.Add(a, uint32(e0+e1+e2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = tt
	vD = *(*float64)(unsafe.Add(a, uint32(e0+e2+bC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vD
aF:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = b1
	hv = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = hv
	hw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	tw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	ty = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = tz
	Fn9876(m, b+6288, b+208, b+192, b+176, b+160)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto j
dW:
	aO = base.I32_trunc_sat_f64_u(vy)
	goto dX
aD:
	tf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tg
	Fn9162(m, b+6288, b+144, 264992, 3057792)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto dZ
d0:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = to
	vB = Fn9546(m, b+240)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	id = vB
	goto d1
d2:
	aQ = base.I32_trunc_sat_f64_u(vC)
	goto d3
aE:
	tu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tv
	Fn9162(m, b+6288, b+224, 264992, 3057864)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto aF
	goto aF
}
func Fn9576(m *base.Module) int32 {
	a := m.M
	var h, d, g, i, j, k, l, n, o, b, p, q, e, r, s, t int32
	var u, v, w, f, c int32
	var x, y, z, A, B, C float64
	_, _, _, _, _ = h, i, l, r, u
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[375]))
	g = *(*int32)(unsafe.Add(a, _consts[376]))
	if g <= d {
		b = -1
	} else {
		x = *(*float64)(unsafe.Add(a, _consts[377]))
		if base.F64_eq(x, float64(0)) != 0 {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[103]))
			z = *(*float64)(unsafe.Add(a, _consts[378]))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(z)+d)+4)))
			b = o
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[103]))
			y = *(*float64)(unsafe.Add(a, _consts[378]))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(y)+d<<1)+4)))
			b = k
		}
	}
	*(*int32)(unsafe.Add(a, _consts[379])) = 1
	if b&-1024 != 55296 {
		c = b
	} else {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[380]))
		if q&144 == p {
			c = b
		} else {
			e = d + 1
			if g <= e {
				c = b
			} else {
				A = *(*float64)(unsafe.Add(a, _consts[377]))
				if base.F64_eq(A, float64(0)) != 0 {
					u = 0
					v = *(*int32)(unsafe.Add(a, _consts[103]))
					C = *(*float64)(unsafe.Add(a, _consts[378]))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(C)+e)+4)))
					f = w
				} else {
					r = 0
					s = *(*int32)(unsafe.Add(a, _consts[103]))
					B = *(*float64)(unsafe.Add(a, _consts[378]))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(B)+e<<1)+4)))
					f = t
				}
				if f&64512 != 56320 {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, _consts[379])) = 2
					c = b<<10 + f + -56613888
				}
			}
		}
	}
	return c
}
