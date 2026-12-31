package p5

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p4"
	"unsafe"
)

func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, g0, b, ds, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, d, e, f int32
	var g, bh, bi, bm, bz, dt, g1, g2, g3, g4, g5, J, g6, g7, K, g8 int32
	var g9, ha, L, N, hb, hc, hd, he, ci, hf, bL, hg, hh, aA, du, cj int32
	var hi, hj, hk, dv, dw, dx, dy, ck, hl, cl, cm, hm, hn, ho, hp, hq int32
	var hr, bM, bN, cn, dz, dA, dB, az, bf, hs, ht, dC, dD, dE, co, hu int32
	var cp, cq, hv, hw, bO, dF, dG, dH, cr, hx, dI, dJ, hy, hz, cs, ct int32
	var cu, dK, dL, dM, dN, cv, b0, dO, hA, dP, cw, bn, bA, dQ, cx, hB int32
	var hC, hD, hE, hF, hG, hH, bP, ax, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var cy, bo, bB, hQ, hR, hS, hT, hU, hV, hW, bd, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, dR, dS, dT, cz, h8, cA, cB, h9, ia, bQ int32
	var dU, dV, dW, cC, ib, dX, dY, ic, id, cD, cE, cF, dZ, d0, d1, d2 int32
	var cG, b1, d3, d4, bg, ie, ig, cH, bp, bC, d5, cI, ih, ii, ij, ik int32
	var il, im, in, aE, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF, b2, iG, iH, iI, iJ, d6, iK, iL, iM, d7 int32
	var iN, iO, d8, W, X, Y, Z, aa, ab, ac, ad, ae, R, S, af, ag int32
	var ah, ai, aj, ak, al, T, am, U, an, Q, P, aq, ao, ap, V, cJ int32
	var av, d9, iP, iQ, ea, eb, ec, cK, iR, ed, ee, iS, iT, cL, cM, cN int32
	var ef, eg, eh, ei, cO, b3, ej, iU, ek, el, cP, bq, bD, em, cQ, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, b4, ay, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, en, eo, cR, b5, jg, jh, ji, bR, b6, ep int32
	var jj, eq, jk, cS, er, es, jl, jm, et, eu, ev, ew, cT, b7, jn, jo int32
	var jp, bE, bF, ex, jq, ey, jr, cU, ez, eA, js, jt, eB, eC, ju, eD int32
	var jv, cV, eE, eF, jw, eG, jx, jy, jz, jA, jB, jC, jD, eH, eI, jE int32
	var jF, eJ, cW, cX, bS, eK, jG, jH, eL, jI, eM, jJ, eN, eO, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, cY, j7, j8, j9, b8, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, cZ, eP, be, kj, kk, eQ, eR, eS, c0, kl, c1, c2, km int32
	var kn, bT, eT, eU, eV, c3, ko, eW, eX, kp, kq, c4, c5, c6, eY, eZ int32
	var e0, e1, c7, b9, e2, kr, e3, c8, br, bG, e4, c9, ks, kt, ku, kv int32
	var kw, kx, ky, aF, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, aB, a9, ba, bb, kQ, kR, kS, kT, e5, da, kU, kV, kW, ca int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, e6, e7, db, e8 int32
	var e9, k9, dc, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH int32
	var fa, bH, O, lI, lJ, H, lK, lL, fb, lM, lN, lO, lP, lQ, dd, fc float64
	var de, bU, lR, lS, lT, lU, bV, lV, bW, lW, fd, fe, ff, lX, fg, lY float64
	var lZ, bs, l7, l8, l9, fh, fi, fj, ma, fk, mb, mc, ar, fl, at, md float64
	var me, mf, bX, mg, mh, bj, bk, bl, mi, mj, mk, ml, fm, fn, fo, fp float64
	var fq, df, dg, dh, mm, mn, mo, mp, bY, mq, mr, fr, fs, ft, ms, fu float64
	var aC, bc, mt, cb, fv, mu, fw, fx, fy, fz, di, mv, c, mw float64
	var bI, au, mx, my, mz, mA, mB, mC, mD, mE, I, bJ, mF, mG, mH, mI int64
	var cc, mJ, mK, mL, cd, mM, mN, mO, mP, mQ, mR, mS, fA, fB, mT, mU int64
	var fC, bt, fD, fE, mV, mW, mX, mY, mZ, fF, fG, bZ, fH, m0, m1, m2 int64
	var m3, m4, m5, m6, fI, m7, m8, m9, na, nb, nc, fJ, nd, ne, nf, ng int64
	var ce, nh, bu, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw, nx, ny, nz, fK, fL, nA, fM, nB, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX int64
	var nY, nZ, n0, n1, n2, n3, n4, n5, bv, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, fN, fO, oo, fP, op int64
	var oq, or, os, ot, fQ, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	var oV, oW, oX, oY, fR, oZ, o0, o1, o2, o3, o4, fS, o5, o6, o7, o8 int64
	var o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, fT, pn int64
	var po, pp, pq, pr, ps, fU, fV, pt, pu, pv, pw, px, bw, py, pz, pA int64
	var pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, fW int64
	var fX, pQ, fY, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int64
	var p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj int64
	var qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, fZ, qw, qx, qy int64
	var qz, qA, qB, f0, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN int64
	var qO, qP, f1, qQ, qR, qS, qT, dj, dk, f2, qU, qV, qW, qX, qY, qZ int64
	var q0, q1, q2, f3, q3, q4, q5, q6, q7, q8, q9, as, f4, ra, rb, rc int64
	var rd, re, rf, rg, f5, rh, ri, rj, rk, rl, rm, rn, f6, bx, f7, ro int64
	var rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, dl, rC, rD int64
	var rE, rF, rG, rH, dm, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, f8, f9, sk, sl, sm int64
	var sn, ga, gb, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA int64
	var sB, sC, sD, gc, gd, ge, gf, gg, cf, gh, gi, sE, sF, gj, gk, gl int64
	var gm, gn, cg, gp, sG, sH, gq, gr, gs, gt, gu, ch, gv, gw, gx, sI int64
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, gy, gz, sT, gA, sU, sV int64
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb int64
	var tc, td, te, tf, tg, th, ti, tj, tk, gB, gC, tl, tm, gD, gE, tn int64
	var to, gF, gG, tp, tq, gH, gI, tr, ts, tt, tu, tv, tw, gJ, tx, ty int64
	var tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int64
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4 int64
	var t5, dn, t6, t7, t8, do, t9, ua, ub, uc, ud, ue, uf, ug, gK, uh int64
	var ui, uj, uk, ul, um, gL, gM, un, uo, gN, up, uq, ur, us, ut, uu int64
	var uv, gO, uw, ux, uy, uz, uA, uB, gP, uC, uD, uE, uF, dp, uG, by int64
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW int64
	var uX, uY, gQ, gR, uZ, gS, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9 int64
	var va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp int64
	var vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF int64
	var vG, vH, vI, vJ, gT, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, vX, gU, vY, vZ, aD, bK, v0, v1, gV, v2, gW, v3, v4, v5 int64
	var v6, dq, v7, v8, v9, dr, wa, wb, gX, wc, wd, we, wf, wg, wh, gY int64
	var wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx int64
	var wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, gZ int64
	_, _, _, _, _ = jD, jF, jG, j2, j4
	aw = 0
	fa = float64(0)
	g0 = m.G0
	b = g0 - 7952
	m.G0 = b
	ds = -1
	h = aw
	i = aw
	j = aw
	k = aw
	l = aw
	n = aw
	o = aw
	p = aw
	q = aw
	r = aw
	s = aw
	t = aw
	u = aw
	v = aw
	w = aw
	x = aw
	y = aw
	z = aw
	A = aw
	B = aw
	C = aw
	D = aw
	E = aw
	F = aw
	G = aw
	d = aw
	e = aw
	f = aw
	g = aw
	bh = aw
	bi = aw
	bm = aw
	bz = aw
	bI = 0
	bH = fa
	dt = aw
	O = fa
ay:
	if ds == 1 {
		goto az
	}
	if 33030144 <= uint32(b+5536) {
		goto O
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g1-(b+5536)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	Fn390(m, b+5536)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		c = O
		goto a
	}
O:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = my
	Fn1867(m, b+5120, b+3528, 94096, 1192224)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		c = O
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = mz
	lI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	mA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mB
	Fn1867(m, b+5104, b+3512, 92968, 1192296)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		c = O
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mC
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	mD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mE
	Fn1867(m, b+5088, b+3496, 83040, 1192368)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		c = O
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = I
	H = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = H
	J = l3 + 8
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bJ != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		c = O
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = gZ
	m.G0 = b + 7952
	return
a:
	k8 = int32(m.ExcTag)
	wG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if k8 == 0 {
		goto aC
	}
	m.ExcPending = 1
aD:
	return
c:
	if base.I32_wrap_i64(aD) != 7 {
		goto aE
	}
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		cb = float64(0)
		goto aF
	}
