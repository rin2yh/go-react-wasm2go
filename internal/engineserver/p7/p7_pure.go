package p7

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p6"
	"unsafe"
)

func Fn204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, hC, b, dc, h, g, i, k, l, o, p, s, v, aw, bc, bd int32
	var be, dd, hD, hE, de, df, bJ, bf, hF, hG, hH, hI, x, hJ, bg, dg int32
	var dh, hK, di, hL, dj, dk, hM, Q, E, hN, dl, hO, dm, dn, hP, hQ int32
	var hR, do, hS, dp, dq, hT, hU, bK, hV, hW, hX, bh, bL, dr, bM, ax int32
	var bN, hY, hZ, h0, bi, ds, dt, du, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, dv, dw, ib, ic, dx, bO, bP, a5, dy, id, ie, dz, ig, dA int32
	var ih, dB, dC, d, e, c, f, dD, ii, ij, dE, ik, dF, il, dG, dH int32
	var bQ, bj, im, in, io, ip, bk, iq, ir, bl, dI, dJ, dK, bm, is, it int32
	var dL, iu, iv, ap, iw, a6, bR, dM, bS, ix, iy, iz, bT, bU, bV, iA int32
	var iB, dN, dO, iC, iD, iE, iF, iG, iH, iI, bW, iJ, iK, iL, bn, iM int32
	var bX, iN, iO, iP, bo, iQ, iR, dP, dQ, bY, bp, iS, iT, iU, iV, bq int32
	var iW, iX, br, dR, dS, dT, bs, iY, iZ, dU, i0, i1, aq, i2, a7, bZ int32
	var dV, b0, i3, i4, i5, b1, b2, b3, i6, i7, dW, dX, i8, i9, ja, jb int32
	var jc, jd, b4, je, jf, jg, bt, b5, jh, ji, jj, bu, jk, jl, dY, am int32
	var ay, jm, jn, X, jo, jp, jq, jr, b6, aV, az, js, jt, ju, dZ, jv int32
	var jw, jx, jy, ar, jz, b7, jA, jB, jC, bv, jD, jE, j, aA, b8, d0 int32
	var V, Y, jF, jG, jH, jI, jJ, b9, aW, aB, jK, jL, jM, d1, jN, jO int32
	var jP, jQ, an, bw, jR, ca, jS, jT, jU, bx, jV, n, jW, jX, jY, d2 int32
	var d3, jZ, j0, j1, d4, d5, j2, j3, j4, j5, cb, j6, j7, j8, cc, R int32
	var aC, cd, aX, aD, j9, ka, kb, d6, kc, kd, ke, kf, F, ce, as, aE int32
	var kg, kh, ki, d7, kj, kk, kl, km, Z, d8, d9, kn, q, r, B, S int32
	var ko, kp, kq, kr, ea, cf, aF, aY, eb, cg, ks, kt, ku, ec, kv, kw int32
	var kx, ky, t, ch, aG, aZ, kz, kA, kB, ed, kC, kD, kE, kF, a8, u int32
	var ee, ef, kG, a9, a0, kH, at, eg, eh, kI, by, ci, C, aa, cj, kJ int32
	var kK, ei, ck, a1, aH, ej, ek, cl, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var y, el, cm, a2, aI, em, en, cn, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var D, eo, ep, k1, z, A, eq, co, a3, aJ, ao, er, es, cp, k2, k3 int32
	var k4, k5, k6, k7, k8, T, k9, cq, la, lb, lc, cr, ld, le, lf, bz int32
	var lg, cs, lh, li, lj, bA, lk, ll, lm, ln, lo, lp, et, lq, lr, ct int32
	var ls, lt, lu, G, H, I, J, K, L, N, O, lv, lw, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, eu, ev, lx, ly, lz, lA, lB, lC, lD, lE int32
	var cu, lF, lG, lH, bB, lI, cv, lJ, lK, lL, bC, lM, cw, lN, lO, lP int32
	var bD, lQ, lR, lS, ew, ex, cx, ey, ez, lT, cy, lU, lV, lW, lX, lY int32
	var lZ, l4, l5, l6, l7, l8, l9, ma, mb int32
	var w, eA, eB, mc, md, eC, me, mf, eD, mg, mh, cz, mi, mj, cA, eE int64
	var eF, eG, mk, eH, eI, eJ, bE, ml, eK, eL, mm, eM, mn, mo, mp, eN int64
	var eO, eP, eQ, mq, mr, ms, mt, mu, mv, eR, eS, eT, eU, cB, mw, mx int64
	var my, cC, mz, mA, eV, eW, cD, mB, mC, mD, cE, mE, mF, eX, eY, mG int64
	var eZ, mH, mI, mJ, e0, e1, mK, mL, mM, mN, mO, mP, e2, e3, mQ, mR int64
	var e4, e5, mS, mT, e6, e7, mU, mV, e8, mW, mX, cF, e9, mY, mZ, cG int64
	var fa, fb, m0, m1, fc, fd, m2, m3, cH, fe, bF, ff, m4, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, aK, nf, ng, nh, ni, nj, nk, nl, nm int64
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, fg, fh, nx, fi, ny, nz int64
	var nA, nB, nC, fj, fk, nD, nE, fl, nF, nG, cI, fm, fn, fo, fp, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cJ, aL, nT, nU, nV int64
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, fq int64
	var fr, ob, fs, oc, od, oe, of, og, ft, fu, oh, oi, fv, oj, ok, cK int64
	var ol, om, on, oo, op, oq, or, os, ot, ou, fw, fx, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, fy, fz, oF, oG, oH, oI, oJ, oK, fA, oL int64
	var oM, oN, oO, oP, fB, oQ, oR, oS, aM, oT, oU, oV, oW, oX, oY, oZ int64
	var o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, fC, fD, pb, fE, pc int64
	var pd, pe, pf, pg, ph, pi, aN, pj, cL, fF, pk, pl, pm, pn, po, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, au, fG, pB, pC, pD int64
	var pE, fH, pF, pG, pH, pI, pJ, fI, pK, pL, pM, pN, pO, aO, pP, pQ int64
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6 int64
	var fJ, fK, p7, fL, p8, p9, qa, qb, qc, qd, qe, cM, aP, qf, qg, qh int64
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, fM int64
	var fN, qx, fO, qy, qz, qA, qB, qC, fP, fQ, qD, qE, qF, qG, fR, cN int64
	var fS, qH, qI, fT, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU int64
	var qV, qW, qX, fU, aQ, fV, fW, qY, qZ, q0, q1, q2, q3, q4, q5, q6 int64
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, fX, aR int64
	var fY, fZ, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, rA, rB, rC, rD, rE, rF, f0, f1, rG, rH, rI, rJ, f2, aS, f3 int64
	var f4, rK, f5, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX int64
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, bG, f6, f7, r8, r9, f8 int64
	var sa, f9, ga, sb, sc, sd, se, sf, sg, gb, gc, sh, si, sj, sk, bH int64
	var gd, sl, sm, cO, ge, gf, sn, so, sp, sq, cP, sr, ss, st, cQ, su int64
	var sv, gg, gh, gi, gj, sw, sx, sy, sz, sA, sB, gk, sC, sD, sE, sF int64
	var sG, gl, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU int64
	var sV, sW, sX, gm, gn, gp, sY, sZ, s0, s1, s2, s3, s4, gq, s5, s6 int64
	var cR, s7, s8, bI, gr, s9, ta, cS, tb, tc, gs, gt, td, te, cT, tf int64
	var tg, th, cU, ti, tj, tk, tl, tm, tn, to int64
	var tp, tq, gu, gv, gw, gx, cV, gy, cW, gz, gA, gB, cX, gC, gD, gE float64
	var gF, tr, gG, gH, gI, gJ, cY, gK, gL, gM, gN, cZ, ts, gO, gP, gQ float64
	var gR, c0, gS, gT, gU, gV, c1, tt, gW, U, tu, gX, gY, gZ, g0, c2 float64
	var g1, tv, c3, tw, tx, ba, g2, g3, g4, g5, c4, ty, g6, g7, g8, g9 float64
	var tz, W, tA, c5, aT, tB, ha, tC, tD, tE, tF, av, hb, c6, ak, a4 float64
	var tG, tH, tI, bb, hc, hd, tJ, tK, tL, tM, tN, tO, al, tP, aU, tQ float64
	var tR, he, hf, tS, tT, hg, hh, hi, hj, c7, hk, hl, hm, hn, c8, tU float64
	var tV, tW, ho, tX, hp, hq, hr, hs, ht, c9, hu, hv, hw, hx, da, hy float64
	var hz, hA, hB, db float64
	_, _, _, _, _, _, _, _, _ = ic, id, jm, jn, jD, jF, jW, lm, lv
	P = 0
	hC = m.G0
	b = hC - 6912
	m.G0 = b
	dc = -1
	h = P
	g = P
	i = P
	k = P
	l = P
	o = P
	p = P
	s = P
	v = P
	aw = P
	bc = P
	bd = P
	be = P
	dd = P
a5:
	if dc == 1 {
		d = aw
		e = bc
		c = bd
		f = be
		dD = dd
		goto ak
	}
	if 33030144 <= uint32(b+4704) {
		goto al
	}
	hD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hD-(b+4704)) < 131073 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = be
	Fn474(m, b+4704)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
al:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = be
	de = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[52]))))
	bJ = de * 12
	bf = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[53])))
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[54])))
	if uint32(hF) <= uint32(bf) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[53]))) = bf + df
	hG = *(*int32)(unsafe.Add(a, _consts[55]))
	hH = 37
	*(*uint8)(unsafe.Add(a, uint32(hG+int32(uint32(bf)>>4)))) = uint8(hH)
	x = bf
a7:
	hJ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(hJ+x))) = l1
	bg = x + 32
	dg = 0
a8:
	dh = 0
	hK = *(*int32)(unsafe.Add(a, _consts[56]))
	di = hK + bg
	*(*uint8)(unsafe.Add(a, uint32(di+-16))) = uint8(dh)
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(di+-24))) = eA
	hL = *(*int32)(unsafe.Add(a, _consts[56]))
	dj = hL + bg
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(dj+-8))) = eA
	dk = dg + 2
	if 2 != dk {
		bg = bg + 32
		dg = dk
		goto a8
	}
	hM = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(hM+x)+4)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	E = Q + x
	tp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = tp
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+32)) = uint8(eB)
	if uint32(base.I32_wrap_i64(eB)) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	hN = 0
	dl = *(*int32)(unsafe.Add(a, _consts[57]))
	if dl == hN {
		goto p
	}
	if uint32(x) < uint32(dl) {
		goto a9
	}
	hO = *(*int32)(unsafe.Add(a, _consts[58]))
	dm = int32(uint32(x) >> 5)
	dn = hO + dm&134217472 + dm&224
	mc = *(*int64)(unsafe.Add(a, uint32(dn)))
	md = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if mc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(md^-1) == 0 {
		goto p
	}
a9:
	hP = *(*int32)(unsafe.Add(a, _consts[59]))
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(x)>>9)))) = uint8(hQ)
p:
	tq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = tq
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(eC)
	if uint32(base.I32_wrap_i64(eC)) < 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	hR = 0
	do = *(*int32)(unsafe.Add(a, _consts[57]))
	if do == hR {
		goto q
	}
	if uint32(x) < uint32(do) {
		goto ba
	}
	hS = *(*int32)(unsafe.Add(a, _consts[58]))
	dp = int32(uint32(x) >> 5)
	dq = hS + dp&134217472 + dp&224
	me = *(*int64)(unsafe.Add(a, uint32(dq)))
	mf = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if me&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(mf^-1) == 0 {
		goto q
	}
ba:
	hT = *(*int32)(unsafe.Add(a, _consts[59]))
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(hT+int32(uint32(x)>>9)))) = uint8(hU)
q:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(eD+-1) {
		goto bb
	}
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	gv = float64(0)
	if base.F64_gt(gu, gv)|base.F64_lt(gu, gv) == 1 {
		goto am
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
an:
	m.G0 = b + 6912
	return
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = to
	goto an
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 0
	goto ap
bc:
	tl = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = tm
	goto ap
a:
	lS = int32(m.ExcTag)
	tk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if lS == 0 {
		goto bd
	}
	m.ExcPending = 1
be:
	return
ak:
	if dD != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[60]))
	dE = Fn1981(m, ii, 6)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[56]))
	dF = dE + ik
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(dF))) = ij + 249
	*(*int64)(unsafe.Add(a, uint32(d))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	gF = base.F64_convert_i32_u(dE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gF
	il = 2
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG<<1)+uint32(_consts[52]))))
	bQ = dG * 12
	bj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[53])))
	im = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[54])))
	if uint32(im) <= uint32(bj) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[53]))) = bj + dH
	in = *(*int32)(unsafe.Add(a, _consts[55]))
	io = 7
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(bj)>>4)))) = uint8(io)
	bk = bj
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(bk)
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[56]))
	bl = ir + bk
	*(*uint16)(unsafe.Add(a, uint32(bl)+2)) = uint16(il)
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(iq)
	*(*int64)(unsafe.Add(a, uint32(bl)+4)) = 65536
	dI = bk + 16
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto bi
	}
	dK = dJ
bj:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dK
	tr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bm = c + base.I32_trunc_sat_f64_u(tr)
	is = 6
	*(*uint8)(unsafe.Add(a, uint32(bm)+16)) = uint8(is)
	*(*float64)(unsafe.Add(a, uint32(bm)+24)) = gF
	it = 1
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(it)
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if dL != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	iu = 0
	iv = m.G0
	ap = iv - 32
	m.G0 = ap
	iw = *(*int32)(unsafe.Add(a, _consts[56]))
	a6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[62])))
	bR = Fn2071(m, a6, a6)
	a = m.M
	dM = a6 << 3
	if dM == iu {
		goto bl
	}
	bS = *(*int32)(unsafe.Add(a, _consts[56]))
	ix = *(*int32)(unsafe.Add(a, uint32(bS+bR)+4))
	base.MemoryCopy(m, bS+ix, bS+104392, dM)
bl:
	if a6 < 1 {
		goto bm
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[56]))
	bT = 104392
	bU = iy
	bV = iz
bn:
	eK = *(*int64)(unsafe.Add(a, uint32(bV+bT)))
	if eK&-8796093022208 != -1618481116086272 {
		dN = bV
		goto bo
	}
	iA = Fn2080(m, base.I32_wrap_i64(eK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ap)+16)) = base.F64_convert_i32_u(iA)
	eL = 72
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = eL
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = eL
	mm = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(ap))) = mm
	Fn2077(m, bR, bU, ap)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, _consts[56]))
	dN = iB
bo:
	dO = bU + 1
	if a6 != dO {
		bT = bT + 8
		bU = dO
		bV = dN
		goto bn
	}
bm:
	m.G0 = ap + 32
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eM
	Fn1003(m, b+4312, b+2576, 1060200, b+2560)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
bp:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eO
	Fn2110(m, b+4688, b+2544, 104344, 1060272)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if iE != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	Fn2001(m, 42, 72808)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto ao
a6:
	hI = Fn2003(m, df, 37)
	a = m.M
	x = hI
	goto a7
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	gy = base.F64_convert_i32_u(bL)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gy
	dr = Q + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+2832)))
	cW = *(*float64)(unsafe.Add(a, uint32(dr)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(bM) & 255
	ax = b + 4696
	if 1 < uint32((bM+-1)&255) {
		goto br
	}
	gz = float64(0)
	if base.F64_gt(cW, gz)|base.F64_lt(cW, gz) == 1 {
		goto i
	}
bs:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	gC = base.F64_convert_i32_u(ds)
	dt = ds
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gC
	du = Q + dt
	h1 = 2
	*(*uint8)(unsafe.Add(a, uint32(du)+2832)) = uint8(h1)
	*(*int64)(unsafe.Add(a, uint32(du)+2824)) = 4607182418800017408
	h2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if h2 != 0 {
		gD = float64(62328)
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	h3 = Fn954(m)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	gD = base.F64_convert_i32_u(h3)
bu:
	eE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gD
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eF
	eG = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eE
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eF
	Fn671(m, b+4672, b+2656, b+2640, 597382131)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[67]))
	if h6 != 0 {
		gE = float64(62328)
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	h7 = Fn954(m)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	gE = base.F64_convert_i32_u(h7)
bv:
	eH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gE
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eI
	eJ = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = eJ
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eH
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bE
	Fn674(m, b+4344, b+2624, b+2608, b+2592, 597382131)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = 0
	dv = *(*int32)(unsafe.Add(a, _consts[74]))
	dw = dv + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ia
	ib = *(*int32)(unsafe.Add(a, _consts[75]))
	if dv < ib {
		dA = dw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	ic = 0
	dx = *(*int32)(unsafe.Add(a, _consts[74]))
	bO = *(*int32)(unsafe.Add(a, _consts[75]))
	if dx <= bO {
		dy = bO
		goto bw
	}
	bP = bO
bx:
	if bP != 0 {
		goto by
	}
	a5 = 8
bz:
	if a5 < dx {
		bP = a5
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = a5
	dy = a5
bw:
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[76]))
	dz = Fn470(m, ie, dy*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = dz
	if dz != 0 {
		goto bA
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if eD == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	mg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mh
	bK = b + 2688
	cz = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	if cz != 1 {
		goto bB
	}
	gw = *(*float64)(unsafe.Add(a, uint32(bK)))
	gx = float64(0)
	bh = base.F64_gt(gw, gx) | base.F64_lt(gw, gx)
s:
	if bh == 0 {
		goto i
	}
	goto am
bB:
	cV = *(*float64)(unsafe.Add(a, uint32(bK)))
	if cz&-129 == 67 {
		hV = 0
		hW = *(*int32)(unsafe.Add(a, _consts[56]))
		hX = *(*int32)(unsafe.Add(a, uint32(hW+base.I32_trunc_sat_f64_u(cV))))
		bh = base.B2i32(hX != hV)
		goto s
	}
	if cz == 4 {
		bh = base.F64_ne(cV, float64(0))
		goto s
	}
	bh = base.B2i32(base.I32_trunc_sat_f64_u(cV) != 0)
	goto s
br:
	if bM&255 == 0 {
		gC = gy
		dt = bL
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mj
	bN = b + 2672
	cA = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if cA != 1 {
		goto bC
	}
	gA = *(*float64)(unsafe.Add(a, uint32(bN)))
	gB = float64(0)
	bi = base.F64_gt(gA, gB) | base.F64_lt(gA, gB)
t:
	if bi != 0 {
		goto i
	}
	goto bs
bC:
	cX = *(*float64)(unsafe.Add(a, uint32(bN)))
	if cA&-129 == 67 {
		hY = 0
		hZ = *(*int32)(unsafe.Add(a, _consts[56]))
		h0 = *(*int32)(unsafe.Add(a, uint32(hZ+base.I32_trunc_sat_f64_u(cX))))
		bi = base.B2i32(h0 != hY)
		goto t
	}
	if cA == 4 {
		bi = base.F64_ne(cX, float64(0))
		goto t
	}
	bi = base.B2i32(base.I32_trunc_sat_f64_u(cX) != 0)
	goto t
aq:
	ih = *(*int32)(unsafe.Add(a, _consts[76]))
	dB = ih + dA*164 + -164
	dC = b + 2708
	if dC == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	d = ax
	e = E
	c = Q
	f = x
	dD = 0
	goto ak
bA:
	ig = *(*int32)(unsafe.Add(a, _consts[74]))
	dA = ig
	goto aq
by:
	a5 = bP << 1
	goto bz
bD:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(eu)
	ev = c + eu
	lx = 2
	*(*uint8)(unsafe.Add(a, uint32(ev)+2832)) = uint8(lx)
	*(*int64)(unsafe.Add(a, uint32(ev)+2824)) = 0
	ly = *(*int32)(unsafe.Add(a, _consts[67]))
	if ly != 0 {
		hp = float64(62328)
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	lz = Fn954(m)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	hp = base.F64_convert_i32_u(lz)
bE:
	gm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hp
	gn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gn
	gp = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s0
	Fn674(m, b+2760, b+144, b+128, b+112, 597382131)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if lC != 1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b))) = s2
	Fn1999(m, b)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto ao
b:
	lv = 0
	lw = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = lw + -1
	ab = G
	ac = g
	ad = H
	ae = I
	af = J
	ag = K
	ah = L
	ai = N
	aj = O
	goto u
j:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	aA = base.I32_wrap_i64(fp)
	b8 = aA & -129
	tv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	d0 = base.I32_trunc_sat_f64_u(tv)
	V = c + d0
	c3 = base.F64_convert_i32_u(d0)
	Y = s
bG:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nI
	jF = base.B2i32(aA != 72)
	if aA != 72 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	jG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(jG)
bI:
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if nN != 1 {
		goto ar
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if nO != 1 {
		goto ar
	}
	tw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	tx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_lt(tw, tx) != 0 {
		goto as
	}
	n = Y
v:
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oq
	jW = base.B2i32(bF&4294967295 != 72)
	if bF&4294967295 != 72 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	jX = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(jX)
bK:
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if fx != 1 {
		goto bL
	}
	if fw != 1 {
		goto d
	}
	if base.F64_ne(g6, g7) != 0 {
		goto d
	}
e:
	if bF&4294967295 != 72 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	j3 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(j3)
	cb = b + 4584
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	tz = *(*float64)(unsafe.Add(a, uint32(cb)))
	W = base.F64_add(tz, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = W
	if fp&4294967295 != 72 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	j6 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(j6)
	cc = b + 4568
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	tA = *(*float64)(unsafe.Add(a, uint32(cc)))
	c5 = base.F64_add(tA, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c5
	if base.F64_ge(W, float64(1)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	if base.F64_ge(c5, float64(0)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	R = o
	aC = p
	aT = c5
bO:
	if ay != 72 {
		goto bP
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto bQ
	}
	aX = aC
	aD = base.I32_trunc_sat_f64_u(W)
bR:
	if 2147483646 < uint32(aD) {
		goto av
	}
	if base.F64_ne(W, base.F64_convert_i32_u(aD)) != 0 {
		goto av
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(j9) <= uint32(aD) {
		goto w
	}
	ka = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(ka) <= uint32(aD) {
		goto w
	}
	kb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(c+kb+aD<<3)))
	if aM == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(aM) {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aM
x:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fD
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pb
	if base.I32_wrap_i64(fD) != 0 {
		goto bT
	}
	fE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fE
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fE
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pc
	Fn1095(m, b+3656, b+1424, aD)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pe
bT:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pg
	F = aX
y:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pi
	if aA != 72 {
		goto bU
	}
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	as = R
	aE = base.I32_trunc_sat_f64_u(aT)
bV:
	if 2147483646 < uint32(aE) {
		goto ax
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(aE)) != 0 {
		goto ax
	}
	kg = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(kg) <= uint32(aE) {
		goto k
	}
	kh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(kh) <= uint32(aE) {
		goto k
	}
	ki = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(c+ki+aE<<3)))
	if aN == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(aN) {
		goto bW
	}
	Z = as
	au = 1
	av = base.F64_reinterpret_i64(aN)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = av
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if fG != 1 {
		goto bX
	}
	if au != 1 {
		goto g
	}
	if base.F64_ne(hb, av) != 0 {
		goto g
	}
	q = Z
	r = F
	ak = W
c:
	B = k
	S = l
	a4 = ak
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4607182418800017408
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fH
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if pF != fH {
		goto bZ
	}
	tG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ge(tG, float64(1)) != 0 {
		goto ay
	}
	G = h
	H = i
	I = B
	J = S
	K = q
	L = r
	N = n
	O = j
	goto b
bf:
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = jE + -1
	fn = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fn
	fo = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 1
	ab = h
	ac = g
	ad = i
	ae = k
	af = l
	ag = o
	ah = p
	ai = s
	aj = v
	goto u
bg:
	ip = Fn2003(m, dH, 7)
	a = m.M
	bk = ip
	goto bh
bi:
	dK = dI
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(bm)+6)) = uint16(dL)
	goto bp
bq:
	eP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = eP
	eQ = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eP
	Fn727(m, b+4296, b+2528, 101384, b+2512, 1193472, 1)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mv
	Fn2110(m, b+4264, b+2496, 104344, 1060344)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eS
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = eT
	eU = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eT
	Fn673(m, b+4600, b+2480, b+2464)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cB
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mw
	if 1 < uint64(cB+-1) {
		goto b0
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	gH = float64(0)
	if base.F64_gt(gG, gH)|base.F64_lt(gG, gH) == 1 {
		goto az
	}
z:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cD
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mB
	if 1 < uint64(cD+-1) {
		goto b1
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	gL = float64(0)
	if base.F64_gt(gK, gL)|base.F64_lt(gK, gL) == 1 {
		goto aA
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = mP
	Fn2110(m, b+4152, b+2304, 104344, 1060560)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e3
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mR
	Fn1311(m, b+4552, b+2288, b+2272)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	e4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = e4
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e4
	Fn1301(m, b+4536, b+2256, b+2240)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e6
	e7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e6
	Fn1301(m, b+4520, b+2224, b+2208)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if 1 < uint64(e8+-1) {
		goto b2
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	gP = float64(0)
	if base.F64_gt(gO, gP)|base.F64_lt(gO, gP) == 1 {
		goto aB
	}
	G = h
	H = i
	I = k
	J = l
	K = o
	L = p
	N = s
	O = v
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mA
	Fn2110(m, b+4232, b+2432, 6264, 1193544)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eV
	goto z
b0:
	if cB == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = my
	bW = b + 2448
	cC = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	if cC != 1 {
		goto b3
	}
	gI = *(*float64)(unsafe.Add(a, uint32(bW)))
	gJ = float64(0)
	bn = base.F64_gt(gI, gJ) | base.F64_lt(gI, gJ)
B:
	if bn == 0 {
		goto z
	}
	goto az
b3:
	cY = *(*float64)(unsafe.Add(a, uint32(bW)))
	if cC&-129 == 67 {
		iJ = 0
		iK = *(*int32)(unsafe.Add(a, _consts[56]))
		iL = *(*int32)(unsafe.Add(a, uint32(iK+base.I32_trunc_sat_f64_u(cY))))
		bn = base.B2i32(iL != iJ)
		goto B
	}
	if cC == 4 {
		bn = base.F64_ne(cY, float64(0))
		goto B
	}
	bn = base.B2i32(base.I32_trunc_sat_f64_u(cY) != 0)
	goto B
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mF
	Fn2110(m, b+4584, b+2400, 104344, 1060416)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	iR = 2
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[52]))))
	bY = dP * 12
	bp = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[53])))
	iS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[54])))
	if uint32(iS) <= uint32(bp) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[53]))) = bp + dQ
	iT = *(*int32)(unsafe.Add(a, _consts[55]))
	iU = 7
	*(*uint8)(unsafe.Add(a, uint32(iT+int32(uint32(bp)>>4)))) = uint8(iU)
	bq = bp
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(bq)
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[56]))
	br = iX + bq
	*(*uint16)(unsafe.Add(a, uint32(br)+2)) = uint16(iR)
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(iW)
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = 65536
	dR = bq + 16
	dS = 2147483647
	if uint32(dR) < uint32(dS) {
		goto b6
	}
	dT = dS
b7:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = dT
	ts = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bs = c + base.I32_trunc_sat_f64_u(ts)
	iY = 195
	*(*uint8)(unsafe.Add(a, uint32(bs)+16)) = uint8(iY)
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = 4681906878291116032
	iZ = 1
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(iZ)
	dU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if dU != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	i0 = 0
	i1 = m.G0
	aq = i1 - 32
	m.G0 = aq
	i2 = *(*int32)(unsafe.Add(a, _consts[56]))
	a7 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[100])))
	bZ = Fn2071(m, a7, a7)
	a = m.M
	dV = a7 << 3
	if dV == i0 {
		goto b9
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[56]))
	i3 = *(*int32)(unsafe.Add(a, uint32(b0+bZ)+4))
	base.MemoryCopy(m, b0+i3, b0+104416, dV)
b9:
	if a7 < 1 {
		goto ca
	}
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[56]))
	b1 = 104416
	b2 = i4
	b3 = i5
cb:
	eX = *(*int64)(unsafe.Add(a, uint32(b3+b1)))
	if eX&-8796093022208 != -1618481116086272 {
		dW = b3
		goto cc
	}
	i6 = Fn2080(m, base.I32_wrap_i64(eX))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aq)+16)) = base.F64_convert_i32_u(i6)
	eY = 72
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = eY
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = eY
	mG = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(aq))) = mG
	Fn2077(m, bZ, b2, aq)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[56]))
	dW = i7
cc:
	dX = b2 + 1
	if a7 != dX {
		b1 = b1 + 8
		b2 = dX
		b3 = dW
		goto cb
	}
ca:
	m.G0 = aq + 32
	eZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = eZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_u(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eZ
	Fn1003(m, b+4200, b+2384, 1060488, b+2368)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
cd:
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e0
	e1 = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e0
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mN
	Fn672(m, b+4168, b+2352, b+2336, b+2320)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto A
b1:
	if cD == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mD
	bX = b + 2416
	cE = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	if cE != 1 {
		goto ce
	}
	gM = *(*float64)(unsafe.Add(a, uint32(bX)))
	gN = float64(0)
	bo = base.F64_gt(gM, gN) | base.F64_lt(gM, gN)
C:
	if bo == 0 {
		goto A
	}
	goto aA
ce:
	cZ = *(*float64)(unsafe.Add(a, uint32(bX)))
	if cE&-129 == 67 {
		iN = 0
		iO = *(*int32)(unsafe.Add(a, _consts[56]))
		iP = *(*int32)(unsafe.Add(a, uint32(iO+base.I32_trunc_sat_f64_u(cZ))))
		bo = base.B2i32(iP != iN)
		goto C
	}
	if cE == 4 {
		bo = base.F64_ne(cZ, float64(0))
		goto C
	}
	bo = base.B2i32(base.I32_trunc_sat_f64_u(cZ) != 0)
	goto C
b4:
	iV = Fn2003(m, dQ, 7)
	a = m.M
	bq = iV
	goto b5
b6:
	dT = dR
	goto b7
b8:
	*(*uint16)(unsafe.Add(a, uint32(bs)+6)) = uint16(dU)
	goto cd
aB:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(e9+-1) {
		goto cf
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	gT = float64(0)
	if base.F64_gt(gS, gT)|base.F64_lt(gS, gT) == 1 {
		goto aC
	}
	G = h
	H = i
	I = k
	J = l
	K = o
	L = p
	N = s
	O = v
	goto b
b2:
	if e8 == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mX
	b4 = b + 2192
	cF = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	if cF != 1 {
		goto cg
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b4)))
	gR = float64(0)
	bt = base.F64_gt(gQ, gR) | base.F64_lt(gQ, gR)
D:
	if bt == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	goto aB
cg:
	c0 = *(*float64)(unsafe.Add(a, uint32(b4)))
	if cF&-129 == 67 {
		je = 0
		jf = *(*int32)(unsafe.Add(a, _consts[56]))
		jg = *(*int32)(unsafe.Add(a, uint32(jf+base.I32_trunc_sat_f64_u(c0))))
		bt = base.B2i32(jg != je)
		goto D
	}
	if cF == 4 {
		bt = base.F64_ne(c0, float64(0))
		goto D
	}
	bt = base.B2i32(base.I32_trunc_sat_f64_u(c0) != 0)
	goto D
aC:
	fa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = fa
	fb = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fa
	Fn1327(m, b+4504, b+2160, b+2144)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fc
	fd = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fc
	Fn1327(m, b+4488, b+2128, b+2112)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cH
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	tt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	dY = base.I32_trunc_sat_f64_u(tt)
	am = c + dY
	gW = base.F64_convert_i32_u(dY)
	ay = base.I32_wrap_i64(bF)
	jm = base.B2i32(ay != 72)
	jn = base.B2i32(ay&-129 != 67)
	X = v
	ff = cH
	U = float64(0)
ch:
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m5
	if ay != 72 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	jo = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(jo)
cj:
	if ff != 1 {
		goto aD
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if na != 1 {
		goto aD
	}
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_lt(U, tu) == 0 {
		j = X
		goto j
	}
ck:
	if ay != 72 {
		goto cl
	}
	if base.F64_gt(U, float64(-1)) == 0 {
		goto aE
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto aE
	}
	aV = X
	az = base.I32_trunc_sat_f64_u(U)
cm:
	if 2147483646 < uint32(az) {
		goto aF
	}
	if base.F64_ne(U, base.F64_convert_i32_u(az)) != 0 {
		goto aF
	}
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(js) <= uint32(az) {
		goto E
	}
	jt = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(jt) <= uint32(az) {
		goto E
	}
	ju = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c+ju+az<<3)))
	if aK == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(aK) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = aK
F:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fh
	nx = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nx
	if base.I32_wrap_i64(fh) != 0 {
		goto co
	}
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fi
	*(*float64)(unsafe.Add(a, uint32(b)+4024)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fi
	ny = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ny
	Fn1095(m, b+4040, b+1952, az)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nA
co:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nC
	ar = aV
G:
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = fj
	fk = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fj
	Fn1328(m, b+3960, b+1936, b+1920)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	if 1 < uint64(fl+-1) {
		goto cp
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+3960))
	gY = float64(0)
	if base.F64_gt(gX, gY)|base.F64_lt(gX, gY) == 1 {
		j = ar
		goto j
	}
aG:
	fm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fm
	g1 = base.F64_add(U, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g1
	X = ar
	ff = fm
	U = g1
	goto ch
cf:
	if e9 == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mZ
	b5 = b + 2176
	cG = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	if cG != 1 {
		goto cq
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b5)))
	gV = float64(0)
	bu = base.F64_gt(gU, gV) | base.F64_lt(gU, gV)
H:
	if bu == 0 {
		G = h
		H = i
		I = k
		J = l
		K = o
		L = p
		N = s
		O = v
		goto b
	}
	goto aC
cq:
	c1 = *(*float64)(unsafe.Add(a, uint32(b5)))
	if cG&-129 == 67 {
		jh = 0
		ji = *(*int32)(unsafe.Add(a, _consts[56]))
		jj = *(*int32)(unsafe.Add(a, uint32(ji+base.I32_trunc_sat_f64_u(c1))))
		bu = base.B2i32(jj != jh)
		goto H
	}
	if cG == 4 {
		bu = base.F64_ne(c1, float64(0))
		goto H
	}
	bu = base.B2i32(base.I32_trunc_sat_f64_u(c1) != 0)
	goto H
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = m7
	Fn1308(m, b+4072, b+2096)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = m9
	goto cj
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ne
	jq = Fn2105(m, b+2080, b+2064)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq != -1 {
		j = X
		goto j
	}
	goto ck
E:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = fg
	goto F
cl:
	if ay&-129 != 67 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = no
	Fn697(m, b+3992, b+2016, b+2000)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nq
	ar = X
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(U, float64(0)) != 0 {
		goto cs
	}
	b6 = 0
ct:
	aV = b6
	az = b6
	goto cm
cs:
	b6 = -1
	goto ct
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ni
	Fn1301(m, b+4008, b+1984, b+1968)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nk
	ar = aV
	goto G