aE:
	kQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	mt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	cb = base.F64_convert_i32_u(base.B2i32(kQ != 7) | base.B2i32(base.I32_trunc_sat_f64_u(mt) != 0))
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cb
	fv = float64(0)
	if base.F64_gt(cb, fv)|base.F64_lt(cb, fv) != 1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v1
	Fn1867(m, b+3664, b+920, 83048, 1195176)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		c = bc
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gV
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 0
	gW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = gW
	if gV != gW {
		goto aH
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	e5 = base.F64_gt(mu, float64(0))
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(e5)
aG:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dq
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v7
	if 1 < uint64(dq+-1) {
		goto aJ
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fx = float64(0)
	if base.F64_gt(fw, fx)|base.F64_lt(fw, fx) == 1 {
		goto P
	}
i:
	if base.I32_wrap_i64(bK) != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	Fn1758(m, 42, 67216)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		c = bc
		goto a
	}
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 0
	eP = base.I32_wrap_i64(cc)
	be = e
	dh = float64(0)
aL:
	gN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = gN
	up = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if up != gN {
		goto aM
	}
	mm = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(dh, mm) != 0 {
		goto R
	}
	aG = h
	aH = i
	aI = j
	aJ = k
	aK = l
	aL = n
	aM = o
	aN = p
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = u
	aT = v
	aU = w
	aV = x
	aW = y
	aX = z
	aY = A
	aZ = B
	a0 = C
	a1 = D
	a2 = E
	a3 = F
	a4 = G
	a5 = d
	a6 = be
	a7 = f
	a8 = g
	aB = L
	a9 = N
	ba = K
	bb = J
	aD = I
	aC = H
	bK = bJ
	bc = O
	goto c
S:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bZ
	aG = h
	aH = i
	aI = j
	aJ = k
	aK = l
	aL = n
	aM = o
	aN = p
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = u
	aT = v
	aU = w
	aV = x
	aW = y
	aX = z
	aY = A
	aZ = B
	a0 = C
	a1 = D
	a2 = E
	a3 = F
	a4 = G
	a5 = d
	a6 = e
	a7 = az
	a8 = bf
	aB = L
	a9 = N
	ba = K
	bb = J
	aD = I
	aC = H
	bK = bJ
	bc = O
	goto c
T:
	cJ = d8
	av = i
	d9 = dt
	at = fl
U:
	switch cJ {
	case 0:
		goto aN
	default:
	}
	if d9 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	te = *(*int64)(unsafe.Add(a, uint32(l3)))
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = te
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = td
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ti
	Fn196(m, b+3888, l1, b+1384, b+1368, b+1352, b+1336)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = tk
	Fn1867(m, b+3872, b+1320, 83024, 1194384)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		c = at
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = tm
	Fn1867(m, b+3856, b+1304, 80136, 1194456)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		c = at
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = to
	Fn1867(m, b+3840, b+1288, 82912, 1194528)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		c = at
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = tq
	Fn1867(m, b+3824, b+1272, 82936, 1194600)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		c = at
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gH
	Fn52(m, b+3808, b+1256, b+1240, b+1224, b+1208)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		c = at
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if jQ != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		c = at
		goto a
	}
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = pm
	dR = b + 2056
	dS = 96800
	dT = 9
	fT = *(*int64)(unsafe.Add(a, uint32(dR)+8))
	if fT&-129 == 67 {
		goto aR
	}
	bQ = 0
d:
	if bQ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ps
	dU = b + 2040
	dV = 96816
	dW = 25
	fU = *(*int64)(unsafe.Add(a, uint32(dU)+8))
	if fU&-129 == 67 {
		goto aS
	}
	b1 = 0
j:
	if b1 != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[94]))
	d4 = base.I32_wrap_i64(cc)
	bg = d
	bs = float64(0)
aT:
	fV = 1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fV
	pt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if pt != fV {
		goto aU
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bs, l7) != 0 {
		goto W
	}
	aG = h
	aH = i
	aI = j
	aJ = k
	aK = l
	aL = n
	aM = o
	aN = p
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = u
	aT = v
	aU = w
	aV = x
	aW = y
	aX = z
	aY = A
	aZ = B
	a0 = C
	a1 = D
	a2 = E
	a3 = F
	a4 = G
	a5 = bg
	a6 = e
	a7 = f
	a8 = g
	aB = L
	a9 = N
	ba = K
	bb = J
	aD = I
	aC = H
	bK = bJ
	bc = O
	goto c
az:
	d8 = 1
	W = h
	X = j
	Y = k
	Z = l
	aa = n
	ab = o
	ac = p
	ad = q
	ae = r
	R = s
	S = t
	af = u
	ag = v
	ah = w
	ai = x
	aj = y
	ak = z
	al = A
	T = B
	am = C
	U = D
	an = E
	Q = F
	P = G
	aq = bh
	ao = bi
	ap = bm
	V = bz
	as = bI
	ar = bH
	fl = O
	goto T
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = mI
	Fn529(m, b+5072, b+3480, 94096, b+3464, 1192440, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		c = O
		goto a
	}
	K = l5 + 8
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if cc != 72 {
		goto aV
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[94]))
	lK = *(*float64)(unsafe.Add(a, uint32(l5)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(lK))))
	fb = base.F64_convert_i32_u(g9)
	cd = 1
aW:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cd
	*(*float64)(unsafe.Add(a, uint32(l4))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	L = b + 5480
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	N = l4 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mN
	Fn1867(m, b+5040, b+3432, 93984, 1192512)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		c = O
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if hc != 7 {
		goto aX
	}
	lM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if base.I32_trunc_sat_f64_u(lM) == 0 {
		goto aQ
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = mP
	Fn1867(m, b+5440, b+3416, 93984, 1192584)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = mR
	Fn1867(m, b+5424, b+3400, 94056, 1192656)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		c = O
		goto a
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mS
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fA
	lN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	ci = base.I32_trunc_sat_f64_u(lN)
	fB = fA & 4294967295
	if fB != 7 {
		goto X
	}
	if ci != 0 {
		goto X
	}
	hf = *(*int32)(unsafe.Add(a, _consts[94]))
	cZ = hf
	goto Q
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mK
	Fn1167(m, b+5056, b+3448)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		c = O
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	lL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	fb = lL
	cd = mL
	goto aW
X:
	bL = base.I32_wrap_i64(fB)
	if bL != 33 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mU
	hg = 0
	hh = m.G0
	aA = hh - 48
	m.G0 = aA
	du = *(*int32)(unsafe.Add(a, _consts[94]))
	lO = *(*float64)(unsafe.Add(a, uint32(b+3384)))
	cj = du + base.I32_trunc_sat_f64_u(lO)
	hi = *(*int32)(unsafe.Add(a, uint32(cj)))
	if hi == hg {
		goto aZ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if hj != 0 {
		goto a0
	}
aZ:
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+40)) = fC
	*(*int64)(unsafe.Add(a, uint32(aA)+32)) = fC
e:
	fE = *(*int64)(unsafe.Add(a, uint32(aA)+40))
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = fE
	mV = *(*int64)(unsafe.Add(a, uint32(aA)+32))
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = mV
	dv = base.I32_wrap_i64(fE)
	if dv == 33 {
		goto a1
	}
	if dv != 6 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 4665131079630323712
Y:
	m.G0 = aA + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mZ
	dw = b + 3368
	dx = 7664
	dy = 6
	fF = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	if fF&-129 == 67 {
		goto a3
	}
	bM = 0
f:
	dd = base.F64_convert_i32_s(bM)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dd
	bN = *(*int32)(unsafe.Add(a, _consts[94]))
	if base.F64_eq(dd, float64(0)) != 0 {
		cZ = bN
		goto Q
	}
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fG
	cn = bN + ci
	fc = float64(0)
	dz = -129
	dA = 67
	dB = base.I32_wrap_i64(cc)
	az = f
	bf = g
	de = fc
	bZ = fG
	bU = fc
a5:
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fH
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if m0 != fH {
		goto a6
	}
	lR = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(de, lR) != 0 {
		goto Z
	}
	goto S
aY:
	dd = base.F64_convert_i32_u(base.B2i32(2 < uint32(bL&-5)) & base.B2i32(bL&-129 != 67))
	goto a4
a0:
	hk = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(du+hk)))
	if bt == 0 {
		fD = 0
		*(*int64)(unsafe.Add(a, uint32(aA)+40)) = fD
		*(*int64)(unsafe.Add(a, uint32(aA)+32)) = fD
		goto e
	}
	if !(18444492273895866367 < uint64(bt)) {
		*(*int64)(unsafe.Add(a, uint32(aA)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(aA)+32)) = bt
		goto e
	}
	if bt&4398046511104 != 0 {
		Fn1739(m, aA+32, bt)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+40)) = int64(uint64(bt)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aA)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bt))
	goto e
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 4665148671816368128
	goto Y
a1:
	mW = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(aA))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = mX
	Fn732(m, aA+32, aA)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 195
	lP = *(*float64)(unsafe.Add(a, uint32(aA)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lP))
	goto Y
a3:
	lQ = *(*float64)(unsafe.Add(a, uint32(dw)))
	ck = base.I32_trunc_sat_f64_u(lQ)
	if dx == ck {
		bM = 1
		goto f
	}
	hl = 0
	cl = *(*int32)(unsafe.Add(a, _consts[94]))
	cm = cl + ck
	hm = *(*int32)(unsafe.Add(a, uint32(cm)))
	if hm != dy {
		goto a7
	}
	if fF == 195 {
		goto a8
	}
	hn = Fn1848(m, dx, ck, dy)
	a = m.M
	bM = hn
	goto f
a7:
	bM = hl
	goto f
a8:
	ho = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	hp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[101])))
	hq = *(*int32)(unsafe.Add(a, uint32(cm+6)))
	hr = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[102])))
	bM = base.B2i32(ho == hp) & base.B2i32(hq == hr)
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	m5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = m6
	dC = b + 3320
	dD = 96800
	dE = 9
	fI = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	if fI&-129 == 67 {
		goto a9
	}
	bO = 0
g:
	if bO != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	nb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = nc
	dF = b + 3304
	dG = 96816
	dH = 25
	fJ = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	if fJ&-129 == 67 {
		goto ba
	}
	b0 = 0
k:
	if b0 != 0 {
		goto aa
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ne
bb:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ce
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = nh
	if dB != 72 {
		goto bc
	}
	if ce != 1 {
		goto l
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if base.F64_gt(bV, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(bV, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	bn = base.I32_trunc_sat_f64_u(bV)
	bA = bf
bd:
	if 2147483646 < uint32(bn) {
		goto ac
	}
	if base.F64_ne(bV, base.F64_convert_i32_u(bn)) != 0 {
		goto ac
	}
	lV = *(*float64)(unsafe.Add(a, uint32(l5)))
	dQ = base.I32_trunc_sat_f64_u(lV)
	cx = bN + dQ
	hB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(hB) <= uint32(bn) {
		goto m
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(hC) <= uint32(bn) {
		goto m
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	bu = *(*int64)(unsafe.Add(a, uint32(bN+hD+bn<<3)))
	if bu == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(bu) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bu
n:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fL
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nA
	if base.I32_wrap_i64(fL) != 0 {
		goto bf
	}
	fM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = base.F64_convert_i32_u(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fM
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = nB
	Fn1040(m, b+4976, b+3176, bn)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		c = O
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nD
bf:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nF
	bP = 1
	ax = bA
o:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nL
	Fn60(m, b+4896, b, b+3160)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		c = O
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = nN
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if hJ != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		c = O
		goto a
	}
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = m4
	hs = Fn1862(m, b+3352, b+3336)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		c = O
		goto a
	}
	if hs != -1 {
		goto S
	}
	goto Z
a9:
	lS = *(*float64)(unsafe.Add(a, uint32(dC)))
	co = base.I32_trunc_sat_f64_u(lS)
	if dD == co {
		bO = 1
		goto g
	}
	hu = 0
	cp = *(*int32)(unsafe.Add(a, _consts[94]))
	cq = cp + co
	hv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if hv != dE {
		goto bh
	}
	if fI == 195 {
		goto bi
	}
	hw = Fn1848(m, dD, co, dE)
	a = m.M
	bO = hw
	goto g
bh:
	bO = hu
	goto g
bi:
	m7 = *(*int64)(unsafe.Add(a, uint32(cq+4)))
	m8 = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[111])))
	m9 = *(*int64)(unsafe.Add(a, uint32(cq+5)))
	na = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[112])))
	bO = base.B2i32(m7 == m8) & base.B2i32(m9 == na)
	goto g