cn:
	if aK&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		dZ = b + 4056
		*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4056)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto F
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nu
	Fn1301(m, b+3976, b+2048, b+2032)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nw
	ar = X
	goto G
cp:
	if fl == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = nG
	b7 = b + 1904
	cI = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	if cI != 1 {
		goto cu
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b7)))
	g0 = float64(0)
	bv = base.F64_gt(gZ, g0) | base.F64_lt(gZ, g0)
I:
	if bv != 0 {
		j = ar
		goto j
	}
	goto aG
cu:
	c2 = *(*float64)(unsafe.Add(a, uint32(b7)))
	if cI&-129 == 67 {
		jA = 0
		jB = *(*int32)(unsafe.Add(a, _consts[56]))
		jC = *(*int32)(unsafe.Add(a, uint32(jB+base.I32_trunc_sat_f64_u(c2))))
		bv = base.B2i32(jC != jA)
		goto I
	}
	if cI == 4 {
		bv = base.F64_ne(c2, float64(0))
		goto I
	}
	bv = base.B2i32(base.I32_trunc_sat_f64_u(c2) != 0)
	goto I
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = nK
	Fn1308(m, b+3928, b+1888)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nM
	goto bI
as:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if aA != 72 {
		goto cv
	}
	if cJ != 1 {
		goto J
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_gt(ba, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(ba, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	aW = Y
	aB = base.I32_trunc_sat_f64_u(ba)
cw:
	if 2147483646 < uint32(aB) {
		goto aI
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(aB)) != 0 {
		goto aI
	}
	jK = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(jK) <= uint32(aB) {
		goto K
	}
	jL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(jL) <= uint32(aB) {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(c+jM+aB<<3)))
	if aL == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(aL) {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aL
L:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fr
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ob
	if base.I32_wrap_i64(fr) != 0 {
		goto cy
	}
	fs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = fs
	*(*float64)(unsafe.Add(a, uint32(b)+3880)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fs
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oc
	Fn1095(m, b+3896, b+1744, aB)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oe
cy:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = og
	an = aW
	bw = 1
M:
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ft
	fu = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ft
	Fn1328(m, b+3816, b+1728, b+1712)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	if 1 < uint64(fv+-1) {
		goto cz
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+3816))
	g3 = float64(0)
	if base.F64_gt(g2, g3)|base.F64_lt(g2, g3) == 1 {
		n = an
		goto v
	}
aJ:
	if bw != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = om
	Fn782(m, b+3784, b+160)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oo
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	ty = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_add(ty, float64(1))
	Y = an
	goto bG
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nS
	jI = Fn2105(m, b+1872, b+1856)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != -1 {
		n = Y
		goto v
	}
	goto as
K:
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fq
	goto L
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = n8
	Fn1301(m, b+3832, b+1808, b+1792)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oa
	an = Y
	bw = base.B2i32(base.I32_wrap_i64(cJ) == 1)
	goto M
cv:
	if b8 != 67 {
		goto J
	}
	if cJ != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n2
	Fn697(m, b+3848, b+1840, b+1824)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = n4
	an = Y
	bw = 1
	goto M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(ba, float64(0)) != 0 {
		goto cB
	}
	b9 = 0
cC:
	aW = b9
	aB = b9
	goto cw
cB:
	b9 = -1
	goto cC
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = nW
	Fn1301(m, b+3864, b+1776, b+1760)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nY
	an = aW
	bw = 1
	goto M
cx:
	if aL&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		d1 = b + 3912
		*(*int64)(unsafe.Add(a, uint32(d1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3912)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto L
cz:
	if fv == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ok
	ca = b + 1696
	cK = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	if cK != 1 {
		goto cD
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(ca)))
	g5 = float64(0)
	bx = base.F64_gt(g4, g5) | base.F64_lt(g4, g5)
N:
	if bx != 0 {
		n = an
		goto v
	}
	goto aJ
cD:
	c4 = *(*float64)(unsafe.Add(a, uint32(ca)))
	if cK&-129 == 67 {
		jS = 0
		jT = *(*int32)(unsafe.Add(a, _consts[56]))
		jU = *(*int32)(unsafe.Add(a, uint32(jT+base.I32_trunc_sat_f64_u(c4))))
		bx = base.B2i32(jU != jS)
		goto N
	}
	if cK == 4 {
		bx = base.F64_ne(c4, float64(0))
		goto N
	}
	bx = base.B2i32(base.I32_trunc_sat_f64_u(c4) != 0)
	goto N
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = os
	Fn1308(m, b+3768, b+1680)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ou
	goto bK
d:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oA
	if aA != 72 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(j0)
cF:
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if fz != 1 {
		goto cG
	}
	if fy != 1 {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.F64_eq(g8, g9) != 0 {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
bL:
	d2 = base.I32_wrap_i64(fw)
	d3 = base.I32_wrap_i64(fx)
	if d3&-129 != 67 {
		goto cH
	}
	if d2&-129 == 67 {
		goto cI
	}
cH:
	if d3 != d2 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(g6) != base.I32_trunc_sat_f64_u(g7) {
		goto d
	}
	goto e
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oy
	jZ = Fn2093(m, b+1664, b+1648)
	a = m.M
	if jZ != 0 {
		goto e
	}
	goto d
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oC
	Fn1308(m, b+3752, b+1632)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oE
	goto cF
cG:
	d4 = base.I32_wrap_i64(fy)
	d5 = base.I32_wrap_i64(fz)
	if d5&-129 != 67 {
		goto cJ
	}
	if d4&-129 == 67 {
		goto cK
	}
cJ:
	if d5 != d4 {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.I32_trunc_sat_f64_u(g8) == base.I32_trunc_sat_f64_u(g9) {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oI
	j2 = Fn2093(m, b+1616, b+1600)
	a = m.M
	if j2 == 0 {
		q = o
		r = p
		ak = U
		goto c
	}
	goto e
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oK
	Fn1308(m, b+3736, b+1584)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fA
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oL
	if fA == 1 {
		cb = b + 4584
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oN
	Fn782(m, b+3720, b+1568)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cb = b + 3720
	goto at
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = oP
	Fn1308(m, b+3704, b+1552)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fB
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oQ
	if fB == 1 {
		cc = b + 4568
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = oS
	Fn782(m, b+3688, b+1536)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	cc = b + 3688
	goto au
cL:
	q = Z
	r = F
	ak = W
	goto c
w:
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fC
	goto x
bP:
	if ay&-129 != 67 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = o2
	Fn697(m, b+3608, b+1488, b+1472)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o4
	F = aC
	goto y
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(W, float64(0)) != 0 {
		goto cN
	}
	cd = 0
cO:
	aX = cd
	aD = cd
	goto bR
cN:
	cd = -1
	goto cO
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oW
	Fn1301(m, b+3624, b+1456, b+1440)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oY
	F = aX
	goto y
bS:
	if aM&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		d6 = b + 3672
		*(*int64)(unsafe.Add(a, uint32(d6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3672)) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto x
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o8
	Fn1301(m, b+3592, b+1520, b+1504)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pa
	F = aC
	goto y
bU:
	if b8 != 67 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pu
	Fn697(m, b+3512, b+1376, b+1360)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	tE = *(*float64)(unsafe.Add(a, uint32(b)+3512))
	Z = R
	au = pv
	av = tE
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(aT, float64(0)) != 0 {
		goto cQ
	}
	ce = 0
cR:
	as = ce
	aE = ce
	goto bV
cQ:
	ce = -1
	goto cR
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pp
	Fn1301(m, b+3528, b+1344, b+1328)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	tD = *(*float64)(unsafe.Add(a, uint32(b)+3528))
	Z = as
	au = pq
	av = tD
	goto f
k:
	fF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fF
	*(*float64)(unsafe.Add(a, uint32(b)+3544)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fF
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pk
	Fn1095(m, b+3560, b+1312, aE)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	tC = *(*float64)(unsafe.Add(a, uint32(b)+3560))
	Z = as
	au = pl
	av = tC
	goto f
bW:
	if aN&4398046511104 == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	d7 = b + 3576
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(d7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	tB = *(*float64)(unsafe.Add(a, uint32(b)+3576))
	cL = pj
	ha = tB
cT:
	if base.I32_wrap_i64(cL) != 0 {
		Z = as
		au = cL
		av = ha
		goto f
	}
	goto k
cS:
	cL = int64(uint64(aN)>>43) & 255
	ha = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto cT
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pz
	Fn1301(m, b+3496, b+1408, b+1392)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	tF = *(*float64)(unsafe.Add(a, uint32(b)+3496))
	Z = R
	au = pA
	av = tF
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	c6 = base.F64_add(aT, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c6
	if base.F64_ge(c6, float64(0)) != 0 {
		R = Z
		aC = F
		aT = c6
		goto bO
	}
	goto cL
bX:
	d8 = base.I32_wrap_i64(au)
	d9 = base.I32_wrap_i64(fG)
	if d9&-129 != 67 {
		goto cU
	}
	if d8&-129 == 67 {
		goto cV
	}
cU:
	if d9 != d8 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(hb) != base.I32_trunc_sat_f64_u(av) {
		goto g
	}
	q = Z
	r = F
	ak = W
	goto c
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pE
	kn = Fn2093(m, b+1296, b+1280)
	a = m.M
	if kn != 0 {
		q = Z
		r = F
		ak = W
		goto c
	}
	goto g
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 0
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = fI
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if pK != fI {
		goto cW
	}
	tH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_ge(tH, float64(0)) != 0 {
		goto aK
	}
	G = h
	H = i
	I = B
	J = S
	K = q
	L = r
	N = n
	O = j
	goto b
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pJ
	ko = Fn2105(m, b+1264, b+1248)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if 0 < ko {
		G = h
		H = i
		I = B
		J = S
		K = q
		L = r
		N = n
		O = j
		goto b
	}
	goto ay
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if ea != 72 {
		goto cX
	}
	if base.F64_gt(a4, float64(-1)) == 0 {
		goto aL
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) == 0 {
		goto aL
	}
	aF = base.I32_trunc_sat_f64_u(a4)
	aY = S
cY:
	if 2147483646 < uint32(aF) {
		goto aM
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(aF)) != 0 {
		goto aM
	}
	tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	eb = base.I32_trunc_sat_f64_u(tI)
	cg = c + eb
	ks = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(ks) <= uint32(aF) {
		goto O
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if uint32(kt) <= uint32(aF) {
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(c+ku+aF<<3)))
	if aO == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(aO) {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aO
P:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = fK
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = p7
	if base.I32_wrap_i64(fK) != 0 {
		goto c0
	}
	fL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3448)) = base.F64_convert_i32_u(eb)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fL
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p8
	Fn1095(m, b+3464, b+1104, aF)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = qa
c0:
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qc
	t = aY
Q:
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = qe
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if aA != 72 {
		goto c1
	}
	if cM != 1 {
		goto R
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_gt(bb, float64(-1)) == 0 {
		goto aN
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) == 0 {
		goto aN
	}
	aG = base.I32_trunc_sat_f64_u(bb)
	aZ = B
c2:
	if 2147483646 < uint32(aG) {
		goto aO
	}
	if base.F64_ne(bb, base.F64_convert_i32_u(aG)) != 0 {
		goto aO
	}
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(kz) <= uint32(aG) {
		goto S
	}
	kA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(kA) <= uint32(aG) {
		goto S
	}
	kB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(c+kB+aG<<3)))
	if aP == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(aP) {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aP
T:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fN
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = qx
	if base.I32_wrap_i64(fN) != 0 {
		goto c4
	}
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fO
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fO
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qy
	Fn1095(m, b+3368, b+992, aG)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = qA
c4:
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qC
	a8 = 1
	u = aZ
U:
	hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fQ != 1 {
		goto c5
	}
	if fP != 1 {
		goto l
	}
	if base.F64_eq(hc, hd) != 0 {
		goto V
	}
l:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if fR != 1 {
		goto aP
	}
	tJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ne(tJ, float64(1)) != 0 {
		goto aP
	}
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cN
	fS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fS
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qI
	a9 = b + 912
	a0 = b + 896
	kH = m.G0
	at = kH - 32
	m.G0 = at
	fT = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if fT != cN {
		goto c6
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	tK = *(*float64)(unsafe.Add(a, uint32(a9)))
	tL = *(*float64)(unsafe.Add(a, uint32(a0)))
	by = base.B2i32(qJ == 1) & base.F64_eq(tK, tL)
W:
	m.G0 = at + 32
	if by != 0 {
		G = h
		H = i
		I = u
		J = t
		K = q
		L = r
		N = n
		O = j
		goto b
	}
aP:
	ci = a8
	C = h
	aa = i
	cj = base.B2i32(base.I32_wrap_i64(fR) == 1)
aQ:
	if cj&1 != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qP
	Fn782(m, b+3272, b+880)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qR
c7:
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	tO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	al = base.F64_add(tO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	if ci&1 != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qV
	Fn782(m, b+3256, b+864)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qX
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	tP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	aU = base.F64_add(tP, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aU
	if base.F64_lt(aU, float64(0)) != 0 {
		z = C
		A = aa
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if ei != 72 {
		goto c9
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aR
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aR
	}
	a1 = aa
	aH = base.I32_trunc_sat_f64_u(al)
da:
	if 2147483646 < uint32(aH) {
		goto aS
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aH)) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	tQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ej = base.I32_trunc_sat_f64_u(tQ)
	ek = *(*int32)(unsafe.Add(a, _consts[56]))
	cl = ek + ej
	kL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(kL) <= uint32(aH) {
		goto db
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if uint32(aH) < uint32(kM) {
		goto dc
	}
db:
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fU
m:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if kO != 0 {
		goto dd
	}
	fW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3224)) = base.F64_convert_i32_u(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fW
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qY
	Fn1095(m, b+3240, b+752, aH)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = q0
dd:
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q2
	y = a1
X:
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rk
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if el != 72 {
		goto de
	}
	if base.F64_gt(aU, float64(-1)) == 0 {
		goto aT
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) == 0 {
		goto aT
	}
	a2 = C
	aI = base.I32_trunc_sat_f64_u(aU)
df:
	if 2147483646 < uint32(aI) {
		goto aU
	}
	if base.F64_ne(aU, base.F64_convert_i32_u(aI)) != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	tR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	em = base.I32_trunc_sat_f64_u(tR)
	en = *(*int32)(unsafe.Add(a, _consts[56]))
	cn = en + em
	kT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(kT) <= uint32(aI) {
		goto dg
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if uint32(aI) < uint32(kU) {
		goto dh
	}
dg:
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fX
n:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if kW != 0 {
		goto di
	}
	fZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = base.F64_convert_i32_u(em)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fZ
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rl
	Fn1095(m, b+3176, b+640, aI)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rn
di:
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rp
	D = a2
Y:
	he = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if f1 != 1 {
		goto dj
	}
	if f0 != 1 {
		z = D
		A = y
		goto h
	}
	if base.F64_eq(he, hf) != 0 {
		goto Z
	}
	z = D
	A = y
h:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if eq != 72 {
		goto dk
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aV
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aV
	}
	a3 = g
	aJ = base.I32_trunc_sat_f64_u(al)
dl:
	if 2147483646 < uint32(aJ) {
		goto aW
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aJ)) != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ao = b + 3112
	tS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	er = base.I32_trunc_sat_f64_u(tS)
	es = *(*int32)(unsafe.Add(a, _consts[56]))
	cp = es + er
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if uint32(k2) <= uint32(aJ) {
		goto dm
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if uint32(aJ) < uint32(k3) {
		goto dn
	}
dm:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = f2
	*(*int64)(unsafe.Add(a, uint32(ao))) = f2
o:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = f4
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rK
	if base.I32_wrap_i64(f4) != 0 {
		goto do
	}
	f5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = base.F64_convert_i32_u(er)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f5
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rL
	Fn1095(m, b+3096, b+432, aJ)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rN
do:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rP
	T = a3
aa:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bG
	f6 = 4681912375849254912
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bG
	f7 = 4681913475360882688
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	Fn1312(m, b+3016, b+416, b+400, b+384)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = f8
	sa = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = sa
	cq = base.I32_wrap_i64(f8)
	if cq < 6 {
		goto ab
	}
	tT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.B2i32(cq == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tT) == 0) != 0 {
		goto ab
	}
	if cq|128 == 195 {
		goto ab
	}
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = f9
	ga = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f9
	Fn660(m, b+2968, b+368, b+352)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = se
dp:
	gb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gb
	gc = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gc
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = si
	Fn897(m, b+4408, b+336, b+320)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sk
	Fn2110(m, b+2920, b+304, 101384, 1193616)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bH
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bH
	if 1 < uint64(bH+-1) {
		goto dq
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	hh = float64(0)
	if base.F64_gt(hg, hh)|base.F64_lt(hg, hh) == 1 {
		goto aX
	}
ac:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cP
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = sr
	if 1 < uint64(cP+-1) {
		goto dr
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	hl = float64(0)
	if base.F64_gt(hk, hl)|base.F64_lt(hk, hl) == 1 {
		goto aY
	}
ad:
	lm = 0
	ln = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ln + -1
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = sB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	ab = z
	ac = T
	ad = A
	ae = u
	af = t
	ag = q
	ah = r
	ai = n
	aj = j
	goto u
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pO
	kq = Fn2105(m, b+1232, b+1216)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if 0 < kq {
		G = h
		H = i
		I = B
		J = S
		K = q
		L = r
		N = n
		O = j
		goto b
	}
	goto aK
O:
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = fJ
	goto P
cX:
	if ea&-129 != 67 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pY
	Fn697(m, b+3416, b+1168, b+1152)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = p0
	t = S
	goto Q
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(a4, float64(0)) != 0 {
		goto dt
	}
	cf = 0
du:
	aF = cf
	aY = cf
	goto cY
dt:
	cf = -1
	goto du
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pS
	Fn1301(m, b+3432, b+1136, b+1120)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pU
	t = aY
	goto Q
cZ:
	if aO&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		ec = b + 3480
		*(*int64)(unsafe.Add(a, uint32(ec)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ec))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3480)) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto P
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p4
	Fn1301(m, b+3400, b+1200, b+1184)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = p6
	t = S
	goto Q
S:
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fM
	goto T
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qu
	Fn1301(m, b+3304, b+1056, b+1040)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qw
	a8 = base.B2i32(base.I32_wrap_i64(cM) == 1)
	u = B
	goto U
c1:
	if b8 != 67 {
		goto R
	}
	if cM != 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qo
	Fn697(m, b+3320, b+1088, b+1072)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qq
	a8 = 1
	u = B
	goto U
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(bb, float64(0)) != 0 {
		goto dv
	}
	ch = 0
dw:
	aG = ch
	aZ = ch
	goto c2
dv:
	ch = -1
	goto dw
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qi
	Fn1301(m, b+3336, b+1024, b+1008)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qk
	a8 = 1
	u = aZ
	goto U
c3:
	if aP&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		ed = b + 3384
		*(*int64)(unsafe.Add(a, uint32(ed)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ed))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3384)) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto T
V:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if ls == 1 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sN
	Fn782(m, b+2824, b+944)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = sP
dx:
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	ho = base.F64_add(tW, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ho
	if a8 != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = sT
	Fn782(m, b+2808, b+928)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sV
dy:
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	tX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_add(tX, float64(-1))
	B = u
	S = t
	a4 = ho
	goto bY
c5:
	ee = base.I32_wrap_i64(fP)
	ef = base.I32_wrap_i64(fQ)
	if ef&-129 != 67 {
		goto dz
	}
	if ee&-129 == 67 {
		goto dA
	}
dz:
	if ef != ee {
		goto l
	}
	if base.I32_trunc_sat_f64_u(hc) != base.I32_trunc_sat_f64_u(hd) {
		goto l
	}
	goto V
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qG
	kG = Fn2093(m, b+976, b+960)
	a = m.M
	if kG != 0 {
		goto V
	}
	goto l
c6:
	eg = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	eh = base.I32_wrap_i64(fT)
	if eh&-129 != 67 {
		goto dB
	}
	if eg&-129 == 67 {
		qK = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = qK
		qL = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = qL
		qM = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(at))) = qM
		qN = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = qN
		kI = Fn2093(m, at+16, at)
		a = m.M
		by = kI
		goto W
	}
dB:
	if eh != eg {
		by = 0
		goto W
	}
	tM = *(*float64)(unsafe.Add(a, uint32(a9)))
	tN = *(*float64)(unsafe.Add(a, uint32(a0)))
	by = base.B2i32(base.I32_trunc_sat_f64_u(tM) == base.I32_trunc_sat_f64_u(tN))
	goto W
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 4607182418800017408
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = gk
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if sC != gk {
		goto dC
	}
	tU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ge(tU, float64(1)) != 0 {
		goto aZ
	}
	G = D
	H = y
	I = u
	J = t
	K = q
	L = r
	N = n
	O = j
	goto b
c9:
	if ei&-129 != 67 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ra
	Fn697(m, b+3208, b+816, b+800)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rc
	y = aa
	goto X
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto dE
	}
	ck = 0
dF:
	a1 = ck
	aH = ck
	goto da
dE:
	ck = -1
	goto dF
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q6
	Fn1301(m, b+4472, b+784, b+768)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	y = a1
	goto X
dc:
	kN = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(ek+kN+aH<<3)))
	if aQ == 0 {
		fV = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fV
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fV
		goto m
	}
	if !(18444492273895866367 < uint64(aQ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aQ
		goto m
	}
	if aQ&4398046511104 != 0 {
		Fn1982(m, b+4456, aQ)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto m
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = rg
	Fn1301(m, b+3192, b+848, b+832)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ri
	y = aa
	goto X
de:
	if el&-129 != 67 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rx
	Fn697(m, b+3144, b+704, b+688)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rz
	D = C
	goto Y
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(aU, float64(0)) != 0 {
		goto dH
	}
	cm = 0
dI:
	a2 = cm
	aI = cm
	goto df
dH:
	cm = -1
	goto dI
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rt
	Fn1301(m, b+4440, b+672, b+656)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	D = a2
	goto Y
dh:
	kV = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(en+kV+aI<<3)))
	if aR == 0 {
		fY = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fY
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fY
		goto n
	}
	if !(18444492273895866367 < uint64(aR)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aR
		goto n
	}
	if aR&4398046511104 != 0 {
		Fn1982(m, b+4424, aR)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto n
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rD
	Fn1301(m, b+3128, b+736, b+720)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rF
	D = C
	goto Y
dj:
	eo = base.I32_wrap_i64(f0)
	ep = base.I32_wrap_i64(f1)
	if ep&-129 != 67 {
		goto dJ
	}
	if eo&-129 == 67 {
		goto dK
	}
dJ:
	if ep != eo {
		z = D
		A = y
		goto h
	}
	if base.I32_trunc_sat_f64_u(he) != base.I32_trunc_sat_f64_u(hf) {
		z = D
		A = y
		goto h
	}
	goto Z
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rJ
	k1 = Fn2093(m, b+624, b+608)
	a = m.M
	if k1 != 0 {
		goto Z
	}
	z = D
	A = y
	goto h
dk:
	if eq&-129 != 67 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rZ
	Fn697(m, b+3048, b+496, b+480)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r1
	T = g
	goto aa
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto dM
	}
	co = 0
dN:
	a3 = co
	aJ = co
	goto dl
dM:
	co = -1
	goto dN
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rT
	Fn1301(m, b+3064, b+464, b+448)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rV
	T = a3
	goto aa
dn:
	k4 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(es+k4+aJ<<3)))
	if aS == 0 {
		f3 = 0
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = f3
		*(*int64)(unsafe.Add(a, uint32(ao))) = f3
		goto o
	}
	if !(18444492273895866367 < uint64(aS)) {
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(ao))) = aS
		goto o
	}
	if aS&4398046511104 != 0 {
		Fn1982(m, ao, aS)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto o
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r5
	Fn1301(m, b+3032, b+528, b+512)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r7
	T = g
	goto aa
ab:
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = sg
	goto dp
aX:
	ge = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ge
	gf = 4681914025116696576
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = so
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ge
	Fn1328(m, b+2904, b+272, b+256)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = sq
	goto ac
dq:
	if bH == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sm
	cr = b + 288
	cO = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	if cO != 1 {
		goto dO
	}
	hi = *(*float64)(unsafe.Add(a, uint32(cr)))
	hj = float64(0)
	bz = base.F64_gt(hi, hj) | base.F64_lt(hi, hj)
ae:
	if bz == 0 {
		goto ac
	}
	goto aX
dO:
	c7 = *(*float64)(unsafe.Add(a, uint32(cr)))
	if cO&-129 == 67 {
		ld = 0
		le = *(*int32)(unsafe.Add(a, _consts[56]))
		lf = *(*int32)(unsafe.Add(a, uint32(le+base.I32_trunc_sat_f64_u(c7))))
		bz = base.B2i32(lf != ld)
		goto ae
	}
	if cO == 4 {
		bz = base.F64_ne(c7, float64(0))
		goto ae
	}
	bz = base.B2i32(base.I32_trunc_sat_f64_u(c7) != 0)
	goto ae
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	su = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sv
	Fn2110(m, b+2872, b+224, 101384, 1193688)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gh
	gi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gi
	gj = 4681914025116696576
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	Fn1312(m, b+2856, b+208, b+192, b+176)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = sz
	goto ad
dr:
	if cP == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = st
	cs = b + 240
	cQ = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	if cQ != 1 {
		goto dP
	}
	hm = *(*float64)(unsafe.Add(a, uint32(cs)))
	hn = float64(0)
	bA = base.F64_gt(hm, hn) | base.F64_lt(hm, hn)
af:
	if bA == 0 {
		goto ad
	}
	goto aY
dP:
	c8 = *(*float64)(unsafe.Add(a, uint32(cs)))
	if cQ&-129 == 67 {
		lh = 0
		li = *(*int32)(unsafe.Add(a, _consts[56]))
		lj = *(*int32)(unsafe.Add(a, uint32(li+base.I32_trunc_sat_f64_u(c8))))
		bA = base.B2i32(lj != lh)
		goto af
	}
	if cQ == 4 {
		bA = base.F64_ne(c8, float64(0))
		goto af
	}
	bA = base.B2i32(base.I32_trunc_sat_f64_u(c8) != 0)
	goto af
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 0
	gl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = gl
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if sH != gl {
		goto dQ
	}
	et = 1
	tV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_ge(tV, float64(0)) != 0 {
		ci = et
		C = D
		aa = y
		cj = et
		goto aQ
	}
	G = D
	H = y
	I = u
	J = t
	K = q
	L = r
	N = n
	O = j
	goto b
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sG
	lo = Fn2105(m, b+592, b+576)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if 0 < lo {
		G = D
		H = y
		I = u
		J = t
		K = q
		L = r
		N = n
		O = j
		goto b
	}
	goto aZ
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sL
	lq = Fn2105(m, b+560, b+544)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	ct = 1
	if lq < ct {
		ci = ct
		C = D
		aa = y
		cj = ct
		goto aQ
	}
	G = D
	H = y
	I = u
	J = t
	K = q
	L = r
	N = n
	O = j
	goto b
bF:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if lE == 2 {
		s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s3
		s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = s4
		goto an
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(gq+-1) {
		goto dR
	}
	hq = *(*float64)(unsafe.Add(a, uint32(l2)))
	hr = float64(0)
	if base.F64_gt(hq, hr)|base.F64_lt(hq, hr) == 1 {
		goto a0
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(d))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 0
dS:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cT
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tf
	if 1 < uint64(cT+-1) {
		goto dT
	}
	hy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	hz = float64(0)
	if base.F64_gt(hy, hz)|base.F64_lt(hy, hz) == 1 {
		goto a2
	}
	goto r
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s8
	Fn2110(m, b+2744, b+80, 101384, 1193760)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bI
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bI
	if 1 < uint64(bI+-1) {
		goto dU
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	hv = float64(0)
	if base.F64_gt(hu, hv)|base.F64_lt(hu, hv) != 1 {
		goto ag
	}
a3:
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = te
	goto dS
dR:
	if gq == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	s5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s6
	cu = b + 96
	cR = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	if cR != 1 {
		goto dV
	}
	hs = *(*float64)(unsafe.Add(a, uint32(cu)))
	ht = float64(0)
	bB = base.F64_gt(hs, ht) | base.F64_lt(hs, ht)
ah:
	if bB == 0 {
		goto a1
	}
	goto a0
dV:
	c9 = *(*float64)(unsafe.Add(a, uint32(cu)))
	if cR&-129 == 67 {
		lF = 0
		lG = *(*int32)(unsafe.Add(a, _consts[56]))
		lH = *(*int32)(unsafe.Add(a, uint32(lG+base.I32_trunc_sat_f64_u(c9))))
		bB = base.B2i32(lH != lF)
		goto ah
	}
	if cR == 4 {
		bB = base.F64_ne(c9, float64(0))
		goto ah
	}
	bB = base.B2i32(base.I32_trunc_sat_f64_u(c9) != 0)
	goto ah
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tc
	Fn2110(m, b+2728, b+48, 320, 1193832)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gs
	goto a3
dU:
	if bI == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ta
	cv = b + 64
	cS = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	if cS != 1 {
		goto dW
	}
	hw = *(*float64)(unsafe.Add(a, uint32(cv)))
	hx = float64(0)
	bC = base.F64_gt(hw, hx) | base.F64_lt(hw, hx)
ai:
	if bC != 0 {
		goto a3
	}
	goto ag
dW:
	da = *(*float64)(unsafe.Add(a, uint32(cv)))
	if cS&-129 == 67 {
		lJ = 0
		lK = *(*int32)(unsafe.Add(a, _consts[56]))
		lL = *(*int32)(unsafe.Add(a, uint32(lK+base.I32_trunc_sat_f64_u(da))))
		bC = base.B2i32(lL != lJ)
		goto ai
	}
	if cS == 4 {
		bC = base.F64_ne(da, float64(0))
		goto ai
	}
	bC = base.B2i32(base.I32_trunc_sat_f64_u(da) != 0)
	goto ai
a2:
	lQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tj
	Fn203(m, b+2712, lQ, b+16)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto bc
dT:
	if cT == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = th
	cw = b + 32
	cU = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	if cU != 1 {
		goto dX
	}
	hA = *(*float64)(unsafe.Add(a, uint32(cw)))
	hB = float64(0)
	bD = base.F64_gt(hA, hB) | base.F64_lt(hA, hB)
aj:
	if bD == 0 {
		goto r
	}
	goto a2
dX:
	db = *(*float64)(unsafe.Add(a, uint32(cw)))
	if cU&-129 == 67 {
		lN = 0
		lO = *(*int32)(unsafe.Add(a, _consts[56]))
		lP = *(*int32)(unsafe.Add(a, uint32(lO+base.I32_trunc_sat_f64_u(db))))
		bD = base.B2i32(lP != lN)
		goto aj
	}
	if cU == 4 {
		bD = base.F64_ne(db, float64(0))
		goto aj
	}
	bD = base.B2i32(base.I32_trunc_sat_f64_u(db) != 0)
	goto aj
bd:
	ew = int32(tk)
	m.G0 = b
	ex = *(*int32)(unsafe.Add(a, uint32(ew+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = b + 2708
	ez = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if ez == 0 {
		goto a4
	}
	if ey == 0 {
		goto a4
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if lT == ey {
		goto dY
	}
	cy = 0
dZ:
	if cy != 0 {
		lU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		lV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		lW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		lX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		lY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		lZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		l4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		l5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		l6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		l7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		l8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		l9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		ma = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		dc = cy
		h = l9
		g = ma
		i = l8
		k = l7
		l = l6
		o = l5
		p = l4
		s = lZ
		v = lY
		aw = lX
		bc = lW
		bd = lV
		be = lU
		dd = ex
		goto a5
	}
	Fn23(m, cx, ex)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	cy = ez
	goto dZ
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var wU, b, wV, wW, hn, wX, wY, wZ, bE, w0, aI, ho, hp, w1, ei, w2 int32
	var w3, ej, w4, w5, w6, w7, hq, hr, w8, w9, e, xa, xb, xc, bF, xd int32
	var hs, xe, ek, xf, xg, el, xh, xi, xj, xk, ht, xl, xm, xn, hu, hv int32
	var em, bG, xo, xp, xq, xr, a0, xs, hw, bH, hx, xt, xu, xv, hy, hz int32
	var hA, hB, en, bI, xw, xx, xy, a1, bJ, xz, hC, xA, eo, hD, hE, xB int32
	var xC, hF, xD, xE, h, ep, xF, xG, xH, xI, xJ, xK, xL, hG, hH, hI int32
	var eq, bK, xM, xN, xO, ap, bL, xP, hJ, xQ, er, hK, hL, xR, xS, hM int32
	var xT, hN, xU, es, hO, hP, xV, hQ, xW, hR, xX, et, hS, hT, xY, hU int32
	var xZ, hV, hW, eu, bM, x0, x1, x2, x3, a2, x4, hX, bN, hY, hZ, x5 int32
	var h0, x6, h1, x7, ev, x8, x9, ew, ya, yb, yc, yd, h2, ye, yf, aJ int32
	var h3, h4, ex, bO, yg, yh, yi, a3, bP, yj, h5, yk, ey, h6, h7, yl int32
	var ym, h8, yn, yo, ez, yp, yq, V, yr, ys, yt, yu, yv, h9, ia, eA int32
	var bQ, yw, yx, yy, a4, bR, yz, ib, yA, eB, ic, id, yB, yC, ie, yD int32
	var ig, ih, eC, bS, yE, yF, yG, a5, bT, yH, ii, yI, eD, ij, ik, yJ int32
	var yK, il, yL, yM, yN, yO, bU, yP, yQ, im, yR, in, io, eE, bV, yS int32
	var yT, yU, yV, bW, yW, yX, bX, ip, iq, ir, j, yY, yZ, y0, is, y1 int32
	var y2, W, y3, a6, eF, it, eG, y4, y5, y6, eH, eI, eJ, y7, y8, iu int32
	var iv, y9, k, za, zb, zc, zd, d, ze, zf, zg, zh, zi, zj, zk, zl int32
	var zm, zn, zo, zp, zq, zr, zs, iw, ix, eK, bY, zt, zu, zv, zw, bZ int32
	var zx, zy, b0, iy, iz, iA, aq, zz, zA, zB, iB, zC, zD, X, zE, a7 int32
	var eL, iC, eM, zF, zG, zH, eN, eO, eP, zI, zJ, iD, iE, zK, zL, iF int32
	var iG, eQ, b1, zM, zN, zO, zP, b2, zQ, zR, b3, iH, iI, iJ, zS, iK int32
	var iL, eR, b4, zT, zU, zV, zW, b5, zX, zY, b6, iM, iN, iO, zZ, iP int32
	var iQ, eS, b7, z0, z1, z2, z3, b8, z4, z5, b9, iR, iS, iT, z6, iU int32
	var iV, eT, ca, z7, z8, z9, Aa, cb, Ab, Ac, cc, iW, iX, iY, Ad, iZ int32
	var i0, eU, cd, Ae, Af, Ag, Ah, ce, Ai, Aj, cf, i1, i2, i3, Ak, i4 int32
	var i5, eV, cg, Al, Am, An, Ao, ch, Ap, Aq, ci, i6, i7, i8, Y, Ar int32
	var i9, As, At, Z, Au, a8, eW, ja, eX, Av, Aw, Ax, eY, eZ, e0, Ay int32
	var Az, jb, jc, AA, AB, jd, je, e1, cj, AC, AD, AE, AF, ck, AG, AH int32
	var cl, jf, jg, jh, AI, ji, jj, e2, cm, AJ, AK, AL, AM, cn, AN, AO int32
	var co, jk, jl, jm, AP, jn, jo, e3, cp, AQ, AR, AS, AT, cq, AU, AV int32
	var cr, jp, jq, jr, g, AW, js, AX, AY, aa, AZ, a9, e4, jt, e5, A0 int32
	var A1, A2, e6, e7, e8, A3, A4, ju, jv, A5, jw, jx, e9, cs, A6, A7 int32
	var A8, A9, ba, Ba, jy, ct, jz, jA, jB, jC, fa, cu, Bb, Bc, Bd, Be int32
	var bb, Bf, jD, cv, jE, jF, jG, jH, fb, cw, Bg, Bh, Bi, Bj, bc, Bk int32
	var jI, cx, jJ, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, jK int32
	var jL, fc, cy, Bx, By, Bz, BA, cz, BB, BC, cA, jM, jN, jO, i, BD int32
	var jP, BE, BF, ab, BG, bd, fd, jQ, fe, BH, BI, BJ, ff, fg, fh, BK int32
	var BL, jR, jS, BM, BN, jT, jU, fi, cB, BO, BP, BQ, BR, cC, BS, BT int32
	var cD, jV, jW, jX, aK, BU, jY, BV, BW, ac, BX, be, fj, jZ, fk, BY int32
	var BZ, B0, fl, fm, fn, B1, B2, j0, j1, B3, B4, j2, j3, fo, cE, B5 int32
	var B6, B7, B8, cF, B9, Ca, cG, j4, j5, j6, f, Cb, Cc, Cd, Ce, Cf int32
	var j7, Cg, Ch, ad, Ci, bf, fp, j8, fq, Cj, Ck, Cl, fr, fs, ft, Cm int32
	var Cn, j9, ka, Co, fu, cH, kb, ae, cI, Cp, Cq, Cr, Cs, Ct, Cu, kc int32
	var ar, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, kd, ke, fv, cJ, CD, CE, CF int32
	var CG, cK, CH, CI, cL, kf, kg, kh, l, CJ, CK, CL, ki, CM, CN, af int32
	var CO, bg, fw, kj, fx, CP, CQ, CR, fy, fz, fA, CS, CT, kk, kl, CU int32
	var CV, CW, CX, CY, CZ, C0, C1, C2, km, kn, ko, fB, C3, fC, fD, C4 int32
	var C5, bh, C6, C7, C8, kp, kq, cM, C9, Da, kr, cN, ks, kt, ku, Db int32
	var kv, cO, Dc, cP, kw, Dd, cQ, kx, bi, ky, kz, bj, fE, De, fF, fG int32
	var Df, kA, kB, kC, Dg, kD, kE, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, kF int32
	var kG, cR, Dp, Dq, kH, cS, kI, kJ, kK, Dr, kL, cT, Ds, cU, kM, Dt int32
	var cV, kN, bk, kO, kP, bl, fH, Du, fI, fJ, Dv, kQ, kR, kS, Dw, kT int32
	var kU, Dx, kV, kW, fK, cW, Dy, Dz, DA, DB, bm, DC, kX, cX, kY, DD int32
	var DE, DF, DG, DH, DI, DJ, DK, DL, kZ, k0, fL, cY, DM, DN, DO, as int32
	var cZ, k1, DP, k2, DQ, fM, k3, k4, DR, DS, k5, k6, DT, k7, DU, fN int32
	var k8, k9, DV, la, lb, DW, lc, DX, fO, ld, le, DY, lf, DZ, D0, D1 int32
	var fP, D2, D3, D4, c0, D5, D6, D7, D8, D9, lg, lh, fQ, c1, Ea, Eb int32
	var Ec, at, c2, li, Ed, lj, Ee, fR, lk, ll, Ef, Eg, lm, ln, Eh, lo int32
	var Ei, fS, lp, lq, Ej, lr, ls, Ek, lt, El, fT, lu, lv, Em, lw, En int32
	var Eo, Ep, Eq, Er, Es, Et, Eu, lx, ly, fU, c3, Ev, Ew, Ex, au, c4 int32
	var lz, Ey, lA, Ez, fV, lB, lC, EA, EB, lD, lE, EC, lF, ED, fW, lG int32
	var lH, EE, lI, lJ, EF, lK, EG, fX, lL, lM, EH, lN, EI, EJ, EK, EL int32
	var EM, EN, EO, EP, lO, lP, fY, c5, EQ, ER, ES, av, c6, lQ, ET, lR int32
	var EU, fZ, lS, lT, EV, EW, lU, lV, EX, lW, EY, f0, lX, lY, EZ, lZ int32
	var l8, E0, l9, E1, f1, ma, mb, E2, mc, E3, E4, E5, E6, md, me, f2 int32
	var c7, E7, E8, E9, bn, c8, mf, Fa, mg, Fb, f3, mh, mi, Fc, Fd, mj int32
	var Fe, Ff, Fg, Fh, Fi, f4, c9, mk, ag, da, Fj, Fk, Fl, Fm, Fn, Fo int32
	var ml, aw, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, mm, mn, f5, db, Fx, Fy int32
	var Fz, FA, dc, FB, FC, dd, mo, mp, mq, ax, FD, FE, mr, FF, FG, ah int32
	var FH, bo, f6, ms, f7, FI, FJ, FK, f8, f9, ga, FL, FM, mt, mu, FN int32
	var FO, FP, FQ, FR, FS, FT, FU, FV, mv, mw, mx, gb, FW, gc, gd, FX int32
	var FY, bp, FZ, F0, F1, my, mz, de, F2, F3, mA, df, mB, mC, mD, F4 int32
	var mE, dg, F5, dh, mF, F6, di, mG, bq, mH, mI, br, ge, F7, gf, gg int32
	var F8, mJ, mK, mL, F9, mM, mN, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, mO int32
	var mP, dj, Gi, Gj, mQ, dk, mR, mS, mT, Gk, mU, dl, Gl, dm, mV, Gm int32
	var dn, mW, bs, mX, mY, bt, gh, Gn, gi, gj, Go, mZ, m0, m1, Gp, m2 int32
	var m3, Gq, m4, m5, gk, do, Gr, Gs, Gt, Gu, bu, Gv, m6, dp, m7, Gw int32
	var Gx, Gy, Gz, GA, GB, GC, GD, GE, m8, m9, gl, dq, GF, GG, GH, ay int32
	var dr, na, GI, nb, GJ, gm, nc, nd, GK, GL, ne, nf, GM, ng, GN, gn int32
	var nh, ni, GO, nj, nk, GP, nl, GQ, gp, nm, nn, GR, no, GS, GT, GU int32
	var gq, GV, GW, GX, ds, GY, GZ, G1, G2, G3, np, nq, gr, dt, G4, G5 int32
	var G6, az, du, nr, G7, ns, G8, gs, nt, nu, G9, Ha, nv, nw, Hb, nx int32
	var Hc, gt, ny, nz, Hd, nA, nB, He, nC, Hf, gu, nD, nE, Hg, nF, Hh int32
	var Hi, Hj, Hk, Hl, Hm, Hn, Ho, nG, nH, gv, dv, Hp, Hq, Hr, aA, dw int32
	var nI, Hs, nJ, Ht, gw, nK, nL, Hu, Hv, nM, nN, Hw, nO, Hx, gx, nP int32
	var nQ, Hy, nR, nS, Hz, nT, HA, gy, nU, nV, HB, nW, HC, HD, HE, HF int32
	var HG, HH, HI, HJ, nX, nY, gz, dx, HK, HL, HM, aB, dy, nZ, HN, n0 int32
	var HO, gA, n1, n2, HP, HQ, n3, n4, HR, n5, HS, gB, n6, n7, HT, n8 int32
	var n9, HU, oa, HV, gC, ob, oc, HW, od, HX, HY, HZ, H0, oe, of, gD int32
	var dz, H1, H2, H3, bv, dA, og, H4, oh, H5, gE, oi, oj, H6, H7, ok int32
	var H8, H9, Ia, Ib, Ic int32
	var c, Id, ol, gF, Ie, If, Ig, gG, Ih, Ii, Ij, Ik, om, gH, Il, Im int64
	var In, on, oo, Io, Ip, Iq, Ir, Is, It, op, oq, Iu, Iv, or, Iw, Ix int64
	var os, Iy, Iz, ot, IA, IB, ou, ov, IC, ID, IE, IF, IG, IH, II, IJ int64
	var IK, ow, gI, IL, IM, IN, gJ, IO, IP, ox, oy, IQ, IR, oz, IS, IT int64
	var IU, IV, oA, IW, oB, oC, IX, IY, IZ, I0, I1, I2, oD, oE, I3, I4 int64
	var oF, I5, oG, oH, I6, I7, I8, I9, Ja, Jb, oI, oJ, Jc, Jd, Je, Jf int64
	var oK, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js, oL, oM int64
	var Jt, Ju, oN, oO, Jv, Jw, oP, oQ, Jx, Jy, oR, oS, oT, Jz, JA, oU int64
	var oV, oW, oX, oY, dB, oZ, o0, JB, JC, JD, JE, JF, JG, JH, JI, o1 int64
	var o2, JJ, JK, JL, JM, JN, JO, o3, o4, JP, JQ, o5, o6, o7, o8, JR int64
	var JS, JT, o9, JU, JV, JW, JX, JY, JZ, J0, J1, pa, J2, J3, pb, pc int64
	var pd, pe, pf, dC, pg, J4, J5, ph, pi, pj, pk, pl, dD, pm, J6, J7 int64
	var pn, po, pp, pq, pr, dE, ps, pt, J8, J9, Ka, Kb, Kc, Kd, pu, Ke int64
	var pv, pw, Kf, Kg, Kh, Ki, Kj, Kk, px, py, Kl, Km, pz, Kn, pA, pB int64
	var Ko, Kp, Kq, Kr, Ks, Kt, pC, Ku, Kv, pD, pE, Kw, Kx, Ky, Kz, KA int64
	var KB, KC, KD, KE, KF, KG, pF, pG, pH, pI, pJ, dF, pK, pL, KH, KI int64
	var KJ, ai, KK, KL, pM, KM, pN, pO, KN, KO, KP, KQ, KR, KS, pP, pQ int64
	var KT, KU, pR, pS, pT, pU, KV, KW, KX, pV, KY, KZ, K0, K1, K2, K3 int64
	var K4, K5, K6, K7, K8, pW, pX, pY, pZ, p0, dG, p1, p2, K9, La, Lb int64
	var Lc, Ld, Le, p3, p4, p5, p6, p7, dH, p8, p9, Lf, Lg, Lh, qa, Li int64
	var Lj, gK, qb, Lk, qc, qd, Ll, Lm, qe, Ln, Lo, Lp, gL, qf, qg, Lq int64
	var qh, Lr, Ls, Lt, Lu, Lv, Lw, Lx, qi, qj, Ly, Lz, LA, LB, LC, LD int64
	var qk, ql, LE, LF, LG, LH, qm, LI, LJ, LK, LL, LM, LN, LO, LP, LQ int64
	var qn, qo, LR, LS, LT, LU, LV, LW, qp, qq, LX, LY, LZ, L0, qr, L2 int64
	var L3, L5, L7, Ma, Mb, Mc, Md, Me, qs, qt, Mf, Mg, Mh, Mi, Mj, Mk int64
	var qu, qv, Ml, Mm, Mn, qw, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx int64
	var gM, qx, qy, My, qz, Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ int64
	var MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, qA, qB, MW, qC int64
	var MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, qD, qE, M7, qF, M8, M9 int64
	var Na, Nb, qG, aL, qH, qI, qJ, qK, aM, qL, Nc, qM, qN, aN, qO, Nd int64
	var qP, qQ, aO, qR, Ne, qS, qT, aP, qU, Nf, qV, qW, aQ, qX, Ng, qY int64
	var qZ, aR, q0, Nh, q1, q2, aS, q3, Ni, q4, q5, aT, q6, Nj, q7, q8 int64
	var aU, q9, Nk, ra, rb, aV, rc, Nl, Nm, rd, re, Nn, rf, No, Np, Nq int64
	var Nr, Ns, Nt, rg, rh, Nu, ri, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND int64
	var gN, NE, NF, NG, rj, rk, NH, rl, NI, NJ, NK, NL, NM, rm, rn, NN int64
	var NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, aC, NY, NZ, N0, N1, N2 int64
	var N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of, ro, rp, Og int64
	var rq, Oh, Oi, Oj, Ok, Ol, Om, On, dI, Oo, Op, Oq, Or, Os, rr, rs int64
	var Ot, rt, Ou, Ov, Ow, ru, rv, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF int64
	var OG, OH, OI, OJ, OK, OL, OM, ON, OO, OP, OQ, OR, OS, OT, OU, OV int64
	var rw, rx, ry, OW, OX, OY, OZ, O0, O1, rz, rA, O2, O3, O4, O5, rB int64
	var O6, O7, O8, O9, rC, Pa, rD, rE, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi int64
	var Pj, Pk, rF, Pl, rG, gO, rH, rI, rJ, Pm, Pn, Po, Pp, Pq, rK, rL int64
	var rM, Pr, Ps, Pt, rN, rO, Pu, Pv, Pw, Px, Py, Pz, rP, rQ, PA, PB int64
	var PC, PD, PE, PF, rR, PG, rS, rT, PH, PI, PJ, PK, PL, PM, PN, PO int64
	var rU, PP, gP, gQ, rV, rW, PQ, PR, PS, PT, PU, PV, PW, PX, rX, rY int64
	var PY, PZ, P0, rZ, r0, P1, P2, P3, P4, P5, P6, r1, P7, P8, P9, Qa int64
	var Qb, r2, r3, Qc, Qd, aj, Qe, Qf, Qg, Qh, Qi, r4, Qj, Qk, Ql, Qm int64
	var Qn, Qo, Qp, Qq, Qr, Qs, r5, Qt, Qu, r6, r7, r8, r9, sa, dJ, sb int64
	var Qv, Qw, sc, sd, se, sf, sg, dK, sh, Qx, Qy, si, sj, sk, sl, sm int64
	var dL, sn, so, Qz, QA, QB, sp, sq, sr, QC, QD, QE, QF, QG, QH, QI int64
	var QJ, QK, gR, QL, QM, QN, gS, QO, QP, QQ, ss, QR, QS, QT, QU, QV int64
	var QW, QX, QY, QZ, Q0, st, Q1, Q2, su, sv, sw, sx, sy, dM, sz, Q3 int64
	var Q4, sA, sB, sC, sD, sE, dN, sF, Q5, Q6, sG, sH, sI, sJ, sK, dO int64
	var sL, sM, Q7, Q8, Q9, sN, sO, sP, sQ, Ra, Rb, Rc, Rd, Re, Rf, Rg int64
	var Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro, Rp, Rq, Rr, sR, Rs, Rt, Ru, Rv int64
	var Rw, Rx, Ry, Rz, sS, RA, RB, sT, sU, sV, sW, sX, dP, sY, RC, RD int64
	var sZ, s0, s1, s2, s3, dQ, s4, RE, RF, s5, s6, s7, s8, s9, dR, ta int64
	var tb, RG, RH, RI, RJ, RK, tc, td, gT, gU, RL, RM, RN, RO, RP, RQ int64
	var RR, RS, RT, RU, RV, te, RW, RX, RY, RZ, R0, tf, R1, R2, R3, R4 int64
	var R5, R6, R7, R8, R9, Sa, tg, Sb, Sc, th, ti, tj, tk, tl, dS, tm int64
	var Sd, Se, tn, to, tp, tq, tr, dT, ts, Sf, Sg, tt, tu, tv, tw, tx int64
	var dU, ty, tz, Sh, Si, Sj, Sk, Sl, tA, tB, tC, tD, Sm, Sn, So, Sp int64
	var Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, SE, tE int64
	var tF, tG, tH, tI, dV, tJ, tK, SF, SG, SH, SI, SJ, tL, tM, gV, gW int64
	var tN, SK, SL, SM, SN, SO, SP, SQ, tO, tP, SR, SS, ST, SU, SV, SW int64
	var SX, SY, SZ, S0, S1, aD, S2, S3, S4, S5, S6, S7, S8, S9, Ta, Tb int64
	var Tc, Td, Te, Tf, Tg, Th, Ti, Tj, tQ, tR, Tk, tS, Tl, Tm, Tn, To int64
	var Tp, dW, Tq, Tr, Ts, Tt, Tu, Tv, Tw, tT, tU, Tx, tV, Ty, Tz, TA int64
	var tW, tX, TB, tY, tZ, TC, TD, TE, TF, TG, TH, t0, TI, TJ, TK, TL int64
	var TM, TN, TO, TP, TQ, TR, t1, t2, t3, TS, TT, TU, TV, TW, TX, TY int64
	var TZ, T0, T1, gX, T2, t4, T3, T4, t5, t6, t7, T5, T6, T7, T8, t8 int64
	var T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um, Un, t9 int64
	var Uo, ua, gY, ub, uc, ud, Up, Uq, Ur, Us, Ut, ue, uf, ug, Uu, Uv int64
	var Uw, uh, ui, Ux, Uy, Uz, UA, UB, UC, uj, uk, UD, UE, UF, UG, UH int64
	var UI, UJ, UK, ul, UL, um, un, UM, UN, UO, UP, UQ, UR, US, UT, uo int64
	var UU, gZ, g0, up, uq, UV, UW, UX, UY, UZ, U0, U1, U2, ur, us, U3 int64
	var U4, U5, ut, uu, U6, U7, U8, U9, Va, Vb, uv, Vc, Vd, Ve, Vf, Vg int64
	var uw, ux, Vh, Vi, ak, Vj, Vk, Vl, Vm, Vn, uy, Vo, Vp, Vq, Vr, Vs int64
	var Vt, Vu, Vv, Vw, Vx, uz, Vy, Vz, uA, uB, uC, uD, uE, dX, uF, VA int64
	var VB, uG, uH, uI, uJ, uK, dY, uL, VC, VD, uM, uN, uO, uP, uQ, dZ int64
	var uR, uS, VE, VF, VG, uT, uU, g1, g2, VH, VI, VJ, VK, VL, VM, VN int64
	var VO, g3, VP, VQ, VR, g4, VS, VT, VU, VV, VW, uV, VX, VY, VZ, V0 int64
	var V1, V2, V3, V4, V5, V6, uW, V7, V8, uX, uY, uZ, u0, u1, d0, u2 int64
	var V9, Wa, u3, u4, u5, u6, u7, d1, u8, Wb, Wc, u9, va, vb, vc, vd int64
	var d2, ve, vf, Wd, We, Wf, Wg, Wh, vg, vh, g5, g6, Wi, Wj, Wk, Wl int64
	var Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, vi, WA int64
	var WB, WC, WD, WE, WF, WG, WH, WI, WJ, vj, WK, WL, vk, vl, vm, vn int64
	var vo, d3, vp, WM, WN, vq, vr, vs, vt, vu, d4, vv, WO, WP, vw, vx int64
	var vy, vz, vA, d5, vB, vC, WQ, WR, WS, WT, WU, vD, vE, g7, g8, WV int64
	var WW, WX, WY, WZ, W0, W1, W2, W3, W4, W5, vF, W6, W7, W8, W9, Xa int64
	var vG, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk, vH, Xl, Xm, vI, vJ int64
	var vK, vL, vM, d6, vN, Xn, Xo, vO, vP, vQ, vR, vS, d7, vT, Xp, Xq int64
	var vU, vV, vW, vX, vY, d8, vZ, v0, Xr, Xs, Xt, Xu, Xv, v1, v2, g9 int64
	var ha, Xw, Xx, Xy, Xz, XA, XB, XC, XD, XE, XF, XG, XH, XI, XJ, XK int64
	var XL, XM, XN, XO, v3, v4, v5, v6, v7, d9, v8, v9, XP, XQ, XR, XS int64
	var XT, wa, wb, hb, hc, wc, XU, XV, XW, XX, XY, XZ, X0, X1, X2 int64
	var wd, we, wf, wg, hd, X3, X4, X5, X6, X7, wh, wi, wj, wk, he, X8 float64
	var X9, Ya, Yb, Yc, wl, wm, n, hf, Yd, Ye, Yf, Yg, Yh, Yi, o, p float64
	var q, Yj, wn, Yk, Yl, Ym, Yn, Yo, r, Yp, wo, Yq, Yr, Ys, Yt, s float64
	var Yu, t, wp, wq, wr, ws, hg, Yv, wt, Yw, wu, Yx, Yy, Yz, YA, YB float64
	var YC, YD, YE, YF, YG, YH, YI, YJ, YK, YL, YM, YN, YO, wv, YP, YQ float64
	var YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, ww, Y2, Y3, wx, Y4 float64
	var Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, aE, aF, Ze, Zf, Zg, Zh, Zi float64
	var Zj, Zk, wy, Zl, bw, Zm, wz, aW, bx, Zn, Zo, ea, eb, al, wA, hh float64
	var wB, Zp, by, aX, bz, Zq, Zr, ec, ed, am, wC, hi, wD, Zs, Zt, Zu float64
	var Zv, u, v, w, Zw, wE, wF, wG, wH, hj, Zx, Zy, Zz, x, y, z float64
	var ZA, ZB, ZC, A, B, C, wI, ZD, ZE, ZF, D, E, F, ZG, G, ZH float64
	var ZI, ZJ, aG, aH, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, wJ, ZR, bA, ZS, wK float64
	var aY, bB, ZT, ZU, ee, ef, an, wL, hk, wM, ZV, bC, aZ, bD, ZW, ZX float64
	var eg, eh, ao, wN, hl, wO, ZY, ZZ, Z0, Z1, H, I, J, wP, wQ, wR float64
	var wS, hm, Z2, Z3, Z4, K, L, N, Z5, Z6, Z7, O, P, Q, wT, Z8 float64
	var Z9, aaa, R, S, T, aab, U, aac, aad float64
	_, _, _, _, _, _ = Cp, Cq, DL, Fj, Fk, GE
	wU = m.G0
	b = wU - 13216
	m.G0 = b
	if 33030144 <= uint32(b+9072) {
		goto au
	}
	wV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(wV-(b+9072)) < 131073 {
		goto au
	}
	Fn474(m, b+9072)
	a = m.M
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
au:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = c
	Id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ol = Id & 4294967167
	if ol == 67 {
		aI = l3
		goto b
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = gF
	Ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Ie
	if 1 < uint64(gF+-1) {
		goto cM
	}
	wd = *(*float64)(unsafe.Add(a, uint32(l3)))
	we = float64(0)
	if base.F64_gt(wd, we)|base.F64_lt(wd, we) == 1 {
		goto av
	}
	aI = b + 9040
b:
	om = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = om
	gH = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = om
	if base.I32_wrap_i64(gH) != 0 {
		goto aw
	}
	X3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(X3) != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(l1)
	ho = *(*int32)(unsafe.Add(a, _consts[56]))
	hp = ho + l1
	Il = int64(*(*uint8)(unsafe.Add(a, uint32(hp)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Il
	X4 = *(*float64)(unsafe.Add(a, uint32(hp)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = X4
	e = ho
cN:
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = IK
	if ol != 67 {
		goto cO
	}
	ow = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = ow
cP:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = oz
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = IS
	if base.I32_wrap_i64(oz) != 0 {
		goto ax
	}
	X8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if base.I32_trunc_sat_f64_u(X8) != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(l1)
	hs = e + l1
	IT = int64(*(*uint8)(unsafe.Add(a, uint32(hs)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = IT
	X9 = *(*float64)(unsafe.Add(a, uint32(hs)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = X9
cQ:
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Jp
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = Jr
	Js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Js
	Fn2110(m, b+11168, b+6368, 89896, 1231992)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = oL
	hu = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu<<1)+uint32(_consts[52]))))
	em = hu * 12
	bG = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[53])))
	xo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[54])))
	if uint32(xo) <= uint32(bG) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[53]))) = bG + hv
	xp = *(*int32)(unsafe.Add(a, _consts[55]))
	xq = 72
	*(*uint8)(unsafe.Add(a, uint32(xp+int32(uint32(bG)>>4)))) = uint8(xq)
	a0 = bG
cS:
	xs = 0
	hw = *(*int32)(unsafe.Add(a, _consts[56]))
	bH = hw + a0
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = xs
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = 4
	hx = a0 + 16
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	base.MemoryFill(m, hw+hx, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+a0))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(a0)
	Jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = Jt
	Ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = Ju
	Fn2110(m, b+11168, b+6352, 100472, 1232064)
	a = m.M
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = oN
	Jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = Jw
	Fn2110(m, b+11168, b+6336, 88432, 1232136)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = oP
	Jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = Jy
	Fn2110(m, b+11168, b+6320, 100504, 1232208)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = oR
	wl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	oT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))))
	if oT == 0 {
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 4607182418800017408
cU:
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	hA = 72
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(hz<<1)+uint32(_consts[52]))))
	en = hz * 12
	bI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[53])))
	xw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[54])))
	if uint32(xw) <= uint32(bI) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[53]))) = bI + hB
	xx = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(xx+int32(uint32(bI)>>4)))) = uint8(hA)
	a1 = bI