aa:
	if cd == 1 {
		dP = l4
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	dO = b + 5008
	nf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ng
	Fn489(m, dO, b+3288)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		c = O
		goto a
	}
	dP = dO
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 1
	lU = *(*float64)(unsafe.Add(a, uint32(dP)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_sub(base.F64_add(lU, float64(-1)), de)
	goto bb
ba:
	lT = *(*float64)(unsafe.Add(a, uint32(dF)))
	cr = base.I32_trunc_sat_f64_u(lT)
	if dG == cr {
		b0 = 1
		goto k
	}
	hx = 0
	dI = *(*int32)(unsafe.Add(a, _consts[94]))
	dJ = dI + cr
	hy = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hy != dH {
		cv = hx
		goto p
	}
	if fJ == 195 {
		goto bk
	}
	hz = Fn1848(m, dG, cr, dH)
	a = m.M
	b0 = hz
	goto k
p:
	b0 = cv
	goto k
bk:
	cs = dJ + 4
	ct = dI + 96820
	cu = 24
bl:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	dM = base.B2i32(dK == dL)
	if dK != dL {
		cv = dM
		goto p
	}
	dN = 1
	if cu != 0 {
		cs = cs + dN
		ct = ct + dN
		cu = cu + -1
		goto bl
	}
	cv = dM
	goto p
m:
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fK
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	nu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = nx
	Fn1160(m, b+4912, b+3240, b+3224)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		c = O
		goto a
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nz
	bP = base.B2i32(ce == 1)
	ax = bf
	goto o
bc:
	if dB&dz != dA {
		goto l
	}
	if ce != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	no = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = nr
	Fn584(m, b+4928, b+3272, b+3256)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		c = O
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nt
	bP = 1
	ax = bf
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	if base.F64_gt(bV, float64(0)) != 0 {
		goto bm
	}
	cw = 0
bn:
	bn = cw
	bA = cw
	goto bd
bm:
	cw = -1
	goto bn
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	ni = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nl
	Fn1160(m, b+4944, b+3208, b+3192)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		c = O
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nn
	bP = 1
	ax = bA
	goto o
be:
	if bu&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bA
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = int64(uint64(bu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bu))
	goto n
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	nO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = nR
	Fn529(m, b+4880, b+3144, 83040, b+3128, 1192872, 1)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		c = O
		goto a
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	nU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	nZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = nY
	Fn54(m, b+5424, l1, b+3112, b+3096, b+3080)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		c = O
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if hN != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		c = O
		goto a
	}
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	n2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = n5
	Fn529(m, b+5360, b+3064, 92968, b+3048, 1192944, 1)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		c = O
		goto a
	}
	if bL != 72 {
		goto bp
	}
	if bP == 0 {
		goto ad
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if base.F64_gt(bW, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(bW, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	bo = base.I32_trunc_sat_f64_u(bW)
	bB = az
bq:
	if 2147483646 < uint32(bo) {
		goto af
	}
	if base.F64_ne(bW, base.F64_convert_i32_u(bo)) != 0 {
		goto af
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(hQ) <= uint32(bo) {
		goto q
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if uint32(hR) <= uint32(bo) {
		goto q
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(bN+hS+bo<<3)))
	if bv == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(bv) {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = bv
r:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fO
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oo
	if base.I32_wrap_i64(fO) != 0 {
		goto bs
	}
	fP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = fP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fP
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = op
	Fn1040(m, b+4848, b+2936, bo)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		c = O
		goto a
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = or
bs:
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ot
	bd = bB
s:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = fQ
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ou
	if base.I32_wrap_i64(fQ) != 1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	oy = *(*int64)(unsafe.Add(a, uint32(l3)))
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ox
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = oE
	Fn200(m, b+4768, l1, b+2856, b+2840, b+2824, b+2808, b+2792)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = oG
	Fn711(m, b+4736, b+2776)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = oK
	Fn511(m, b+4752, b+2760, b+2744)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		c = O
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oM
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = oY
	Fn1867(m, b+4704, b+2728, 83048, 1193016)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		c = O
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = fR
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oZ
	if base.I32_wrap_i64(fR) != 1 {
		goto bv
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = o1
bw:
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = o4
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	lW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_add(lW, float64(-1))
	if base.I32_wrap_i64(fS) != 0 {
		goto bx
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		c = O
		goto a
	}
	goto b
q:
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fN
	goto r
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ol
	Fn1160(m, b+4784, b+3000, b+2984)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		c = O
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = on
	bd = az
	goto s
bp:
	if base.B2i32(bL&dz == dA)&bP != 1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = of
	Fn584(m, b+4800, b+3032, b+3016)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		c = O
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oh
	bd = az
	goto s
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	if base.F64_gt(bW, float64(0)) != 0 {
		goto by
	}
	cy = 0
bz:
	bo = cy
	bB = cy
	goto bq
by:
	cy = -1
	goto bz
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = n9
	Fn1160(m, b+4816, b+2968, b+2952)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		c = O
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ob
	bd = bB
	goto s
br:
	if bv&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = int64(uint64(bv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bv))
	goto r
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	oQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oP
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = oU
	Fn196(m, b+4720, l1, b+2920, b+2904, b+2888, b+2872)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		c = O
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oW
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = o3
	Fn477(m, b+4688, b+2712)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		c = O
		goto a
	}
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = o8
	Fn529(m, b+5328, b+2696, 83048, b+2680, 1193088, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		c = O
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if base.F64_ne(fd, float64(0)) != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pa
	Fn1867(m, b+7624, b+2664, 4208, 1110720)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = pc
	Fn1867(m, b+7608, b+2648, 83104, 1110792)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pi
	Fn58(m, b+7592, l1, b+2632, b+2616, b+2600)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		c = O
		goto a
	}
bA:
	fe = float64(0)
	if base.F64_eq(fd, fe) != 0 {
		goto bB
	}
	ff = fe
bC:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pk
	lX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fg = base.F64_add(lX, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fg
	az = bd
	bf = ax
	de = fg
	bZ = 2
	bU = ff
	goto a5
bB:
	ff = float64(1)
	goto bC
aR:
	lY = *(*float64)(unsafe.Add(a, uint32(dR)))
	cz = base.I32_trunc_sat_f64_u(lY)
	if dS == cz {
		bQ = 1
		goto d
	}
	h8 = 0
	cA = *(*int32)(unsafe.Add(a, _consts[94]))
	cB = cA + cz
	h9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if h9 != dT {
		goto bD
	}
	if fT == 195 {
		goto bE
	}
	ia = Fn1848(m, dS, cz, dT)
	a = m.M
	bQ = ia
	goto d
bD:
	bQ = h8
	goto d
bE:
	pn = *(*int64)(unsafe.Add(a, uint32(cB+4)))
	po = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[111])))
	pp = *(*int64)(unsafe.Add(a, uint32(cB+5)))
	pq = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[112])))
	bQ = base.B2i32(pn == po) & base.B2i32(pp == pq)
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = qT
	Fn1867(m, b+4320, b+2024, 83880, 1193736)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		c = O
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dk
	Fn1867(m, b+4304, b+2008, 69144, 1193808)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		c = O
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f2
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qU
	b2 = b + 5448
	if base.I32_wrap_i64(f2) != 72 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 1
	iG = *(*int32)(unsafe.Add(a, _consts[94]))
	mb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iH = *(*int32)(unsafe.Add(a, uint32(iG+base.I32_trunc_sat_f64_u(mb))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(iH)
bG:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = q2
	Fn1867(m, b+4272, b+1976, 83024, 1193880)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		c = O
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f3
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = q3
	if base.I32_wrap_i64(f3) != 72 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 1
	d6 = *(*int32)(unsafe.Add(a, _consts[94]))
	mc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iK = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(mc))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(iK)
	d7 = d6
bI:
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 0
	iN = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	d8 = 0
	W = b + 5256
	X = l4 + 8
	Y = b + 5240
	Z = b + 5224
	aa = b + 3784
	ab = b + 5176
	ac = b + 3976
	ad = b + 3992
	ae = b + 4008
	R = iN
	S = iO
	af = b + 3928
	ag = b + 5144
	ah = b + 3960
	ai = b + 4056
	aj = b + 4072
	ak = b + 5336
	al = b + 4200
	T = b + 4232
	am = b + 5432
	U = b + 5352
	an = b + 5384
	Q = d7
	P = b2
	aq = L
	ao = N
	ap = K
	V = J
	as = I
	ar = H
	fl = float64(0)
	goto T
aS:
	lZ = *(*float64)(unsafe.Add(a, uint32(dU)))
	cC = base.I32_trunc_sat_f64_u(lZ)
	if dV == cC {
		b1 = 1
		goto j
	}
	ib = 0
	dX = *(*int32)(unsafe.Add(a, _consts[94]))
	dY = dX + cC
	ic = *(*int32)(unsafe.Add(a, uint32(dY)))
	if ic != dW {
		cG = ib
		goto t
	}
	if fU == 195 {
		goto bJ
	}
	id = Fn1848(m, dV, cC, dW)
	a = m.M
	b1 = id
	goto j
t:
	b1 = cG
	goto j
bJ:
	cD = dY + 4
	cE = dX + 96820
	cF = 24
bK:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	d1 = base.B2i32(dZ == d0)
	if dZ != d0 {
		cG = d1
		goto t
	}
	d2 = 1
	if cF != 0 {
		cD = cD + d2
		cE = cE + d2
		cF = cF + -1
		goto bK
	}
	cG = d1
	goto t
W:
	if d4 != 72 {
		goto bL
	}
	if base.F64_gt(bs, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(bs, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	bp = base.I32_trunc_sat_f64_u(bs)
	bC = bg
bM:
	if 2147483646 < uint32(bp) {
		goto ah
	}
	if base.F64_ne(bs, base.F64_convert_i32_u(bp)) != 0 {
		goto ah
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	d5 = base.I32_trunc_sat_f64_u(l8)
	cI = d3 + d5
	ih = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(ih) <= uint32(bp) {
		goto u
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(ii) <= uint32(bp) {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(d3+ij+bp<<3)))
	if bw == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(bw) {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = bw
v:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fX
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pQ
	if base.I32_wrap_i64(fX) != 0 {
		goto bO
	}
	fY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(d5)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fY
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = pR
	Fn1040(m, b+4480, b+1816, bp)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		c = O
		goto a
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pT
bO:
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pV
	aE = bC
w:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = p1
	Fn60(m, b+4400, b, b+1800)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		c = O
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p3
	ip = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if ip != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		c = O
		goto a
	}
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = px
	ie = Fn1862(m, b+1944, b+1928)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		c = O
		goto a
	}
	if ie != -1 {
		aG = h
		aH = i
		aI = j
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		aO = q
		aP = r
		aQ = s
		aR = t
		aS = u
		aT = v
		aU = w
		aV = x
		aW = y
		aX = z
		aY = A
		aZ = B
		a0 = C
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a5 = bg
		a6 = e
		a7 = f
		a8 = g
		aB = L
		a9 = N
		ba = K
		bb = J
		aD = I
		aC = H
		bK = bJ
		bc = O
		goto c
	}
	goto W
u:
	fW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = fW
	goto v
bL:
	if d4&-129 != 67 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pH
	Fn584(m, b+4432, b+1880, b+1864)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		c = O
		goto a
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pJ
	aE = bg
	goto w
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	if base.F64_gt(bs, float64(0)) != 0 {
		goto bR
	}
	cH = 0
bS:
	bp = cH
	bC = cH
	goto bM
bR:
	cH = -1
	goto bS
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	py = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pB
	Fn1160(m, b+4448, b+1848, b+1832)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		c = O
		goto a
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pD
	aE = bC
	goto w
bN:
	if bw&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bC
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bw)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = int64(uint64(bw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bw))
	goto v
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	pK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pN
	Fn1160(m, b+4416, b+1912, b+1896)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		c = O
		goto a
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pP
	aE = bg
	goto w
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	p4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = p7
	Fn529(m, b+4384, b+1784, 83040, b+1768, 1193448, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		c = O
		goto a
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	qa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = qb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qh
	Fn54(m, b+5312, l1, b+1752, b+1736, b+1720)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		c = O
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if it != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		c = O
		goto a
	}
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ql
	Fn529(m, b+5296, b+1704, 92968, b+1688, 1193520, 1)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qt
	Fn196(m, b+4368, l1, b+1672, b+1656, b+1640, b+1624)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qv
	Fn1867(m, b+4352, b+1608, 83048, 1193592)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		c = O
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = fZ
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qw
	if base.I32_wrap_i64(fZ) != 1 {
		goto bU
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = qy
bV:
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = qB
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(l9, float64(-1))
	if base.I32_wrap_i64(f0) != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		c = O
		goto a
	}
	goto b
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = qA
	Fn477(m, b+4336, b+1592)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		c = O
		goto a
	}
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qF
	Fn529(m, b+5232, b+1576, 83048, b+1560, 1193664, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		c = O
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	fh = float64(0)
	fi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.F64_eq(fi, fh) != 0 {
		goto bX
	}
	fj = fh
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = fj
	if base.F64_ne(fi, float64(0)) != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = qH
	Fn1867(m, b+7720, b+1544, 4208, 1110720)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = qJ
	Fn1867(m, b+7704, b+1528, 83104, 1110792)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qP
	Fn58(m, b+7688, l1, b+1512, b+1496, b+1480)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		c = O
		goto a
	}
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = f1
bZ:
	qQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qQ
	ma = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fk = base.F64_add(ma, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l6))) = fk
	qR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qR
	bg = aE
	bs = fk
	goto aT
bX:
	fj = float64(1)
	goto bY
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qW
	Fn1167(m, b+4288, b+1992)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		c = O
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qY
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = q5
	Fn1167(m, b+4256, b+1960)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		c = O
		goto a
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = q7
	iM = *(*int32)(unsafe.Add(a, _consts[94]))
	d7 = iM
	goto bI
ai:
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	if gK != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		c = at
		goto a
	}
	goto b