cW:
	bJ = e + a1
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = a1 + 16
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = Jz
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = JA
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	oV = oU + -1
	if 3 < uint64(oV) {
		goto i
	}
	switch base.I32_wrap_i64(oV) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto cX
	}
	oW = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(oW) {
		goto cY
	}
	oX = oW
cZ:
	dB = oX
ay:
	xB = 0
	xC = *(*int32)(unsafe.Add(a, _consts[56]))
	hF = xC + a1
	*(*int32)(unsafe.Add(a, uint32(hF))) = 1
	if dB == 0 {
		goto c0
	}
	oZ = dB
c1:
	*(*int64)(unsafe.Add(a, uint32(hF+xB)+16)) = oZ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = base.F64_convert_i32_u(a1)
	o0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o0
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = JD
	Fn669(m, b+11168, b+6288, b+6272)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = JH
	Fn226(m, b+11168, l1, b+6256, b+6240)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	hf = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = hf
	h = e + l1
	JI = int64(*(*uint8)(unsafe.Add(a, uint32(h)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = JI
	Yd = *(*float64)(unsafe.Add(a, uint32(h)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Yd
	ep = base.I32_wrap_i64(oT)
	if ep < 6 {
		goto j
	}
	if base.B2i32(ep == 7)&base.B2i32(base.I32_trunc_sat_f64_u(wl) == 0) != 0 {
		goto j
	}
	if ep|128 == 195 {
		goto j
	}
	o1 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = o1
	o2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = o2
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = JK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = o2
	Fn660(m, b+11168, b+6224, b+6208)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = JM
c2:
	o3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = o3
	o4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = o4
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = JQ
	Fn897(m, b+11168, b+6192, b+6176)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = hf
	o7 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = o7
	Ye = *(*float64)(unsafe.Add(a, uint32(h)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Ye
	o8 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+336)))
	Yf = *(*float64)(unsafe.Add(a, uint32(h)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Yf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = o5
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = JR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = o8
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = JS
	Fn1312(m, b+11168, b+6160, b+6144, b+6128)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	Yg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = JT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = Yg
	if 33030144 <= uint32(b+11168) {
		goto az
	}
	xI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(xI-(b+11168)) < 131073 {
		goto az
	}
	Fn474(m, b+11168)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
az:
	Yh = *(*float64)(unsafe.Add(a, uint32(h)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Yh
	o9 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = o9
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = JU
	Fn2110(m, b+11136, b+6112, 86240, 1089864)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = JV
	JW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = JX
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = JZ
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = J0
	Fn1300(m, b+8800, b+6096, b+6080, b+6064)
	a = m.M
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hf
	J1 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = J1
	Yi = *(*float64)(unsafe.Add(a, uint32(h)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Yi
	hG = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	hH = 72
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(hG<<1)+uint32(_consts[52]))))
	eq = hG * 12
	bK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[53])))
	xM = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[54])))
	if uint32(xM) <= uint32(bK) {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[53]))) = bK + hI
	xN = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(xN+int32(uint32(bK)>>4)))) = uint8(hH)
	ap = bK
c4:
	bL = e + ap
	pa = 3
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = pa
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ap + 16
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = J3
	o = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	pc = pb + -1
	if uint64(pa) < uint64(pc) {
		goto k
	}
	switch base.I32_wrap_i64(pc) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto c5
	}
	pd = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(pd) {
		goto c6
	}
	pe = pd
c7:
	dC = pe
aA:
	xR = 0
	xS = *(*int32)(unsafe.Add(a, _consts[56]))
	hM = xS + ap
	*(*int32)(unsafe.Add(a, uint32(hM))) = 1
	if dC == 0 {
		goto c8
	}
	pg = dC
c9:
	*(*int64)(unsafe.Add(a, uint32(hM+xR)+16)) = pg
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = J5
	p = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	pi = ph + -1
	if 3 < uint64(pi) {
		goto l
	}
	switch base.I32_wrap_i64(pi) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto da
	}
	pj = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(pj) {
		goto db
	}
	pk = pj
dc:
	dD = pk
aB:
	xV = *(*int32)(unsafe.Add(a, _consts[56]))
	hQ = xV + ap
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 2
	if dD == 0 {
		goto dd
	}
	pm = dD
de:
	*(*int64)(unsafe.Add(a, uint32(hQ+8)+16)) = pm
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = J7
	q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	po = pn + -1
	if 3 < uint64(po) {
		goto m
	}
	switch base.I32_wrap_i64(po) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto df
	}
	pp = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(pp) {
		goto dg
	}
	pq = pp
dh:
	dE = pq
aC:
	xY = *(*int32)(unsafe.Add(a, _consts[56]))
	hU = xY + ap
	*(*int32)(unsafe.Add(a, uint32(hU))) = 3
	if dE == 0 {
		goto di
	}
	ps = dE
dj:
	*(*int64)(unsafe.Add(a, uint32(hU+16)+16)) = ps
	*(*int32)(unsafe.Add(a, uint32(bL))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = base.F64_convert_i32_u(ap)
	pt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = pt
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = Ka
	Fn669(m, b+11168, b+6000, b+5984)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
dk:
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(hV<<1)+uint32(_consts[52]))))
	eu = hV * 12
	bM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[53])))
	x0 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
	if uint32(x0) <= uint32(bM) {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[53]))) = bM + hW
	x1 = *(*int32)(unsafe.Add(a, _consts[55]))
	x2 = 72
	*(*uint8)(unsafe.Add(a, uint32(x1+int32(uint32(bM)>>4)))) = uint8(x2)
	a2 = bM
dm:
	x4 = 0
	hX = *(*int32)(unsafe.Add(a, _consts[56]))
	bN = hX + a2
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = x4
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = 4
	hY = a2 + 16
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	base.MemoryFill(m, hX+hY, int32(0), int32(32))
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(e+a2))) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(a2)
	x5 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if x5 == hZ {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 4607182418800017408
do:
	x6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if x6 != 0 {
		goto aD
	}
	Yk = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(Yk) != 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(l1)
	h1 = e + l1
	Kb = int64(*(*uint8)(unsafe.Add(a, uint32(h1)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Kb
	Yl = *(*float64)(unsafe.Add(a, uint32(h1)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Yl
dp:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	h3 = 72
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[52]))))
	ex = aJ * 12
	bO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[53])))
	yg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[54])))
	if uint32(yg) <= uint32(bO) {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[53]))) = bO + h4
	yh = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(yh+int32(uint32(bO)>>4)))) = uint8(h3)
	a3 = bO
dr:
	bP = e + a3
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = a3 + 16
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	KF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = KG
	r = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	pG = pF + -1
	if 3 < uint64(pG) {
		goto n
	}
	switch base.I32_wrap_i64(pG) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ds
	}
	pH = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(pH) {
		goto dt
	}
	pI = pH
du:
	dF = pI
aE:
	yl = 0
	ym = *(*int32)(unsafe.Add(a, _consts[56]))
	h8 = ym + a3
	*(*int32)(unsafe.Add(a, uint32(h8))) = 1
	if dF == 0 {
		goto dv
	}
	pK = dF
dw:
	*(*int64)(unsafe.Add(a, uint32(h8+yl)+16)) = pK
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(a3)
	pL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = pL
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = KJ
	Fn669(m, b+11168, b+5744, b+5728)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ai
	KK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = KL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = ai
	Fn846(m, b+11168, b+5712, b+5696, b+5680)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = pM
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = KM
	ez = base.I32_wrap_i64(pM)
	if ez < 6 {
		goto o
	}
	Yp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.B2i32(ez == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Yp) == 0) != 0 {
		goto o
	}
	if ez|128 == 195 {
		goto o
	}
	pN = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = pN
	pO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = pO
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = KN
	KO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = KO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = pO
	Fn660(m, b+11168, b+5664, b+5648)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	KP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = KP
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = KQ
dx:
	pP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = pP
	pQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = pQ
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = KU
	Fn897(m, b+11168, b+5632, b+5616)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 37
	wo = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = wo
	V = e + l1
	pT = int64(*(*uint8)(unsafe.Add(a, uint32(V)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = pT
	Yq = *(*float64)(unsafe.Add(a, uint32(V)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Yq
	pU = int64(*(*uint8)(unsafe.Add(a, uint32(V)+336)))
	Yr = *(*float64)(unsafe.Add(a, uint32(V)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Yr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = pS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = pR
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = KV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = pU
	KW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = KW
	Fn1312(m, b+11168, b+5600, b+5584, b+5568)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	Ys = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = KX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = Ys
	if 33030144 <= uint32(b+11168) {
		goto aF
	}
	ys = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ys-(b+11168)) < 131073 {
		goto aF
	}
	Fn474(m, b+11168)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
aF:
	Yt = *(*float64)(unsafe.Add(a, uint32(V)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Yt
	pV = int64(*(*uint8)(unsafe.Add(a, uint32(V)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = pV
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = KY
	Fn2110(m, b+11136, b+5552, 86240, 1089864)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = KZ
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = K0
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = K2
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = K4
	Fn1300(m, b+8112, b+5536, b+5520, b+5504)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = K6
	h9 = 72
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[52]))))
	eA = aJ * 12
	bQ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[53])))
	yw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[54])))
	if uint32(yw) <= uint32(bQ) {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[53]))) = bQ + ia
	yx = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(yx+int32(uint32(bQ)>>4)))) = uint8(h9)
	a4 = bQ
dz:
	bR = e + a4
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = a4 + 16
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = K7
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = K8
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	pX = pW + -1
	if 3 < uint64(pX) {
		goto p
	}
	switch base.I32_wrap_i64(pX) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto dA
	}
	pY = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(pY) {
		goto dB
	}
	pZ = pY
dC:
	dG = pZ
aG:
	yB = 0
	yC = *(*int32)(unsafe.Add(a, _consts[56]))
	ie = yC + a4
	*(*int32)(unsafe.Add(a, uint32(ie))) = 1
	if dG == 0 {
		goto dD
	}
	p1 = dG
dE:
	*(*int64)(unsafe.Add(a, uint32(ie+yB)+16)) = p1
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = base.F64_convert_i32_u(a4)
	p2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = p2
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = K9
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = Lb
	Fn669(m, b+11168, b+5472, b+5456)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = wo
	Lc = int64(*(*uint8)(unsafe.Add(a, uint32(V)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Lc
	Yu = *(*float64)(unsafe.Add(a, uint32(V)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Yu
	ig = 72
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[52]))))
	eC = aJ * 12
	bS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[53])))
	yE = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[54])))
	if uint32(yE) <= uint32(bS) {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[53]))) = bS + ih
	yF = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(yF+int32(uint32(bS)>>4)))) = uint8(ig)
	a5 = bS
dG:
	bT = e + a5
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = a5 + 16
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = Le
	t = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	p4 = p3 + -1
	if 3 < uint64(p4) {
		goto q
	}
	switch base.I32_wrap_i64(p4) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto dH
	}
	p5 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(p5) {
		goto dI
	}
	p6 = p5
dJ:
	dH = p6
aH:
	yJ = 0
	yK = *(*int32)(unsafe.Add(a, _consts[56]))
	il = yK + a5
	*(*int32)(unsafe.Add(a, uint32(il))) = 1
	if dH == 0 {
		goto dK
	}
	p8 = dH
dL:
	*(*int64)(unsafe.Add(a, uint32(il+yJ)+16)) = p8
	*(*int32)(unsafe.Add(a, uint32(bT))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = base.F64_convert_i32_u(a5)
	p9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = p9
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = Lg
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = Lh
	Fn669(m, b+11168, b+5424, b+5408)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
dM:
	qa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(qa+-1) {
		goto dN
	}
	wp = *(*float64)(unsafe.Add(a, uint32(l6)))
	wq = float64(0)
	if base.F64_gt(wp, wq)|base.F64_lt(wp, wq) == 1 {
		goto aI
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 0
dO:
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = Lx
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if k < 6 {
		goto r
	}
	Yy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Yy) == 0) != 0 {
		goto r
	}
	if k|128 == 195 {
		goto r
	}
	qi = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = qi
	qj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = qj
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = Lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = qj
	Fn660(m, b+11168, b+5312, b+5296)
	a = m.M
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = LB
dP:
	qk = 4681987692395757568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = qk
	ql = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = ql
	LE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = LF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = ql
	Fn897(m, b+11168, b+5280, b+5264)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = LH
	if 33030144 <= uint32(b+11168) {
		goto aK
	}
	zc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(zc-(b+11168)) < 131073 {
		goto aK
	}
	Fn474(m, b+11168)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
aK:
	d = e + l1
	Yz = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Yz
	qm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = qm
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = LI
	Fn2110(m, b+11136, b+5248, 86240, 1089720)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = LN
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = LO
	Fn1300(m, b+11120, b+5232, b+5216, b+5200)
	a = m.M
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = LQ
	if k < 6 {
		goto s
	}
	YA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(YA) == 0) != 0 {
		goto s
	}
	if k|128 == 195 {
		goto s
	}
	qn = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = qn
	qo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = qo
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = LS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = qo
	Fn660(m, b+11168, b+5184, b+5168)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = LU
dQ:
	qp = 4681988242151571456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = qp
	qq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = qq
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = LY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = qq
	Fn897(m, b+11168, b+5152, b+5136)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = L0
	if 33030144 <= uint32(b+11168) {
		goto aL
	}
	zi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(zi-(b+11168)) < 131073 {
		goto aL
	}
	Fn474(m, b+11168)
	a = m.M
	zj = m.ExcPending
	if zj != 0 {
		goto a
	}
aL:
	YB = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = YB
	qr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = qr
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = L2
	Fn2110(m, b+11136, b+5120, 86240, 1089720)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = L5
	L7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = L7
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = Mc
	Fn1300(m, b+11120, b+5104, b+5088, b+5072)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Me
	if k < 6 {
		goto t
	}
	YC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(YC) == 0) != 0 {
		goto t
	}
	if k|128 == 195 {
		goto t
	}
	qs = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = qs
	qt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = qt
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = Mg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = qt
	Fn660(m, b+11168, b+5056, b+5040)
	a = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Mi
dR:
	qu = 4681988791907385344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = qu
	qv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = qv
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = Mm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = qv
	Fn897(m, b+11168, b+5024, b+5008)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	YD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = Mn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = YD
	if 33030144 <= uint32(b+11168) {
		goto aM
	}
	zo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(zo-(b+11168)) < 131073 {
		goto aM
	}
	Fn474(m, b+11168)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
aM:
	YE = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = YE
	qw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = qw
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = Mo
	Fn2110(m, b+11136, b+4992, 86240, 1089720)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = Mu
	Fn1300(m, b+8816, b+4976, b+4960, b+4944)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Mw
	YF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	zs = 3
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(iw<<1)+uint32(_consts[52]))))
	eK = iw * 12
	bY = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	zt = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[54])))
	if uint32(zt) <= uint32(bY) {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53]))) = bY + ix
	zu = *(*int32)(unsafe.Add(a, _consts[55]))
	zv = 7
	*(*uint8)(unsafe.Add(a, uint32(zu+int32(uint32(bY)>>4)))) = uint8(zv)
	bZ = bY
dT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = base.F64_convert_i32_u(bZ)
	zx = 0
	zy = *(*int32)(unsafe.Add(a, _consts[56]))
	b0 = zy + bZ
	*(*uint16)(unsafe.Add(a, uint32(b0)+2)) = uint16(zs)
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(zx)
	*(*int64)(unsafe.Add(a, uint32(b0)+4)) = 65536
	iy = bZ + 16
	iz = 2147483647
	if uint32(iy) < uint32(iz) {
		goto dU
	}
	iA = iz
dV:
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = iA
	YG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	aq = e + base.I32_trunc_sat_f64_u(YG)
	zz = 7
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(zz)
	zA = 1799
	*(*uint16)(unsafe.Add(a, uint32(aq)+17)) = uint16(zA)
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = gM
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = gM
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = gM
	zB = 3
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(zB)
	iB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	if iB != 0 {
		goto dW
	}
	zC = 0
	zD = m.G0
	X = zD - 32
	m.G0 = X
	zE = *(*int32)(unsafe.Add(a, _consts[56]))
	a7 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[381])))
	eL = Fn2071(m, a7, a7)
	a = m.M
	iC = a7 << 3
	if iC == zC {
		goto dX
	}
	eM = *(*int32)(unsafe.Add(a, _consts[56]))
	zF = *(*int32)(unsafe.Add(a, uint32(eM+eL)+4))
	base.MemoryCopy(m, eM+zF, eM+103960, iC)
dX:
	if a7 < 1 {
		goto dY
	}
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[56]))
	eN = 103960
	eO = zG
	eP = zH
dZ:
	qx = *(*int64)(unsafe.Add(a, uint32(eP+eN)))
	if qx&-8796093022208 != -1618481116086272 {
		iD = eP
		goto d0
	}
	zI = Fn2080(m, base.I32_wrap_i64(qx))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(X)+16)) = base.F64_convert_i32_u(zI)
	qy = 72
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = qy
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = qy
	My = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(X))) = My
	Fn2077(m, eL, eO, X)
	a = m.M
	zJ = *(*int32)(unsafe.Add(a, _consts[56]))
	iD = zJ
d0:
	iE = eO + 1
	if a7 != iE {
		eN = eN + 8
		eO = iE
		eP = iD
		goto dZ
	}
dY:
	m.G0 = X + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(eL)
	qz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = qz
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = MB
	Fn1003(m, b+11152, b+4928, 1059768, b+4912)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
d1:
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = MC
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = MJ
	YH = *(*float64)(unsafe.Add(a, uint32(l5)))
	MK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	zL = 2
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(iF<<1)+uint32(_consts[52]))))
	eQ = iF * 12
	b1 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[53])))
	zM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[54])))
	if uint32(zM) <= uint32(b1) {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[53]))) = b1 + iG
	zN = *(*int32)(unsafe.Add(a, _consts[55]))
	zO = 7
	*(*uint8)(unsafe.Add(a, uint32(zN+int32(uint32(b1)>>4)))) = uint8(zO)
	b2 = b1
d3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.F64_convert_i32_u(b2)
	zQ = 0
	zR = *(*int32)(unsafe.Add(a, _consts[56]))
	b3 = zR + b2
	*(*uint16)(unsafe.Add(a, uint32(b3)+2)) = uint16(zL)
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(zQ)
	*(*int64)(unsafe.Add(a, uint32(b3)+4)) = 65536
	iH = b2 + 16
	iI = 2147483647
	if uint32(iH) < uint32(iI) {
		goto d4
	}
	iJ = iI
d5:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = iJ
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	YI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	zS = 2
	iK = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<1)+uint32(_consts[52]))))
	eR = iK * 12
	b4 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[53])))
	zT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[54])))
	if uint32(zT) <= uint32(b4) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[53]))) = b4 + iL
	zU = *(*int32)(unsafe.Add(a, _consts[55]))
	zV = 7
	*(*uint8)(unsafe.Add(a, uint32(zU+int32(uint32(b4)>>4)))) = uint8(zV)
	b5 = b4
d7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = base.F64_convert_i32_u(b5)
	zX = 0
	zY = *(*int32)(unsafe.Add(a, _consts[56]))
	b6 = zY + b5
	*(*uint16)(unsafe.Add(a, uint32(b6)+2)) = uint16(zS)
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(zX)
	*(*int64)(unsafe.Add(a, uint32(b6)+4)) = 65536
	iM = b5 + 16
	iN = 2147483647
	if uint32(iM) < uint32(iN) {
		goto d8
	}
	iO = iN
d9:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = iO
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	YJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	zZ = 2
	iP = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(iP<<1)+uint32(_consts[52]))))
	eS = iP * 12
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[53])))
	z0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[54])))
	if uint32(z0) <= uint32(b7) {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[53]))) = b7 + iQ
	z1 = *(*int32)(unsafe.Add(a, _consts[55]))
	z2 = 7
	*(*uint8)(unsafe.Add(a, uint32(z1+int32(uint32(b7)>>4)))) = uint8(z2)
	b8 = b7
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = base.F64_convert_i32_u(b8)
	z4 = 0
	z5 = *(*int32)(unsafe.Add(a, _consts[56]))
	b9 = z5 + b8
	*(*uint16)(unsafe.Add(a, uint32(b9)+2)) = uint16(zZ)
	*(*uint16)(unsafe.Add(a, uint32(b9))) = uint16(z4)
	*(*int64)(unsafe.Add(a, uint32(b9)+4)) = 65536
	iR = b8 + 16
	iS = 2147483647
	if uint32(iR) < uint32(iS) {
		goto ec
	}
	iT = iS
ed:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = iT
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = MO
	z6 = 2
	iU = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(iU<<1)+uint32(_consts[52]))))
	eT = iU * 12
	ca = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[53])))
	z7 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[54])))
	if uint32(z7) <= uint32(ca) {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[53]))) = ca + iV
	z8 = *(*int32)(unsafe.Add(a, _consts[55]))
	z9 = 7
	*(*uint8)(unsafe.Add(a, uint32(z8+int32(uint32(ca)>>4)))) = uint8(z9)
	cb = ca
ef:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = base.F64_convert_i32_u(cb)
	Ab = 0
	Ac = *(*int32)(unsafe.Add(a, _consts[56]))
	cc = Ac + cb
	*(*uint16)(unsafe.Add(a, uint32(cc)+2)) = uint16(z6)
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(Ab)
	*(*int64)(unsafe.Add(a, uint32(cc)+4)) = 65536
	iW = cb + 16
	iX = 2147483647
	if uint32(iW) < uint32(iX) {
		goto eg
	}
	iY = iX
eh:
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = iY
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = MQ
	Ad = 2
	iZ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iZ<<1)+uint32(_consts[52]))))
	eU = iZ * 12
	cd = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[53])))
	Ae = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[54])))
	if uint32(Ae) <= uint32(cd) {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[53]))) = cd + i0
	Af = *(*int32)(unsafe.Add(a, _consts[55]))
	Ag = 7
	*(*uint8)(unsafe.Add(a, uint32(Af+int32(uint32(cd)>>4)))) = uint8(Ag)
	ce = cd
ej:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.F64_convert_i32_u(ce)
	Ai = 0
	Aj = *(*int32)(unsafe.Add(a, _consts[56]))
	cf = Aj + ce
	*(*uint16)(unsafe.Add(a, uint32(cf)+2)) = uint16(Ad)
	*(*uint16)(unsafe.Add(a, uint32(cf))) = uint16(Ai)
	*(*int64)(unsafe.Add(a, uint32(cf)+4)) = 65536
	i1 = ce + 16
	i2 = 2147483647
	if uint32(i1) < uint32(i2) {
		goto ek
	}
	i3 = i2
el:
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = i3
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = MS
	Ak = 3
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(i4<<1)+uint32(_consts[52]))))
	eV = i4 * 12
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[53])))
	Al = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	if uint32(Al) <= uint32(cg) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[53]))) = cg + i5
	Am = *(*int32)(unsafe.Add(a, _consts[55]))
	An = 7
	*(*uint8)(unsafe.Add(a, uint32(Am+int32(uint32(cg)>>4)))) = uint8(An)
	ch = cg
en:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_convert_i32_u(ch)
	Ap = 0
	Aq = *(*int32)(unsafe.Add(a, _consts[56]))
	ci = Aq + ch
	*(*uint16)(unsafe.Add(a, uint32(ci)+2)) = uint16(Ak)
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(Ap)
	*(*int64)(unsafe.Add(a, uint32(ci)+4)) = 65536
	i6 = ch + 16
	i7 = 2147483647
	if uint32(i6) < uint32(i7) {
		goto eo
	}
	i8 = i7
ep:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = i8
	YK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	Y = e + base.I32_trunc_sat_f64_u(YK)
	YL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = YL
	MT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(MT)
	YM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*float64)(unsafe.Add(a, uint32(Y)+32)) = YM
	MU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+17)) = uint8(MU)
	YN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*float64)(unsafe.Add(a, uint32(Y)+40)) = YN
	MV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+18)) = uint8(MV)
	Ar = 3
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Ar)
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	if i9 != 0 {
		goto eq
	}
	As = 0
	At = m.G0
	Z = At - 32
	m.G0 = Z
	Au = *(*int32)(unsafe.Add(a, _consts[56]))
	a8 = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[387])))
	eW = Fn2071(m, a8, a8)
	a = m.M
	ja = a8 << 3
	if ja == As {
		goto er
	}
	eX = *(*int32)(unsafe.Add(a, _consts[56]))
	Av = *(*int32)(unsafe.Add(a, uint32(eX+eW)+4))
	base.MemoryCopy(m, eX+Av, eX+105560, ja)
er:
	if a8 < 1 {
		goto es
	}
	Aw = 0
	Ax = *(*int32)(unsafe.Add(a, _consts[56]))
	eY = 105560
	eZ = Aw
	e0 = Ax
et:
	qA = *(*int64)(unsafe.Add(a, uint32(e0+eY)))
	if qA&-8796093022208 != -1618481116086272 {
		jb = e0
		goto eu
	}
	Ay = Fn2080(m, base.I32_wrap_i64(qA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(Z)+16)) = base.F64_convert_i32_u(Ay)
	qB = 72
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = qB
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = qB
	MW = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(Z))) = MW
	Fn2077(m, eW, eZ, Z)
	a = m.M
	Az = *(*int32)(unsafe.Add(a, _consts[56]))
	jb = Az
eu:
	jc = eZ + 1
	if a8 != jc {
		eY = eY + 8
		eZ = jc
		e0 = jb
		goto et
	}
es:
	m.G0 = Z + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = base.F64_convert_i32_u(eW)
	qC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = qC
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = MZ
	Fn1003(m, b+11168, b+4896, 1061640, b+4880)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
ev:
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = M1
	AB = 2
	jd = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd<<1)+uint32(_consts[52]))))
	e1 = jd * 12
	cj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53])))
	AC = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[54])))
	if uint32(AC) <= uint32(cj) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53]))) = cj + je
	AD = *(*int32)(unsafe.Add(a, _consts[55]))
	AE = 7
	*(*uint8)(unsafe.Add(a, uint32(AD+int32(uint32(cj)>>4)))) = uint8(AE)
	ck = cj
ex:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = base.F64_convert_i32_u(ck)
	AG = 0
	AH = *(*int32)(unsafe.Add(a, _consts[56]))
	cl = AH + ck
	*(*uint16)(unsafe.Add(a, uint32(cl)+2)) = uint16(AB)
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(AG)
	*(*int64)(unsafe.Add(a, uint32(cl)+4)) = 65536
	jf = ck + 16
	jg = 2147483647
	if uint32(jf) < uint32(jg) {
		goto ey
	}
	jh = jg
ez:
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = jh
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = M3
	AI = 2
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[52]))))
	e2 = ji * 12
	cm = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[53])))
	AJ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[54])))
	if uint32(AJ) <= uint32(cm) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[53]))) = cm + jj
	AK = *(*int32)(unsafe.Add(a, _consts[55]))
	AL = 7
	*(*uint8)(unsafe.Add(a, uint32(AK+int32(uint32(cm)>>4)))) = uint8(AL)
	cn = cm
eB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.F64_convert_i32_u(cn)
	AN = 0
	AO = *(*int32)(unsafe.Add(a, _consts[56]))
	co = AO + cn
	*(*uint16)(unsafe.Add(a, uint32(co)+2)) = uint16(AI)
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(AN)
	*(*int64)(unsafe.Add(a, uint32(co)+4)) = 65536
	jk = cn + 16
	jl = 2147483647
	if uint32(jk) < uint32(jl) {
		goto eC
	}
	jm = jl
eD:
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = jm
	YO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	AP = 5
	jn = int32(*(*uint8)(unsafe.Add(a, _consts[394])))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(jn<<1)+uint32(_consts[52]))))
	e3 = jn * 12
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[53])))
	AQ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[54])))
	if uint32(AQ) <= uint32(cp) {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[53]))) = cp + jo
	AR = *(*int32)(unsafe.Add(a, _consts[55]))
	AS = 7
	*(*uint8)(unsafe.Add(a, uint32(AR+int32(uint32(cp)>>4)))) = uint8(AS)
	cq = cp
eF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = base.F64_convert_i32_u(cq)
	AU = 0
	AV = *(*int32)(unsafe.Add(a, _consts[56]))
	cr = AV + cq
	*(*uint16)(unsafe.Add(a, uint32(cr)+2)) = uint16(AP)
	*(*uint16)(unsafe.Add(a, uint32(cr))) = uint16(AU)
	*(*int64)(unsafe.Add(a, uint32(cr)+4)) = 65536
	jp = cq + 16
	jq = 2147483647
	if uint32(jp) < uint32(jq) {
		goto eG
	}
	jr = jq
eH:
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = jr
	wv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	g = e + base.I32_trunc_sat_f64_u(wv)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = YJ
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ML)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = YI
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(MM)
	YP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = YP
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(M5)
	YQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = YQ
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(M6)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(M4)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = YO
	AW = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(AW)
	js = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[395])))
	if js != 0 {
		goto eI
	}
	AX = 0
	AY = m.G0
	aa = AY - 32
	m.G0 = aa
	AZ = *(*int32)(unsafe.Add(a, _consts[56]))
	a9 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[396])))
	e4 = Fn2071(m, a9, a9)
	a = m.M
	jt = a9 << 3
	if jt == AX {
		goto eJ
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[56]))
	A0 = *(*int32)(unsafe.Add(a, uint32(e5+e4)+4))
	base.MemoryCopy(m, e5+A0, e5+105600, jt)
eJ:
	if a9 < 1 {
		goto eK
	}
	A1 = 0
	A2 = *(*int32)(unsafe.Add(a, _consts[56]))
	e6 = 105600
	e7 = A1
	e8 = A2
eL:
	qD = *(*int64)(unsafe.Add(a, uint32(e8+e6)))
	if qD&-8796093022208 != -1618481116086272 {
		ju = e8
		goto eM
	}
	A3 = Fn2080(m, base.I32_wrap_i64(qD))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aa)+16)) = base.F64_convert_i32_u(A3)
	qE = 72
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = qE
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = qE
	M7 = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(aa))) = M7
	Fn2077(m, e4, e7, aa)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, _consts[56]))
	ju = A4
eM:
	jv = e7 + 1
	if a9 != jv {
		e6 = e6 + 8
		e7 = jv
		e8 = ju
		goto eL
	}
eK:
	m.G0 = aa + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = base.F64_convert_i32_u(e4)
	qF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = qF
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = Na
	Fn1003(m, b+11168, b+4864, 1061712, b+4848)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto a
	}
eN:
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	jw = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw<<1)+uint32(_consts[52]))))
	e9 = jw * 12
	cs = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[53])))
	A6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[54])))
	if uint32(A6) <= uint32(cs) {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[53]))) = cs + jx
	A7 = *(*int32)(unsafe.Add(a, _consts[55]))
	A8 = 72
	*(*uint8)(unsafe.Add(a, uint32(A7+int32(uint32(cs)>>4)))) = uint8(A8)
	ba = cs
eP:
	Ba = 0
	jy = *(*int32)(unsafe.Add(a, _consts[56]))
	ct = jy + ba
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = Ba
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = 4
	jz = ba + 16
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	base.MemoryFill(m, jy+jz, int32(0), int32(32))
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(e+ba))) = jA
	jB = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(jB<<1)+uint32(_consts[52]))))
	fa = jB * 12
	cu = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[53])))
	Bb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[54])))
	if uint32(Bb) <= uint32(cu) {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[53]))) = cu + jC
	Bc = *(*int32)(unsafe.Add(a, _consts[55]))
	Bd = 72
	*(*uint8)(unsafe.Add(a, uint32(Bc+int32(uint32(cu)>>4)))) = uint8(Bd)
	bb = cu
eR:
	Bf = 0
	jD = *(*int32)(unsafe.Add(a, _consts[56]))
	cv = jD + bb
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = Bf
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = 4
	jE = bb + 16
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(cv))) = jA
	base.MemoryFill(m, jD+jE, int32(0), int32(32))
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(e+bb))) = jF
	jG = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[52]))))
	fb = jG * 12
	cw = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[53])))
	Bg = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[54])))
	if uint32(Bg) <= uint32(cw) {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[53]))) = cw + jH
	Bh = *(*int32)(unsafe.Add(a, _consts[55]))
	Bi = 72
	*(*uint8)(unsafe.Add(a, uint32(Bh+int32(uint32(cw)>>4)))) = uint8(Bi)
	bc = cw
eT:
	Bk = 0
	jI = *(*int32)(unsafe.Add(a, _consts[56]))
	cx = jI + bc
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = Bk
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = 4
	jJ = bc + 16
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = jJ
	*(*int32)(unsafe.Add(a, uint32(cx))) = jF
	base.MemoryFill(m, jI+jJ, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+bc))) = 0
	qG = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = qG
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = aL
	qH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = qH
	qI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = aL
	Fn1134(m, b+11168, b+4832, b+4816, b+4800)
	a = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto a
	}
	qJ = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = qJ
	qK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = qK
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = aM
	qL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = aM
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn1134(m, b+11168, b+4784, b+4768, b+4752)
	a = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	qM = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = qM
	qN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = qN
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = aN
	qO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = aN
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn1134(m, b+11168, b+4736, b+4720, b+4704)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	qP = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = qP
	qQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = qQ
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = aO
	qR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aO
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn753(m, b+11168, b+4688, b+4672, b+4656)
	a = m.M
	Bo = m.ExcPending
	if Bo != 0 {
		goto a
	}
	qS = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = qS
	qT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = qT
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = aP
	qU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = qU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aP
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn1134(m, b+11168, b+4640, b+4624, b+4608)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	qV = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = qV
	qW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = qW
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = aQ
	qX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aQ
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn1134(m, b+11168, b+4592, b+4576, b+4560)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	qY = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = qY
	qZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = qZ
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = aR
	q0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aR
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn1134(m, b+11168, b+4544, b+4528, b+4512)
	a = m.M
	Br = m.ExcPending
	if Br != 0 {
		goto a
	}
	q1 = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = q1
	q2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = q2
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = aS
	q3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = q2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aS
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	YX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Fn753(m, b+11168, b+4496, b+4480, b+4464)
	a = m.M
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	q4 = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = q4
	q5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = q5
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = aT
	q6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aT
	YY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	Fn753(m, b+11168, b+4448, b+4432, b+4416)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	q7 = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = q7
	q8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = q8
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = aU
	q9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = q8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = aU
	YZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	Fn753(m, b+11168, b+4400, b+4384, b+4368)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	ra = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = ra
	rb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = rb
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = aV
	rc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = aV
	Y0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	Fn753(m, b+11168, b+4352, b+4336, b+4320)
	a = m.M
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	Y1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	Bw = 4
	jK = int32(*(*uint8)(unsafe.Add(a, _consts[491])))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(jK<<1)+uint32(_consts[52]))))
	fc = jK * 12
	cy = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[53])))
	Bx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[54])))
	if uint32(Bx) <= uint32(cy) {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[53]))) = cy + jL
	By = *(*int32)(unsafe.Add(a, _consts[55]))
	Bz = 7
	*(*uint8)(unsafe.Add(a, uint32(By+int32(uint32(cy)>>4)))) = uint8(Bz)
	cz = cy
eV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = base.F64_convert_i32_u(cz)
	BB = 0
	BC = *(*int32)(unsafe.Add(a, _consts[56]))
	cA = BC + cz
	*(*uint16)(unsafe.Add(a, uint32(cA)+2)) = uint16(Bw)
	*(*uint16)(unsafe.Add(a, uint32(cA))) = uint16(BB)
	*(*int64)(unsafe.Add(a, uint32(cA)+4)) = 65536
	jM = cz + 16
	jN = 2147483647
	if uint32(jM) < uint32(jN) {
		goto eW
	}
	jO = jN
eX:
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = jO
	ww = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	i = e + base.I32_trunc_sat_f64_u(ww)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(Nl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(Nj)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(Nk)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(Nm)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = YZ
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = YY
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = Y0
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = Y1
	BD = 4
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(BD)
	jP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[492])))
	if jP != 0 {
		goto eY
	}
	BE = 0
	BF = m.G0
	ab = BF - 32
	m.G0 = ab
	BG = *(*int32)(unsafe.Add(a, _consts[56]))
	bd = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[493])))
	fd = Fn2071(m, bd, bd)
	a = m.M
	jQ = bd << 3
	if jQ == BE {
		goto eZ
	}
	fe = *(*int32)(unsafe.Add(a, _consts[56]))
	BH = *(*int32)(unsafe.Add(a, uint32(fe+fd)+4))
	base.MemoryCopy(m, fe+BH, fe+105656, jQ)
eZ:
	if bd < 1 {
		goto e0
	}
	BI = 0
	BJ = *(*int32)(unsafe.Add(a, _consts[56]))
	ff = 105656
	fg = BI
	fh = BJ
e1:
	rd = *(*int64)(unsafe.Add(a, uint32(fh+ff)))
	if rd&-8796093022208 != -1618481116086272 {
		jR = fh
		goto e2
	}
	BK = Fn2080(m, base.I32_wrap_i64(rd))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ab)+16)) = base.F64_convert_i32_u(BK)
	re = 72
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = re
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = re
	Nn = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(ab))) = Nn
	Fn2077(m, fd, fg, ab)
	a = m.M
	BL = *(*int32)(unsafe.Add(a, _consts[56]))
	jR = BL
e2:
	jS = fg + 1
	if bd != jS {
		ff = ff + 8
		fg = jS
		fh = jR
		goto e1
	}
e0:
	m.G0 = ab + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = base.F64_convert_i32_u(fd)
	rf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = rf
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = No
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Nq
	Fn1003(m, b+11168, b+4304, 1061784, b+4288)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
e3:
	Y2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	Nr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	Y3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	BN = 2
	jT = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(jT<<1)+uint32(_consts[52]))))
	fi = jT * 12
	cB = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[53])))
	BO = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[54])))
	if uint32(BO) <= uint32(cB) {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[53]))) = cB + jU
	BP = *(*int32)(unsafe.Add(a, _consts[55]))
	BQ = 7
	*(*uint8)(unsafe.Add(a, uint32(BP+int32(uint32(cB)>>4)))) = uint8(BQ)
	cC = cB
e5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = base.F64_convert_i32_u(cC)
	BS = 0
	BT = *(*int32)(unsafe.Add(a, _consts[56]))
	cD = BT + cC
	*(*uint16)(unsafe.Add(a, uint32(cD)+2)) = uint16(BN)
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(BS)
	*(*int64)(unsafe.Add(a, uint32(cD)+4)) = 65536
	jV = cC + 16
	jW = 2147483647
	if uint32(jV) < uint32(jW) {
		goto e6
	}
	jX = jW
e7:
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = jX
	wx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	aK = e + base.I32_trunc_sat_f64_u(wx)
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(Nr)
	*(*uint8)(unsafe.Add(a, uint32(aK)+17)) = uint8(Nt)
	*(*float64)(unsafe.Add(a, uint32(aK)+32)) = Y3
	*(*float64)(unsafe.Add(a, uint32(aK)+24)) = Y2
	BU = 2
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(BU)
	jY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[497])))
	if jY != 0 {
		goto e8
	}
	BV = 0
	BW = m.G0
	ac = BW - 32
	m.G0 = ac
	BX = *(*int32)(unsafe.Add(a, _consts[56]))
	be = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[498])))
	fj = Fn2071(m, be, be)
	a = m.M
	jZ = be << 3
	if jZ == BV {
		goto e9
	}
	fk = *(*int32)(unsafe.Add(a, _consts[56]))
	BY = *(*int32)(unsafe.Add(a, uint32(fk+fj)+4))
	base.MemoryCopy(m, fk+BY, fk+105704, jZ)
e9:
	if be < 1 {
		goto fa
	}
	BZ = 0
	B0 = *(*int32)(unsafe.Add(a, _consts[56]))
	fl = 105704
	fm = BZ
	fn = B0
fb:
	rg = *(*int64)(unsafe.Add(a, uint32(fn+fl)))
	if rg&-8796093022208 != -1618481116086272 {
		j0 = fn
		goto fc
	}
	B1 = Fn2080(m, base.I32_wrap_i64(rg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ac)+16)) = base.F64_convert_i32_u(B1)
	rh = 72
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = rh
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = rh
	Nu = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(ac))) = Nu
	Fn2077(m, fj, fm, ac)
	a = m.M
	B2 = *(*int32)(unsafe.Add(a, _consts[56]))
	j0 = B2
fc:
	j1 = fm + 1
	if be != j1 {
		fl = fl + 8
		fm = j1
		fn = j0
		goto fb
	}
fa:
	m.G0 = ac + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = base.F64_convert_i32_u(fj)
	ri = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ri
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Nx
	Fn1003(m, b+11168, b+4272, 1061856, b+4256)
	a = m.M
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
fd:
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	B4 = 32
	j2 = int32(*(*uint8)(unsafe.Add(a, _consts[501])))
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(j2<<1)+uint32(_consts[52]))))
	fo = j2 * 12
	cE = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[53])))
	B5 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[54])))
	if uint32(B5) <= uint32(cE) {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[53]))) = cE + j3
	B6 = *(*int32)(unsafe.Add(a, _consts[55]))
	B7 = 7
	*(*uint8)(unsafe.Add(a, uint32(B6+int32(uint32(cE)>>4)))) = uint8(B7)
	cF = cE
ff:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = base.F64_convert_i32_u(cF)
	B9 = 0
	Ca = *(*int32)(unsafe.Add(a, _consts[56]))
	cG = Ca + cF
	*(*uint16)(unsafe.Add(a, uint32(cG)+2)) = uint16(B4)
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(B9)
	*(*int64)(unsafe.Add(a, uint32(cG)+4)) = 65536
	j4 = cF + 16
	j5 = 2147483647
	if uint32(j4) < uint32(j5) {
		goto fg
	}
	j6 = j5
fh:
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = j6
	Y4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	f = e + base.I32_trunc_sat_f64_u(Y4)
	Y5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = Y5
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Nz)
	Y6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y6
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(NA)
	Y7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = Y7
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = YF
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(NB)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(Mx)
	Y8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = Y8
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(NC)
	Y9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = Y9
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	gN = 0
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = gN
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(ND)
	Cb = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(Cb)
	Za = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = Za
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(NE)
	Zb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = Zb
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(NF)
	Zc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = Zc
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*float64)(unsafe.Add(a, uint32(f)+112)) = YH
	*(*uint8)(unsafe.Add(a, uint32(f)+89)) = uint8(NG)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = wv
	*(*uint8)(unsafe.Add(a, uint32(f)+90)) = uint8(MK)
	*(*float64)(unsafe.Add(a, uint32(f)+128)) = base.F64_convert_i32_u(ba)
	*(*uint8)(unsafe.Add(a, uint32(f)+91)) = uint8(Nb)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = base.F64_convert_i32_u(bb)
	Cc = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(Cc)
	*(*float64)(unsafe.Add(a, uint32(f)+144)) = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(f)+152)) = YR
	Cd = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+93)) = uint16(Cd)
	*(*float64)(unsafe.Add(a, uint32(f)+168)) = YS
	*(*uint8)(unsafe.Add(a, uint32(f)+95)) = uint8(Nc)
	*(*float64)(unsafe.Add(a, uint32(f)+176)) = YT
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(Nd)
	*(*float64)(unsafe.Add(a, uint32(f)+184)) = YU
	*(*uint8)(unsafe.Add(a, uint32(f)+161)) = uint8(Ne)
	*(*float64)(unsafe.Add(a, uint32(f)+192)) = YV
	*(*uint8)(unsafe.Add(a, uint32(f)+162)) = uint8(Nf)
	*(*uint8)(unsafe.Add(a, uint32(f)+163)) = uint8(Ng)
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(Nh)
	*(*uint8)(unsafe.Add(a, uint32(f)+165)) = uint8(Ni)
	*(*uint8)(unsafe.Add(a, uint32(f)+166)) = uint8(Ns)
	*(*uint8)(unsafe.Add(a, uint32(f)+167)) = uint8(Ny)
	Ce = 519
	*(*uint16)(unsafe.Add(a, uint32(f)+232)) = uint16(Ce)
	*(*float64)(unsafe.Add(a, uint32(f)+200)) = YW
	*(*float64)(unsafe.Add(a, uint32(f)+208)) = YX
	*(*float64)(unsafe.Add(a, uint32(f)+216)) = ww
	*(*float64)(unsafe.Add(a, uint32(f)+224)) = wx
	*(*int64)(unsafe.Add(a, uint32(f)+240)) = gN
	*(*int64)(unsafe.Add(a, uint32(f)+248)) = gN
	Cf = 26
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Cf)
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[502])))
	if j7 != 0 {
		goto fi
	}
	Cg = 0
	Ch = m.G0
	ad = Ch - 32
	m.G0 = ad
	Ci = *(*int32)(unsafe.Add(a, _consts[56]))
	bf = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[503])))
	fp = Fn2071(m, bf, bf)
	a = m.M
	j8 = bf << 3
	if j8 == Cg {
		goto fj
	}
	fq = *(*int32)(unsafe.Add(a, _consts[56]))
	Cj = *(*int32)(unsafe.Add(a, uint32(fq+fp)+4))
	base.MemoryCopy(m, fq+Cj, fq+105768, j8)