aN:
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(an))) = f4
	ra = *(*int64)(unsafe.Add(a, uint32(X)))
	if ra != f4 {
		goto b1
	}
	md = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(at, md) == 0 {
		goto ai
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rg
	ea = b + 664
	eb = 96816
	ec = 25
	f5 = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	if f5&-129 == 67 {
		goto b3
	}
	b3 = 0
x:
	if b3 == 0 {
		goto b4
	}
	rh = *(*int64)(unsafe.Add(a, uint32(ao)))
	if rh == 1 {
		ek = l4
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	ej = b + 4240
	ri = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rj
	Fn489(m, ej, b+648)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		c = at
		goto a
	}
	ek = ej
b5:
	*(*int64)(unsafe.Add(a, uint32(P))) = 1
	mf = *(*float64)(unsafe.Add(a, uint32(ek)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_sub(base.F64_add(mf, float64(-1)), at)
b6:
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rn
	el = *(*int32)(unsafe.Add(a, uint32(ap)))
	if el != 72 {
		goto b7
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(U)))
	if f6 != 1 {
		dm = f6
		goto y
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if base.F64_gt(bX, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(bX, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	bq = base.I32_trunc_sat_f64_u(bX)
	bD = av
b8:
	if 2147483646 < uint32(bq) {
		goto ak
	}
	if base.F64_ne(bX, base.F64_convert_i32_u(bq)) != 0 {
		goto ak
	}
	mg = *(*float64)(unsafe.Add(a, uint32(l5)))
	em = base.I32_trunc_sat_f64_u(mg)
	cQ = Q + em
	iV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(iV) <= uint32(bq) {
		goto al
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if uint32(iW) <= uint32(bq) {
		goto al
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	bx = *(*int64)(unsafe.Add(a, uint32(Q+iX+bq<<3)))
	if bx != 0 {
		goto b9
	}
al:
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = f7
z:
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rp
	iY = *(*int32)(unsafe.Add(a, uint32(am)))
	if iY != 0 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(al))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = base.F64_convert_i32_u(em)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rr
	Fn1040(m, b+4208, b+536, bq)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		c = at
		goto a
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rt
ca:
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rv
	b4 = 0
	ay = bD
A:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rT
	Fn60(m, b+4128, b, b+520)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		c = at
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = rV
	i4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if i4 != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		c = at
		goto a
	}
	goto b
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = re
	iP = Fn1862(m, b+1016, b+1000)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		c = at
		goto a
	}
	if iP != -1 {
		goto ai
	}
	goto b2
b3:
	me = *(*float64)(unsafe.Add(a, uint32(ea)))
	cK = base.I32_trunc_sat_f64_u(me)
	if eb == cK {
		b3 = 1
		goto x
	}
	iR = 0
	ed = *(*int32)(unsafe.Add(a, _consts[94]))
	ee = ed + cK
	iS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if iS != ec {
		cO = iR
		goto B
	}
	if f5 == 195 {
		goto cc
	}
	iT = Fn1848(m, eb, cK, ec)
	a = m.M
	b3 = iT
	goto x
B:
	b3 = cO
	goto x
cc:
	cL = ee + 4
	cM = ed + 96820
	cN = 24
cd:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	eh = base.B2i32(ef == eg)
	if ef != eg {
		cO = eh
		goto B
	}
	ei = 1
	if cN != 0 {
		cL = cL + ei
		cM = cM + ei
		cN = cN + -1
		goto cd
	}
	cO = eh
	goto B
b4:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rl
	goto b6
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rL
	Fn1160(m, b+4144, b+600, b+584)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		c = at
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rN
	b4 = base.B2i32(dm != 1)
	ay = av
	goto A
b7:
	dl = *(*int64)(unsafe.Add(a, uint32(U)))
	if el&-129 != 67 {
		dm = dl
		goto y
	}
	if dl != 1 {
		dm = dl
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rF
	Fn584(m, b+4160, b+632, b+616)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		c = at
		goto a
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rH
	b4 = 0
	ay = av
	goto A
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	if base.F64_gt(bX, float64(0)) != 0 {
		goto ce
	}
	cP = 0
cf:
	bq = cP
	bD = cP
	goto b8
ce:
	cP = -1
	goto cf
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rz
	Fn1160(m, b+4176, b+568, b+552)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		c = at
		goto a
	}
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rB
	b4 = 0
	ay = bD
	goto A
b9:
	if !(18444492273895866367 < uint64(bx)) {
		*(*int64)(unsafe.Add(a, uint32(T))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = bx
		goto z
	}
	if bx&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bD
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bx)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(T))) = int64(uint64(bx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bx))
	goto z
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	rW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rZ
	Fn529(m, b+4112, b+504, 83040, b+488, 1193952, 1)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		c = at
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = r3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r6
	Fn54(m, b+5424, l1, b+472, b+456, b+440)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		c = at
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if i8 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		c = at
		goto a
	}
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sd
	Fn529(m, b+4096, b+424, 92968, b+408, 1194024, 1)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		c = at
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = sh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	si = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sj
	Fn1867(m, b+4080, b+392, 94072, 1194096)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		c = at
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = f8
	mh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if b4|base.F64_ne(mh, float64(0)) != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sl
	Fn1867(m, b+5312, b+376, 82912, 1194168)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		c = at
		goto a
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sn
ci:
	*(*int64)(unsafe.Add(a, uint32(aj))) = 7
	*(*int64)(unsafe.Add(a, uint32(ai))) = 2
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ga
	gb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	so = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ga
	ss = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gb
	Fn191(m, b+5168, b+360, b+344, b+328, b+312, b+296, b+280)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sz
	Fn1867(m, b+4032, b+264, 69144, 1194240)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		c = at
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = sB
	jf = *(*int32)(unsafe.Add(a, uint32(P)))
	if jf != 72 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	en = 72
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[201]))))
	cR = S * 12
	b5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[202])))
	jg = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[203])))
	if uint32(jg) <= uint32(b5) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[202]))) = b5 + eo
	jh = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*uint8)(unsafe.Add(a, uint32(jh+int32(uint32(b5)>>4)))) = uint8(en)
	bR = b5
cl:
	b6 = Q + bR
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bR + 16
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sD
	ep = b + 152
	bj = *(*float64)(unsafe.Add(a, uint32(ep)))
	gc = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	gd = gc + -1
	if 3 < uint64(gd) {
		goto C
	}
	switch base.I32_wrap_i64(gd) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto cm
	}
	ge = base.I64_reinterpret_f64(bj)
	if 18444492273895866367 < uint64(ge) {
		goto cn
	}
	gf = ge
co:
	cf = gf
am:
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[94]))
	et = jm + bR
	*(*int32)(unsafe.Add(a, uint32(et))) = 1
	if cf == 0 {
		goto cp
	}
	gh = cf
cq:
	*(*int64)(unsafe.Add(a, uint32(et+jl)+16)) = gh
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	ev = 72
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(eu)%32))+uint32(_consts[201]))))
	cT = R * 12
	b7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[202])))
	jn = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[203])))
	if uint32(jn) <= uint32(b7) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[202]))) = b7 + ew
	jo = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*uint8)(unsafe.Add(a, uint32(jo+int32(uint32(b7)>>4)))) = uint8(ev)
	bE = b7
cs:
	bF = Q + bE
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bE + 16
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	gi = 3
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sF
	ex = b + 136
	bk = *(*float64)(unsafe.Add(a, uint32(ex)))
	gj = *(*int64)(unsafe.Add(a, uint32(ex)+8))
	gk = gj + -1
	if uint64(gi) < uint64(gk) {
		goto D
	}
	switch base.I32_wrap_i64(gk) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto ct
	}
	gl = base.I64_reinterpret_f64(bk)
	if 18444492273895866367 < uint64(gl) {
		goto cu
	}
	gm = gl
cv:
	cg = gm
an:
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[94]))
	eB = jt + bE
	*(*int32)(unsafe.Add(a, uint32(eB))) = 1
	if cg == 0 {
		goto cw
	}
	gp = cg
cx:
	*(*int64)(unsafe.Add(a, uint32(eB+js)+16)) = gp
	*(*int32)(unsafe.Add(a, uint32(bF))) = 2
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = -2243003720663040
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sH
	eC = b + 120
	bl = *(*float64)(unsafe.Add(a, uint32(eC)))
	gq = *(*int64)(unsafe.Add(a, uint32(eC)+8))
	gr = gq + -1
	if 3 < uint64(gr) {
		goto E
	}
	switch base.I32_wrap_i64(gr) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto cy
	}
	gs = base.I64_reinterpret_f64(bl)
	if 18444492273895866367 < uint64(gs) {
		goto cz
	}
	gt = gs
cA:
	ch = gt
ao:
	jw = *(*int32)(unsafe.Add(a, _consts[94]))
	eG = jw + bE
	*(*int32)(unsafe.Add(a, uint32(eG))) = 3
	if ch == 0 {
		goto cB
	}
	gv = ch
cC:
	*(*int64)(unsafe.Add(a, uint32(eG+16)+16)) = gv
	*(*int32)(unsafe.Add(a, uint32(bF))) = 3
	*(*int64)(unsafe.Add(a, uint32(ae))) = 1
	gw = 72
	*(*int64)(unsafe.Add(a, uint32(ad))) = gw
	*(*int64)(unsafe.Add(a, uint32(ac))) = gw
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = gx
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(bR)
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gx
	sM = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sQ
	Fn994(m, b+4016, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		c = at
		goto a
	}
	sR = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = sS
cD:
	jA = *(*int32)(unsafe.Add(a, uint32(V)))
	if jA != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		c = at
		goto a
	}
	goto b
ch:
	*(*int64)(unsafe.Add(a, uint32(ak))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 4607182418800017408
	goto ci
cj:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gz
	Fn1867(m, b+3952, b+248, 100752, 1281720)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		c = at
		goto a
	}
	mi = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	sT = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = sT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = mi
	*(*int64)(unsafe.Add(a, uint32(af))) = 1
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gA
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s2
	Fn1696(m, b+3936, b+232, b+216, b+200, b+184, b+168)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		c = at
		goto a
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = s4
	goto cD
ck:
	ji = Fn1760(m, eo, en)
	a = m.M
	bR = ji
	goto cl
C:
	cf = gc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bj)) | -2251799813685248
	goto am