fj:
	if bf < 1 {
		goto fk
	}
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[56]))
	fr = 105768
	fs = Ck
	ft = Cl
fl:
	rj = *(*int64)(unsafe.Add(a, uint32(ft+fr)))
	if rj&-8796093022208 != -1618481116086272 {
		j9 = ft
		goto fm
	}
	Cm = Fn2080(m, base.I32_wrap_i64(rj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ad)+16)) = base.F64_convert_i32_u(Cm)
	rk = 72
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = rk
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = rk
	NH = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(ad))) = NH
	Fn2077(m, fp, fs, ad)
	a = m.M
	Cn = *(*int32)(unsafe.Add(a, _consts[56]))
	j9 = Cn
fm:
	ka = fs + 1
	if bf != ka {
		fr = fr + 8
		fs = ka
		ft = j9
		goto fl
	}
fk:
	m.G0 = ad + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = base.F64_convert_i32_u(fp)
	rl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = rl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = rl
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = NK
	Fn1003(m, b+11168, b+4240, 1061928, b+4224)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
fn:
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = NM
	Zd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	fu = base.I32_trunc_sat_f64_u(Zd)
	rm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))))
	if rm != 0 {
		goto fo
	}
	if fu == 0 {
		goto aN
	}
fo:
	cH = e + fu
	kb = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aE = base.F64_convert_i32_u(l1)
	cI = base.I32_wrap_i64(rm)
	Cp = base.B2i32(cI != 72)
	Cq = base.B2i32(33030144 <= uint32(b+11168))
	aF = float64(0)
fp:
	*(*float64)(unsafe.Add(a, uint32(l5))) = aF
	rn = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = rn
	NN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = NN
	if cI != 72 {
		goto fq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 1
	Cr = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(Cr)
fr:
	NS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if NS != 1 {
		goto aO
	}
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if NT != 1 {
		goto aO
	}
	Ze = *(*float64)(unsafe.Add(a, uint32(l5)))
	Zf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if base.F64_lt(Ze, Zf) != 0 {
		goto aP
	}
aN:
	ZJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	f4 = base.I32_trunc_sat_f64_u(ZJ)
	tO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))))
	if tO != 0 {
		goto fs
	}
	if f4 == 0 {
		goto aQ
	}
fs:
	c9 = e + f4
	mk = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aG = base.F64_convert_i32_u(l1)
	da = base.I32_wrap_i64(tO)
	Fj = base.B2i32(da != 72)
	Fk = base.B2i32(33030144 <= uint32(b+11168))
	aH = float64(0)
ft:
	*(*float64)(unsafe.Add(a, uint32(l3))) = aH
	tP = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = tP
	SR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = SR
	if da != 72 {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 1
	Fl = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(Fl)
fv:
	SW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if SW != 1 {
		goto aR
	}
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if SX != 1 {
		goto aR
	}
	ZK = *(*float64)(unsafe.Add(a, uint32(l3)))
	ZL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if base.F64_lt(ZK, ZL) != 0 {
		goto aS
	}
aQ:
	X1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X2
	m.G0 = b + 13216
	return
a:
	return
av:
	Ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Ii
	Fn2110(m, b+9024, b+6832, 76952, 1231848)
	a = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Ik
	aI = b + 9040
	goto b
cM:
	hn = b + 9040
	if gF == 0 {
		aI = hn
		goto b
	}
	If = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Ig
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	if gG != 1 {
		goto fw
	}
	wf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	wg = float64(0)
	bE = base.F64_gt(wf, wg) | base.F64_lt(wf, wg)
u:
	if bE == 0 {
		aI = hn
		goto b
	}
	goto av
fw:
	hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if gG&-129 == 67 {
		wX = 0
		wY = *(*int32)(unsafe.Add(a, _consts[56]))
		wZ = *(*int32)(unsafe.Add(a, uint32(wY+base.I32_trunc_sat_f64_u(hd))))
		bE = base.B2i32(wZ != wX)
		goto u
	}
	if gG == 4 {
		bE = base.F64_ne(hd, float64(0))
		goto u
	}
	bE = base.B2i32(base.I32_trunc_sat_f64_u(hd) != 0)
	goto u
aw:
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Im
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = In
	Fn364(m, b+9040, l1, b+6816)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if ei < 6 {
		goto v
	}
	X5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if base.B2i32(ei == 7)&base.B2i32(base.I32_trunc_sat_f64_u(X5) == 0) != 0 {
		goto v
	}
	if ei|128 == 195 {
		goto v
	}
	on = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = on
	oo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = oo
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = on
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = oo
	Fn660(m, b+11168, b+6800, b+6784)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Ir
fx:
	op = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = op
	oq = 4681978346546921472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = op
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Iv
	Fn897(m, b+8992, b+6768, b+6752)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if ej < 6 {
		goto w
	}
	X6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.B2i32(ej == 7)&base.B2i32(base.I32_trunc_sat_f64_u(X6) == 0) != 0 {
		goto w
	}
	if ej|128 == 195 {
		goto w
	}
	or = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = or
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = Ix
	os = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = or
	Fn660(m, b+8976, b+6736, b+6720)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
fy:
	ot = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = ot
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = IB
	ou = 4680864541267984384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = ot
	Fn897(m, b+8960, b+6704, b+6688)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	if 33030144 <= uint32(b+11168) {
		goto aT
	}
	w6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w6-(b+11168)) < 131073 {
		goto aT
	}
	Fn474(m, b+11168)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
aT:
	hq = *(*int32)(unsafe.Add(a, _consts[56]))
	hr = hq + l1
	X7 = *(*float64)(unsafe.Add(a, uint32(hr)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = X7
	ov = int64(*(*uint8)(unsafe.Add(a, uint32(hr)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = ov
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = IC
	Fn2110(m, b+11136, b+6672, 86240, 1089720)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = IG
	IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = IH
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = II
	Fn1300(m, b+9056, b+6656, b+6640, b+6624)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	e = hq
	goto cN
v:
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Is
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = It
	goto fx
w:
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Iz
	goto fy
cO:
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = gI
	IL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = IL
	if 1 < uint64(gI+-1) {
		goto fz
	}
	wh = *(*float64)(unsafe.Add(a, uint32(l3)))
	wi = float64(0)
	if base.F64_gt(wh, wi)|base.F64_lt(wh, wi) == 1 {
		goto aU
	}
x:
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = IR
	goto cP
aU:
	IO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = IP
	Fn2110(m, b+11168, b+6592, 76880, 1231920)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ox
	goto x
fz:
	if gI == 0 {
		goto x
	}
	IM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = IM
	IN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = IN
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	if gJ != 1 {
		goto fA
	}
	wj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	wk = float64(0)
	bF = base.F64_gt(wj, wk) | base.F64_lt(wj, wk)
y:
	if bF == 0 {
		goto x
	}
	goto aU
fA:
	he = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	if gJ&-129 == 67 {
		xa = 0
		xb = *(*int32)(unsafe.Add(a, _consts[56]))
		xc = *(*int32)(unsafe.Add(a, uint32(xb+base.I32_trunc_sat_f64_u(he))))
		bF = base.B2i32(xc != xa)
		goto y
	}
	if gJ == 4 {
		bF = base.F64_ne(he, float64(0))
		goto y
	}
	bF = base.B2i32(base.I32_trunc_sat_f64_u(he) != 0)
	goto y
ax:
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = IV
	Fn364(m, b+11168, l1, b+6576)
	a = m.M
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = oA
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = IW
	ek = base.I32_wrap_i64(oA)
	if ek < 6 {
		goto z
	}
	Ya = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if base.B2i32(ek == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Ya) == 0) != 0 {
		goto z
	}
	if ek|128 == 195 {
		goto z
	}
	oB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = oB
	oC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = oC
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = IY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = oC
	Fn660(m, b+11168, b+6560, b+6544)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	IZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = I0
fB:
	oD = 4681979995814363136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = oD
	oE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = oE
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = I4
	Fn897(m, b+11168, b+6528, b+6512)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = oF
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = I5
	el = base.I32_wrap_i64(oF)
	if el < 6 {
		goto A
	}
	Yb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.B2i32(el == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Yb) == 0) != 0 {
		goto A
	}
	if el|128 == 195 {
		goto A
	}
	oG = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = oG
	oH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = oH
	I6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = I6
	I7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = I7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = oH
	Fn660(m, b+11168, b+6496, b+6480)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	I8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = I8
	I9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = I9
fC:
	oI = 4680864541267984384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = oI
	oJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = oJ
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = Jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = oJ
	Fn897(m, b+11168, b+6464, b+6448)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	Je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Je
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Jf
	if 33030144 <= uint32(b+11168) {
		goto aV
	}
	xj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(xj-(b+11168)) < 131073 {
		goto aV
	}
	Fn474(m, b+11168)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
aV:
	ht = e + l1
	Yc = *(*float64)(unsafe.Add(a, uint32(ht)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Yc
	oK = int64(*(*uint8)(unsafe.Add(a, uint32(ht)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = oK
	Jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Jg
	Fn2110(m, b+11136, b+6432, 86240, 1089720)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = Ji
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = Jk
	Jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = Jl
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = Jm
	Fn1300(m, b+11120, b+6416, b+6400, b+6384)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Jn
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Jo
	goto cQ
z:
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = I2
	goto fB
A:
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Ja
	Jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Jb
	goto fC
cR:
	xr = Fn2003(m, hv, 72)
	a = m.M
	a0 = xr
	goto cS
cT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 2
	hy = base.I32_trunc_sat_f64_u(wl)
	if hy != 0 {
		goto fD
	}
	wm = float64(0)
fE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = wm
	if hy == 0 {
		goto dk
	}
	goto cU
fD:
	wm = float64(1)
	goto fE
cV:
	xy = Fn2003(m, hB, hA)
	a = m.M
	a1 = xy
	goto cW
i:
	dB = oU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ay
cX:
	if base.F64_ge(n, float64(0)) == 0 {
		goto fF
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
fF:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto aW
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto aW
	}
	hE = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
fG:
	dB = base.I64_extend_i32_u(hE) | -2212217395085312
	goto ay
cY:
	oX = 9221120237041090560
	goto cZ
aW:
	xz = 0
	hC = Fn1981(m, xz, 4)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, _consts[56]))
	eo = hC + xA
	oY = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = oY
	*(*int32)(unsafe.Add(a, uint32(eo))) = base.F64_lt(n, float64(0))
	if uint64(oY) < 4294967296 {
		goto fH
	}
	hD = 2
fI:
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = hD
	hE = hC
	goto fG
fH:
	hD = 1
	goto fI
c0:
	oZ = -2243003720663040
	goto c1
j:
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = JO
	goto c2
c3:
	xO = Fn2003(m, hI, hH)
	a = m.M
	ap = xO
	goto c4
k:
	dC = pb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto aA
c5:
	if base.F64_ge(o, float64(0)) == 0 {
		goto fJ
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
fJ:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aX
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aX
	}
	hL = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
fK:
	dC = base.I64_extend_i32_u(hL) | -2212217395085312
	goto aA
c6:
	pe = 9221120237041090560
	goto c7
aX:
	xP = 0
	hJ = Fn1981(m, xP, 4)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, _consts[56]))
	er = hJ + xQ
	pf = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = pf
	*(*int32)(unsafe.Add(a, uint32(er))) = base.F64_lt(o, float64(0))
	if uint64(pf) < 4294967296 {
		goto fL
	}
	hK = 2
fM:
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = hK
	hL = hJ
	goto fK
fL:
	hK = 1
	goto fM
c8:
	pg = -2243003720663040
	goto c9
l:
	dD = ph<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto aB
da:
	if base.F64_ge(p, float64(0)) == 0 {
		goto fN
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
fN:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aY
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aY
	}
	hP = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
fO:
	dD = base.I64_extend_i32_u(hP) | -2212217395085312
	goto aB
db:
	pk = 9221120237041090560
	goto dc
aY:
	xT = 0
	hN = Fn1981(m, xT, 4)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, _consts[56]))
	es = hN + xU
	pl = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = pl
	*(*int32)(unsafe.Add(a, uint32(es))) = base.F64_lt(p, float64(0))
	if uint64(pl) < 4294967296 {
		goto fP
	}
	hO = 2
fQ:
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = hO
	hP = hN
	goto fO
fP:
	hO = 1
	goto fQ
dd:
	pm = -2243003720663040
	goto de
m:
	dE = pn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto aC
df:
	if base.F64_ge(q, float64(0)) == 0 {
		goto fR
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
fR:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aZ
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aZ
	}
	hT = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
fS:
	dE = base.I64_extend_i32_u(hT) | -2212217395085312
	goto aC
dg:
	pq = 9221120237041090560
	goto dh
aZ:
	xW = 0
	hR = Fn1981(m, xW, 4)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, _consts[56]))
	et = hR + xX
	pr = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = pr
	*(*int32)(unsafe.Add(a, uint32(et))) = base.F64_lt(q, float64(0))
	if uint64(pr) < 4294967296 {
		goto fT
	}
	hS = 2
fU:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = hS
	hT = hR
	goto fS
fT:
	hS = 1
	goto fU
di:
	ps = -2243003720663040
	goto dj
dl:
	x3 = Fn2003(m, hW, 72)
	a = m.M
	a2 = x3
	goto dm
dn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 2
	Yj = *(*float64)(unsafe.Add(a, uint32(l5)))
	h0 = base.I32_trunc_sat_f64_u(Yj)
	if h0 != 0 {
		goto fV
	}
	wn = float64(0)
fW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = wn
	if h0 == 0 {
		goto dM
	}
	goto do
fV:
	wn = float64(1)
	goto fW
aD:
	Kc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = Kd
	Fn364(m, b+11168, l1, b+5968)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = pu
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Ke
	ev = base.I32_wrap_i64(pu)
	if ev < 6 {
		goto B
	}
	Ym = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.B2i32(ev == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Ym) == 0) != 0 {
		goto B
	}
	if ev|128 == 195 {
		goto B
	}
	pv = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = pv
	pw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = pw
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = Kg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = pw
	Fn660(m, b+11168, b+5952, b+5936)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Ki
fX:
	px = 4681981645081804800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = px
	py = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = py
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = py
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = Km
	Fn897(m, b+11168, b+5920, b+5904)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = pz
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Kn
	ew = base.I32_wrap_i64(pz)
	if ew < 6 {
		goto C
	}
	Yn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if base.B2i32(ew == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Yn) == 0) != 0 {
		goto C
	}
	if ew|128 == 195 {
		goto C
	}
	pA = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = pA
	pB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = pB
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = Kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = pA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = pB
	Fn660(m, b+11168, b+5888, b+5872)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Kq
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Kr
fY:
	pC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = pC
	Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = Kv
	pD = 4681135021128417280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = pC
	Fn897(m, b+8832, b+5856, b+5840)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	if 33030144 <= uint32(b+11168) {
		goto a0
	}
	yc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(yc-(b+11168)) < 131073 {
		goto a0
	}
	Fn474(m, b+11168)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
a0:
	h2 = e + l1
	Yo = *(*float64)(unsafe.Add(a, uint32(h2)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Yo
	pE = int64(*(*uint8)(unsafe.Add(a, uint32(h2)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = pE
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = Kw
	Fn2110(m, b+11136, b+5824, 86240, 1089720)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = KC
	Fn1300(m, b+11120, b+5808, b+5792, b+5776)
	a = m.M
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = KE
	goto dp
B:
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Kk
	goto fX
C:
	Ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Ks
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Kt
	goto fY
dq:
	yi = Fn2003(m, h4, h3)
	a = m.M
	a3 = yi
	goto dr
n:
	dF = pF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto aE
ds:
	if base.F64_ge(r, float64(0)) == 0 {
		goto fZ
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
fZ:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto a1
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto a1
	}
	h7 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
f0:
	dF = base.I64_extend_i32_u(h7) | -2212217395085312
	goto aE
dt:
	pI = 9221120237041090560
	goto du
a1:
	yj = 0
	h5 = Fn1981(m, yj, 4)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, _consts[56]))
	ey = h5 + yk
	pJ = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = pJ
	*(*int32)(unsafe.Add(a, uint32(ey))) = base.F64_lt(r, float64(0))
	if uint64(pJ) < 4294967296 {
		goto f1
	}
	h6 = 2
f2:
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = h6
	h7 = h5
	goto f0
f1:
	h6 = 1
	goto f2
dv:
	pK = -2243003720663040
	goto dw
o:
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = KS
	goto dx
dy:
	yy = Fn2003(m, ia, h9)
	a = m.M
	a4 = yy
	goto dz
p:
	dG = pW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto aG
dA:
	if base.F64_ge(s, float64(0)) == 0 {
		goto f3
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto p
	}
f3:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto a2
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto a2
	}
	id = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
f4:
	dG = base.I64_extend_i32_u(id) | -2212217395085312
	goto aG
dB:
	pZ = 9221120237041090560
	goto dC
a2:
	yz = 0
	ib = Fn1981(m, yz, 4)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, _consts[56]))
	eB = ib + yA
	p0 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = p0
	*(*int32)(unsafe.Add(a, uint32(eB))) = base.F64_lt(s, float64(0))
	if uint64(p0) < 4294967296 {
		goto f5
	}
	ic = 2
f6:
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ic
	id = ib
	goto f4
f5:
	ic = 1
	goto f6
dD:
	p1 = -2243003720663040
	goto dE
dF:
	yG = Fn2003(m, ih, ig)
	a = m.M
	a5 = yG
	goto dG
q:
	dH = p3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aH
dH:
	if base.F64_ge(t, float64(0)) == 0 {
		goto f7
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto q
	}
f7:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto a3
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto a3
	}
	ik = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
f8:
	dH = base.I64_extend_i32_u(ik) | -2212217395085312
	goto aH
dI:
	p6 = 9221120237041090560
	goto dJ
a3:
	yH = 0
	ii = Fn1981(m, yH, 4)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, _consts[56]))
	eD = ii + yI
	p7 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = p7
	*(*int32)(unsafe.Add(a, uint32(eD))) = base.F64_lt(t, float64(0))
	if uint64(p7) < 4294967296 {
		goto f9
	}
	ij = 2
ga:
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = ij
	ik = ii
	goto f8
f9:
	ij = 1
	goto ga
dK:
	p8 = -2243003720663040
	goto dL
aI:
	yP = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if yP == 1 {
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 4656510908468559872
gc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	Yv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	wt = base.F64_add(Yv, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = wt
	wu = wt
	im = 1
gd:
	yR = 4
	in = int32(*(*uint8)(unsafe.Add(a, _consts[491])))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(in<<1)+uint32(_consts[52]))))
	eE = in * 12
	bV = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[53])))
	yS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[54])))
	if uint32(yS) <= uint32(bV) {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[53]))) = bV + io
	yT = *(*int32)(unsafe.Add(a, _consts[55]))
	yU = 7
	*(*uint8)(unsafe.Add(a, uint32(yT+int32(uint32(bV)>>4)))) = uint8(yU)
	bW = bV
gf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(bW)
	yW = 0
	yX = *(*int32)(unsafe.Add(a, _consts[56]))
	bX = yX + bW
	*(*uint16)(unsafe.Add(a, uint32(bX)+2)) = uint16(yR)
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(yW)
	*(*int64)(unsafe.Add(a, uint32(bX)+4)) = 65536
	ip = bW + 16
	iq = 2147483647
	if uint32(ip) < uint32(iq) {
		goto gg
	}
	ir = iq
gh:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ir
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Lp
	Yx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	j = e + base.I32_trunc_sat_f64_u(Yx)
	yY = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(yY)
	yZ = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(yZ)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(im)
	gL = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gL
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = gL
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = gL
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = wu
	y0 = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(y0)
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[604])))
	if is != 0 {
		goto gi
	}
	y1 = 0
	y2 = m.G0
	W = y2 - 32
	m.G0 = W
	y3 = *(*int32)(unsafe.Add(a, _consts[56]))
	a6 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[605])))
	eF = Fn2071(m, a6, a6)
	a = m.M
	it = a6 << 3
	if it == y1 {
		goto gj
	}
	eG = *(*int32)(unsafe.Add(a, _consts[56]))
	y4 = *(*int32)(unsafe.Add(a, uint32(eG+eF)+4))
	base.MemoryCopy(m, eG+y4, eG+105488, it)
gj:
	if a6 < 1 {
		goto gk
	}
	y5 = 0
	y6 = *(*int32)(unsafe.Add(a, _consts[56]))
	eH = 105488
	eI = y5
	eJ = y6
gl:
	qf = *(*int64)(unsafe.Add(a, uint32(eJ+eH)))
	if qf&-8796093022208 != -1618481116086272 {
		iu = eJ
		goto gm
	}
	y7 = Fn2080(m, base.I32_wrap_i64(qf))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(W)+16)) = base.F64_convert_i32_u(y7)
	qg = 72
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = qg
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = qg
	Lq = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = Lq
	Fn2077(m, eF, eI, W)
	a = m.M
	y8 = *(*int32)(unsafe.Add(a, _consts[56]))
	iu = y8
gm:
	iv = eI + 1
	if a6 != iv {
		eH = eH + 8
		eI = iv
		eJ = iu
		goto gl
	}
gk:
	m.G0 = W + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = base.F64_convert_i32_u(eF)
	qh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = qh
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = Lt
	Fn1003(m, b+11168, b+5344, 1061568, b+5328)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
gn:
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Lv
	goto dO
dN:
	if qa == 0 {
		goto aJ
	}
	Li = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = Lj
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	if gK != 1 {
		goto gp
	}
	wr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	ws = float64(0)
	bU = base.F64_gt(wr, ws) | base.F64_lt(wr, ws)
D:
	if bU == 0 {
		goto aJ
	}
	goto aI
gp:
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	if gK&-129 == 67 {
		yM = 0
		yN = *(*int32)(unsafe.Add(a, _consts[56]))
		yO = *(*int32)(unsafe.Add(a, uint32(yN+base.I32_trunc_sat_f64_u(hg))))
		bU = base.B2i32(yO != yM)
		goto D
	}
	if gK == 4 {
		bU = base.F64_ne(hg, float64(0))
		goto D
	}
	bU = base.B2i32(base.I32_trunc_sat_f64_u(hg) != 0)
	goto D
gq:
	qc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = qc
	qd = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = qc
	Ll = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = Lm
	Fn611(m, b+11168, b+5376, b+5360)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = qe
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Ln
	Yw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	wu = Yw
	im = base.I32_wrap_i64(qe)
	goto gd
gb:
	qb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = qb
	Lk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Lk
	if qb != 1 {
		goto gq
	}
	goto gc
ge:
	yV = Fn2003(m, io, 7)
	a = m.M
	bW = yV
	goto gf
gg:
	ir = ip
	goto gh
gi:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(is)
	goto gn
r:
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = LD
	goto dP
s:
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = LW
	goto dQ
t:
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Mk
	goto dR
dS:
	zw = Fn2003(m, ix, 7)
	a = m.M
	bZ = zw
	goto dT
dU:
	iA = iy
	goto dV
dW:
	*(*uint16)(unsafe.Add(a, uint32(aq)+6)) = uint16(iB)
	goto d1
d2:
	zP = Fn2003(m, iG, 7)
	a = m.M
	b2 = zP
	goto d3
d4:
	iJ = iH
	goto d5
d6:
	zW = Fn2003(m, iL, 7)
	a = m.M
	b5 = zW
	goto d7
d8:
	iO = iM
	goto d9
ea:
	z3 = Fn2003(m, iQ, 7)
	a = m.M
	b8 = z3
	goto eb
ec:
	iT = iR
	goto ed
ee:
	Aa = Fn2003(m, iV, 7)
	a = m.M
	cb = Aa
	goto ef
eg:
	iY = iW
	goto eh
ei:
	Ah = Fn2003(m, i0, 7)
	a = m.M
	ce = Ah
	goto ej
ek:
	i3 = i1
	goto el
em:
	Ao = Fn2003(m, i5, 7)
	a = m.M
	ch = Ao
	goto en
eo:
	i8 = i6
	goto ep
eq:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(i9)
	goto ev
ew:
	AF = Fn2003(m, je, 7)
	a = m.M
	ck = AF
	goto ex
ey:
	jh = jf
	goto ez
eA:
	AM = Fn2003(m, jj, 7)
	a = m.M
	cn = AM
	goto eB
eC:
	jm = jk
	goto eD
eE:
	AT = Fn2003(m, jo, 7)
	a = m.M
	cq = AT
	goto eF
eG:
	jr = jp
	goto eH
eI:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(js)
	goto eN
eO:
	A9 = Fn2003(m, jx, 72)
	a = m.M
	ba = A9
	goto eP
eQ:
	Be = Fn2003(m, jC, 72)
	a = m.M
	bb = Be
	goto eR
eS:
	Bj = Fn2003(m, jH, 72)
	a = m.M
	bc = Bj
	goto eT
eU:
	BA = Fn2003(m, jL, 7)
	a = m.M
	cz = BA
	goto eV
eW:
	jO = jM
	goto eX
eY:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(jP)
	goto e3
e4:
	BR = Fn2003(m, jU, 7)
	a = m.M
	cC = BR
	goto e5
e6:
	jX = jV
	goto e7
e8:
	*(*uint16)(unsafe.Add(a, uint32(aK)+6)) = uint16(jY)
	goto fd
fe:
	B8 = Fn2003(m, j3, 7)
	a = m.M
	cF = B8
	goto ff
fg:
	j6 = j4
	goto fh
fi:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j7)
	goto fn
gr:
	Fn2001(m, 42, 72808)
	a = m.M
	Fi = m.ExcPending
	if Fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	Fn2001(m, 42, 73624)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = NP
	Fn1308(m, b+11168, b+4208)
	a = m.M
	Cs = m.ExcPending
	if Cs != 0 {
		goto a
	}
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = NR
	goto fr
aP:
	if cI != 72 {
		goto gt
	}
	if base.F64_gt(aF, float64(-1)) == 0 {
		goto a4
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) == 0 {
		goto a4
	}
	ar = base.I32_trunc_sat_f64_u(aF)
gu:
	if 2147483646 < uint32(ar) {
		goto a5
	}
	if base.F64_ne(aF, base.F64_convert_i32_u(ar)) != 0 {
		goto a5
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(Cv) <= uint32(ar) {
		goto E
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if uint32(Cw) <= uint32(ar) {
		goto E
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(e+Cx+ar<<3)))
	if aC == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(aC) {
		goto gv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = aC
F:
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = rp
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Og
	if base.I32_wrap_i64(rp) != 0 {
		goto gw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = base.F64_convert_i32_u(fu)
	rq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = rq
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Oh
	Fn1095(m, b+11168, b+4064, ar)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Oj
gw:
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Ol
G:
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = On
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dI
	Oo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Op
	CC = 4
	kd = int32(*(*uint8)(unsafe.Add(a, _consts[491])))
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(kd<<1)+uint32(_consts[52]))))
	fv = kd * 12
	cJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[53])))
	CD = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[54])))
	if uint32(CD) <= uint32(cJ) {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[53]))) = cJ + ke
	CE = *(*int32)(unsafe.Add(a, _consts[55]))
	CF = 7
	*(*uint8)(unsafe.Add(a, uint32(CE+int32(uint32(cJ)>>4)))) = uint8(CF)
	cK = cJ
gy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(cK)
	CH = 0
	CI = *(*int32)(unsafe.Add(a, _consts[56]))
	cL = CI + cK
	*(*uint16)(unsafe.Add(a, uint32(cL)+2)) = uint16(CC)
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(CH)
	*(*int64)(unsafe.Add(a, uint32(cL)+4)) = 65536
	kf = cK + 16
	kg = 2147483647
	if uint32(kf) < uint32(kg) {
		goto gz
	}
	kh = kg
gA:
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = kh
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Or
	Zg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	l = e + base.I32_trunc_sat_f64_u(Zg)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4680024514384363520
	CJ = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(CJ)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4680034959744827392
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 4681820566628335616
	CK = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(CK)
	Zh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = Zh
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(Os)
	CL = 4
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(CL)
	ki = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[623])))
	if ki != 0 {
		goto gB
	}
	CM = 0
	CN = m.G0
	af = CN - 32
	m.G0 = af
	CO = *(*int32)(unsafe.Add(a, _consts[56]))
	bg = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[624])))
	fw = Fn2071(m, bg, bg)
	a = m.M
	kj = bg << 3
	if kj == CM {
		goto gC
	}
	fx = *(*int32)(unsafe.Add(a, _consts[56]))
	CP = *(*int32)(unsafe.Add(a, uint32(fx+fw)+4))
	base.MemoryCopy(m, fx+CP, fx+105992, kj)
gC:
	if bg < 1 {
		goto gD
	}
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[56]))
	fy = 105992
	fz = CQ
	fA = CR
gE:
	rr = *(*int64)(unsafe.Add(a, uint32(fA+fy)))
	if rr&-8796093022208 != -1618481116086272 {
		kk = fA
		goto gF
	}
	CS = Fn2080(m, base.I32_wrap_i64(rr))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(af)+16)) = base.F64_convert_i32_u(CS)
	rs = 72
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = rs
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = rs
	Ot = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(af))) = Ot
	Fn2077(m, fw, fz, af)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, _consts[56]))
	kk = CT
gF:
	kl = fz + 1
	if bg != kl {
		fy = fy + 8
		fz = kl
		fA = kk
		goto gE
	}
gD:
	m.G0 = af + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = base.F64_convert_i32_u(fw)
	rt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = rt
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Ow
	Fn1003(m, b+11168, b+4048, 1062000, b+4032)
	a = m.M
	CU = m.ExcPending
	if CU != 0 {
		goto a
	}
gG:
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = ru
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if Ox&4294967167 != 67 {
		goto gH
	}
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = OD
	Fn727(m, b+11168, b+3824, 86672, b+3808, 1062072, 1)
	a = m.M
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = OF
gI:
	Pf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = Pk
	Fn2110(m, b+11168, b+3792, 91176, 1232640)
	a = m.M
	C7 = m.ExcPending
	if C7 != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = rF
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Pl
	rG = rF & 4294967295
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if C8 != 1 {
		goto gJ
	}
	kp = base.I32_wrap_i64(rG)
	switch kp + -72 {
	case 0:
		goto gK
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto gL
	case 9:
		goto gM
	default:
	}
	if kp == 0 {
		goto gN
	}
gL:
	rN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = rN
	rO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = rO
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Px = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Px
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Pw
	Fn659(m, b+11168, b+3568, b+3552, b+3536)
	a = m.M
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Pz
a6:
	PN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = PO
	Fn2110(m, b+11168, b+3520, 91304, 1232712)
	a = m.M
	Do = m.ExcPending
	if Do != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = rU
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = PP
	kF = base.I32_wrap_i64(rU)
	switch kF + -72 {
	case 0:
		goto gO
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto gP
	case 9:
		goto gQ
	default:
	}
	if kF == 0 {
		goto gr
	}
gP:
	rZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = rZ
	r0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = r0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	P4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = P4
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = P3
	Fn659(m, b+11168, b+3408, b+3392, b+3376)
	a = m.M
	Dx = m.ExcPending
	if Dx != 0 {
		goto a
	}
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = P6
H:
	kV = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(kV<<1)+uint32(_consts[52]))))
	fK = kV * 12
	cW = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[53])))
	Dy = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[54])))
	if uint32(Dy) <= uint32(cW) {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[53]))) = cW + kW
	Dz = *(*int32)(unsafe.Add(a, _consts[55]))
	DA = 72
	*(*uint8)(unsafe.Add(a, uint32(Dz+int32(uint32(cW)>>4)))) = uint8(DA)
	bm = cW
gS:
	DC = 0
	kX = *(*int32)(unsafe.Add(a, _consts[56]))
	cX = kX + bm
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = DC
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = 4
	kY = bm + 16
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = kY
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	base.MemoryFill(m, kX+kY, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+bm))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(bm)
	r1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = r1
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = P9
	Fn244(m, b+11168, l1, b+3360, b+3344)
	a = m.M
	DD = m.ExcPending
	if DD != 0 {
		goto a
	}
	Qa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Qb
	Fn2110(m, b+11168, b+3328, 88432, 1232784)
	a = m.M
	DE = m.ExcPending
	if DE != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = r2
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Qc
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Qd
	Fn1320(m, b+11168, b+3312, b+3296)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if aj == 0 {
		goto a7
	}
	if aj != 7 {
		goto gT
	}
	Zs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if base.I32_trunc_sat_f64_u(Zs) == 0 {
		goto a7
	}
gT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aE
	Qe = int64(*(*uint8)(unsafe.Add(a, uint32(d)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Qe
	Zt = *(*float64)(unsafe.Add(a, uint32(d)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Zt
	Qf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Qg
	Fn364(m, b+11168, l1, b+3280)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Qi
	if 33030144 <= uint32(b+11168) {
		goto a8
	}
	DH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(DH-(b+11168)) < 131073 {
		goto a8
	}
	Fn474(m, b+11168)
	a = m.M
	DI = m.ExcPending
	if DI != 0 {
		goto a
	}
a8:
	Zu = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Zu
	r4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = r4
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Qj
	Fn2110(m, b+11136, b+3264, 86240, 1089864)
	a = m.M
	DJ = m.ExcPending
	if DJ != 0 {
		goto a
	}
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Qp
	Fn1300(m, b+11120, b+3248, b+3232, b+3216)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Qr
	Qs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Qs
	Zv = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Zv
	DL = base.B2i32(aj&4294967295 != 72)
	if aj&4294967295 != 72 {
		goto gU
	}
	kZ = 72
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[52]))))
	fL = ae * 12
	cY = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[53])))
	DM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[54])))
	if uint32(DM) <= uint32(cY) {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[53]))) = cY + k0
	DN = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(DN+int32(uint32(cY)>>4)))) = uint8(kZ)
	as = cY
gW:
	cZ = e + as
	r5 = 3
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = r5
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = as + 16
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Qu
	k1 = b + 3104
	u = *(*float64)(unsafe.Add(a, uint32(k1)))
	r6 = *(*int64)(unsafe.Add(a, uint32(k1)+8))
	r7 = r6 + -1
	if uint64(r5) < uint64(r7) {
		goto I
	}
	switch base.I32_wrap_i64(r7) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto gX
	}
	r8 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(r8) {
		goto gY
	}
	r9 = r8
gZ:
	dJ = r9
a9:
	DR = 0
	DS = *(*int32)(unsafe.Add(a, _consts[56]))
	k5 = DS + as
	*(*int32)(unsafe.Add(a, uint32(k5))) = 1
	if dJ == 0 {
		goto g0
	}
	sb = dJ