cm:
	if base.F64_ge(bj, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(bj, float64(4.294967296e+09)) != 0 {
		goto C
	}
cF:
	if base.F64_ge(bj, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(bj, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	es = base.I32_trunc_sat_f64_u(base.F64_add(bj, float64(-2.251799813685248e+15)))
cG:
	cf = base.I64_extend_i32_u(es) | -2212217395085312
	goto am
cn:
	gf = 9221120237041090560
	goto co
ap:
	jj = 0
	eq = Fn1738(m, jj, 4)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, _consts[94]))
	cS = eq + jk
	gg = base.I64_trunc_sat_f64_u(base.F64_abs(bj))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(cS))) = base.F64_lt(bj, float64(0))
	if uint64(gg) < 4294967296 {
		goto cH
	}
	er = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = er
	es = eq
	goto cG
cH:
	er = 1
	goto cI
cp:
	gh = -2243003720663040
	goto cq
cr:
	jp = Fn1760(m, ew, ev)
	a = m.M
	bE = jp
	goto cs
D:
	cg = gj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bk)) | -2251799813685248
	goto an
ct:
	if base.F64_ge(bk, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(bk, float64(4.294967296e+09)) != 0 {
		goto D
	}
cJ:
	if base.F64_ge(bk, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(bk, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	eA = base.I32_trunc_sat_f64_u(base.F64_add(bk, float64(-2.251799813685248e+15)))
cK:
	cg = base.I64_extend_i32_u(eA) | -2212217395085312
	goto an
cu:
	gm = 9221120237041090560
	goto cv
aq:
	jq = 0
	ey = Fn1738(m, jq, 4)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, _consts[94]))
	cU = ey + jr
	gn = base.I64_trunc_sat_f64_u(base.F64_abs(bk))
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(cU))) = base.F64_lt(bk, float64(0))
	if uint64(gn) < 4294967296 {
		goto cL
	}
	ez = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = ez
	eA = ey
	goto cK
cL:
	ez = 1
	goto cM
cw:
	gp = -2243003720663040
	goto cx
E:
	ch = gq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bl)) | -2251799813685248
	goto ao
cy:
	if base.F64_ge(bl, float64(0)) == 0 {
		goto cN
	}
	if base.F64_lt(bl, float64(4.294967296e+09)) != 0 {
		goto E
	}
cN:
	if base.F64_ge(bl, float64(2.251799813685248e+15)) == 0 {
		goto ar
	}
	if base.F64_lt(bl, float64(2.251804108652544e+15)) == 0 {
		goto ar
	}
	eF = base.I32_trunc_sat_f64_u(base.F64_add(bl, float64(-2.251799813685248e+15)))
cO:
	ch = base.I64_extend_i32_u(eF) | -2212217395085312
	goto ao
cz:
	gt = 9221120237041090560
	goto cA
ar:
	ju = 0
	eD = Fn1738(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[94]))
	cV = eD + jv
	gu = base.I64_trunc_sat_f64_u(base.F64_abs(bl))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.F64_lt(bl, float64(0))
	if uint64(gu) < 4294967296 {
		goto cP
	}
	eE = 2
cQ:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = eE
	eF = eD
	goto cO
cP:
	eE = 1
	goto cQ
cB:
	gv = -2243003720663040
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	s5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s8
	Fn529(m, b+3904, b+24, 83880, b+8, 1194312, 1)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		c = at
		goto a
	}
	jD = 0
	eH = *(*int32)(unsafe.Add(a, _consts[205]))
	eI = eH + 1
	*(*int32)(unsafe.Add(a, _consts[205])) = eI
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ta
	jE = *(*int32)(unsafe.Add(a, _consts[206]))
	if eH < jE {
		eM = eI
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	jF = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[205]))
	cW = *(*int32)(unsafe.Add(a, _consts[206]))
	if eJ <= cW {
		eK = cW
		goto cR
	}
	cX = cW
cS:
	if cX != 0 {
		goto cT
	}
	bS = 8
cU:
	if bS < eJ {
		cX = bS
		goto cS
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = bS
	eK = bS
cR:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[207]))
	eL = Fn386(m, jH, eK*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[207])) = eL
	if eL != 0 {
		goto cV
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	jJ = *(*int32)(unsafe.Add(a, _consts[207]))
	eN = jJ + eM*164 + -164
	eO = b + 3548
	if eO == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	cJ = 1
	av = ay
	d9 = 0
	goto U
cV:
	jI = *(*int32)(unsafe.Add(a, _consts[205]))
	eM = jI
	goto as
cT:
	bS = cX << 1
	goto cU
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	cJ = 0
	at = fm
	goto U
aO:
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, _consts[205])) = j5 + -1
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = t1
	t2 = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = t2
	t3 = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = t3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	t4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = t5
	Fn1867(m, b+3744, b+1464, 93744, 1194888)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		c = at
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dn
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = t6
	if 1 < uint64(dn+-1) {
		goto cY
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) != 1 {
		goto F
	}
	dg = float64(3)
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dg
	ka = *(*int32)(unsafe.Add(a, uint32(P)))
	if ka != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		c = at
		goto a
	}
	goto b
aP:
	*(*int64)(unsafe.Add(a, uint32(aa))) = 1
	gJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ty
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gJ
	tz = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = tz
	Fn529(m, b+3792, b+1192, 68192, b+1176, 1194672, 1)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		c = at
		goto a
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = tB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = tD
	Fn1867(m, b+5248, b+1160, 83048, 1194744)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		c = at
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(W)))
	if jU != 1 {
		goto c0
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = tF
c1:
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = tJ
	mj = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(Z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(mj, float64(-1))
	jW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if jW != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		c = at
		goto a
	}
	goto b
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = tH
	Fn477(m, b+3760, b+1144)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		c = at
		goto a
	}
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = tN
	Fn529(m, b+5200, b+1128, 83048, b+1112, 1194816, 1)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		c = at
		goto a
	}
	mk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if base.F64_ne(mk, float64(0)) != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = tP
	Fn1867(m, b+7768, b+1096, 4208, 1110720)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = tR
	Fn1867(m, b+7752, b+1080, 83104, 1110792)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	tS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = tX
	Fn58(m, b+7736, l1, b+1064, b+1048, b+1032)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		c = at
		goto a
	}
c3:
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, _consts[205])) = j3 + -1
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = tZ
	ml = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fm = base.F64_add(ml, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fm
	goto cX
F:
	dg = float64(4)
	goto at
cY:
	if dn == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = t8
	cY = b + 1448
	do = *(*int64)(unsafe.Add(a, uint32(cY)+8))
	if do != 1 {
		goto c4
	}
	fp = *(*float64)(unsafe.Add(a, uint32(cY)))
	fq = float64(0)
	b8 = base.F64_gt(fp, fq) | base.F64_lt(fp, fq)
G:
	if b8 == 0 {
		goto F
	}
	dg = float64(3)
	goto at
c4:
	df = *(*float64)(unsafe.Add(a, uint32(cY)))
	if do&-129 == 67 {
		j7 = 0
		j8 = *(*int32)(unsafe.Add(a, _consts[94]))
		j9 = *(*int32)(unsafe.Add(a, uint32(j8+base.I32_trunc_sat_f64_u(df))))
		b8 = base.B2i32(j9 != j7)
		goto G
	}
	if do == 4 {
		b8 = base.F64_ne(df, float64(0))
		goto G
	}
	b8 = base.B2i32(base.I32_trunc_sat_f64_u(df) != 0)
	goto G
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = uc
	Fn529(m, b+3728, b+1432, 68192, b+1416, 1194960, 1)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		c = at
		goto a
	}
	ud = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ug
	Fn1756(m, b+1400)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		c = at
		goto a
	}
	goto b
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	uh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = uk
	Fn529(m, b+3712, b+984, 83880, b+968, 1195032, 1)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		c = at
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = um
	kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if kg != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	Fn1758(m, 42, 67216)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		c = at
		goto a
	}
	goto b
c5:
	gL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = gL
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ar
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = uo
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gL
	Fn529(m, b+3696, b+952, 82912, b+936, 1195104, 1)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		c = at
		goto a
	}
	aG = W
	aH = av
	aI = X
	aJ = Y
	aK = Z
	aL = aa
	aM = ab
	aN = ac
	aO = ad
	aP = ae
	aQ = R
	aR = S
	aS = af
	aT = ag
	aU = ah
	aV = ai
	aW = aj
	aX = ak
	aY = al
	aZ = T
	a0 = am
	a1 = U
	a2 = an
	a3 = Q
	a4 = P
	a5 = d
	a6 = e
	a7 = f
	a8 = g
	aB = aq
	a9 = ao
	ba = ap
	bb = V
	aD = as
	aC = ar
	bK = gK
	bc = at
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	uu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = uv
	eQ = b + 2552
	eR = 96800
	eS = 9
	gO = *(*int64)(unsafe.Add(a, uint32(eQ)+8))
	if gO&-129 == 67 {
		goto c6
	}
	bT = 0
h:
	if bT != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	uA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = uB
	eT = b + 2536
	eU = 96816
	eV = 25
	gP = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	if gP&-129 == 67 {
		goto c7
	}
	b9 = 0
H:
	if b9 != 0 {
		goto au
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = uD
c8:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dp
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = uG
	if eP != 72 {
		goto c9
	}
	if dp != 1 {
		goto I
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if base.F64_gt(bY, float64(-1)) == 0 {
		goto av
	}
	if base.F64_lt(bY, float64(4.294967296e+09)) == 0 {
		goto av
	}
	br = base.I32_trunc_sat_f64_u(bY)
	bG = be
da:
	if 2147483646 < uint32(br) {
		goto aw
	}
	if base.F64_ne(bY, base.F64_convert_i32_u(br)) != 0 {
		goto aw
	}
	mq = *(*float64)(unsafe.Add(a, uint32(l5)))
	e4 = base.I32_trunc_sat_f64_u(mq)
	c9 = cZ + e4
	ks = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(ks) <= uint32(br) {
		goto J
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(kt) <= uint32(br) {
		goto J
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	by = *(*int64)(unsafe.Add(a, uint32(cZ+ku+br<<3)))
	if by == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(by) {
		goto db
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = by
K:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gR
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = uZ
	if base.I32_wrap_i64(gR) != 0 {
		goto dc
	}
	gS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = base.F64_convert_i32_u(e4)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gS
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = u0
	Fn1040(m, b+4640, b+2408, br)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		c = O
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = u2
dc:
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = u4
	aF = bG
L:
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = u8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = va
	Fn60(m, b+4560, b, b+2392)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		c = O
		goto a
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = vc
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if kA != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		c = O
		goto a
	}
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ut
	kj = Fn1862(m, b+2584, b+2568)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		c = O
		goto a
	}
	if kj != -1 {
		aG = h
		aH = i
		aI = j
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		aO = q
		aP = r
		aQ = s
		aR = t
		aS = u
		aT = v
		aU = w
		aV = x
		aW = y
		aX = z
		aY = A
		aZ = B
		a0 = C
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a5 = d
		a6 = be
		a7 = f
		a8 = g
		aB = L
		a9 = N
		ba = K
		bb = J
		aD = I
		aC = H
		bK = bJ
		bc = O
		goto c
	}
	goto R
c6:
	mn = *(*float64)(unsafe.Add(a, uint32(eQ)))
	c0 = base.I32_trunc_sat_f64_u(mn)
	if eR == c0 {
		bT = 1
		goto h
	}
	kl = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[94]))
	c2 = c1 + c0
	km = *(*int32)(unsafe.Add(a, uint32(c2)))
	if km != eS {
		goto de
	}
	if gO == 195 {
		goto df
	}
	kn = Fn1848(m, eR, c0, eS)
	a = m.M
	bT = kn
	goto h
de:
	bT = kl
	goto h
df:
	uw = *(*int64)(unsafe.Add(a, uint32(c2+4)))
	ux = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[111])))
	uy = *(*int64)(unsafe.Add(a, uint32(c2+5)))
	uz = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[112])))
	bT = base.B2i32(uw == ux) & base.B2i32(uy == uz)
	goto h
au:
	if cd == 1 {
		e3 = l4
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	e2 = b + 4672
	uE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = uF
	Fn489(m, e2, b+2520)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		c = O
		goto a
	}
	e3 = e2
dg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 1
	mp = *(*float64)(unsafe.Add(a, uint32(e3)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_sub(base.F64_add(mp, float64(-1)), dh)
	goto c8
c7:
	mo = *(*float64)(unsafe.Add(a, uint32(eT)))
	c3 = base.I32_trunc_sat_f64_u(mo)
	if eU == c3 {
		b9 = 1
		goto H
	}
	ko = 0
	eW = *(*int32)(unsafe.Add(a, _consts[94]))
	eX = eW + c3
	kp = *(*int32)(unsafe.Add(a, uint32(eX)))
	if kp != eV {
		c7 = ko
		goto M
	}
	if gP == 195 {
		goto dh
	}
	kq = Fn1848(m, eU, c3, eV)
	a = m.M
	b9 = kq
	goto H
M:
	b9 = c7
	goto H
dh:
	c4 = eX + 4
	c5 = eW + 96820
	c6 = 24
di:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	e0 = base.B2i32(eY == eZ)
	if eY != eZ {
		c7 = e0
		goto M
	}
	e1 = 1
	if c6 != 0 {
		c4 = c4 + e1
		c5 = c5 + e1
		c6 = c6 + -1
		goto di
	}
	c7 = e0
	goto M
J:
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = gQ
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	uT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = uW
	Fn1160(m, b+4576, b+2472, b+2456)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		c = O
		goto a
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = uY
	aF = be
	goto L
c9:
	if eP&-129 != 67 {
		goto I
	}
	if dp != 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	uN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = uQ
	Fn584(m, b+4592, b+2504, b+2488)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		c = O
		goto a
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = uS
	aF = be
	goto L
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	if base.F64_gt(bY, float64(0)) != 0 {
		goto dj
	}
	c8 = 0
dk:
	br = c8
	bG = c8
	goto da
dj:
	c8 = -1
	goto dk
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	uH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = uK
	Fn1160(m, b+4608, b+2440, b+2424)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		c = O
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = uM
	aF = bG
	goto L
db:
	if by&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bG
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(by)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = int64(uint64(by)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(base.I32_wrap_i64(by))
	goto K
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = vg
	Fn529(m, b+4544, b+2376, 83040, b+2360, 1193160, 1)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		c = O
		goto a
	}
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = vi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	vj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	vo = *(*int64)(unsafe.Add(a, uint32(l4)))
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = vn
	Fn54(m, b+5296, l1, b+2344, b+2328, b+2312)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		c = O
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if kE != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		c = O
		goto a
	}
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = vu
	Fn529(m, b+5280, b+2296, 92968, b+2280, 1193232, 1)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vy = *(*int64)(unsafe.Add(a, uint32(l3)))
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = vx
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = vC
	Fn196(m, b+4528, l1, b+2264, b+2248, b+2232, b+2216)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = vE
	Fn1867(m, b+5264, b+2200, 83048, 1193304)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		c = O
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if kJ != 1 {
		goto dm
	}
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = vG
dn:
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vJ
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 1
	mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.F64_add(mr, float64(-1))
	if base.I32_wrap_i64(gT) != 0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	Fn1758(m, 42, 67216)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		c = O
		goto a
	}
	goto b
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = vI
	Fn477(m, b+4512, b+2184)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		c = O
		goto a
	}
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = vN
	Fn529(m, b+5216, b+2168, 83048, b+2152, 1193376, 1)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		c = O
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	fr = float64(0)
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if base.F64_eq(fs, fr) != 0 {
		goto dp
	}
	ft = fr
dq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ft
	if base.F64_ne(fs, float64(0)) != 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = vP
	Fn1867(m, b+7672, b+2136, 4208, 1110720)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = vR
	Fn1867(m, b+7656, b+2120, 83104, 1110792)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	vS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = vX
	Fn58(m, b+7640, l1, b+2104, b+2088, b+2072)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		c = O
		goto a
	}
	gU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = gU
dr:
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = vZ
	ms = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fu = base.F64_add(ms, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fu
	be = aF
	dh = fu
	goto aL
dp:
	ft = float64(1)
	goto dq
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = v6
	kS = Fn1862(m, b+904, b+888)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		c = bc
		goto a
	}
	e5 = base.B2i32(kS == -1)
	goto aI
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = wb
	Fn1867(m, b+3648, b+856, 83048, 1195248)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		c = bc
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gX
	wc = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = wc
	if base.I32_wrap_i64(gX) != 1 {
		goto ds
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = we
dt:
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = wh
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	mv = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(mv, float64(1))
	if base.I32_wrap_i64(gY) != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	Fn1758(m, 42, 67216)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		c = bc
		goto a
	}
	goto b
aJ:
	if dq == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v9
	da = b + 872
	dr = *(*int64)(unsafe.Add(a, uint32(da)+8))
	if dr != 1 {
		goto dv
	}
	fy = *(*float64)(unsafe.Add(a, uint32(da)))
	fz = float64(0)
	ca = base.F64_gt(fy, fz) | base.F64_lt(fy, fz)
N:
	if ca == 0 {
		goto i
	}
	goto P
dv:
	di = *(*float64)(unsafe.Add(a, uint32(da)))
	if dr&-129 == 67 {
		kU = 0
		kV = *(*int32)(unsafe.Add(a, _consts[94]))
		kW = *(*int32)(unsafe.Add(a, uint32(kV+base.I32_trunc_sat_f64_u(di))))
		ca = base.B2i32(kW != kU)
		goto N
	}
	if dr == 4 {
		ca = base.F64_ne(di, float64(0))
		goto N
	}
	ca = base.B2i32(base.I32_trunc_sat_f64_u(di) != 0)
	goto N
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = wg
	Fn477(m, b+3632, b+840)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		c = bc
		goto a
	}
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = wl
	Fn529(m, b+3616, b+824, 83048, b+808, 1195320, 1)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		c = bc
		goto a
	}
	wm = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = wn
	k1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if k1 != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	Fn1758(m, 42, 67216)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		c = bc
		goto a
	}
	goto b
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = wr
	Fn529(m, b+3600, b+792, 4208, b+776, 1195392, 1)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		c = bc
		goto a
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = wt
	goto i
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = wx
	Fn529(m, b+3584, b+760, 92968, b+744, 1195464, 1)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		c = bc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = wB
	Fn529(m, b+3568, b+728, 83040, b+712, 1195536, 1)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		c = bc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aC
	wC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = wF
	Fn529(m, b+3552, b+696, 94096, b+680, 1195608, 1)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		c = bc
		goto a
	}
	goto aB