g1:
	*(*int64)(unsafe.Add(a, uint32(k5+DR)+16)) = sb
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = Qw
	k6 = b + 3088
	v = *(*float64)(unsafe.Add(a, uint32(k6)))
	sc = *(*int64)(unsafe.Add(a, uint32(k6)+8))
	sd = sc + -1
	if 3 < uint64(sd) {
		goto J
	}
	switch base.I32_wrap_i64(sd) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto g2
	}
	se = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(se) {
		goto g3
	}
	sf = se
g4:
	dK = sf
ba:
	DV = *(*int32)(unsafe.Add(a, _consts[56]))
	la = DV + as
	*(*int32)(unsafe.Add(a, uint32(la))) = 2
	if dK == 0 {
		goto g5
	}
	sh = dK
g6:
	*(*int64)(unsafe.Add(a, uint32(la+8)+16)) = sh
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Qy
	lb = b + 3072
	w = *(*float64)(unsafe.Add(a, uint32(lb)))
	si = *(*int64)(unsafe.Add(a, uint32(lb)+8))
	sj = si + -1
	if 3 < uint64(sj) {
		goto K
	}
	switch base.I32_wrap_i64(sj) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto g7
	}
	sk = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(sk) {
		goto g8
	}
	sl = sk
g9:
	dL = sl
bb:
	DY = *(*int32)(unsafe.Add(a, _consts[56]))
	lf = DY + as
	*(*int32)(unsafe.Add(a, uint32(lf))) = 3
	if dL == 0 {
		goto ha
	}
	sn = dL
hb:
	*(*int64)(unsafe.Add(a, uint32(lf+16)+16)) = sn
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = base.F64_convert_i32_u(as)
	so = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = so
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = so
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = QB
	Fn669(m, b+11168, b+3056, b+3040)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
hc:
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = gR
	QL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = QL
	if 1 < uint64(gR+-1) {
		goto hd
	}
	wE = *(*float64)(unsafe.Add(a, uint32(l4)))
	wF = float64(0)
	if base.F64_gt(wE, wF)|base.F64_lt(wE, wF) == 1 {
		goto bc
	}
L:
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if Rm&4294967167 != 67 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aE
	Rn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Rn
	ZA = *(*float64)(unsafe.Add(a, uint32(d)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = ZA
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Rp
	Fn364(m, b+11168, l1, b+2752)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Rr
	if 33030144 <= uint32(b+11168) {
		goto be
	}
	Er = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Er-(b+11168)) < 131073 {
		goto be
	}
	Fn474(m, b+11168)
	a = m.M
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
be:
	ZB = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ZB
	sR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = sR
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Rs
	Fn2110(m, b+11136, b+2736, 86240, 1089864)
	a = m.M
	Et = m.ExcPending
	if Et != 0 {
		goto a
	}
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Ry
	Fn1300(m, b+8640, b+2720, b+2704, b+2688)
	a = m.M
	Eu = m.ExcPending
	if Eu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aE
	Rz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Rz
	ZC = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = ZC
	if aj&4294967295 != 72 {
		goto he
	}
	lx = 72
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[52]))))
	fU = ae * 12
	c3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[53])))
	Ev = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[54])))
	if uint32(Ev) <= uint32(c3) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[53]))) = c3 + ly
	Ew = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(Ew+int32(uint32(c3)>>4)))) = uint8(lx)
	au = c3
hg:
	c4 = e + au
	sS = 3
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = sS
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = au + 16
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = RB
	lz = b + 2576
	A = *(*float64)(unsafe.Add(a, uint32(lz)))
	sT = *(*int64)(unsafe.Add(a, uint32(lz)+8))
	sU = sT + -1
	if uint64(sS) < uint64(sU) {
		goto M
	}
	switch base.I32_wrap_i64(sU) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto hh
	}
	sV = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(sV) {
		goto hi
	}
	sW = sV
hj:
	dP = sW
bf:
	EA = 0
	EB = *(*int32)(unsafe.Add(a, _consts[56]))
	lD = EB + au
	*(*int32)(unsafe.Add(a, uint32(lD))) = 1
	if dP == 0 {
		goto hk
	}
	sY = dP
hl:
	*(*int64)(unsafe.Add(a, uint32(lD+EA)+16)) = sY
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = RD
	lE = b + 2560
	B = *(*float64)(unsafe.Add(a, uint32(lE)))
	sZ = *(*int64)(unsafe.Add(a, uint32(lE)+8))
	s0 = sZ + -1
	if 3 < uint64(s0) {
		goto N
	}
	switch base.I32_wrap_i64(s0) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto hm
	}
	s1 = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(s1) {
		goto hn
	}
	s2 = s1
ho:
	dQ = s2
bg:
	EE = *(*int32)(unsafe.Add(a, _consts[56]))
	lI = EE + au
	*(*int32)(unsafe.Add(a, uint32(lI))) = 2
	if dQ == 0 {
		goto hp
	}
	s4 = dQ
hq:
	*(*int64)(unsafe.Add(a, uint32(lI+8)+16)) = s4
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = RF
	lJ = b + 2544
	C = *(*float64)(unsafe.Add(a, uint32(lJ)))
	s5 = *(*int64)(unsafe.Add(a, uint32(lJ)+8))
	s6 = s5 + -1
	if 3 < uint64(s6) {
		goto O
	}
	switch base.I32_wrap_i64(s6) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto hr
	}
	s7 = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(s7) {
		goto hs
	}
	s8 = s7
ht:
	dR = s8
bh:
	EH = *(*int32)(unsafe.Add(a, _consts[56]))
	lN = EH + au
	*(*int32)(unsafe.Add(a, uint32(lN))) = 3
	if dR == 0 {
		goto hu
	}
	ta = dR
hv:
	*(*int64)(unsafe.Add(a, uint32(lN+16)+16)) = ta
	*(*int32)(unsafe.Add(a, uint32(c4))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = base.F64_convert_i32_u(au)
	tb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = tb
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = tb
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = RI
	Fn669(m, b+11168, b+2528, b+2512)
	a = m.M
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = RK
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = 2
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	te = RV & 4294967167
	if te == 67 {
		goto hw
	}
	wI = float64(0)
hx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = wI
	if te != 67 {
		goto hy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aE
	RW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = RW
	ZD = *(*float64)(unsafe.Add(a, uint32(d)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ZD
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = RY
	Fn364(m, b+11168, l1, b+2496)
	a = m.M
	EL = m.ExcPending
	if EL != 0 {
		goto a
	}
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = R0
	if 33030144 <= uint32(b+11168) {
		goto bi
	}
	EM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(EM-(b+11168)) < 131073 {
		goto bi
	}
	Fn474(m, b+11168)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
bi:
	ZE = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ZE
	tf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tf
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = R1
	Fn2110(m, b+11136, b+2480, 86240, 1089864)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = R7
	Fn1300(m, b+11120, b+2464, b+2448, b+2432)
	a = m.M
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = R9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aE
	Sa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = Sa
	ZF = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ZF
	if aj&4294967295 != 72 {
		goto hz
	}
	lO = 72
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[52]))))
	fY = ae * 12
	c5 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[53])))
	EQ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[54])))
	if uint32(EQ) <= uint32(c5) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[53]))) = c5 + lP
	ER = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(ER+int32(uint32(c5)>>4)))) = uint8(lO)
	av = c5
hB:
	c6 = e + av
	tg = 3
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = tg
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = av + 16
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Sc
	lQ = b + 2320
	D = *(*float64)(unsafe.Add(a, uint32(lQ)))
	th = *(*int64)(unsafe.Add(a, uint32(lQ)+8))
	ti = th + -1
	if uint64(tg) < uint64(ti) {
		goto P
	}
	switch base.I32_wrap_i64(ti) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto hC
	}
	tj = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(tj) {
		goto hD
	}
	tk = tj
hE:
	dS = tk
bj:
	EV = 0
	EW = *(*int32)(unsafe.Add(a, _consts[56]))
	lU = EW + av
	*(*int32)(unsafe.Add(a, uint32(lU))) = 1
	if dS == 0 {
		goto hF
	}
	tm = dS
hG:
	*(*int64)(unsafe.Add(a, uint32(lU+EV)+16)) = tm
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Se
	lV = b + 2304
	E = *(*float64)(unsafe.Add(a, uint32(lV)))
	tn = *(*int64)(unsafe.Add(a, uint32(lV)+8))
	to = tn + -1
	if 3 < uint64(to) {
		goto Q
	}
	switch base.I32_wrap_i64(to) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto hH
	}
	tp = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(tp) {
		goto hI
	}
	tq = tp
hJ:
	dT = tq
bk:
	EZ = *(*int32)(unsafe.Add(a, _consts[56]))
	lZ = EZ + av
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 2
	if dT == 0 {
		goto hK
	}
	ts = dT
hL:
	*(*int64)(unsafe.Add(a, uint32(lZ+8)+16)) = ts
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Sg
	l8 = b + 2288
	F = *(*float64)(unsafe.Add(a, uint32(l8)))
	tt = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	tu = tt + -1
	if 3 < uint64(tu) {
		goto R
	}
	switch base.I32_wrap_i64(tu) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto hM
	}
	tv = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(tv) {
		goto hN
	}
	tw = tv
hO:
	dU = tw
bl:
	E2 = *(*int32)(unsafe.Add(a, _consts[56]))
	mc = E2 + av
	*(*int32)(unsafe.Add(a, uint32(mc))) = 3
	if dU == 0 {
		goto hP
	}
	ty = dU
hQ:
	*(*int64)(unsafe.Add(a, uint32(mc+16)+16)) = ty
	*(*int32)(unsafe.Add(a, uint32(c6))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = base.F64_convert_i32_u(av)
	tz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = tz
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Sj
	Fn669(m, b+11168, b+2272, b+2256)
	a = m.M
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Sl
hR:
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Sx
hy:
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = SB
	Fn226(m, b+11168, l1, b+2240, b+2224)
	a = m.M
	E6 = m.ExcPending
	if E6 != 0 {
		goto a
	}
	if aj&4294967295 != 72 {
		goto hS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aE
	SC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = SC
	ZG = *(*float64)(unsafe.Add(a, uint32(d)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ZG
	md = 72
	me = int32(*(*uint16)(unsafe.Add(a, uint32(kb<<1)+uint32(_consts[52]))))
	f2 = kb * 12
	c7 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[53])))
	E7 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[54])))
	if uint32(E7) <= uint32(c7) {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[53]))) = c7 + me
	E8 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(E8+int32(uint32(c7)>>4)))) = uint8(md)
	bn = c7
hU:
	c8 = e + bn
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bn + 16
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = SE
	mf = b + 2144
	G = *(*float64)(unsafe.Add(a, uint32(mf)))
	tE = *(*int64)(unsafe.Add(a, uint32(mf)+8))
	tF = tE + -1
	if 3 < uint64(tF) {
		goto S
	}
	switch base.I32_wrap_i64(tF) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto hV
	}
	tG = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(tG) {
		goto hW
	}
	tH = tG
hX:
	dV = tH
bm:
	Fc = 0
	Fd = *(*int32)(unsafe.Add(a, _consts[56]))
	mj = Fd + bn
	*(*int32)(unsafe.Add(a, uint32(mj))) = 1
	if dV == 0 {
		goto hY
	}
	tJ = dV
hZ:
	*(*int64)(unsafe.Add(a, uint32(mj+Fc)+16)) = tJ
	*(*int32)(unsafe.Add(a, uint32(c8))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = base.F64_convert_i32_u(bn)
	tK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = tK
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = SH
	Fn669(m, b+11168, b+2128, b+2112)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = SI
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = SJ
h0:
	SP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = SQ
	ZI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	aF = base.F64_add(ZI, float64(1))
	goto fp
aO:
	NU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = NX
	Ct = Fn2105(m, b+4192, b+4176)
	a = m.M
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
	if Ct != -1 {
		goto aN
	}
	goto aP
E:
	ro = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = ro
	goto F
gt:
	if cI&-129 != 67 {
		goto h1
	}
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = N7
	Fn697(m, b+11168, b+4128, b+4112)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = N9
	goto G
a4:
	if base.F64_gt(aF, float64(0)) != 0 {
		goto h2
	}
	kc = 0
h3:
	ar = kc
	goto gu
h2:
	kc = -1
	goto h3
a5:
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = N1
	Fn1301(m, b+11168, b+4096, b+4080)
	a = m.M
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = N3
	goto G
gv:
	if aC&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto F
h1:
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Od
	Fn1301(m, b+11168, b+4160, b+4144)
	a = m.M
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Of
	goto G
gx:
	CG = Fn2003(m, ke, 7)
	a = m.M
	cK = CG
	goto gy
gz:
	kh = kf
	goto gA
gB:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ki)
	goto gG
gH:
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = OH
	Fn2110(m, b+11168, b+4016, 86656, 1232280)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
	Zi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = OI
	*(*float64)(unsafe.Add(a, uint32(l7))) = Zi
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = OM
	Fn727(m, b+11168, b+4000, 86672, b+3984, 1062144, 1)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = OQ
	Fn2110(m, b+11168, b+3968, 76840, 1232352)
	a = m.M
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if OR&4294967167 != 67 {
		goto h4
	}
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = OT
	Fn2110(m, b+8784, b+3952, 76840, 1232424)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = OV
h5:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ry
	OW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = OX
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ry
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = rx
	Fn727(m, b+11168, b+3936, 76840, b+3920, 1062216, 1)
	a = m.M
	C0 = m.ExcPending
	if C0 != 0 {
		goto a
	}
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = O1
	Fn2110(m, b+8768, b+3904, 76752, 1232496)
	a = m.M
	C1 = m.ExcPending
	if C1 != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	if rz == 0 {
		goto h6
	}
	if rz != 7 {
		goto bn
	}
	Zj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if base.I32_trunc_sat_f64_u(Zj) != 0 {
		goto bn
	}
h6:
	rA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = rA
h7:
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = rE
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = Pc
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = rD
	Fn727(m, b+11168, b+3856, 76752, b+3840, 1062288, 1)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Pe
	goto gI
h4:
	rw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = rw
	goto h5
bn:
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = O3
	Fn2110(m, b+8752, b+3888, 76752, 1232568)
	a = m.M
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = O5
	km = b + 3872
	kn = 76768
	ko = 15
	rB = *(*int64)(unsafe.Add(a, uint32(km)+8))
	if rB&-129 == 67 {
		goto h8
	}
	bh = 0
c:
	if bh != 0 {
		goto h9
	}
	wy = float64(0)
ia:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = wy
	rC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = rC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = rC
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Pa
	goto h7
h8:
	Zk = *(*float64)(unsafe.Add(a, uint32(km)))
	fB = base.I32_trunc_sat_f64_u(Zk)
	if kn == fB {
		bh = 1
		goto c
	}
	C3 = 0
	fC = *(*int32)(unsafe.Add(a, _consts[56]))
	fD = fC + fB
	C4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if C4 != ko {
		goto ib
	}
	if rB == 195 {
		goto ic
	}
	C5 = Fn2091(m, kn, fB, ko)
	a = m.M
	bh = C5
	goto c
ib:
	bh = C3
	goto c
ic:
	O6 = *(*int64)(unsafe.Add(a, uint32(fD+4)))
	O7 = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[642])))
	O8 = *(*int64)(unsafe.Add(a, uint32(fD+11)))
	O9 = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[643])))
	bh = base.B2i32(O6 == O7) & base.B2i32(O8 == O9)
	goto c
h9:
	wy = float64(76768)
	goto ia
gN:
	Fn2001(m, 42, 72808)
	a = m.M
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	if rG != 0 {
		goto id
	}
	Fn2001(m, 42, 72808)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	rL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = rL
	rM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = rL
	Fn749(m, b+11152, b+3664)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.F64_gt(bx, float64(-1)) == 0 {
		goto bo
	}
	if base.F64_lt(bx, float64(4.294967296e+09)) == 0 {
		goto bo
	}
	cN = base.I32_trunc_sat_f64_u(bx)
ie:
	if base.F64_ne(bx, base.F64_convert_i32_u(cN)) != 0 {
		goto bp
	}
	Zn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	ks = e + base.I32_trunc_sat_f64_u(Zn)
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if kt != -1 {
		kC = kt
		goto ig
	}
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Ps
	ku = b + 3648
	Db = 0
	kv = *(*int32)(unsafe.Add(a, _consts[56]))
	Zo = *(*float64)(unsafe.Add(a, uint32(ku)))
	cO = kv + base.I32_trunc_sat_f64_u(Zo)
	Dc = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	kw = Dc - cP + kv
	Dd = *(*int32)(unsafe.Add(a, uint32(kw)))
	if Dd&2147483647 == 2147483646 {
		kA = Db
		goto bq
	}
	ea = float64(0)
	cQ = *(*int32)(unsafe.Add(a, uint32(kw+-4)))
	if cQ < 0 {
		al = ea
		goto d
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cO)))
	if -1 < kx {
		fG = kx
		goto br
	}
	Pt = *(*int64)(unsafe.Add(a, uint32(ku)+8))
	bi = base.I32_wrap_i64(Pt)
	if 83 <= bi {
		goto ih
	}
	bj = 1
T:
	fE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if -1 < fE {
		goto ii
	}
	if cQ < cP {
		al = ea
		goto d
	}
	eb = base.F64_floor(base.F64_div(base.F64_convert_i32_s(cQ-cP), base.F64_convert_i32_u(bj)))
	if base.F64_gt(eb, float64(-2.147483649e+09)) == 0 {
		goto bs
	}
	if base.F64_lt(eb, float64(2.147483648e+09)) == 0 {
		goto bs
	}
	fF = base.I32_trunc_sat_f64_s(eb)
ij:
	if fF < 0 {
		al = ea
		goto d
	}
	fG = fF
br:
	al = base.F64_convert_i32_u(fG)
d:
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto bt
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto bt
	}
	kB = base.I32_trunc_sat_f64_s(al)
ik:
	kC = kB
ig:
	if uint32(kC) <= uint32(cN) {
		goto bp
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto il
	}
	kE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
im:
	*(*uint8)(unsafe.Add(a, uint32(e+Dg+cN)+4)) = uint8(kE)
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = 0
	goto a6
gK:
	Zl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.F64_gt(bw, float64(-1)) == 0 {
		goto bu
	}
	if base.F64_lt(bw, float64(4.294967296e+09)) == 0 {
		goto bu
	}
	cM = base.I32_trunc_sat_f64_u(bw)
in:
	if 2147483646 < uint32(cM) {
		goto bv
	}
	if base.F64_ne(bw, base.F64_convert_i32_u(cM)) != 0 {
		goto bv
	}
	gO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = gO
	rH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = gO
	Fn2077(m, base.I32_trunc_sat_f64_u(Zl), cM, b+3584)
	a = m.M
	rK = gO
	wz = float64(0)
io:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = rK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = wz
	goto a6
bu:
	if base.F64_gt(bw, float64(0)) != 0 {
		goto ip
	}
	kq = 0
iq:
	cM = kq
	goto in
ip:
	kq = -1
	goto iq
bv:
	rI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = rI
	rJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = rJ
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Pp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = Pp
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Po
	Fn659(m, b+11168, b+3632, b+3616, b+3600)
	a = m.M
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	Zm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	rK = Pq
	wz = Zm
	goto io
bo:
	if base.F64_gt(bx, float64(0)) != 0 {
		goto ir
	}
	kr = 0
is:
	cN = kr
	goto ie
ir:
	kr = -1
	goto is
bq:
	kB = kA
	goto ik
ih:
	if !(85 <= uint32(bi)) {
		bj = 2
		goto T
	}
	if !(87 <= uint32(bi)) {
		bj = 4
		goto T
	}
	if bi == 90 {
		goto it
	}
	ky = 8
iu:
	if bi == 89 {
		goto iv
	}
	kz = ky
iw:
	bj = kz
	goto T
it:
	ky = 4
	goto iu
iv:
	kz = 2
	goto iw
bs:
	De = Fn1990(m, eb)
	a = m.M
	fF = De
	goto ij
ii:
	if fE*bj+cP <= cQ {
		fG = fE
		goto br
	}
	al = ea
	goto d
bt:
	Df = Fn1990(m, al)
	a = m.M
	kA = Df
	goto bq
il:
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		kD = 0
		goto ix
	}
	wA = float64(4.294967296e+09)
	hh = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), wA)), aW)
	if base.F64_lt(hh, float64(0)) != 0 {
		goto iy
	}
	wB = hh
iz:
	kD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(wB))
ix:
	kE = kD
	goto im
iy:
	wB = base.F64_add(hh, wA)
	goto iz
id:
	rP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = rP
	rQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = rQ
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = PB
	PC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	PD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = rQ
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = PD
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = PC
	Fn659(m, b+8736, b+3776, b+3760, b+3744)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	PE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = PF
	Fn2110(m, b+11168, b+3728, 91304, 1232712)
	a = m.M
	Dk = m.ExcPending
	if Dk != 0 {
		goto a
	}
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = rR
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = PG
	if base.I32_wrap_i64(rR) == 0 {
		goto iA
	}
	rS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = rS
	rT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = rT
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	PK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = PK
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = PJ
	Fn659(m, b+11168, b+3712, b+3696, b+3680)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = PM
	goto H
iA:
	Fn2001(m, 42, 72808)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	rX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = rX
	rY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = rX
	Fn749(m, b+11152, b+3504)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.F64_gt(bz, float64(-1)) == 0 {
		goto bw
	}
	if base.F64_lt(bz, float64(4.294967296e+09)) == 0 {
		goto bw
	}
	cS = base.I32_trunc_sat_f64_u(bz)
iB:
	if base.F64_ne(bz, base.F64_convert_i32_u(cS)) != 0 {
		goto bx
	}
	Zq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	kI = e + base.I32_trunc_sat_f64_u(Zq)
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	if kJ != -1 {
		kS = kJ
		goto iC
	}
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = PZ
	kK = b + 3488
	Dr = 0
	kL = *(*int32)(unsafe.Add(a, _consts[56]))
	Zr = *(*float64)(unsafe.Add(a, uint32(kK)))
	cT = kL + base.I32_trunc_sat_f64_u(Zr)
	Ds = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	kM = Ds - cU + kL
	Dt = *(*int32)(unsafe.Add(a, uint32(kM)))
	if Dt&2147483647 == 2147483646 {
		kQ = Dr
		goto by
	}
	ec = float64(0)
	cV = *(*int32)(unsafe.Add(a, uint32(kM+-4)))
	if cV < 0 {
		am = ec
		goto e
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if -1 < kN {
		fJ = kN
		goto bz
	}
	P0 = *(*int64)(unsafe.Add(a, uint32(kK)+8))
	bk = base.I32_wrap_i64(P0)
	if 83 <= bk {
		goto iD
	}
	bl = 1
U:
	fH = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if -1 < fH {
		goto iE
	}
	if cV < cU {
		am = ec
		goto e
	}
	ed = base.F64_floor(base.F64_div(base.F64_convert_i32_s(cV-cU), base.F64_convert_i32_u(bl)))
	if base.F64_gt(ed, float64(-2.147483649e+09)) == 0 {
		goto bA
	}
	if base.F64_lt(ed, float64(2.147483648e+09)) == 0 {
		goto bA
	}
	fI = base.I32_trunc_sat_f64_s(ed)
iF:
	if fI < 0 {
		am = ec
		goto e
	}
	fJ = fI
bz:
	am = base.F64_convert_i32_u(fJ)
e:
	if base.F64_gt(am, float64(-2.147483649e+09)) == 0 {
		goto bB
	}
	if base.F64_lt(am, float64(2.147483648e+09)) == 0 {
		goto bB
	}
	kR = base.I32_trunc_sat_f64_s(am)
iG:
	kS = kR
iC:
	if uint32(kS) <= uint32(cS) {
		goto bx
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	if base.F64_lt(base.F64_abs(aX), float64(9.223372036854776e+18)) == 0 {
		goto iH
	}
	kU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
iI:
	*(*uint8)(unsafe.Add(a, uint32(e+Dw+cS)+4)) = uint8(kU)
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 0
	goto H
gO:
	Zp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	by = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.F64_gt(by, float64(-1)) == 0 {
		goto bC
	}
	if base.F64_lt(by, float64(4.294967296e+09)) == 0 {
		goto bC
	}
	cR = base.I32_trunc_sat_f64_u(by)
iJ:
	if 2147483646 < uint32(cR) {
		goto bD
	}
	if base.F64_ne(by, base.F64_convert_i32_u(cR)) != 0 {
		goto bD
	}
	gP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = gP
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = gP
	Fn2077(m, base.I32_trunc_sat_f64_u(Zp), cR, b+3424)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = gQ
iK:
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = PX
	goto H
bC:
	if base.F64_gt(by, float64(0)) != 0 {
		goto iL
	}
	kG = 0
iM:
	cR = kG
	goto iJ
iL:
	kG = -1
	goto iM
bD:
	rV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = rV
	rW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = rW
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	PT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = PT
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = PS
	Fn659(m, b+11168, b+3472, b+3456, b+3440)
	a = m.M
	Dp = m.ExcPending
	if Dp != 0 {
		goto a
	}
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = PV
	goto iK
bw:
	if base.F64_gt(bz, float64(0)) != 0 {
		goto iN
	}
	kH = 0
iO:
	cS = kH
	goto iB
iN:
	kH = -1
	goto iO
by:
	kR = kQ
	goto iG
iD:
	if !(85 <= uint32(bk)) {
		bl = 2
		goto U
	}
	if !(87 <= uint32(bk)) {
		bl = 4
		goto U
	}
	if bk == 90 {
		goto iP
	}
	kO = 8
iQ:
	if bk == 89 {
		goto iR
	}
	kP = kO
iS:
	bl = kP
	goto U
iP:
	kO = 4
	goto iQ
iR:
	kP = 2
	goto iS
bA:
	Du = Fn1990(m, ed)
	a = m.M
	fI = Du
	goto iF
iE:
	if fH*bl+cU <= cV {
		fJ = fH
		goto bz
	}
	am = ec
	goto e
bB:
	Dv = Fn1990(m, am)
	a = m.M
	kQ = Dv
	goto by
iH:
	if 9218868437227405311 < base.I64_reinterpret_f64(aX)&9223372036854775807 {
		kT = 0
		goto iT
	}
	wC = float64(4.294967296e+09)
	hi = base.F64_copysign(base.F64_sub(aX, base.F64_mul(base.F64_trunc(base.F64_mul(aX, float64(2.3283064365386963e-10))), wC)), aX)
	if base.F64_lt(hi, float64(0)) != 0 {
		goto iU
	}
	wD = hi
iV:
	kT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(wD))
iT:
	kU = kT
	goto iI
iU:
	wD = base.F64_add(hi, wC)
	goto iV
gR:
	DB = Fn2003(m, kW, 72)
	a = m.M
	bm = DB
	goto gS
a7:
	goto gs
gU:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = sp
	Fn2110(m, b+11168, b+3200, 108584, 1269216)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	Zw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Zw
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = sr
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = QK
	Fn1939(m, b+11168, b+3184, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	goto hc
gV:
	DO = Fn2003(m, k0, kZ)
	a = m.M
	as = DO
	goto gW
I:
	dJ = r6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto a9
gX:
	if base.F64_ge(u, float64(0)) == 0 {
		goto iW
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto I
	}
iW:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	k4 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
iX:
	dJ = base.I64_extend_i32_u(k4) | -2212217395085312
	goto a9
gY:
	r9 = 9221120237041090560
	goto gZ
bE:
	DP = 0
	k2 = Fn1981(m, DP, 4)
	a = m.M
	DQ = *(*int32)(unsafe.Add(a, _consts[56]))
	fM = k2 + DQ
	sa = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(fM)+8)) = sa
	*(*int32)(unsafe.Add(a, uint32(fM))) = base.F64_lt(u, float64(0))
	if uint64(sa) < 4294967296 {
		goto iY
	}
	k3 = 2
iZ:
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = k3
	k4 = k2
	goto iX
iY:
	k3 = 1
	goto iZ
g0:
	sb = -2243003720663040
	goto g1
J:
	dK = sc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto ba
g2:
	if base.F64_ge(v, float64(0)) == 0 {
		goto i0
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto J
	}
i0:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto bF
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto bF
	}
	k9 = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
i1:
	dK = base.I64_extend_i32_u(k9) | -2212217395085312
	goto ba
g3:
	sf = 9221120237041090560
	goto g4
bF:
	DT = 0
	k7 = Fn1981(m, DT, 4)
	a = m.M
	DU = *(*int32)(unsafe.Add(a, _consts[56]))
	fN = k7 + DU
	sg = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = sg
	*(*int32)(unsafe.Add(a, uint32(fN))) = base.F64_lt(v, float64(0))
	if uint64(sg) < 4294967296 {
		goto i2
	}
	k8 = 2
i3:
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = k8
	k9 = k7
	goto i1
i2:
	k8 = 1
	goto i3
g5:
	sh = -2243003720663040
	goto g6
K:
	dL = si<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto bb
g7:
	if base.F64_ge(w, float64(0)) == 0 {
		goto i4
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto K
	}
i4:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	le = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
i5:
	dL = base.I64_extend_i32_u(le) | -2212217395085312
	goto bb
g8:
	sl = 9221120237041090560
	goto g9
bG:
	DW = 0
	lc = Fn1981(m, DW, 4)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, _consts[56]))
	fO = lc + DX
	sm = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = sm
	*(*int32)(unsafe.Add(a, uint32(fO))) = base.F64_lt(w, float64(0))
	if uint64(sm) < 4294967296 {
		goto i6
	}
	ld = 2
i7:
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = ld
	le = lc
	goto i5
i6:
	ld = 1
	goto i7
ha:
	sn = -2243003720663040
	goto hb
bc:
	QO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = QO
	Zx = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Zx
	QP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = QQ
	Fn364(m, b+8672, l1, b+3008)
	a = m.M
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
	if 33030144 <= uint32(b+11168) {
		goto bH
	}
	D6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D6-(b+11168)) < 131073 {
		goto bH
	}
	Fn474(m, b+11168)
	a = m.M
	D7 = m.ExcPending
	if D7 != 0 {
		goto a
	}
bH:
	Zy = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Zy
	ss = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ss
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = QR
	Fn2110(m, b+11136, b+2992, 86240, 1089864)
	a = m.M
	D8 = m.ExcPending
	if D8 != 0 {
		goto a
	}
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = QX
	Fn1300(m, b+11120, b+2976, b+2960, b+2944)
	a = m.M
	D9 = m.ExcPending
	if D9 != 0 {
		goto a
	}
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = QZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aE
	Q0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Q0
	Zz = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Zz
	if aj&4294967295 != 72 {
		goto i8
	}
	lg = 72
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[52]))))
	fQ = ae * 12
	c1 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[53])))
	Ea = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[54])))
	if uint32(Ea) <= uint32(c1) {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[53]))) = c1 + lh
	Eb = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(Eb+int32(uint32(c1)>>4)))) = uint8(lg)
	at = c1
ja:
	c2 = e + at
	st = 3
	*(*int64)(unsafe.Add(a, uint32(c2)+8)) = st
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = at + 16
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = Q2
	li = b + 2832
	x = *(*float64)(unsafe.Add(a, uint32(li)))
	su = *(*int64)(unsafe.Add(a, uint32(li)+8))
	sv = su + -1
	if uint64(st) < uint64(sv) {
		goto V
	}
	switch base.I32_wrap_i64(sv) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto jb
	}
	sw = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(sw) {
		goto jc
	}
	sx = sw
jd:
	dM = sx
bI:
	Ef = 0
	Eg = *(*int32)(unsafe.Add(a, _consts[56]))
	lm = Eg + at
	*(*int32)(unsafe.Add(a, uint32(lm))) = 1
	if dM == 0 {
		goto je
	}
	sz = dM
jf:
	*(*int64)(unsafe.Add(a, uint32(lm+Ef)+16)) = sz
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Q4
	ln = b + 2816
	y = *(*float64)(unsafe.Add(a, uint32(ln)))
	sA = *(*int64)(unsafe.Add(a, uint32(ln)+8))
	sB = sA + -1
	if 3 < uint64(sB) {
		goto W
	}
	switch base.I32_wrap_i64(sB) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto jg
	}
	sC = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(sC) {
		goto jh
	}
	sD = sC
ji:
	dN = sD
bJ:
	Ej = *(*int32)(unsafe.Add(a, _consts[56]))
	lr = Ej + at
	*(*int32)(unsafe.Add(a, uint32(lr))) = 2
	if dN == 0 {
		goto jj
	}
	sF = dN
jk:
	*(*int64)(unsafe.Add(a, uint32(lr+8)+16)) = sF
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Q6
	ls = b + 2800
	z = *(*float64)(unsafe.Add(a, uint32(ls)))
	sG = *(*int64)(unsafe.Add(a, uint32(ls)+8))
	sH = sG + -1
	if 3 < uint64(sH) {
		goto X
	}
	switch base.I32_wrap_i64(sH) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto jl
	}
	sI = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(sI) {
		goto jm
	}
	sJ = sI
jn:
	dO = sJ
bK:
	Em = *(*int32)(unsafe.Add(a, _consts[56]))
	lw = Em + at
	*(*int32)(unsafe.Add(a, uint32(lw))) = 3
	if dO == 0 {
		goto jo
	}
	sL = dO
jp:
	*(*int64)(unsafe.Add(a, uint32(lw+16)+16)) = sL
	*(*int32)(unsafe.Add(a, uint32(c2))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = base.F64_convert_i32_u(at)
	sM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = sM
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Q8
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Q9
	Fn669(m, b+8608, b+2784, b+2768)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
jq:
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Rl
	goto L
hd:
	if gR == 0 {
		goto L
	}
	QM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = QN
	fP = b + 3024
	gS = *(*int64)(unsafe.Add(a, uint32(fP)+8))
	if gS != 1 {
		goto jr
	}
	wG = *(*float64)(unsafe.Add(a, uint32(fP)))
	wH = float64(0)
	c0 = base.F64_gt(wG, wH) | base.F64_lt(wG, wH)
Y:
	if c0 == 0 {
		goto L
	}
	goto bc
jr:
	hj = *(*float64)(unsafe.Add(a, uint32(fP)))
	if gS&-129 == 67 {
		D2 = 0
		D3 = *(*int32)(unsafe.Add(a, _consts[56]))
		D4 = *(*int32)(unsafe.Add(a, uint32(D3+base.I32_trunc_sat_f64_u(hj))))
		c0 = base.B2i32(D4 != D2)
		goto Y
	}
	if gS == 4 {
		c0 = base.F64_ne(hj, float64(0))
		goto Y
	}
	c0 = base.B2i32(base.I32_trunc_sat_f64_u(hj) != 0)
	goto Y
i8:
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = sN
	Fn2110(m, b+8576, b+2928, 108584, 1269288)
	a = m.M
	Eo = m.ExcPending
	if Eo != 0 {
		goto a
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sP
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Rh
	Fn1939(m, b+11168, b+2912, b+2896, b+2880, b+2864, b+2848)
	a = m.M
	Ep = m.ExcPending
	if Ep != 0 {
		goto a
	}
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Rj
	goto jq
i9:
	Ec = Fn2003(m, lh, lg)
	a = m.M
	at = Ec
	goto ja
V:
	dM = su<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto bI
jb:
	if base.F64_ge(x, float64(0)) == 0 {
		goto js
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto V
	}
js:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto bL
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto bL
	}
	ll = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
jt:
	dM = base.I64_extend_i32_u(ll) | -2212217395085312
	goto bI
jc:
	sx = 9221120237041090560
	goto jd
bL:
	Ed = 0
	lj = Fn1981(m, Ed, 4)
	a = m.M
	Ee = *(*int32)(unsafe.Add(a, _consts[56]))
	fR = lj + Ee
	sy = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(fR)+8)) = sy
	*(*int32)(unsafe.Add(a, uint32(fR))) = base.F64_lt(x, float64(0))
	if uint64(sy) < 4294967296 {
		goto ju
	}
	lk = 2