aC:
	e6 = int32(wG)
	m.G0 = b
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	db = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = b + 3548
	e9 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if e9 == 0 {
		goto ax
	}
	if e8 == 0 {
		goto ax
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(db)))
	if k9 == e8 {
		goto dx
	}
	dc = 0
dy:
	if dc != 0 {
		mw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		la = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		lb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		ld = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		le = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		lf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		lo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		lp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		lq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		lr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		ls = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		lt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		lu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		lv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		lw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		ly = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		lA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		lB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		lD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		lE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		lF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		lG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		ds = dc
		h = lF
		i = lG
		j = lE
		k = lD
		l = lC
		n = lB
		o = lA
		p = lz
		q = ly
		r = lx
		s = lw
		t = lv
		u = lu
		v = lt
		w = ls
		x = lr
		y = lq
		z = lp
		A = lo
		B = lm
		C = ln
		D = ll
		E = lk
		F = lj
		G = li
		d = lh
		e = lg
		f = lf
		g = le
		bh = ld
		bi = lc
		bm = lb
		bz = la
		bI = wH
		bH = mw
		dt = e7
		O = c
		goto ay
	}
	Fn22(m, db, e7)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	dc = e9
	goto dy
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, J, K, aH, aI, L, N, aJ, aK, O, aL, aM, aN, aO, aP, aQ int64
	var aR, P, Q, aS, aT, R, S, aU, aV, o, aW, aX, aY, p, T, U int64
	var aZ, a0, V, W, a1, a2, q, a3, a4, a5, r, X, Y, a6, a7, Z int64
	var aa, a8, a9, ab, ac, ba, bb, ad, ae, bc, bd, s, be, bf, bg, t int64
	var af, bh, bi, bj, bk, bl, bm, bn, ag int64
	var bo, b, bp, bq, br, bs, bt, bu, i, u, bv, bw, v, bx, by, bz int32
	var j, bA, bB, w, bC, bD, bE, k, bF, ah, ai, aj, bG, ak, al, am int32
	var x, bH, bI, y, bJ, bK, bL, l, z, A, bM, an, e, n, B, C int32
	var D, ao, ap, bN, bO, E, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2 int32
	var aq, ar, b3, as, d, c, b4, at, au, av, aw, F, b5, ax, ay, az float64
	var aA, G, f, g, b6, aB, aC, aD, aE, H, aF, h, b7, aG, b8 float64
	I = 0
	bo = m.G0
	b = bo - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	J = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	Fn616(m, b+672, b+464, b+448)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aq = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(ar, aq) != 0 {
		c = aq
		goto p
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	N = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	Fn807(m, b+656, b+432, b+416, 344506837)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+664)))
	if O != 1 {
		goto q
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = b3
j:
	if base.F64_gt(d, float64(4.294967295e+09)) != 0 {
		goto e
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto e
	}
	c = d
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	bt = Fn1039(m, b+368)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Q = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(bt+i)+16)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	Fn616(m, b+672, b+352, b+336)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(b4, float64(0)) != 0 {
		goto b
	}
	R = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	Fn807(m, b+672, b+320, b+304, 378559351)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	if 1 < uint64(o+-1) {
		goto r
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+656))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto b
	}
s:
	Fn1758(m, 42, 6464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	Fn1758(m, 42, 6464)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_ne(h, float64(0)) != 0 {
		goto t
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bY = Fn1039(m, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = u & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bY)+16)) = uint8(b0)
t:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 688
	return
u:
	Fn1758(m, 42, 6464)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1758(m, 42, 6464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1758(m, 42, 6464)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 45, 3064)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	Fn477(m, b+672, b+400)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if O != 7 {
		d = as
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn477(m, b+672, b+384)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = as
	goto j
b:
	T = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	Fn616(m, b+672, b+272, b+256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(b5, float64(0)) != 0 {
		goto d
	}
	V = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn807(m, b+672, b+240, b+224, -2091850227)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	if 1 < uint64(q+-1) {
		goto x
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto d
	}
	goto k
r:
	if o == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	v = b + 288
	p = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if p != 1 {
		goto y
	}
	av = *(*float64)(unsafe.Add(a, uint32(v)))
	aw = float64(0)
	j = base.F64_gt(av, aw) | base.F64_lt(av, aw)
f:
	if j != 0 {
		goto s
	}
	goto b
y:
	F = *(*float64)(unsafe.Add(a, uint32(v)))
	if p&-129 == 67 {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[94]))
		bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(F))))
		j = base.B2i32(bz != bx)
		goto f
	}
	if p == 4 {
		j = base.F64_ne(F, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto f
d:
	X = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn616(m, b+672, b+192, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aj = base.I32_trunc_sat_f64_s(f)
z:
	Z = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn616(m, b+528, b+160, b+144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	am = base.I32_trunc_sat_f64_s(g)
A:
	if am|aj != 0 {
		goto w
	}
	x = int32(uint32(u)>>3) & 1
	ab = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn616(m, b+672, b+128, b+112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(b6, float64(0)) != 0 {
		goto B
	}
	h = base.F64_convert_i32_u(x)
g:
	if base.F64_eq(ar, float64(0)) != 0 {
		goto c
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(b7)
	bM = *(*int32)(unsafe.Add(a, uint32(i+A)))
	aG = base.F64_convert_i32_u(bM)
	if base.F64_eq(c, aG) != 0 {
		goto c
	}
	if x == 0 {
		goto u
	}
	if base.F64_gt(c, aG) == 0 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	e = base.I32_trunc_sat_f64_u(c)
D:
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	B = n + A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(e) {
		E = n
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(e) {
		E = n
		goto o
	}
	if uint32(C) < uint32(D) {
		goto E
	}
	ao = D
F:
	ap = (ao - e) << 3
	if ap == 0 {
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, n+bN+e<<3, int32(0), ap)
G:
	bO = *(*int32)(unsafe.Add(a, _consts[94]))
	E = bO
o:
	*(*int32)(unsafe.Add(a, uint32(E+A))) = e
	goto c
x:
	if q == 0 {
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	w = b + 208
	r = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if r != 1 {
		goto H
	}
	az = *(*float64)(unsafe.Add(a, uint32(w)))
	aA = float64(0)
	k = base.F64_gt(az, aA) | base.F64_lt(az, aA)
h:
	if k != 0 {
		goto k
	}
	goto d
H:
	G = *(*float64)(unsafe.Add(a, uint32(w)))
	if r&-129 == 67 {
		bC = 0
		bD = *(*int32)(unsafe.Add(a, _consts[94]))
		bE = *(*int32)(unsafe.Add(a, uint32(bD+base.I32_trunc_sat_f64_u(G))))
		k = base.B2i32(bE != bC)
		goto h
	}
	if r == 4 {
		k = base.F64_ne(G, float64(0))
		goto h
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(G) != 0)
	goto h
l:
	if base.F64_lt(f, float64(0)) != 0 {
		goto I
	}
	ah = 2147483647
J:
	if base.F64_ne(f, f) != 0 {
		goto K
	}
	ai = ah
L:
	aj = ai
	goto z
I:
	ah = -2147483648
	goto J
K:
	ai = 0
	goto L
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto M
	}
	ak = 2147483647
N:
	if base.F64_ne(g, g) != 0 {
		goto O
	}
	al = ak
P:
	am = al
	goto A
M:
	ak = -2147483648
	goto N
O:
	al = 0
	goto P
B:
	ad = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn807(m, b+672, b+96, b+80, 1217607948)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	if 1 < uint64(s+-1) {
		goto Q
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aC = float64(0)
	z = base.F64_gt(aB, aC) | base.F64_lt(aB, aC)
R:
	aF = base.F64_convert_i32_s(z)
	if x != 0 {
		h = aF
		goto g
	}
	if z&1 != 0 {
		goto v
	}
	h = aF
	goto g
Q:
	if base.B2i32(s == 0) != 0 {
		h = float64(0)
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	y = b + 64
	t = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if t != 1 {
		goto S
	}
	aD = *(*float64)(unsafe.Add(a, uint32(y)))
	aE = float64(0)
	l = base.F64_gt(aD, aE) | base.F64_lt(aD, aE)
i:
	z = l
	goto R
S:
	H = *(*float64)(unsafe.Add(a, uint32(y)))
	if t&-129 == 67 {
		bJ = 0
		bK = *(*int32)(unsafe.Add(a, _consts[94]))
		bL = *(*int32)(unsafe.Add(a, uint32(bK+base.I32_trunc_sat_f64_u(H))))
		l = base.B2i32(bL != bJ)
		goto i
	}
	if t == 4 {
		l = base.F64_ne(H, float64(0))
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto i
C:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn825(m, b+672, b+48, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(b8, c) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto T
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bQ = Fn1039(m, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = u & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bQ)+16)) = uint8(bS)
T:
	Fn1758(m, 42, 6504)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	an = 0
V:
	e = an
	goto D
U:
	an = -1
	goto V
E:
	ao = C
	goto F
}
func Fn1698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 33561622
	*(*int32)(unsafe.Add(a, uint32(b))) = 33561770
	d = *(*int32)(unsafe.Add(a, _consts[236]))
	e = Fn1732(m, d, 33561788, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