jv:
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = lk
	ll = lj
	goto jt
ju:
	lk = 1
	goto jv
je:
	sz = -2243003720663040
	goto jf
W:
	dN = sA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto bJ
jg:
	if base.F64_ge(y, float64(0)) == 0 {
		goto jw
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto W
	}
jw:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	lq = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
jx:
	dN = base.I64_extend_i32_u(lq) | -2212217395085312
	goto bJ
jh:
	sD = 9221120237041090560
	goto ji
bM:
	Eh = 0
	lo = Fn1981(m, Eh, 4)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, _consts[56]))
	fS = lo + Ei
	sE = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = sE
	*(*int32)(unsafe.Add(a, uint32(fS))) = base.F64_lt(y, float64(0))
	if uint64(sE) < 4294967296 {
		goto jy
	}
	lp = 2
jz:
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = lp
	lq = lo
	goto jx
jy:
	lp = 1
	goto jz
jj:
	sF = -2243003720663040
	goto jk
X:
	dO = sG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto bK
jl:
	if base.F64_ge(z, float64(0)) == 0 {
		goto jA
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto X
	}
jA:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto bN
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto bN
	}
	lv = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
jB:
	dO = base.I64_extend_i32_u(lv) | -2212217395085312
	goto bK
jm:
	sJ = 9221120237041090560
	goto jn
bN:
	Ek = 0
	lt = Fn1981(m, Ek, 4)
	a = m.M
	El = *(*int32)(unsafe.Add(a, _consts[56]))
	fT = lt + El
	sK = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = sK
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.F64_lt(z, float64(0))
	if uint64(sK) < 4294967296 {
		goto jC
	}
	lu = 2
jD:
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = lu
	lv = lt
	goto jB
jC:
	lu = 1
	goto jD
jo:
	sL = -2243003720663040
	goto jp
he:
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = td
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = td
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = tc
	Fn2110(m, b+11168, b+2672, 108584, 1269360)
	a = m.M
	EJ = m.ExcPending
	if EJ != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gT
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = RS
	Fn1939(m, b+11168, b+2656, b+2640, b+2624, b+2608, b+2592)
	a = m.M
	EK = m.ExcPending
	if EK != 0 {
		goto a
	}
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = RU
	goto bd
hf:
	Ex = Fn2003(m, ly, lx)
	a = m.M
	au = Ex
	goto hg
M:
	dP = sT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto bf
hh:
	if base.F64_ge(A, float64(0)) == 0 {
		goto jE
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto M
	}
jE:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	lC = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
jF:
	dP = base.I64_extend_i32_u(lC) | -2212217395085312
	goto bf
hi:
	sW = 9221120237041090560
	goto hj
bO:
	Ey = 0
	lA = Fn1981(m, Ey, 4)
	a = m.M
	Ez = *(*int32)(unsafe.Add(a, _consts[56]))
	fV = lA + Ez
	sX = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = sX
	*(*int32)(unsafe.Add(a, uint32(fV))) = base.F64_lt(A, float64(0))
	if uint64(sX) < 4294967296 {
		goto jG
	}
	lB = 2
jH:
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = lB
	lC = lA
	goto jF
jG:
	lB = 1
	goto jH
hk:
	sY = -2243003720663040
	goto hl
N:
	dQ = sZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto bg
hm:
	if base.F64_ge(B, float64(0)) == 0 {
		goto jI
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto N
	}
jI:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	lH = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
jJ:
	dQ = base.I64_extend_i32_u(lH) | -2212217395085312
	goto bg
hn:
	s2 = 9221120237041090560
	goto ho
bP:
	EC = 0
	lF = Fn1981(m, EC, 4)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, _consts[56]))
	fW = lF + ED
	s3 = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = s3
	*(*int32)(unsafe.Add(a, uint32(fW))) = base.F64_lt(B, float64(0))
	if uint64(s3) < 4294967296 {
		goto jK
	}
	lG = 2
jL:
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = lG
	lH = lF
	goto jJ
jK:
	lG = 1
	goto jL
hp:
	s4 = -2243003720663040
	goto hq
O:
	dR = s5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto bh
hr:
	if base.F64_ge(C, float64(0)) == 0 {
		goto jM
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto O
	}
jM:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	lM = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
jN:
	dR = base.I64_extend_i32_u(lM) | -2212217395085312
	goto bh
hs:
	s8 = 9221120237041090560
	goto ht
bQ:
	EF = 0
	lK = Fn1981(m, EF, 4)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, _consts[56]))
	fX = lK + EG
	s9 = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = s9
	*(*int32)(unsafe.Add(a, uint32(fX))) = base.F64_lt(C, float64(0))
	if uint64(s9) < 4294967296 {
		goto jO
	}
	lL = 2
jP:
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = lL
	lM = lK
	goto jN
jO:
	lL = 1
	goto jP
hu:
	ta = -2243003720663040
	goto hv
hw:
	wI = float64(1)
	goto hx
hz:
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = tB
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = tA
	Fn2110(m, b+8544, b+2416, 108584, 1269432)
	a = m.M
	E4 = m.ExcPending
	if E4 != 0 {
		goto a
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tD
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = tD
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = tC
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = St
	Fn1939(m, b+11168, b+2400, b+2384, b+2368, b+2352, b+2336)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Sv
	goto hR
hA:
	ES = Fn2003(m, lP, lO)
	a = m.M
	av = ES
	goto hB
P:
	dS = th<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto bj
hC:
	if base.F64_ge(D, float64(0)) == 0 {
		goto jQ
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto P
	}
jQ:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bR
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bR
	}
	lT = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
jR:
	dS = base.I64_extend_i32_u(lT) | -2212217395085312
	goto bj
hD:
	tk = 9221120237041090560
	goto hE
bR:
	ET = 0
	lR = Fn1981(m, ET, 4)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[56]))
	fZ = lR + EU
	tl = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = tl
	*(*int32)(unsafe.Add(a, uint32(fZ))) = base.F64_lt(D, float64(0))
	if uint64(tl) < 4294967296 {
		goto jS
	}
	lS = 2
jT:
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = lS
	lT = lR
	goto jR
jS:
	lS = 1
	goto jT
hF:
	tm = -2243003720663040
	goto hG
Q:
	dT = tn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto bk
hH:
	if base.F64_ge(E, float64(0)) == 0 {
		goto jU
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto Q
	}
jU:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto bS
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto bS
	}
	lY = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
jV:
	dT = base.I64_extend_i32_u(lY) | -2212217395085312
	goto bk
hI:
	tq = 9221120237041090560
	goto hJ
bS:
	EX = 0
	lW = Fn1981(m, EX, 4)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, _consts[56]))
	f0 = lW + EY
	tr = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = tr
	*(*int32)(unsafe.Add(a, uint32(f0))) = base.F64_lt(E, float64(0))
	if uint64(tr) < 4294967296 {
		goto jW
	}
	lX = 2
jX:
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = lX
	lY = lW
	goto jV
jW:
	lX = 1
	goto jX
hK:
	ts = -2243003720663040
	goto hL
R:
	dU = tt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto bl
hM:
	if base.F64_ge(F, float64(0)) == 0 {
		goto jY
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto R
	}
jY:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto bT
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto bT
	}
	mb = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
jZ:
	dU = base.I64_extend_i32_u(mb) | -2212217395085312
	goto bl
hN:
	tw = 9221120237041090560
	goto hO
bT:
	E0 = 0
	l9 = Fn1981(m, E0, 4)
	a = m.M
	E1 = *(*int32)(unsafe.Add(a, _consts[56]))
	f1 = l9 + E1
	tx = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(f1)+8)) = tx
	*(*int32)(unsafe.Add(a, uint32(f1))) = base.F64_lt(F, float64(0))
	if uint64(tx) < 4294967296 {
		goto j0
	}
	ma = 2
j1:
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = ma
	mb = l9
	goto jZ
j0:
	ma = 1
	goto j1
hP:
	ty = -2243003720663040
	goto hQ
hS:
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tL
	Fn2110(m, b+11168, b+2208, 108584, 1269504)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = gV
	tN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+480)))
	ZH = *(*float64)(unsafe.Add(a, uint32(d)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = ZH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = tN
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = SM
	Fn1300(m, b+11168, b+2192, b+2176, b+2160)
	a = m.M
	Fg = m.ExcPending
	if Fg != 0 {
		goto a
	}
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = SO
	goto h0
hT:
	E9 = Fn2003(m, me, md)
	a = m.M
	bn = E9
	goto hU
S:
	dV = tE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto bm
hV:
	if base.F64_ge(G, float64(0)) == 0 {
		goto j2
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto S
	}
j2:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	mi = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
j3:
	dV = base.I64_extend_i32_u(mi) | -2212217395085312
	goto bm
hW:
	tH = 9221120237041090560
	goto hX
bU:
	Fa = 0
	mg = Fn1981(m, Fa, 4)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, _consts[56]))
	f3 = mg + Fb
	tI = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = tI
	*(*int32)(unsafe.Add(a, uint32(f3))) = base.F64_lt(G, float64(0))
	if uint64(tI) < 4294967296 {
		goto j4
	}
	mh = 2
j5:
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = mh
	mi = mg
	goto j3
j4:
	mh = 1
	goto j5
hY:
	tJ = -2243003720663040
	goto hZ
j6:
	Fn2001(m, 42, 72808)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j7:
	Fn2001(m, 42, 73624)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ST
	Fn1308(m, b+11168, b+2096)
	a = m.M
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = SV
	goto fv
aS:
	if da != 72 {
		goto j8
	}
	if base.F64_gt(aH, float64(-1)) == 0 {
		goto bV
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) == 0 {
		goto bV
	}
	aw = base.I32_trunc_sat_f64_u(aH)
j9:
	if 2147483646 < uint32(aw) {
		goto bW
	}
	if base.F64_ne(aH, base.F64_convert_i32_u(aw)) != 0 {
		goto bW
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(Fp) <= uint32(aw) {
		goto Z
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(Fq) <= uint32(aw) {
		goto Z
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(e+Fr+aw<<3)))
	if aD == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(aD) {
		goto ka
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = aD
aa:
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = tR
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Tk
	if base.I32_wrap_i64(tR) != 0 {
		goto kb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = base.F64_convert_i32_u(f4)
	tS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = tS
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = Tl
	Fn1095(m, b+11168, b+1952, aw)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Tn
kb:
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Tp
ab:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = dW
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dW
	*(*int64)(unsafe.Add(a, uint32(l7))) = dW
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = dW
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Tt
	Fw = 3
	mm = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(mm<<1)+uint32(_consts[52]))))
	f5 = mm * 12
	db = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[53])))
	Fx = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[54])))
	if uint32(Fx) <= uint32(db) {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[53]))) = db + mn
	Fy = *(*int32)(unsafe.Add(a, _consts[55]))
	Fz = 7
	*(*uint8)(unsafe.Add(a, uint32(Fy+int32(uint32(db)>>4)))) = uint8(Fz)
	dc = db
kd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(dc)
	FB = 0
	FC = *(*int32)(unsafe.Add(a, _consts[56]))
	dd = FC + dc
	*(*uint16)(unsafe.Add(a, uint32(dd)+2)) = uint16(Fw)
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(FB)
	*(*int64)(unsafe.Add(a, uint32(dd)+4)) = 65536
	mo = dc + 16
	mp = 2147483647
	if uint32(mo) < uint32(mp) {
		goto ke
	}
	mq = mp
kf:
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = mq
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Tv
	ZM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	ax = e + base.I32_trunc_sat_f64_u(ZM)
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = 4681820566628335616
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = 4681016823628431360
	FD = 50115
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(FD)
	ZN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(ax)+40)) = ZN
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+18)) = uint8(Tw)
	FE = 3
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(FE)
	mr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[660])))
	if mr != 0 {
		goto kg
	}
	FF = 0
	FG = m.G0
	ah = FG - 32
	m.G0 = ah
	FH = *(*int32)(unsafe.Add(a, _consts[56]))
	bo = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[661])))
	f6 = Fn2071(m, bo, bo)
	a = m.M
	ms = bo << 3
	if ms == FF {
		goto kh
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[56]))
	FI = *(*int32)(unsafe.Add(a, uint32(f7+f6)+4))
	base.MemoryCopy(m, f7+FI, f7+106040, ms)
kh:
	if bo < 1 {
		goto ki
	}
	FJ = 0
	FK = *(*int32)(unsafe.Add(a, _consts[56]))
	f8 = 106040
	f9 = FJ
	ga = FK
kj:
	tT = *(*int64)(unsafe.Add(a, uint32(ga+f8)))
	if tT&-8796093022208 != -1618481116086272 {
		mt = ga
		goto kk
	}
	FL = Fn2080(m, base.I32_wrap_i64(tT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ah)+16)) = base.F64_convert_i32_u(FL)
	tU = 72
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = tU
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = tU
	Tx = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = Tx
	Fn2077(m, f6, f9, ah)
	a = m.M
	FM = *(*int32)(unsafe.Add(a, _consts[56]))
	mt = FM
kk:
	mu = f9 + 1
	if bo != mu {
		f8 = f8 + 8
		f9 = mu
		ga = mt
		goto kj
	}
ki:
	m.G0 = ah + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = base.F64_convert_i32_u(f6)
	tV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = tV
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = tV
	Ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Ty
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = TA
	Fn1003(m, b+11168, b+1936, 1062360, b+1920)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
kl:
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = tW
	TB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if TB&4294967167 != 67 {
		goto km
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = tZ
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = TD
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = tZ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = tY
	Fn727(m, b+11168, b+1712, 86672, b+1696, 1062432, 1)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = TF
kn:
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Ui
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Un
	Fn2110(m, b+11168, b+1680, 91176, 1233216)
	a = m.M
	F0 = m.ExcPending
	if F0 != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = t9
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Uo
	ua = t9 & 4294967295
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if F1 != 1 {
		goto ko
	}
	my = base.I32_wrap_i64(ua)
	switch my + -72 {
	case 0:
		goto kp
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto kq
	case 9:
		goto kr
	default:
	}
	if my == 0 {
		goto ks
	}
kq:
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = uh
	ui = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = ui
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Uy
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = UA
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = uh
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ui
	Fn659(m, b+11168, b+1456, b+1440, b+1424)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto a
	}
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = UC
bX:
	US = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = US
	UT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = UT
	Fn2110(m, b+11168, b+1408, 91304, 1233288)
	a = m.M
	Gh = m.ExcPending
	if Gh != 0 {
		goto a
	}
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = uo
	UU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = UU
	mO = base.I32_wrap_i64(uo)
	switch mO + -72 {
	case 0:
		goto kt
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ku
	case 9:
		goto kv
	default:
	}
	if mO == 0 {
		goto j6
	}
ku:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = ut
	uu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = uu
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U9
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = uu
	Fn659(m, b+11168, b+1296, b+1280, b+1264)
	a = m.M
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Va
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Vb
ac:
	m4 = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(m4<<1)+uint32(_consts[52]))))
	gk = m4 * 12
	do = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[53])))
	Gr = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[54])))
	if uint32(Gr) <= uint32(do) {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[53]))) = do + m5
	Gs = *(*int32)(unsafe.Add(a, _consts[55]))
	Gt = 72
	*(*uint8)(unsafe.Add(a, uint32(Gs+int32(uint32(do)>>4)))) = uint8(Gt)
	bu = do
kx:
	Gv = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[56]))
	dp = m6 + bu
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = Gv
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = 4
	m7 = bu + 16
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = m7
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	base.MemoryFill(m, m6+m7, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+bu))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.F64_convert_i32_u(bu)
	uv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = uv
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Ve
	Fn244(m, b+11168, l1, b+1248, b+1232)
	a = m.M
	Gw = m.ExcPending
	if Gw != 0 {
		goto a
	}
	Vf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Vg
	Fn2110(m, b+11168, b+1216, 88432, 1233360)
	a = m.M
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = uw
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Vi
	Fn1320(m, b+11168, b+1200, b+1184)
	a = m.M
	Gy = m.ExcPending
	if Gy != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if ak == 0 {
		goto bY
	}
	if ak != 7 {
		goto ky
	}
	ZY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if base.I32_trunc_sat_f64_u(ZY) == 0 {
		goto bY
	}
ky:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aG
	Vj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+496)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Vj
	ZZ = *(*float64)(unsafe.Add(a, uint32(d)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = ZZ
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Vl
	Fn364(m, b+11168, l1, b+1168)
	a = m.M
	Gz = m.ExcPending
	if Gz != 0 {
		goto a
	}
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Vn
	if 33030144 <= uint32(b+11168) {
		goto bZ
	}
	GA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(GA-(b+11168)) < 131073 {
		goto bZ
	}
	Fn474(m, b+11168)
	a = m.M
	GB = m.ExcPending
	if GB != 0 {
		goto a
	}
bZ:
	Z0 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Z0
	uy = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = uy
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = uy
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Vo
	Fn2110(m, b+11136, b+1152, 86240, 1089864)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Vu
	Fn1300(m, b+11120, b+1136, b+1120, b+1104)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Vw
	Vx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Vx
	Z1 = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Z1
	GE = base.B2i32(ak&4294967295 != 72)
	if ak&4294967295 != 72 {
		goto kz
	}
	m8 = 72
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[52]))))
	gl = ag * 12
	dq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[53])))
	GF = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[54])))
	if uint32(GF) <= uint32(dq) {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[53]))) = dq + m9
	GG = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(GG+int32(uint32(dq)>>4)))) = uint8(m8)
	ay = dq
kB:
	dr = e + ay
	uz = 3
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = uz
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = ay + 16
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Vz
	na = b + 992
	H = *(*float64)(unsafe.Add(a, uint32(na)))
	uA = *(*int64)(unsafe.Add(a, uint32(na)+8))
	uB = uA + -1
	if uint64(uz) < uint64(uB) {
		goto ad
	}
	switch base.I32_wrap_i64(uB) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto kC
	}
	uC = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(uC) {
		goto kD
	}
	uD = uC
kE:
	dX = uD
b0:
	GK = 0
	GL = *(*int32)(unsafe.Add(a, _consts[56]))
	ne = GL + ay
	*(*int32)(unsafe.Add(a, uint32(ne))) = 1
	if dX == 0 {
		goto kF
	}
	uF = dX
kG:
	*(*int64)(unsafe.Add(a, uint32(ne+GK)+16)) = uF
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = VB
	nf = b + 976
	I = *(*float64)(unsafe.Add(a, uint32(nf)))
	uG = *(*int64)(unsafe.Add(a, uint32(nf)+8))
	uH = uG + -1
	if 3 < uint64(uH) {
		goto ae
	}
	switch base.I32_wrap_i64(uH) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto kH
	}
	uI = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(uI) {
		goto kI
	}
	uJ = uI
kJ:
	dY = uJ
b1:
	GO = *(*int32)(unsafe.Add(a, _consts[56]))
	nj = GO + ay
	*(*int32)(unsafe.Add(a, uint32(nj))) = 2
	if dY == 0 {
		goto kK
	}
	uL = dY
kL:
	*(*int64)(unsafe.Add(a, uint32(nj+8)+16)) = uL
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = VD
	nk = b + 960
	J = *(*float64)(unsafe.Add(a, uint32(nk)))
	uM = *(*int64)(unsafe.Add(a, uint32(nk)+8))
	uN = uM + -1
	if 3 < uint64(uN) {
		goto af
	}
	switch base.I32_wrap_i64(uN) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto kM
	}
	uO = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(uO) {
		goto kN
	}
	uP = uO
kO:
	dZ = uP
b2:
	GR = *(*int32)(unsafe.Add(a, _consts[56]))
	no = GR + ay
	*(*int32)(unsafe.Add(a, uint32(no))) = 3
	if dZ == 0 {
		goto kP
	}
	uR = dZ
kQ:
	*(*int64)(unsafe.Add(a, uint32(no+16)+16)) = uR
	*(*int32)(unsafe.Add(a, uint32(dr))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = base.F64_convert_i32_u(ay)
	uS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = uS
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = VG
	Fn669(m, b+11168, b+944, b+928)
	a = m.M
	GS = m.ExcPending
	if GS != 0 {
		goto a
	}
kR:
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = g3
	VP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = VP
	if 1 < uint64(g3+-1) {
		goto kS
	}
	wP = *(*float64)(unsafe.Add(a, uint32(l4)))
	wQ = float64(0)
	if base.F64_gt(wP, wQ)|base.F64_lt(wP, wQ) == 1 {
		goto b3
	}
ag:
	Wu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if Wu&4294967167 != 67 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	Wv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Wv
	Z5 = *(*float64)(unsafe.Add(a, uint32(d)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z5
	Ww = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Wx
	Fn364(m, b+11168, l1, b+640)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	Wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Wz
	if 33030144 <= uint32(b+11168) {
		goto b5
	}
	Hl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Hl-(b+11168)) < 131073 {
		goto b5
	}
	Fn474(m, b+11168)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
b5:
	Z6 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Z6
	vi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = vi
	WA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = WA
	Fn2110(m, b+11136, b+624, 86240, 1089864)
	a = m.M
	Hn = m.ExcPending
	if Hn != 0 {
		goto a
	}
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = WB
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = WD
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = WF
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = WG
	Fn1300(m, b+11120, b+608, b+592, b+576)
	a = m.M
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = WH
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = WI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aG
	WJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = WJ
	Z7 = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Z7
	if ak&4294967295 != 72 {
		goto kT
	}
	nG = 72
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[52]))))
	gv = ag * 12
	dv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[53])))
	Hp = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[54])))
	if uint32(Hp) <= uint32(dv) {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[53]))) = dv + nH
	Hq = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(Hq+int32(uint32(dv)>>4)))) = uint8(nG)
	aA = dv
kV:
	dw = e + aA
	vj = 3
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = vj
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = aA + 16
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = WL
	nI = b + 464
	O = *(*float64)(unsafe.Add(a, uint32(nI)))
	vk = *(*int64)(unsafe.Add(a, uint32(nI)+8))
	vl = vk + -1
	if uint64(vj) < uint64(vl) {
		goto ah
	}
	switch base.I32_wrap_i64(vl) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto kW
	}
	vm = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(vm) {
		goto kX
	}
	vn = vm
kY:
	d3 = vn
b6:
	Hu = 0
	Hv = *(*int32)(unsafe.Add(a, _consts[56]))
	nM = Hv + aA
	*(*int32)(unsafe.Add(a, uint32(nM))) = 1
	if d3 == 0 {
		goto kZ
	}
	vp = d3
k0:
	*(*int64)(unsafe.Add(a, uint32(nM+Hu)+16)) = vp
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = WM
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = WN
	nN = b + 448
	P = *(*float64)(unsafe.Add(a, uint32(nN)))
	vq = *(*int64)(unsafe.Add(a, uint32(nN)+8))
	vr = vq + -1
	if 3 < uint64(vr) {
		goto ai
	}
	switch base.I32_wrap_i64(vr) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto k1
	}
	vs = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(vs) {
		goto k2
	}
	vt = vs
k3:
	d4 = vt
b7:
	Hy = *(*int32)(unsafe.Add(a, _consts[56]))
	nR = Hy + aA
	*(*int32)(unsafe.Add(a, uint32(nR))) = 2
	if d4 == 0 {
		goto k4
	}
	vv = d4
k5:
	*(*int64)(unsafe.Add(a, uint32(nR+8)+16)) = vv
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = WO
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = WP
	nS = b + 432
	Q = *(*float64)(unsafe.Add(a, uint32(nS)))
	vw = *(*int64)(unsafe.Add(a, uint32(nS)+8))
	vx = vw + -1
	if 3 < uint64(vx) {
		goto aj
	}
	switch base.I32_wrap_i64(vx) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto k6
	}
	vy = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(vy) {
		goto k7
	}
	vz = vy
k8:
	d5 = vz
b8:
	HB = *(*int32)(unsafe.Add(a, _consts[56]))
	nW = HB + aA
	*(*int32)(unsafe.Add(a, uint32(nW))) = 3
	if d5 == 0 {
		goto k9
	}
	vB = d5
la:
	*(*int64)(unsafe.Add(a, uint32(nW+16)+16)) = vB
	*(*int32)(unsafe.Add(a, uint32(dw))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(aA)
	vC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = vC
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = WR
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = WS
	Fn669(m, b+11168, b+416, b+400)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = WU
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = 2
	W5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	vF = W5 & 4294967167
	if vF == 67 {
		goto lb
	}
	wT = float64(0)
lc:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = wT
	if vF != 67 {
		goto ld
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aG
	W6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = W6
	Z8 = *(*float64)(unsafe.Add(a, uint32(d)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Z8
	W7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W7
	W8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W8
	Fn364(m, b+11168, l1, b+384)
	a = m.M
	HF = m.ExcPending
	if HF != 0 {
		goto a
	}
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Xa
	if 33030144 <= uint32(b+11168) {
		goto b9
	}
	HG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(HG-(b+11168)) < 131073 {
		goto b9
	}
	Fn474(m, b+11168)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
b9:
	Z9 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Z9
	vG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = vG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = vG
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Xb
	Fn2110(m, b+11136, b+368, 86240, 1089864)
	a = m.M
	HI = m.ExcPending
	if HI != 0 {
		goto a
	}
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Xf
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Xh
	Fn1300(m, b+11120, b+352, b+336, b+320)
	a = m.M
	HJ = m.ExcPending
	if HJ != 0 {
		goto a
	}
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Xj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aG
	Xk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = Xk
	aaa = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = aaa
	if ak&4294967295 != 72 {
		goto le
	}
	nX = 72
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[52]))))
	gz = ag * 12
	dx = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[53])))
	HK = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[54])))
	if uint32(HK) <= uint32(dx) {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[53]))) = dx + nY
	HL = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(HL+int32(uint32(dx)>>4)))) = uint8(nX)
	aB = dx
lg:
	dy = e + aB
	vH = 3
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = vH
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = aB + 16
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Xl
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Xm
	nZ = b + 208
	R = *(*float64)(unsafe.Add(a, uint32(nZ)))
	vI = *(*int64)(unsafe.Add(a, uint32(nZ)+8))
	vJ = vI + -1
	if uint64(vH) < uint64(vJ) {
		goto ak
	}
	switch base.I32_wrap_i64(vJ) {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto lh
	}
	vK = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(vK) {
		goto li
	}
	vL = vK
lj:
	d6 = vL
ca:
	HP = 0
	HQ = *(*int32)(unsafe.Add(a, _consts[56]))
	n3 = HQ + aB
	*(*int32)(unsafe.Add(a, uint32(n3))) = 1
	if d6 == 0 {
		goto lk
	}
	vN = d6
ll:
	*(*int64)(unsafe.Add(a, uint32(n3+HP)+16)) = vN
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Xn
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Xo
	n4 = b + 192
	S = *(*float64)(unsafe.Add(a, uint32(n4)))
	vO = *(*int64)(unsafe.Add(a, uint32(n4)+8))
	vP = vO + -1
	if 3 < uint64(vP) {
		goto al
	}
	switch base.I32_wrap_i64(vP) {
	default:
	case 1, 2:
		goto al
	case 3:
		goto lm
	}
	vQ = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(vQ) {
		goto ln
	}
	vR = vQ
lo:
	d7 = vR
cb:
	HT = *(*int32)(unsafe.Add(a, _consts[56]))
	n8 = HT + aB
	*(*int32)(unsafe.Add(a, uint32(n8))) = 2
	if d7 == 0 {
		goto lp
	}
	vT = d7
lq:
	*(*int64)(unsafe.Add(a, uint32(n8+8)+16)) = vT
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Xp
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Xq
	n9 = b + 176
	T = *(*float64)(unsafe.Add(a, uint32(n9)))
	vU = *(*int64)(unsafe.Add(a, uint32(n9)+8))
	vV = vU + -1
	if 3 < uint64(vV) {
		goto am
	}
	switch base.I32_wrap_i64(vV) {
	default:
	case 1, 2:
		goto am
	case 3:
		goto lr
	}
	vW = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(vW) {
		goto ls
	}
	vX = vW
lt:
	d8 = vX
cc:
	HW = *(*int32)(unsafe.Add(a, _consts[56]))
	od = HW + aB
	*(*int32)(unsafe.Add(a, uint32(od))) = 3
	if d8 == 0 {
		goto lu
	}
	vZ = d8
lv:
	*(*int64)(unsafe.Add(a, uint32(od+16)+16)) = vZ
	*(*int32)(unsafe.Add(a, uint32(dy))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(aB)
	v0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v0
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Xt
	Fn669(m, b+11168, b+160, b+144)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Xv
lw:
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = XH
ld:
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = XK
	XL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = XL
	Fn226(m, b+11168, l1, b+128, b+112)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto a
	}
	if ak&4294967295 != 72 {
		goto lx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aG
	XM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = XM
	aab = *(*float64)(unsafe.Add(a, uint32(d)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aab
	oe = 72
	of = int32(*(*uint16)(unsafe.Add(a, uint32(mk<<1)+uint32(_consts[52]))))
	gD = mk * 12
	dz = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[53])))
	H1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[54])))
	if uint32(H1) <= uint32(dz) {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[53]))) = dz + of
	H2 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(H2+int32(uint32(dz)>>4)))) = uint8(oe)
	bv = dz
lz:
	dA = e + bv
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = bv + 16
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = XO
	og = b + 32
	U = *(*float64)(unsafe.Add(a, uint32(og)))
	v3 = *(*int64)(unsafe.Add(a, uint32(og)+8))
	v4 = v3 + -1
	if 3 < uint64(v4) {
		goto an
	}
	switch base.I32_wrap_i64(v4) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto lA
	}
	v5 = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(v5) {
		goto lB
	}
	v6 = v5
lC:
	d9 = v6
cd:
	H6 = 0
	H7 = *(*int32)(unsafe.Add(a, _consts[56]))
	ok = H7 + bv
	*(*int32)(unsafe.Add(a, uint32(ok))) = 1
	if d9 == 0 {
		goto lD
	}
	v8 = d9
lE:
	*(*int64)(unsafe.Add(a, uint32(ok+H6)+16)) = v8
	*(*int32)(unsafe.Add(a, uint32(dA))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(bv)
	v9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v9
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = XR
	Fn669(m, b+11168, b+16, b)
	a = m.M
	H8 = m.ExcPending
	if H8 != 0 {
		goto a
	}
	XS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = XT
lF:
	XZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = X0
	aad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	aH = base.F64_add(aad, float64(1))
	goto ft
aR:
	SY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = S1
	Fn = Fn2105(m, b+2080, b+2064)
	a = m.M
	Fo = m.ExcPending
	if Fo != 0 {
		goto a
	}
	if Fn != -1 {
		goto aQ
	}
	goto aS
Z:
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = tQ
	goto aa
j8:
	if da&-129 != 67 {
		goto lG
	}
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Tb
	Fn697(m, b+11168, b+2016, b+2000)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Td
	goto ab
bV:
	if base.F64_gt(aH, float64(0)) != 0 {
		goto lH
	}
	ml = 0
lI:
	aw = ml
	goto j9
lH:
	ml = -1
	goto lI
bW:
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = S5
	Fn1301(m, b+11168, b+1984, b+1968)
	a = m.M
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = S7
	goto ab
ka:
	if aD&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = int64(uint64(aD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aD))
	goto aa
lG:
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = Th
	Fn1301(m, b+11168, b+2048, b+2032)
	a = m.M
	Fu = m.ExcPending
	if Fu != 0 {
		goto a
	}
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Tj
	goto ab
kc:
	FA = Fn2003(m, mn, 7)
	a = m.M
	dc = FA
	goto kd
ke:
	mq = mo
	goto kf
kg:
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(mr)
	goto kl
km:
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = TH
	Fn2110(m, b+11168, b+1904, 86656, 1232856)
	a = m.M
	FP = m.ExcPending
	if FP != 0 {
		goto a
	}
	ZO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = ZO
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = t0
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = TJ
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = t0
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = TK
	Fn727(m, b+11168, b+1888, 86672, b+1872, 1062504, 1)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	TL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = TN
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = TO
	Fn2110(m, b+11168, b+1856, 76840, 1232928)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if TP&4294967167 != 67 {
		goto lJ
	}
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = TR
	Fn2110(m, b+11168, b+1840, 76840, 1233000)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = t1
lK:
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = TX
	Fn727(m, b+11168, b+1824, 76840, b+1808, 1062576, 1)
	a = m.M
	FT = m.ExcPending
	if FT != 0 {
		goto a
	}
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = T1
	Fn2110(m, b+11168, b+1792, 76752, 1233072)
	a = m.M
	FU = m.ExcPending
	if FU != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gX
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = T2
	if gX == 0 {
		goto lL
	}
	if gX != 7 {
		goto ce
	}
	ZP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if base.I32_trunc_sat_f64_u(ZP) != 0 {
		goto ce
	}
lL:
	t4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = t4
lM:
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Uf
	Fn727(m, b+11168, b+1744, 76752, b+1728, 1062648, 1)
	a = m.M
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Uh
	goto kn
lJ:
	t3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = t3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = t3
	goto lK
ce:
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = T4
	Fn2110(m, b+11168, b+1776, 76752, 1233144)
	a = m.M
	FV = m.ExcPending
	if FV != 0 {
		goto a
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = t5
	mv = b + 1760
	mw = 76768
	mx = 15
	t7 = *(*int64)(unsafe.Add(a, uint32(mv)+8))
	if t7&-129 == 67 {
		goto lN
	}
	bp = 0
f:
	if bp != 0 {
		goto lO
	}
	wJ = float64(0)
lP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = wJ
	t8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = t8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = T9
	goto lM
lN:
	ZQ = *(*float64)(unsafe.Add(a, uint32(mv)))
	gb = base.I32_trunc_sat_f64_u(ZQ)
	if mw == gb {
		bp = 1
		goto f
	}
	FW = 0
	gc = *(*int32)(unsafe.Add(a, _consts[56]))
	gd = gc + gb
	FX = *(*int32)(unsafe.Add(a, uint32(gd)))
	if FX != mx {
		goto lQ
	}
	if t7 == 195 {
		goto lR
	}
	FY = Fn2091(m, mw, gb, mx)
	a = m.M
	bp = FY
	goto f
lQ:
	bp = FW
	goto f
lR:
	T5 = *(*int64)(unsafe.Add(a, uint32(gd+4)))
	T6 = *(*int64)(unsafe.Add(a, uint32(gc)+uint32(_consts[642])))
	T7 = *(*int64)(unsafe.Add(a, uint32(gd+11)))
	T8 = *(*int64)(unsafe.Add(a, uint32(gc)+uint32(_consts[643])))
	bp = base.B2i32(T5 == T6) & base.B2i32(T7 == T8)
	goto f
lO:
	wJ = float64(76768)
	goto lP
ks:
	Fn2001(m, 42, 72808)
	a = m.M
	Gg = m.ExcPending
	if Gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ko:
	if ua != 0 {
		goto lS
	}
	Fn2001(m, 42, 72808)
	a = m.M
	Gb = m.ExcPending
	if Gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kr:
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = uf
	ug = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = ug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = uf
	Fn749(m, b+11152, b+1552)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if base.F64_gt(bB, float64(-1)) == 0 {
		goto cf
	}
	if base.F64_lt(bB, float64(4.294967296e+09)) == 0 {
		goto cf
	}
	df = base.I32_trunc_sat_f64_u(bB)
lT:
	if base.F64_ne(bB, base.F64_convert_i32_u(df)) != 0 {
		goto cg
	}
	ZT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	mB = e + base.I32_trunc_sat_f64_u(ZT)
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	if mC != -1 {
		mL = mC
		goto lU
	}
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Uu
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Uv
	mD = b + 1536
	F4 = 0
	mE = *(*int32)(unsafe.Add(a, _consts[56]))
	ZU = *(*float64)(unsafe.Add(a, uint32(mD)))
	dg = mE + base.I32_trunc_sat_f64_u(ZU)
	F5 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	mF = F5 - dh + mE
	F6 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if F6&2147483647 == 2147483646 {
		mJ = F4
		goto ch
	}
	ee = float64(0)
	di = *(*int32)(unsafe.Add(a, uint32(mF+-4)))
	if di < 0 {
		an = ee
		goto g
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if -1 < mG {
		gg = mG
		goto ci
	}
	Uw = *(*int64)(unsafe.Add(a, uint32(mD)+8))
	bq = base.I32_wrap_i64(Uw)
	if 83 <= bq {
		goto lV
	}
	br = 1
ao:
	ge = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	if -1 < ge {
		goto lW
	}
	if di < dh {
		an = ee
		goto g
	}
	ef = base.F64_floor(base.F64_div(base.F64_convert_i32_s(di-dh), base.F64_convert_i32_u(br)))
	if base.F64_gt(ef, float64(-2.147483649e+09)) == 0 {
		goto cj
	}
	if base.F64_lt(ef, float64(2.147483648e+09)) == 0 {
		goto cj
	}
	gf = base.I32_trunc_sat_f64_s(ef)
lX:
	if gf < 0 {
		an = ee
		goto g
	}
	gg = gf
ci:
	an = base.F64_convert_i32_u(gg)
g:
	if base.F64_gt(an, float64(-2.147483649e+09)) == 0 {
		goto ck
	}
	if base.F64_lt(an, float64(2.147483648e+09)) == 0 {
		goto ck
	}
	mK = base.I32_trunc_sat_f64_s(an)
lY:
	mL = mK
lU:
	if uint32(mL) <= uint32(df) {
		goto cg
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	if base.F64_lt(base.F64_abs(aY), float64(9.223372036854776e+18)) == 0 {
		goto lZ
	}
	mN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
l0:
	*(*uint8)(unsafe.Add(a, uint32(e+F9+df)+4)) = uint8(mN)
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = 0
	goto bX
kp:
	ZR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if base.F64_gt(bA, float64(-1)) == 0 {
		goto cl
	}
	if base.F64_lt(bA, float64(4.294967296e+09)) == 0 {
		goto cl
	}
	de = base.I32_trunc_sat_f64_u(bA)
l1:
	if 2147483646 < uint32(de) {
		goto cm
	}
	if base.F64_ne(bA, base.F64_convert_i32_u(de)) != 0 {
		goto cm
	}
	gY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = gY
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gY
	Fn2077(m, base.I32_trunc_sat_f64_u(ZR), de, b+1472)
	a = m.M
	ue = gY
	wK = float64(0)
l2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ue
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = wK
	goto bX
cl:
	if base.F64_gt(bA, float64(0)) != 0 {
		goto l3
	}
	mz = 0
l4:
	de = mz
	goto l1
l3:
	mz = -1
	goto l4
cm:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = uc
	ud = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = ud
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Us
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ud
	Fn659(m, b+11168, b+1520, b+1504, b+1488)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	ZS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	ue = Ut
	wK = ZS
	goto l2
cf:
	if base.F64_gt(bB, float64(0)) != 0 {
		goto l5
	}
	mA = 0
l6:
	df = mA
	goto lT
l5:
	mA = -1
	goto l6
ch:
	mK = mJ
	goto lY
lV:
	if !(85 <= uint32(bq)) {
		br = 2
		goto ao
	}
	if !(87 <= uint32(bq)) {
		br = 4
		goto ao
	}
	if bq == 90 {
		goto l7
	}
	mH = 8
l8:
	if bq == 89 {
		goto l9
	}
	mI = mH
ma:
	br = mI
	goto ao
l7:
	mH = 4
	goto l8
l9:
	mI = 2
	goto ma
cj:
	F7 = Fn1990(m, ef)
	a = m.M
	gf = F7
	goto lX
lW:
	if ge*br+dh <= di {
		gg = ge
		goto ci
	}
	an = ee
	goto g
ck:
	F8 = Fn1990(m, an)
	a = m.M
	mJ = F8
	goto ch
lZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(aY)&9223372036854775807 {
		mM = 0
		goto mb
	}
	wL = float64(4.294967296e+09)
	hk = base.F64_copysign(base.F64_sub(aY, base.F64_mul(base.F64_trunc(base.F64_mul(aY, float64(2.3283064365386963e-10))), wL)), aY)
	if base.F64_lt(hk, float64(0)) != 0 {
		goto mc
	}
	wM = hk
md:
	mM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(wM))
mb:
	mN = mM
	goto l0
mc:
	wM = base.F64_add(hk, wL)
	goto md
lS:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = uj
	uk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = uk
	UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = UG
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = uk
	Fn659(m, b+11168, b+1664, b+1648, b+1632)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = UK
	Fn2110(m, b+11168, b+1616, 91304, 1233288)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ul
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = UL
	if base.I32_wrap_i64(ul) == 0 {
		goto me
	}
	um = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = um
	un = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = un
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = UP
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = um
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = un
	Fn659(m, b+11168, b+1600, b+1584, b+1568)
	a = m.M
	Ge = m.ExcPending
	if Ge != 0 {
		goto a
	}
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = UR
	goto ac
me:
	Fn2001(m, 42, 72808)
	a = m.M
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
kv:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ur
	us = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = ur
	Fn749(m, b+11152, b+1392)
	a = m.M
	Gj = m.ExcPending
	if Gj != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if base.F64_gt(bD, float64(-1)) == 0 {
		goto cn
	}
	if base.F64_lt(bD, float64(4.294967296e+09)) == 0 {
		goto cn
	}
	dk = base.I32_trunc_sat_f64_u(bD)
mf:
	if base.F64_ne(bD, base.F64_convert_i32_u(dk)) != 0 {
		goto co
	}
	ZW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	mR = e + base.I32_trunc_sat_f64_u(ZW)
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	if mS != -1 {
		m1 = mS
		goto mg
	}
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = U4
	mT = b + 1376
	Gk = 0
	mU = *(*int32)(unsafe.Add(a, _consts[56]))
	ZX = *(*float64)(unsafe.Add(a, uint32(mT)))
	dl = mU + base.I32_trunc_sat_f64_u(ZX)
	Gl = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	mV = Gl - dm + mU
	Gm = *(*int32)(unsafe.Add(a, uint32(mV)))
	if Gm&2147483647 == 2147483646 {
		mZ = Gk
		goto cp
	}
	eg = float64(0)
	dn = *(*int32)(unsafe.Add(a, uint32(mV+-4)))
	if dn < 0 {
		ao = eg
		goto h
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dl)))
	if -1 < mW {
		gj = mW
		goto cq
	}
	U5 = *(*int64)(unsafe.Add(a, uint32(mT)+8))
	bs = base.I32_wrap_i64(U5)
	if 83 <= bs {
		goto mh
	}
	bt = 1
ap:
	gh = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if -1 < gh {
		goto mi
	}
	if dn < dm {
		ao = eg
		goto h
	}
	eh = base.F64_floor(base.F64_div(base.F64_convert_i32_s(dn-dm), base.F64_convert_i32_u(bt)))
	if base.F64_gt(eh, float64(-2.147483649e+09)) == 0 {
		goto cr
	}
	if base.F64_lt(eh, float64(2.147483648e+09)) == 0 {
		goto cr
	}
	gi = base.I32_trunc_sat_f64_s(eh)
mj:
	if gi < 0 {
		ao = eg
		goto h
	}
	gj = gi
cq:
	ao = base.F64_convert_i32_u(gj)
h:
	if base.F64_gt(ao, float64(-2.147483649e+09)) == 0 {
		goto cs
	}
	if base.F64_lt(ao, float64(2.147483648e+09)) == 0 {
		goto cs
	}
	m0 = base.I32_trunc_sat_f64_s(ao)
mk:
	m1 = m0
mg:
	if uint32(m1) <= uint32(dk) {
		goto co
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	if base.F64_lt(base.F64_abs(aZ), float64(9.223372036854776e+18)) == 0 {
		goto ml
	}
	m3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
mm:
	*(*uint8)(unsafe.Add(a, uint32(e+Gp+dk)+4)) = uint8(m3)
co:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = 0
	goto ac
kt:
	ZV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if base.F64_gt(bC, float64(-1)) == 0 {
		goto ct
	}
	if base.F64_lt(bC, float64(4.294967296e+09)) == 0 {
		goto ct
	}
	dj = base.I32_trunc_sat_f64_u(bC)
mn:
	if 2147483646 < uint32(dj) {
		goto cu
	}
	if base.F64_ne(bC, base.F64_convert_i32_u(dj)) != 0 {
		goto cu
	}
	gZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = gZ
	g0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gZ
	Fn2077(m, base.I32_trunc_sat_f64_u(ZV), dj, b+1312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = g0
mo:
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = U2
	goto ac
ct:
	if base.F64_gt(bC, float64(0)) != 0 {
		goto mp
	}
	mP = 0
mq:
	dj = mP
	goto mn
mp:
	mP = -1
	goto mq
cu:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = up
	uq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = uq
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = UY
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = up
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = uq
	Fn659(m, b+11168, b+1360, b+1344, b+1328)
	a = m.M
	Gi = m.ExcPending
	if Gi != 0 {
		goto a
	}
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = U0
	goto mo
cn:
	if base.F64_gt(bD, float64(0)) != 0 {
		goto mr
	}
	mQ = 0
ms:
	dk = mQ
	goto mf
mr:
	mQ = -1
	goto ms
cp:
	m0 = mZ
	goto mk
mh:
	if !(85 <= uint32(bs)) {
		bt = 2
		goto ap
	}
	if !(87 <= uint32(bs)) {
		bt = 4
		goto ap
	}
	if bs == 90 {
		goto mt
	}
	mX = 8
mu:
	if bs == 89 {
		goto mv
	}
	mY = mX
mw:
	bt = mY
	goto ap
mt:
	mX = 4
	goto mu
mv:
	mY = 2
	goto mw
cr:
	Gn = Fn1990(m, eh)
	a = m.M
	gi = Gn
	goto mj
mi:
	if gh*bt+dm <= dn {
		gj = gh
		goto cq
	}
	ao = eg
	goto h
cs:
	Go = Fn1990(m, ao)
	a = m.M
	mZ = Go
	goto cp
ml:
	if 9218868437227405311 < base.I64_reinterpret_f64(aZ)&9223372036854775807 {
		m2 = 0
		goto mx
	}
	wN = float64(4.294967296e+09)
	hl = base.F64_copysign(base.F64_sub(aZ, base.F64_mul(base.F64_trunc(base.F64_mul(aZ, float64(2.3283064365386963e-10))), wN)), aZ)
	if base.F64_lt(hl, float64(0)) != 0 {
		goto my
	}
	wO = hl
mz:
	m2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(wO))
mx:
	m3 = m2
	goto mm
my:
	wO = base.F64_add(hl, wN)
	goto mz
kw:
	Gu = Fn2003(m, m5, 72)
	a = m.M
	bu = Gu
	goto kx
bY:
	goto j7
kz:
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = uU
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = uU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = uT
	Fn2110(m, b+11168, b+1088, 108584, 1269576)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g1
	VH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = VL
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = VO
	Fn1939(m, b+11168, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	GU = m.ExcPending
	if GU != 0 {
		goto a
	}
	goto kR
kA:
	GH = Fn2003(m, m9, m8)
	a = m.M
	ay = GH
	goto kB
ad:
	dX = uA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto b0
kC:
	if base.F64_ge(H, float64(0)) == 0 {
		goto mA
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto ad
	}
mA:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto cv
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto cv
	}
	nd = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
mB:
	dX = base.I64_extend_i32_u(nd) | -2212217395085312
	goto b0
kD:
	uD = 9221120237041090560
	goto kE
cv:
	GI = 0
	nb = Fn1981(m, GI, 4)
	a = m.M
	GJ = *(*int32)(unsafe.Add(a, _consts[56]))
	gm = nb + GJ
	uE = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(gm)+8)) = uE
	*(*int32)(unsafe.Add(a, uint32(gm))) = base.F64_lt(H, float64(0))
	if uint64(uE) < 4294967296 {
		goto mC
	}
	nc = 2
mD:
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = nc
	nd = nb
	goto mB
mC:
	nc = 1
	goto mD
kF:
	uF = -2243003720663040
	goto kG
ae:
	dY = uG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto b1
kH:
	if base.F64_ge(I, float64(0)) == 0 {
		goto mE
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto ae
	}
mE:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto cw
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto cw
	}
	ni = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
mF:
	dY = base.I64_extend_i32_u(ni) | -2212217395085312
	goto b1
kI:
	uJ = 9221120237041090560
	goto kJ
cw:
	GM = 0
	ng = Fn1981(m, GM, 4)
	a = m.M
	GN = *(*int32)(unsafe.Add(a, _consts[56]))
	gn = ng + GN
	uK = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(gn)+8)) = uK
	*(*int32)(unsafe.Add(a, uint32(gn))) = base.F64_lt(I, float64(0))
	if uint64(uK) < 4294967296 {
		goto mG
	}
	nh = 2
mH:
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = nh
	ni = ng
	goto mF
mG:
	nh = 1
	goto mH
kK:
	uL = -2243003720663040
	goto kL
af:
	dZ = uM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto b2
kM:
	if base.F64_ge(J, float64(0)) == 0 {
		goto mI
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto af
	}
mI:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto cx
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto cx
	}
	nn = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
mJ:
	dZ = base.I64_extend_i32_u(nn) | -2212217395085312
	goto b2
kN:
	uP = 9221120237041090560
	goto kO
cx:
	GP = 0
	nl = Fn1981(m, GP, 4)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, _consts[56]))
	gp = nl + GQ
	uQ = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = uQ
	*(*int32)(unsafe.Add(a, uint32(gp))) = base.F64_lt(J, float64(0))
	if uint64(uQ) < 4294967296 {
		goto mK
	}
	nm = 2
mL:
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = nm
	nn = nl
	goto mJ
mK:
	nm = 1
	goto mL
kP:
	uR = -2243003720663040
	goto kQ
b3:
	VS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = VS
	Z2 = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Z2
	VT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = VT
	VU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = VU
	Fn364(m, b+11168, l1, b+896)
	a = m.M
	GY = m.ExcPending
	if GY != 0 {
		goto a
	}
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = VW
	if 33030144 <= uint32(b+11168) {
		goto cy
	}
	GZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(GZ-(b+11168)) < 131073 {
		goto cy
	}
	Fn474(m, b+11168)
	a = m.M
	G1 = m.ExcPending
	if G1 != 0 {
		goto a
	}
cy:
	Z3 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Z3
	uV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = uV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = uV
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = VX
	Fn2110(m, b+11136, b+880, 86240, 1089864)
	a = m.M
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V3
	Fn1300(m, b+11120, b+864, b+848, b+832)
	a = m.M
	G3 = m.ExcPending
	if G3 != 0 {
		goto a
	}
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = V5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aG
	V6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = V6
	Z4 = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Z4
	if ak&4294967295 != 72 {
		goto mM
	}
	np = 72
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[52]))))
	gr = ag * 12
	dt = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[53])))
	G4 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[54])))
	if uint32(G4) <= uint32(dt) {
		goto mN
	}
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[53]))) = dt + nq
	G5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(G5+int32(uint32(dt)>>4)))) = uint8(np)
	az = dt
mO:
	du = e + az
	uW = 3
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = uW
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = az + 16
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	V7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = V8
	nr = b + 720
	K = *(*float64)(unsafe.Add(a, uint32(nr)))
	uX = *(*int64)(unsafe.Add(a, uint32(nr)+8))
	uY = uX + -1
	if uint64(uW) < uint64(uY) {
		goto aq
	}
	switch base.I32_wrap_i64(uY) {
	default:
	case 1, 2:
		goto aq
	case 3:
		goto mP
	}
	uZ = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(uZ) {
		goto mQ
	}
	u0 = uZ
mR:
	d0 = u0
cz:
	G9 = 0
	Ha = *(*int32)(unsafe.Add(a, _consts[56]))
	nv = Ha + az
	*(*int32)(unsafe.Add(a, uint32(nv))) = 1
	if d0 == 0 {
		goto mS
	}
	u2 = d0
mT:
	*(*int64)(unsafe.Add(a, uint32(nv+G9)+16)) = u2
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Wa
	nw = b + 704
	L = *(*float64)(unsafe.Add(a, uint32(nw)))
	u3 = *(*int64)(unsafe.Add(a, uint32(nw)+8))
	u4 = u3 + -1
	if 3 < uint64(u4) {
		goto ar
	}
	switch base.I32_wrap_i64(u4) {
	default:
	case 1, 2:
		goto ar
	case 3:
		goto mU
	}
	u5 = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(u5) {
		goto mV
	}
	u6 = u5
mW:
	d1 = u6
cA:
	Hd = *(*int32)(unsafe.Add(a, _consts[56]))
	nA = Hd + az
	*(*int32)(unsafe.Add(a, uint32(nA))) = 2
	if d1 == 0 {
		goto mX
	}
	u8 = d1
mY:
	*(*int64)(unsafe.Add(a, uint32(nA+8)+16)) = u8
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Wc
	nB = b + 688
	N = *(*float64)(unsafe.Add(a, uint32(nB)))
	u9 = *(*int64)(unsafe.Add(a, uint32(nB)+8))
	va = u9 + -1
	if 3 < uint64(va) {
		goto as
	}
	switch base.I32_wrap_i64(va) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto mZ
	}
	vb = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(vb) {
		goto m0
	}
	vc = vb
m1:
	d2 = vc
cB:
	Hg = *(*int32)(unsafe.Add(a, _consts[56]))
	nF = Hg + az
	*(*int32)(unsafe.Add(a, uint32(nF))) = 3
	if d2 == 0 {
		goto m2
	}
	ve = d2
m3:
	*(*int64)(unsafe.Add(a, uint32(nF+16)+16)) = ve
	*(*int32)(unsafe.Add(a, uint32(du))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = base.F64_convert_i32_u(az)
	vf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = vf
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = vf
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Wf
	Fn669(m, b+11168, b+672, b+656)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto a
	}
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Wh
m4:
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Ws
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Wt
	goto ag
kS:
	if g3 == 0 {
		goto ag
	}
	VQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = VR
	gq = b + 912
	g4 = *(*int64)(unsafe.Add(a, uint32(gq)+8))
	if g4 != 1 {
		goto m5
	}
	wR = *(*float64)(unsafe.Add(a, uint32(gq)))
	wS = float64(0)
	ds = base.F64_gt(wR, wS) | base.F64_lt(wR, wS)
at:
	if ds == 0 {
		goto ag
	}
	goto b3
m5:
	hm = *(*float64)(unsafe.Add(a, uint32(gq)))
	if g4&-129 == 67 {
		GV = 0
		GW = *(*int32)(unsafe.Add(a, _consts[56]))
		GX = *(*int32)(unsafe.Add(a, uint32(GW+base.I32_trunc_sat_f64_u(hm))))
		ds = base.B2i32(GX != GV)
		goto at
	}
	if g4 == 4 {
		ds = base.F64_ne(hm, float64(0))
		goto at
	}
	ds = base.B2i32(base.I32_trunc_sat_f64_u(hm) != 0)
	goto at
mM:
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = vg
	Fn2110(m, b+11168, b+816, 108584, 1269648)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g5
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Wm
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Wp
	Fn1939(m, b+11168, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	Wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Wr
	goto m4
mN:
	G6 = Fn2003(m, nq, np)
	a = m.M
	az = G6
	goto mO
aq:
	d0 = uX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto cz
mP:
	if base.F64_ge(K, float64(0)) == 0 {
		goto m6
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto aq
	}
m6:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto cC
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto cC
	}
	nu = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
m7:
	d0 = base.I64_extend_i32_u(nu) | -2212217395085312
	goto cz
mQ:
	u0 = 9221120237041090560
	goto mR
cC:
	G7 = 0
	ns = Fn1981(m, G7, 4)
	a = m.M
	G8 = *(*int32)(unsafe.Add(a, _consts[56]))
	gs = ns + G8
	u1 = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(gs)+8)) = u1
	*(*int32)(unsafe.Add(a, uint32(gs))) = base.F64_lt(K, float64(0))
	if uint64(u1) < 4294967296 {
		goto m8
	}
	nt = 2
m9:
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = nt
	nu = ns
	goto m7
m8:
	nt = 1
	goto m9
mS:
	u2 = -2243003720663040
	goto mT
ar:
	d1 = u3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto cA
mU:
	if base.F64_ge(L, float64(0)) == 0 {
		goto na
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto ar
	}
na:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto cD
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto cD
	}
	nz = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
nb:
	d1 = base.I64_extend_i32_u(nz) | -2212217395085312
	goto cA
mV:
	u6 = 9221120237041090560
	goto mW
cD:
	Hb = 0
	nx = Fn1981(m, Hb, 4)
	a = m.M
	Hc = *(*int32)(unsafe.Add(a, _consts[56]))
	gt = nx + Hc
	u7 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(gt)+8)) = u7
	*(*int32)(unsafe.Add(a, uint32(gt))) = base.F64_lt(L, float64(0))
	if uint64(u7) < 4294967296 {
		goto nc
	}
	ny = 2
nd:
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = ny
	nz = nx
	goto nb
nc:
	ny = 1
	goto nd
mX:
	u8 = -2243003720663040
	goto mY
as:
	d2 = u9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto cB
mZ:
	if base.F64_ge(N, float64(0)) == 0 {
		goto ne
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto as
	}
ne:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto cE
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto cE
	}
	nE = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
nf:
	d2 = base.I64_extend_i32_u(nE) | -2212217395085312
	goto cB
m0:
	vc = 9221120237041090560
	goto m1
cE:
	He = 0
	nC = Fn1981(m, He, 4)
	a = m.M
	Hf = *(*int32)(unsafe.Add(a, _consts[56]))
	gu = nC + Hf
	vd = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(gu)+8)) = vd
	*(*int32)(unsafe.Add(a, uint32(gu))) = base.F64_lt(N, float64(0))
	if uint64(vd) < 4294967296 {
		goto ng
	}
	nD = 2
nh:
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = nD
	nE = nC
	goto nf
ng:
	nD = 1
	goto nh
m2:
	ve = -2243003720663040
	goto m3
kT:
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = vE
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = vE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = vD
	Fn2110(m, b+11168, b+560, 108584, 1269720)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g7
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = WZ
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W1
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = W2
	Fn1939(m, b+11168, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = W4
	goto b4
kU:
	Hr = Fn2003(m, nH, nG)
	a = m.M
	aA = Hr
	goto kV
ah:
	d3 = vk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto b6
kW:
	if base.F64_ge(O, float64(0)) == 0 {
		goto ni
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto ah
	}
ni:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto cF
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto cF
	}
	nL = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
nj:
	d3 = base.I64_extend_i32_u(nL) | -2212217395085312
	goto b6
kX:
	vn = 9221120237041090560
	goto kY
cF:
	Hs = 0
	nJ = Fn1981(m, Hs, 4)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, _consts[56]))
	gw = nJ + Ht
	vo = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(gw)+8)) = vo
	*(*int32)(unsafe.Add(a, uint32(gw))) = base.F64_lt(O, float64(0))
	if uint64(vo) < 4294967296 {
		goto nk
	}
	nK = 2
nl:
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = nK
	nL = nJ
	goto nj
nk:
	nK = 1
	goto nl
kZ:
	vp = -2243003720663040
	goto k0
ai:
	d4 = vq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto b7
k1:
	if base.F64_ge(P, float64(0)) == 0 {
		goto nm
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto ai
	}
nm:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto cG
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto cG
	}
	nQ = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
nn:
	d4 = base.I64_extend_i32_u(nQ) | -2212217395085312
	goto b7
k2:
	vt = 9221120237041090560
	goto k3
cG:
	Hw = 0
	nO = Fn1981(m, Hw, 4)
	a = m.M
	Hx = *(*int32)(unsafe.Add(a, _consts[56]))
	gx = nO + Hx
	vu = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(gx)+8)) = vu
	*(*int32)(unsafe.Add(a, uint32(gx))) = base.F64_lt(P, float64(0))
	if uint64(vu) < 4294967296 {
		goto no
	}
	nP = 2
np:
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = nP
	nQ = nO
	goto nn
no:
	nP = 1
	goto np
k4:
	vv = -2243003720663040
	goto k5
aj:
	d5 = vw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto b8
k6:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto nq
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto aj
	}
nq:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto cH
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto cH
	}
	nV = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
nr:
	d5 = base.I64_extend_i32_u(nV) | -2212217395085312
	goto b8
k7:
	vz = 9221120237041090560
	goto k8
cH:
	Hz = 0
	nT = Fn1981(m, Hz, 4)
	a = m.M
	HA = *(*int32)(unsafe.Add(a, _consts[56]))
	gy = nT + HA
	vA = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(gy)+8)) = vA
	*(*int32)(unsafe.Add(a, uint32(gy))) = base.F64_lt(Q, float64(0))
	if uint64(vA) < 4294967296 {
		goto ns
	}
	nU = 2
nt:
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = nU
	nV = nT
	goto nr
ns:
	nU = 1
	goto nt
k9:
	vB = -2243003720663040
	goto la
lb:
	wT = float64(1)
	goto lc
le:
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v1
	Fn2110(m, b+11168, b+304, 108584, 1269792)
	a = m.M
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g9
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Xw
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Xy
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = XA
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = XC
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = XD
	Fn1939(m, b+11168, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = XF
	goto lw
lf:
	HM = Fn2003(m, nY, nX)
	a = m.M
	aB = HM
	goto lg
ak:
	d6 = vI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto ca
lh:
	if base.F64_ge(R, float64(0)) == 0 {
		goto nu
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto ak
	}
nu:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto cI
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto cI
	}
	n2 = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
nv:
	d6 = base.I64_extend_i32_u(n2) | -2212217395085312
	goto ca
li:
	vL = 9221120237041090560
	goto lj
cI:
	HN = 0
	n0 = Fn1981(m, HN, 4)
	a = m.M
	HO = *(*int32)(unsafe.Add(a, _consts[56]))
	gA = n0 + HO
	vM = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(gA)+8)) = vM
	*(*int32)(unsafe.Add(a, uint32(gA))) = base.F64_lt(R, float64(0))
	if uint64(vM) < 4294967296 {
		goto nw
	}
	n1 = 2
nx:
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = n1
	n2 = n0
	goto nv
nw:
	n1 = 1
	goto nx
lk:
	vN = -2243003720663040
	goto ll
al:
	d7 = vO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto cb
lm:
	if base.F64_ge(S, float64(0)) == 0 {
		goto ny
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto al
	}
ny:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto cJ
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto cJ
	}
	n7 = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
nz:
	d7 = base.I64_extend_i32_u(n7) | -2212217395085312
	goto cb
ln:
	vR = 9221120237041090560
	goto lo
cJ:
	HR = 0
	n5 = Fn1981(m, HR, 4)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, _consts[56]))
	gB = n5 + HS
	vS = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = vS
	*(*int32)(unsafe.Add(a, uint32(gB))) = base.F64_lt(S, float64(0))
	if uint64(vS) < 4294967296 {
		goto nA
	}
	n6 = 2
nB:
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = n6
	n7 = n5
	goto nz
nA:
	n6 = 1
	goto nB
lp:
	vT = -2243003720663040
	goto lq
am:
	d8 = vU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto cc
lr:
	if base.F64_ge(T, float64(0)) == 0 {
		goto nC
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto am
	}
nC:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto cK
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto cK
	}
	oc = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
nD:
	d8 = base.I64_extend_i32_u(oc) | -2212217395085312
	goto cc
ls:
	vX = 9221120237041090560
	goto lt
cK:
	HU = 0
	oa = Fn1981(m, HU, 4)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, _consts[56]))
	gC = oa + HV
	vY = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(gC)+8)) = vY
	*(*int32)(unsafe.Add(a, uint32(gC))) = base.F64_lt(T, float64(0))
	if uint64(vY) < 4294967296 {
		goto nE
	}
	ob = 2
nF:
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = ob
	oc = oa
	goto nD
nE:
	ob = 1
	goto nF
lu:
	vZ = -2243003720663040
	goto lv
lx:
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = wb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = wb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = wa
	Fn2110(m, b+11168, b+96, 108584, 1269864)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = hb
	wc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+480)))
	aac = *(*float64)(unsafe.Add(a, uint32(d)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = aac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wc
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = XW
	Fn1300(m, b+11168, b+80, b+64, b+48)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = XY
	goto lF
ly:
	H3 = Fn2003(m, of, oe)
	a = m.M
	bv = H3
	goto lz
an:
	d9 = v3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto cd
lA:
	if base.F64_ge(U, float64(0)) == 0 {
		goto nG
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto an
	}
nG:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto cL
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto cL
	}
	oj = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
nH:
	d9 = base.I64_extend_i32_u(oj) | -2212217395085312
	goto cd
lB:
	v6 = 9221120237041090560
	goto lC
cL:
	H4 = 0
	oh = Fn1981(m, H4, 4)
	a = m.M
	H5 = *(*int32)(unsafe.Add(a, _consts[56]))
	gE = oh + H5
	v7 = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(gE)+8)) = v7
	*(*int32)(unsafe.Add(a, uint32(gE))) = base.F64_lt(U, float64(0))
	if uint64(v7) < 4294967296 {
		goto nI
	}
	oi = 2
nJ:
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = oi
	oj = oh
	goto nH
nI:
	oi = 1
	goto nJ
lD:
	v8 = -2243003720663040
	goto lE
}
func Fn926(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, b, k, r, ai, B, aj, ak, C, al, s, D, h, E, t int32
	var c, am, F, f, u, an, ao, d, v, w, ap, aq, x, y, ar, as int32
	var G, at, H, I, e, i, J, K, z, l, au, av, aw, n, o, ax int32
	var ay, az, A, L, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var N, aJ, aK, O, P, aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, aT int64
	var S, p, aU, aV, aW, T, q, aX, aY, aZ, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad int64
	var a0, a1, a2, g, a3, a4, j, a5, ae, af float64
	_, _, _, _, _ = ag, ai, ak, am, ay
	ag = 0
	ah = m.G0
	b = ah - 464
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	k = *(*int32)(unsafe.Add(a, _consts[684]))
	r = *(*int32)(unsafe.Add(a, _consts[685]))
	if r <= k {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, _consts[686]))
	if base.F64_eq(a0, float64(0)) != 0 {
		goto f
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	a1 = *(*float64)(unsafe.Add(a, _consts[687]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(a1)+k<<1)+4)))
	s = B
	D = aj
g:
	if D != 60 {
		goto d
	}
	h = k + 1
	*(*int32)(unsafe.Add(a, _consts[684])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	if r <= h {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	t = r
	c = h
	g = float64(0)
i:
	am = 0
	a3 = *(*float64)(unsafe.Add(a, _consts[687]))
	F = base.I32_trunc_sat_f64_u(a3)
	f = s + F
	a4 = *(*float64)(unsafe.Add(a, _consts[686]))
	u = base.F64_eq(a4, float64(0))
	if u != 0 {
		goto j
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1)+4)))
	d = an
k:
	if d == 62 {
		goto l
	}
	if d&64512 != 55296 {
		goto m
	}
	v = 1
	w = c + v
	if t <= w {
		e = d
		j = g
		i = v
		goto b
	}
	if u != 0 {
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1)+4)))
	x = ap
o:
	if x&64512 != 56320 {
		e = d
		j = g
		i = v
		goto b
	}
	e = d<<10 + x + -56613888
	j = g
	i = 2
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn1197(m, b+448, e, b+192)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[52]))))
	z = E * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	if uint32(au) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53]))) = l + K
	av = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l)>>4)))) = uint8(J)
	n = l
r:
	o = s + n
	if e != 0 {
		goto s
	}
	O = -2243003720663040
t:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn734(m, b+368, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn896(m, b+448, b+160, b+144)
	a = m.M
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[684]))
	A = az + i
	*(*int32)(unsafe.Add(a, _consts[684])) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	L = *(*int32)(unsafe.Add(a, _consts[685]))
	if A < L {
		t = L
		c = A
		g = j
		goto i
	}
h:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = 4673647896699076608
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn902(m, b, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = 4673676484001398784
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn902(m, b, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn902(m, b, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn902(m, b, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn902(m, b, b+224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = 4673639100606054400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn902(m, b, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = 0
	C = *(*int32)(unsafe.Add(a, _consts[56]))
	a2 = *(*float64)(unsafe.Add(a, _consts[687]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(a2)+k)+4)))
	s = C
	D = al
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[684])) = c + 1
	if h == c {
		goto u
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
c:
	m.G0 = b + 464
	return
j:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+c)+4)))
	d = ao
	goto k
m:
	if d == 92 {
		goto x
	}
	e = d
	j = g
	i = 1
	goto b
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+w)+4)))
	x = aq
	goto o
x:
	y = c + 1
	if t <= y {
		goto e
	}
	if u != 0 {
		goto y
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f+y<<1)+4)))
	G = ar
z:
	if G != 117 {
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[684])) = c + 2
	H = *(*int32)(unsafe.Add(a, _consts[688]))
	*(*int32)(unsafe.Add(a, _consts[688])) = H | 16
	I = Fn643(m, 117)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[688])) = H
	if I <= -1 {
		goto v
	}
	e = I
	j = float64(1)
	i = at
	goto b
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+y)+4)))
	G = as
	goto z
q:
	aw = Fn2003(m, K, J)
	a = m.M
	n = aw
	goto r
s:
	O = base.I64_reinterpret_f64(base.F64_convert_i32_u(e))
	goto t
a:
	return
w:
	aB = *(*int32)(unsafe.Add(a, _consts[689]))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	ae = base.F64_convert_i32_s(c)
	af = base.F64_convert_i32_s(h)
	if aB != 195 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn1154(m, l0, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
A:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	T = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	Fn1195(m, l0, b+96, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1955(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
