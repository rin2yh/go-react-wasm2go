package p37

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p36"
	"unsafe"
)

func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var ip, a, iq, ir, au, is, it, d, k, ca, iu, iv, iw, ix, ah, iy int32
	var iz, iA, iB, iC, cb, aL, o, cc, iD, iE, iF, aM, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, cd, iQ, ce, aN, iR, iS, iT, cf, aO, h int32
	var cg, iU, iV, iW, aP, iX, iY, iZ, i0, i1, i2, ai, aj, i3, ch, i4 int32
	var i5, ci, aQ, i6, i7, i8, i9, ja, jb, aR, jc, jd, je, cj, aS, i int32
	var ck, jf, jg, jh, ji, aT, jj, jk, jl, jm, ak, jn, cl, jo, jp, jq int32
	var jr, js, aU, aV, jt, ju, cm, p, jv, jw, cn, jx, jy, co, u, jz int32
	var jA, cp, jB, jC, jD, jE, jF, cq, aW, q, cr, jG, jH, jI, aX, jJ int32
	var jK, jL, jM, jN, jO, cs, al, jP, ct, jQ, jR, cu, aY, jS, jT, jU int32
	var jV, jW, jX, cv, jY, cw, cx, jZ, j0, j1, j2, aZ, a0, j3, j4, cy int32
	var r, j5, j6, cz, j7, j8, cA, v, j9, ka, cB, kb, kc, kd, ke, kf int32
	var kg, cC, w, kh, cD, cE, a1, ki, kj, kk, kl, km, kn, ko, kp, cF int32
	var a2, kq, kr, ks, kt, ku, kv, cG, kw, kx, ky, cH, a3, av, l, cI int32
	var kz, kA, kB, a4, kC, kD, kE, kF, kG, kH, aa, kI, kJ, kK, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, cJ, a5, n, cK, kT, kU, kV, a6, kW, kX int32
	var kY, kZ, k0, k1, k2, cL, a7, j, cM, k3, k4, k5, a8, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, lq, am, cN, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, lY, lZ, l7, l8, cO, l9, a9, ba, cP, bb, s int32
	var cQ, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, cR, mq, mr, ms, bc, mt, mu, mv, mw, mx, cS, bd, e, cT, my int32
	var mz, mA, be, mB, mC, mD, mE, mF, g, an, mG, cU, bf, ab, mH, mI int32
	var mJ, cV, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, cW, mV, cX int32
	var mW, mX, mY, mZ, cY, bg, m0, m1, m2, m3, m4, m5, m6, cZ, bh, m7 int32
	var m8, c0, m9, na, bi, nb, c1, c2, nc, nd, bj, c3, x, ne, nf, c4 int32
	var ng, nh, c5, y, c6, ni, nj, nk, nl, nm, nn, no, np int32
	var c, nq, nr, ns, aw, c7, c8, ac, c9, nt, ao, da, ad, db, dc, nu int64
	var nv, nw, nx, ny, nz, nA, dd, nB, nC, nD, nE, nF, nG, de, nH, nI int64
	var df, bk, nJ, nK, nL, nM, dg, z, nN, nO, nP, nQ, A, dh, di, nR int64
	var nS, nT, nU, nV, nW, dj, nX, nY, nZ, n0, n1, n2, dk, n3, n4, n5 int64
	var n6, n7, n8, n9, oa, dl, dm, dn, ob, oc, do, dp, B, od, oe, bl int64
	var C, dq, dr, of, og, oh, oi, oj, ds, bm, ok, dt, ol, du, om, dv int64
	var ap, bn, dw, on, oo, dx, dy, bo, dz, op, oq, or, os, ot, ax, D int64
	var dA, dB, dC, ou, ov, dD, dE, ow, ox, oy, dF, bp, oz, dG, oA, dH int64
	var oB, dI, bq, br, oC, oD, oE, oF, dJ, dK, dL, oG, oH, dM, dN, E int64
	var oI, bs, dO, oJ, oK, bt, oL, oM, bu, F, dP, dQ, oN, oO, aq, dR int64
	var oP, oQ, dS, dT, oR, oS, dU, dV, dW, dX, oT, oU, dY, oV, oW, oX int64
	var oY, dZ, d0, d1, d2, oZ, o0, o1, d3, o2, o3, o4, o5, o6, o7, o8 int64
	var d4, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, d5, d6 int64
	var d7, pm, pn, d8, d9, G, po, pp, pq, H, ea, eb, pr, ps, pt, pu int64
	var pv, ec, ed, pw, ee, px, py, pz, pA, pB, pC, ef, eg, bv, eh, pD int64
	var pE, ei, ej, bw, ek, pF, pG, pH, pI, pJ, pK, pL, pM, ay, el, I int64
	var em, en, pN, eo, pO, pP, pQ, pR, pS, bx, ep, eq, pT, pU, pV, pW int64
	var er, es, pX, pY, pZ, p0, by, p1, p2, et, p3, p4, eu, p5, ev, ew int64
	var p6, p7, p8, p9, qa, qb, ex, qc, qd, qe, qf, ey, ez, qg, eA, qh int64
	var qi, qj, qk, ql, eB, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw int64
	var qx, qy, qz, qA, qB, eC, eD, bz, qC, eE, qD, qE, eF, bA, bB, eG int64
	var qF, qG, eH, eI, bC, eJ, az, J, eK, eL, eM, qH, qI, eN, eO, qJ int64
	var qK, qL, qM, qN, qO, qP, qQ, qR, eP, bD, qS, eQ, qT, qU, eR, eS int64
	var eT, K, eU, eV, qV, qW, qX, qY, eW, eX, qZ, q0, q1, q2, eY, eZ int64
	var q3, e0, q4, q5, q6, q7, e1, e2, q8, q9, ra, rb, bE, e3, e4, e5 int64
	var rc, rd, re, rf, L, rg, rh, ri, rj, N, e6, e7, rk, rl, rm, rn int64
	var ro, rp, e8, bF, rq, e9, rr, rs, fa, fb, rt, ru, fc, rv, rw, fd int64
	var fe, ff, fg, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ int64
	var rK, fh, rL, rM, rN, rO, fi, rP, rQ, fj, fk, fl, fm, fn, fo, rR int64
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, bG, fp, fq int64
	var fr, r5, r6, fs, ft, O, r7, r8, r9, sa, P, fu, fv, sb, sc, sd int64
	var se, sf, sg, sh, si, bH, fw, fx, fy, sj, sk, fz, fA, Q, sl, sm int64
	var bI, R, fB, fC, sn, so, sp, sq, sr, fD, ss, st, bJ, su, ae, fE int64
	var fF, fG, sv, bK, sw, sx, sy, sz, sA, sB, fH, fI, fJ, fK, aA, sC int64
	var sD, sE, sF, sG, sH, sI, sJ, sK, sL, bL, sM, sN, sO, aB, sP, sQ int64
	var sR, sS, sT, sU, fL, bM, sV, fM, sW, fN, sX, fO, S, af, aC, fP int64
	var fQ, sY, bN, sZ, s0, s1, s2, s3, s4, fR, fS, fT, fU, aD, s5, s6 int64
	var s7, s8, s9, ta, tb, tc, td, te, fV, fW, tf, tg, aE, th, ti, tj int64
	var tk, tl, ag, fX, fY, tm, bO, tn, to, tp, tq, tr, ts, fZ, f0, f1 int64
	var f2, aF, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, f3, f4 int64
	var tF, tG, aG, tH, tI, tJ, tK, tL, tM, tN, f5, f6, f7, f8, tO, tP int64
	var f9, ga, gb, gc, tQ, tR, gd, ge, gf, gg, gh, tS, tT, bP, gi, gj int64
	var gk, tU, tV, gl, gm, T, tW, tX, tY, U, gn, gp, tZ, t0, t1, t2 int64
	var t3, t4, t5, gq, gr, gs, gt, t6, t7, t, t8, t9, ua, ub, uc, ud int64
	var gu, gv, ue, gw, uf, ug, uh, gx, gy, ui, uj, gz, bQ, uk, gA, ul int64
	var gB, um, gC, bR, un, aH, gD, gE, uo, up, uq, ur, us, bS, gF, gG int64
	var gH, ut, uu, gI, gJ, V, uv, uw, ux, uy, W, gK, gL, uz, uA, gM int64
	var gN, uB, gO, uC, gP, bT, bU, gQ, uD, uE, gR, gS, bV, gT, aI, X int64
	var bW, gU, uF, uG, gV, uH, uI, uJ, uK, uL, uM, uN, uO, gW, gX, uP int64
	var uQ, uR, uS, uT, uU, gY, gZ, uV, uW, uX, uY, g0, g1, uZ, u0, u1 int64
	var u2, g2, g3, u3, g4, u4, g5, g6, Y, g7, g8, u5, g9, u6, u7, u8 int64
	var bX, u9, va, ha, vb, vc, vd, ve, bY, vf, vg, hb, hc, hd, he, vh int64
	var vi, hf, hg, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, hh, hi, hj int64
	var hk, vt, vu, hl, hm, vv, vw, bZ, hn, vx, vy, vz, vA, vB, vC, vD int64
	var vE, vF, vG, ho, hp, vH, vI, vJ, hq, vK, hr, hs, vL, vM, ht, hu int64
	var vN, vO, vP, vQ, vR, vS, vT, hv, hw, vU, vV, vW, vX, vY, vZ, v0 int64
	var v1, v2, v3, v4, v5, v6, hx, hy, v7, v8, v9, wa, wb, wc, wd, we int64
	var hz, hA, wf, wg int64
	var wh, b0, wi, aJ, hB, hC, hD, Z, wj, hE, hF, wk, hG, b1, hH, hI float64
	var b2, wl, hJ, hK, wm, wn, ar, wo, wp, wq, wr, b3, hL, ws, hM, wt float64
	var b4, b5, wu, hN, hO, aK, wv, hP, hQ, ww, wx, hR, wy, hS, wz, wA float64
	var hT, hU, wB, wC, wD, wE, hV, hW, wF, wG, wH, wI, b6, wJ, wK, wL float64
	var wM, wN, hX, wO, hY, hZ, wP, as, wQ, h0, h1, wR, wS, h2, h3, h4 float64
	var h5, h6, b7, h7, h8, wT, wU, h9, ia, wV, wW, b8, wX, ib, ic, wY float64
	var wZ, at, w0, w1, id, w2, w3, f, w4, w5, w6, w7, w8, w9, ie, ig float64
	var xa, xb, xc, xd, ih, ii, xe, xf, xg, ij, ik, b9, il, xh, xi, xj float64
	var im, in, xk, io, xl float64
	_, _ = ls, mW
	ip = m.G0
	a = ip - 8368
	m.G0 = a
	if 33030144 <= uint32(a+6288) {
		goto az
	}
	iq = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(iq-(a+6288)) < 131073 {
		goto az
	}
	Fn8678(m, a+6288)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
az:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c
	au = Fn10114(m, l2, 1)
	b = m.M
	nq = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = nr
	Fn10157(m, a+8352, a+4584, 127048, 4775496)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = ns
	wh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = wh
	aw = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if aw == 0 {
		goto bb
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(l6)))
	if aw != 7 {
		ao = aw
		aJ = b0
		goto aA
	}
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		ao = aw
		aJ = b0
		goto aA
	}
bb:
	c7 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c7
	c8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c8
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ac
	c9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = ac
	Fn9121(m, a+8352, a+4568, a+4552, a+4536)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	ao = nt
	aJ = wi
aA:
	d = *(*int32)(unsafe.Add(b, _consts[89]))
	k = d + au
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(ao)
	*(*float64)(unsafe.Add(b, uint32(k)+8)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = aJ
	ca = base.I32_wrap_i64(ao)
	if uint32(ca) < 3 {
		goto bc
	}
	Fn10056(m, au)
	b = m.M
bc:
	da = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = da
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ad
	db = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = ad
	dc = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = ad
	Fn8869(m, a+6240, a+4520, a+4504, a+4488)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	switch ca + -11 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = nz
	Fn10157(m, a+8352, a+4440, 293344, 4775568)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
aB:
	ah = *(*int32)(unsafe.Add(b, _consts[104]))
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	hB = float64(0)
	dd = nA
bf:
	switch base.I32_wrap_i64(dd) + -11 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = nG
	Fn10157(m, a+8352, a+4392, 293344, 4775712)
	b = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
aC:
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	hC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = nI
	Fn10157(m, a+8352, a+4376, 622128, 4775784)
	b = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	df = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = df
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bk
	hD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hD
	if base.I32_wrap_i64(bk) == 72 {
		goto bi
	}
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = nK
	Fn9115(m, a+6208, a+4360)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = nM
	Fn10116(m, a+4344)
	b = m.M
bi:
	cb = base.I32_trunc_sat_f64_u(hD)
	aL = d + cb
	dg = bk
	Z = hB
	o = 0
bj:
	if base.I32_wrap_i64(dg) != 72 {
		goto bk
	}
	cc = *(*int32)(unsafe.Add(b, uint32(aL)))
	if cc <= o {
		goto h
	}
	if uint32(cc) <= uint32(o) {
		goto i
	}
	iD = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	if uint32(iD) <= uint32(o) {
		goto i
	}
	iE = *(*int32)(unsafe.Add(b, uint32(aL)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+iE+o<<3)))
	if z == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(z) {
		goto bl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = z
j:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bz
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = qC
	if base.I32_wrap_i64(bz) != 0 {
		eF = bz
		goto bm
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = base.F64_convert_i32_u(cb)
	eE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eE
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = qD
	Fn9424(m, a+6192, a+3000, o)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	eF = qE
bm:
	bA = eF
	cC = o + 1
bn:
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = b6
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bA
	w = base.I32_wrap_i64(bA)
	if uint32(w+-80) < 12 {
		eK = bB
		goto aD
	}
	eG = 0
	if w == 72 {
		az = eG
		goto aE
	}
	if w == 195 {
		az = eG
		goto aE
	}
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = qG
	Fn9115(m, a+8352, a+2984)
	b = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = eH
	Fn10116(m, a+2968)
	b = m.M
	wJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	cD = base.I32_trunc_sat_f64_u(wJ)
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	eJ = bC & 4294967295
	if eJ != 0 {
		goto aF
	}
	if cD != 0 {
		goto aF
	}
	az = bC
aE:
	if w != 72 {
		eK = az
		goto aD
	}
	cE = base.I32_trunc_sat_f64_u(b6)
	a1 = d + cE
	ki = *(*int32)(unsafe.Add(b, uint32(a1)))
	if ki == 0 {
		goto k
	}
	kj = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	if kj == 0 {
		goto k
	}
	kk = *(*int32)(unsafe.Add(b, uint32(a1)+4))
	J = *(*int64)(unsafe.Add(b, uint32(d+kk)))
	if J == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(J) {
		goto bo
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = J
l:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bD
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = qS
	if base.I32_wrap_i64(bD) != 0 {
		eR = bD
		goto bp
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = base.F64_convert_i32_u(cE)
	eQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = eQ
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = qT
	Fn9424(m, a+6144, a+2952, 0)
	b = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	eR = qU
bp:
	wN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	eS = eR
	eT = az
	hX = wN
bq:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = eS
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hX
	if w != 72 {
		goto br
	}
	cF = base.I32_trunc_sat_f64_u(b6)
	a2 = d + cF
	kq = *(*int32)(unsafe.Add(b, uint32(a2)))
	if uint32(kq) < 2 {
		goto m
	}
	kr = *(*int32)(unsafe.Add(b, uint32(a2)+8))
	if uint32(kr) <= 1 {
		goto m
	}
	ks = *(*int32)(unsafe.Add(b, uint32(a2)+4))
	K = *(*int64)(unsafe.Add(b, uint32(d+ks)+8))
	if K == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(K) {
		goto bs
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = K
n:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = eZ
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = q3
	if base.I32_wrap_i64(eZ) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = base.F64_convert_i32_u(cF)
	e0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = e0
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = q4
	Fn9424(m, a+6112, a+2776, 1)
	b = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
bt:
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = q6
aG:
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	wO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	cG = 0
	e1 = q7
	e2 = eT
	hY = wO
bu:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = e1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hY
	if e2 != 0 {
		goto bv
	}
	if cG == 0 {
		goto bw
	}
bv:
	Fn10117(m)
	b = m.M
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = q8
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = q9
	Fn9116(m, a+8352, a+2760)
	b = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
bw:
	hZ = float64(0)
	if base.F64_gt(Z, hZ)|base.F64_lt(Z, hZ) == 0 {
		goto bx
	}
	b7 = Z
aH:
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = rO
	Fn8778(m, a+5408, a+2648)
	b = m.M
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	if 1 < uint64(fi+-1) {
		goto by
	}
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	h8 = float64(0)
	if base.F64_gt(h7, h8)|base.F64_lt(h7, h8) == 1 {
		goto aI
	}
aJ:
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = rX
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = rZ
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = r0
	Fn8871(m, a+8352, a+2536, a+2520)
	b = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = r1
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = r2
bz:
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = r4
	Fn10157(m, a+8352, a+2504, 623648, 4775928)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bG
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fp
	fq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fp
	fr = bG & 4294967295
	if fr == 72 {
		goto bA
	}
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = r5
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = r6
	Fn9115(m, a+8352, a+2488)
	b = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fs
	Fn10116(m, a+2472)
	b = m.M
bA:
	wT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	cJ = base.I32_trunc_sat_f64_u(wT)
	a5 = d + cJ
	n = 0
aK:
	if fr != 72 {
		goto bB
	}
	cK = *(*int32)(unsafe.Add(b, uint32(a5)))
	if cK <= n {
		goto o
	}
	if uint32(cK) <= uint32(n) {
		goto p
	}
	kT = *(*int32)(unsafe.Add(b, uint32(a5)+8))
	if uint32(kT) <= uint32(n) {
		goto p
	}
	kU = *(*int32)(unsafe.Add(b, uint32(a5)+4))
	O = *(*int64)(unsafe.Add(b, uint32(d+kU+n<<3)))
	if O == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(O) {
		goto bC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = O
q:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bQ
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = uk
	if base.I32_wrap_i64(bQ) != 0 {
		gC = bQ
		goto bD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = base.F64_convert_i32_u(cJ)
	gA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gA
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ul
	Fn9424(m, a+8352, a+1144, n)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = gB
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = um
	gC = gB
bD:
	bR = gC
	bc = n + 1
bE:
	xa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = xa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bR
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = un
	Fn10157(m, a+8352, a+1128, 623672, 4776000)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = aH
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = gD
	if aH == 0 {
		goto aL
	}
	if aH != 7 {
		goto bF
	}
	xb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(xb) == 0 {
		goto aL
	}
bF:
	mu = Fn10113(m, ah+7704, au)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(mu)
	gE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gE
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = up
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = uq
	Fn9892(m, a+8352, a+1112, a+1096)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = 0
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ur
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = us
	Fn10157(m, a+8352, a+1080, 623672, 4776216)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bS
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = gF
	gG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = gF
	gH = bS & 4294967295
	if gH == 72 {
		goto bG
	}
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = uu
	Fn9115(m, a+8352, a+1064)
	b = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gI
	Fn10116(m, a+1048)
	b = m.M
bG:
	xc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	cS = base.I32_trunc_sat_f64_u(xc)
	bd = d + cS
	e = 0
b:
	if gH != 72 {
		goto bH
	}
	cT = *(*int32)(unsafe.Add(b, uint32(bd)))
	if cT <= e {
		goto r
	}
	if uint32(cT) <= uint32(e) {
		goto s
	}
	my = *(*int32)(unsafe.Add(b, uint32(bd)+8))
	if uint32(my) <= uint32(e) {
		goto s
	}
	mz = *(*int32)(unsafe.Add(b, uint32(bd)+4))
	V = *(*int64)(unsafe.Add(b, uint32(d+mz+e<<3)))
	if V == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(V) {
		goto bI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = V
t:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = gN
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = uB
	if base.I32_wrap_i64(gN) != 0 {
		goto bJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = base.F64_convert_i32_u(cS)
	gO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gO
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = uC
	Fn9424(m, a+5952, a+1000, e)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
bJ:
	g = e + 1
u:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gP
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = bU
	an = base.I32_wrap_i64(bU)
	if uint32(an+-80) < 12 {
		bW = bT
		goto aM
	}
	xe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	gQ = 0
	if an == 72 {
		aI = gQ
		goto aN
	}
	if an == 195 {
		aI = gQ
		goto aN
	}
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = uD
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = uE
	Fn9115(m, a+8352, a+984)
	b = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gR
	Fn10116(m, a+968)
	b = m.M
	xf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	cU = base.I32_trunc_sat_f64_u(xf)
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	gT = bV & 4294967295
	if gT != 0 {
		goto aO
	}
	if cU != 0 {
		goto aO
	}
	aI = bV
aN:
	if an != 72 {
		bW = aI
		goto aM
	}
	bf = base.I32_trunc_sat_f64_u(xe)
	ab = d + bf
	mH = *(*int32)(unsafe.Add(b, uint32(ab)))
	if mH == 0 {
		goto v
	}
	mI = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if mI == 0 {
		goto v
	}
	mJ = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	X = *(*int64)(unsafe.Add(b, uint32(d+mJ)))
	if X == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(X) {
		goto bK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = X
w:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = g3
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = u3
	if base.I32_wrap_i64(g3) != 0 {
		goto bL
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(bf)
	g4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g4
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = u4
	Fn9424(m, a+5904, a+952, 0)
	b = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
bL:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = g5
	mR = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(mR) < 2 {
		goto x
	}
	mS = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(mS) <= 1 {
		goto x
	}
	mT = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	Y = *(*int64)(unsafe.Add(b, uint32(d+mT)+8))
	if Y == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(Y) {
		goto bM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = Y
y:
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = g8
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = u5
	if base.I32_wrap_i64(g8) != 0 {
		goto bN
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = base.F64_convert_i32_u(bf)
	g9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g9
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = u6
	Fn9424(m, a+5872, a+936, 1)
	b = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
bN:
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = u7
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = u8
	bX = aI
aP:
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = va
	cW = 0
	ha = bX
bO:
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = vb
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = vc
	if ha != 0 {
		goto bP
	}
	if cW == 0 {
		goto bQ
	}
bP:
	Fn10117(m)
	b = m.M
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ve
	Fn9116(m, a+8352, a+760)
	b = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
bQ:
	xg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	cX = base.I32_trunc_sat_f64_u(xg)
	bY = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))))
	mW = base.B2i32(bY != 7)
	if bY != 7 {
		goto bR
	}
	if cX == 0 {
		goto c
	}
bR:
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = vf
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = vg
	Fn10157(m, a+8352, a+744, 183536, 4776288)
	b = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hb
	Fn10157(m, a+8352, a+728, 111736, 4776360)
	b = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = he
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = he
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = hd
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = vh
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = vi
	Fn10157(m, a+5840, a+712, 111736, 4776432)
	b = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	ij = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	ik = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if hg != 1 {
		goto bS
	}
	if hf != 1 {
		goto c
	}
	if base.F64_eq(ij, ik) != 0 {
		e = g
		goto b
	}
c:
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = vs
	Fn10157(m, a+8352, a+632, 183536, 4776504)
	b = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hh
	Fn10157(m, a+8352, a+616, 111736, 4776576)
	b = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = hj
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = vt
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = vu
	Fn10157(m, a+8352, a+600, 594416, 4776648)
	b = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hl
	Fn10157(m, a+5824, a+584, 183536, 4776720)
	b = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = vw
	Fn10157(m, a+8352, a+568, 111736, 4776792)
	b = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bZ
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = b9
	il = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if hn != 1 {
		goto bT
	}
	if bZ != 1 {
		goto d
	}
	if base.F64_eq(il, b9) != 0 {
		e = g
		goto b
	}
d:
	c0 = 1
	if bY != 7 {
		bi = c0
		goto z
	}
	if cX != 0 {
		bi = c0
		goto z
	}
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = vF
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = vG
	Fn10157(m, a+8352, a+184, 183536, 4776864)
	b = m.M
	m9 = m.ExcPending
	if m9 == 0 {
		ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ho
		hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = hp
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = hp
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ho
		e = g
		goto b
	}
a:
	return
bd:
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = nx
	Fn8796(m, a+8352, a+4472)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto aB
be:
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = nv
	Fn8760(m, a+8352, a+4456)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto aB
bg:
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = nE
	Fn8796(m, a+8352, a+4424)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto aC
bh:
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = nC
	Fn8760(m, a+8352, a+4408)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto aC
i:
	eD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = eD
	goto j
h:
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if nU != 0 {
		goto bU
	}
	wk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(wk) == 0 {
		goto bV
	}
bU:
	Fn10117(m)
	b = m.M
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = nW
	Fn9116(m, a+8352, a+4296)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
bV:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	switch base.I32_wrap_i64(dj) + -11 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = n2
	Fn10157(m, a+8352, a+4248, 293344, 4775640)
	b = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
aQ:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	hG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = de
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = dk
	if dk != 1 {
		goto aR
	}
	if de != 1 {
		goto aR
	}
	cd = base.F64_gt(hG, hC)
bY:
	if cd == 0 {
		goto bZ
	}
	if base.F64_ne(Z, float64(0)) != 0 {
		hB = Z
		dd = dj
		goto bf
	}
bZ:
	iQ = *(*int32)(unsafe.Add(b, uint32(k)))
	ce = d + iQ
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(ce)+uint32(_consts[143]))))
	b1 = *(*float64)(unsafe.Add(b, uint32(ce)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = base.I64_extend_i32_u(aN) & 255
	if 1 < uint32((aN+-1)&255) {
		goto b0
	}
	hH = float64(0)
	if base.F64_gt(b1, hH)|base.F64_lt(b1, hH) == 1 {
		goto aS
	}
e:
	kf = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if kf == 0 {
		goto b1
	}
	qA = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = qA
	qB = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = qB
b2:
	m.G0 = a + 8368
	return
bk:
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = nO
	Fn9207(m, a+8352, a+4328)
	b = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = nQ
	wj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	aM = d + base.I32_trunc_sat_f64_u(wj)
	iG = *(*int32)(unsafe.Add(b, uint32(aM)))
	if uint32(iG) < 3 {
		goto A
	}
	iH = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	if uint32(iH) <= 2 {
		goto A
	}
	iI = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+iI)+16))
	if A == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(A) {
		goto b3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = A
B:
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	if 1 < uint64(di+-1) {
		goto b4
	}
	hE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	hF = float64(0)
	if base.F64_gt(hE, hF)|base.F64_lt(hE, hF) != 1 {
		goto C
	}
	goto h
bl:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto j
A:
	dh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = dh
	goto B
b3:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto B
C:
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	bA = nT
	cC = o
	goto bn
b4:
	if di == 0 {
		goto C
	}
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = nS
	iJ = Fn10003(m, a+4312)
	b = m.M
	if iJ != 0 {
		goto h
	}
	goto C
bW:
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = n0
	Fn8796(m, a+8352, a+4280)
	b = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto aQ
bX:
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = nY
	Fn8760(m, a+8352, a+4264)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto aQ
aR:
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = n6
	iO = Fn10149(m, a+4232, a+4216)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	cd = base.B2i32(iO == 1)
	goto bY
aS:
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = oa
	Fn10157(m, a+8352, a+4184, 622128, 4778232)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	dl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = dm
	hI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hI
	dn = dm & 4294967295
	if dn == 72 {
		goto b5
	}
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = oc
	Fn9115(m, a+8352, a+4168)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = do
	Fn10116(m, a+4152)
	b = m.M
b5:
	cf = base.I32_trunc_sat_f64_u(hI)
	aO = d + cf
	h = 0
aT:
	if dn != 72 {
		goto b6
	}
	cg = *(*int32)(unsafe.Add(b, uint32(aO)))
	if cg <= h {
		goto D
	}
	if uint32(cg) <= uint32(h) {
		goto E
	}
	iU = *(*int32)(unsafe.Add(b, uint32(aO)+8))
	if uint32(iU) <= uint32(h) {
		goto E
	}
	iV = *(*int32)(unsafe.Add(b, uint32(aO)+4))
	B = *(*int64)(unsafe.Add(b, uint32(d+iV+h<<3)))
	if B == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(B) {
		goto b7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = B
F:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bm
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = ok
	if base.I32_wrap_i64(bm) != 0 {
		dv = bm
		goto b8
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = base.F64_convert_i32_u(cf)
	dt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = dt
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = ol
	Fn9424(m, a+8352, a+4088, h)
	b = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = du
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = om
	dv = du
b8:
	wn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	ai = h + 1
	ap = dv
	ar = wn
G:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = ar
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = ap
	aj = base.I32_wrap_i64(ap)
	if uint32(aj+-80) < 12 {
		dA = bn
		goto aU
	}
	dw = 0
	if aj == 72 {
		ax = dw
		goto H
	}
	if aj == 195 {
		ax = dw
		goto H
	}
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = oo
	Fn9115(m, a+8352, a+4072)
	b = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = dx
	Fn10116(m, a+4056)
	b = m.M
	wo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	ch = base.I32_trunc_sat_f64_u(wo)
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	dz = bo & 4294967295
	if dz != 0 {
		goto b9
	}
	if ch == 0 {
		ax = bo
		goto H
	}
b9:
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = oq
	Fn8912(m, a+8352, a+4024)
	b = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = os
	Fn9207(m, a+8352, a+4008)
	b = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	aR = base.B2i32(dz == 0) | base.B2i32(ch != 0)
	bq = ot
	b3 = wp
	br = bo
aV:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = bq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = b3
	if br != 0 {
		goto ca
	}
	if aR == 0 {
		goto cb
	}
ca:
	Fn10117(m)
	b = m.M
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = oD
	Fn9116(m, a+8352, a+3928)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
cb:
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = oF
	Fn10157(m, a+8352, a+3912, 623648, 4778304)
	b = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	dJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dK
	hL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hL
	dL = dK & 4294967295
	if dL == 72 {
		goto cc
	}
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = oH
	Fn9115(m, a+8352, a+3896)
	b = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dM
	Fn10116(m, a+3880)
	b = m.M
cc:
	cj = base.I32_trunc_sat_f64_u(hL)
	aS = d + cj
	i = 0
aW:
	if dL != 72 {
		goto cd
	}
	ck = *(*int32)(unsafe.Add(b, uint32(aS)))
	if ck <= i {
		goto I
	}
	if uint32(ck) <= uint32(i) {
		goto f
	}
	jf = *(*int32)(unsafe.Add(b, uint32(aS)+8))
	if uint32(jf) <= uint32(i) {
		goto f
	}
	jg = *(*int32)(unsafe.Add(b, uint32(aS)+4))
	E = *(*int64)(unsafe.Add(b, uint32(d+jg+i<<3)))
	if E == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(E) {
		goto ce
	}
	bt = 1
	b4 = base.F64_reinterpret_i64(E)
aX:
	aq = bt
	aK = b4
	ak = i + 1
J:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = aK
	jn = *(*int32)(unsafe.Add(b, uint32(k)))
	cl = d + jn
	dR = int64(*(*uint8)(unsafe.Add(b, uint32(cl)+1120)))
	wv = *(*float64)(unsafe.Add(b, uint32(cl)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = wv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = aq
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = oP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = dR
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = oQ
	Fn10157(m, a+8352, a+3800, 487464, 4778376)
	b = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dS
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = oS
	Fn10157(m, a+8352, a+3784, 594416, 4778448)
	b = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = dU
	Fn10157(m, a+8352, a+3768, 183536, 4778520)
	b = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dX
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = oU
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = dW
	Fn9886(m, a+4760, a+3752, a+3736)
	b = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	if 1 < uint64(dY+-1) {
		goto cf
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	hQ = float64(0)
	aU = base.F64_gt(hP, hQ) | base.F64_lt(hP, hQ) ^ 1
aY:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(aU)
	aV = Fn10106(m, 0, 2)
	b = m.M
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = oY
	Fn10157(m, a+8352, a+3704, 594416, 4778592)
	b = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = dZ
	Fn10157(m, a+8352, a+3688, 128032, 4778664)
	b = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = d1
	cm = 3
	Fn9120(m, a+8352, cm)
	b = m.M
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = o0
	ww = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	p = d + base.I32_trunc_sat_f64_u(ww)
	jv = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(jv)
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4688354277037441024
	wx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(p)+32)) = wx
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*uint8)(unsafe.Add(b, uint32(p)+17)) = uint8(o1)
	jw = 7
	*(*uint8)(unsafe.Add(b, uint32(p)+18)) = uint8(jw)
	*(*int64)(unsafe.Add(b, uint32(p)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[170])))
	if cn != 0 {
		goto cg
	}
	jx = Fn10115(m, 635632)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = base.F64_convert_i32_u(jx)
	d3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = d3
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = o4
	Fn9394(m, a+8352, a+3672, 2387760, a+3656)
	b = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
ch:
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = o6
	Fn10112(m, aV, 0, a+3640)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aV))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = 72
	hR = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = hR
	co = 3
	Fn9120(m, a+8352, co)
	b = m.M
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = o8
	wy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	u = d + base.I32_trunc_sat_f64_u(wy)
	jz = 195
	*(*uint8)(unsafe.Add(b, uint32(u)+16)) = uint8(jz)
	jA = 18439
	*(*uint16)(unsafe.Add(b, uint32(u)+17)) = uint16(jA)
	*(*int64)(unsafe.Add(b, uint32(u)+24)) = 4693706768360931328
	*(*int64)(unsafe.Add(b, uint32(u)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(u)+40)) = hR
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(co)
	cp = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[173])))
	if cp != 0 {
		goto ci
	}
	jB = Fn10115(m, 635672)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = base.F64_convert_i32_u(jB)
	d4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = d4
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = pa
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = pb
	Fn9394(m, a+8352, a+3624, 2387832, a+3608)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
cj:
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = pj
	Fn9876(m, a+8352, a+3592, a+3576, a+3560, a+3544)
	b = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = pl
	Fn10157(m, a+8352, a+3528, 623672, 4778736)
	b = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	d5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = d6
	hS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = hS
	d7 = d6 & 4294967295
	if d7 == 72 {
		goto ck
	}
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = pm
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = pn
	Fn9115(m, a+8352, a+3512)
	b = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = d8
	Fn10116(m, a+3496)
	b = m.M
ck:
	cq = base.I32_trunc_sat_f64_u(hS)
	aW = d + cq
	q = 0
cl:
	if d7 != 72 {
		goto cm
	}
	cr = *(*int32)(unsafe.Add(b, uint32(aW)))
	if cr <= q {
		goto K
	}
	if uint32(cr) <= uint32(q) {
		goto L
	}
	jG = *(*int32)(unsafe.Add(b, uint32(aW)+8))
	if uint32(jG) <= uint32(q) {
		goto L
	}
	jH = *(*int32)(unsafe.Add(b, uint32(aW)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+jH+q<<3)))
	if G == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(G) {
		goto cn
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = G
M:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ed
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = pw
	if base.I32_wrap_i64(ed) != 0 {
		goto co
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = base.F64_convert_i32_u(cq)
	ee = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ee
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = px
	Fn9424(m, a+8352, a+3432, q)
	b = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = pz
co:
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = pB
	cs = q + 1
cp:
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = pC
	ef = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eg
	al = base.I32_wrap_i64(eg)
	if 11 < uint32(al+-80) {
		goto cq
	}
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bv
	bx = bv
cr:
	if al&-129 != 67 {
		goto cs
	}
	ep = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = ep
	eq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = eq
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = pU
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = eq
	Fn9060(m, a+8352, a+3304, a+3288)
	b = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = pV
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = pW
	by = bx
aZ:
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = p2
	cv = 0
	et = by
ct:
	if et != 0 {
		goto cu
	}
	if cv == 0 {
		goto cv
	}
cu:
	Fn10117(m)
	b = m.M
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = p3
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = p4
	Fn9116(m, a+8352, a+3272)
	b = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
cv:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = 37
	cw = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = base.F64_convert_i32_u(cw)
	cx = d + cw
	eu = int64(*(*uint8)(unsafe.Add(b, uint32(cx)+1120)))
	wE = *(*float64)(unsafe.Add(b, uint32(cx)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = wE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = eu
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = p5
	Fn10157(m, a+8352, a+3256, 487464, 4778808)
	b = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ev
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = p7
	Fn10157(m, a+5856, a+3240, 183536, 4778880)
	b = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = p9
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = qb
	Fn9886(m, a+4632, a+3224, a+3208)
	b = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	if 1 < uint64(ex+-1) {
		goto cw
	}
	hV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	hW = float64(0)
	aZ = base.F64_gt(hV, hW) | base.F64_lt(hV, hW) ^ 1
a0:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = base.F64_convert_i32_u(aZ)
	a0 = Fn10106(m, 0, 2)
	b = m.M
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = qf
	Fn10157(m, a+8352, a+3176, 594416, 4778952)
	b = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ey
	Fn10157(m, a+8352, a+3160, 128032, 4779024)
	b = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	wF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	cy = 3
	Fn9120(m, a+5728, cy)
	b = m.M
	wG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	r = d + base.I32_trunc_sat_f64_u(wG)
	*(*uint8)(unsafe.Add(b, uint32(r)+17)) = uint8(qg)
	j5 = 195
	*(*uint8)(unsafe.Add(b, uint32(r)+16)) = uint8(j5)
	j6 = 7
	*(*uint8)(unsafe.Add(b, uint32(r)+18)) = uint8(j6)
	*(*int64)(unsafe.Add(b, uint32(r)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(r)+32)) = wF
	*(*int64)(unsafe.Add(b, uint32(r)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(r))) = uint16(cy)
	cz = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[182])))
	if cz != 0 {
		goto cx
	}
	j7 = Fn10115(m, 635712)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = base.F64_convert_i32_u(j7)
	eA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = eA
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = qj
	Fn9394(m, a+8352, a+3144, 2387904, a+3128)
	b = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
cy:
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = ql
	Fn10112(m, a0, 0, a+3112)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+a0))) = 1
	cA = 3
	Fn9120(m, a+5712, cA)
	b = m.M
	wH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	v = d + base.I32_trunc_sat_f64_u(wH)
	j9 = 195
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(j9)
	ka = 18439
	*(*uint16)(unsafe.Add(b, uint32(v)+17)) = uint16(ka)
	*(*int64)(unsafe.Add(b, uint32(v)+24)) = 4693706768360931328
	*(*int64)(unsafe.Add(b, uint32(v)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(v)+40)) = base.F64_convert_i32_u(a0)
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(cA)
	cB = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[185])))
	if cB != 0 {
		goto cz
	}
	kb = Fn10115(m, 635752)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = base.F64_convert_i32_u(kb)
	eB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = eB
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = qm
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = qo
	Fn9394(m, a+8352, a+3096, 2387976, a+3080)
	b = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
cA:
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = qq
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = qu
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = qw
	Fn9876(m, a+8352, a+3064, a+3048, a+3032, a+3016)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	q = cs
	goto cl
b0:
	if aN&255 == 0 {
		goto e
	}
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = n8
	iR = Fn10003(m, a+4200)
	b = m.M
	if iR == 0 {
		goto e
	}
	goto aS
E:
	ds = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ds
	goto F
D:
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if oh != 0 {
		goto cB
	}
	wm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(wm) == 0 {
		goto e
	}
cB:
	Fn10117(m)
	b = m.M
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = oi
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = oj
	Fn9116(m, a+8352, a+4104)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto e
b6:
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = oe
	Fn9207(m, a+8352, a+4136)
	b = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	wl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	aP = d + base.I32_trunc_sat_f64_u(wl)
	iX = *(*int32)(unsafe.Add(b, uint32(aP)))
	if uint32(iX) < 3 {
		goto N
	}
	iY = *(*int32)(unsafe.Add(b, uint32(aP)+8))
	if uint32(iY) <= 2 {
		goto N
	}
	iZ = *(*int32)(unsafe.Add(b, uint32(aP)+4))
	C = *(*int64)(unsafe.Add(b, uint32(d+iZ)+16))
	if C == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(C) {
		goto cC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = C
O:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194])))
	if 1 < uint64(dr+-1) {
		goto cD
	}
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[195])))
	hK = float64(0)
	if base.F64_gt(hJ, hK)|base.F64_lt(hJ, hK) != 1 {
		ai = h
		ap = bl
		ar = b2
		goto G
	}
	goto D
b7:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto F
N:
	dq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = dq
	goto O
cC:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto O
cD:
	if dr == 0 {
		ai = h
		ap = bl
		ar = b2
		goto G
	}
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = og
	i0 = Fn10003(m, a+4120)
	b = m.M
	if i0 == 0 {
		ai = h
		ap = bl
		ar = b2
		goto G
	}
	goto D
g:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bp
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = oz
	if base.I32_wrap_i64(bp) != 0 {
		dI = bp
		goto cE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = base.F64_convert_i32_u(ci)
	dG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = dG
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = oA
	Fn9424(m, a+8352, a+4040, 1)
	b = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dH
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = oB
	dI = dH
cE:
	wr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	aR = 0
	bq = dI
	b3 = wr
	br = ax
	goto aV
P:
	dF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = dF
	goto g
aU:
	if aj&-129 != 67 {
		goto cF
	}
	dB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = dB
	dC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = dC
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = ov
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dC
	Fn9060(m, a+8352, a+3960, a+3944)
	b = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
cG:
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	aR = 0
	bq = oy
	b3 = wq
	br = dA
	goto aV
H:
	if aj != 72 {
		dA = ax
		goto aU
	}
	ci = base.I32_trunc_sat_f64_u(ar)
	aQ = d + ci
	i6 = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if uint32(i6) < 2 {
		goto P
	}
	i7 = *(*int32)(unsafe.Add(b, uint32(aQ)+8))
	if uint32(i7) <= 1 {
		goto P
	}
	i8 = *(*int32)(unsafe.Add(b, uint32(aQ)+4))
	D = *(*int64)(unsafe.Add(b, uint32(d+i8)+8))
	if D == 0 {
		goto P
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = D
		goto g
	}
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto g
cF:
	dD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = dD
	dE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = dE
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ox
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dE
	Fn9878(m, a+8352, a+3992, a+3976)
	b = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto cG
I:
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	if qx != 0 {
		goto cH
	}
	wI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if base.I32_trunc_sat_f64_u(wI) == 0 {
		h = ai
		goto aT
	}
cH:
	Fn10117(m)
	b = m.M
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = qy
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = qz
	Fn9116(m, a+8352, a+3832)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	h = ai
	goto aT
cd:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = oM
	Fn9207(m, a+8352, a+3864)
	b = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	wu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	aT = d + base.I32_trunc_sat_f64_u(wu)
	jj = *(*int32)(unsafe.Add(b, uint32(aT)))
	if uint32(jj) < 3 {
		goto Q
	}
	jk = *(*int32)(unsafe.Add(b, uint32(aT)+8))
	if uint32(jk) <= 2 {
		goto Q
	}
	jl = *(*int32)(unsafe.Add(b, uint32(aT)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+jl)+16))
	if F == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(F) {
		goto cI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = F
R:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	if 1 < uint64(dQ+-1) {
		goto cJ
	}
	hN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	hO = float64(0)
	if base.F64_gt(hN, hO)|base.F64_lt(hN, hO) != 1 {
		aq = bu
		aK = b5
		ak = i
		goto J
	}
	goto I
f:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = base.F64_convert_i32_u(cj)
	dO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = dO
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = oJ
	Fn9424(m, a+8352, a+3816, i)
	b = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	bt = oK
	b4 = wt
	goto aX
ce:
	if E&4398046511104 == 0 {
		goto cK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	ws = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	bs = oI
	hM = ws
cL:
	if base.I32_wrap_i64(bs) != 0 {
		bt = bs
		b4 = hM
		goto aX
	}
	goto f
cK:
	bs = int64(uint64(E)>>43) & 255
	hM = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto cL
Q:
	dP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = dP
	goto R
cI:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto R
cJ:
	if dQ == 0 {
		aq = bu
		aK = b5
		ak = i
		goto J
	}
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = oO
	jm = Fn10003(m, a+3848)
	b = m.M
	if jm != 0 {
		goto I
	}
	aq = bu
	aK = b5
	ak = i
	goto J
cf:
	if base.B2i32(dY == 0) != 0 {
		aU = 1
		goto aY
	}
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = oW
	js = Fn10003(m, a+3720)
	b = m.M
	aU = base.B2i32(js == 0)
	goto aY
cg:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(cn)
	goto ch
ci:
	*(*uint16)(unsafe.Add(b, uint32(u)+6)) = uint16(cp)
	goto cj
L:
	ec = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ec
	goto M
K:
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if pt != 0 {
		goto cM
	}
	wB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(wB) == 0 {
		i = ak
		goto aW
	}
cM:
	Fn10117(m)
	b = m.M
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = pv
	Fn9116(m, a+8352, a+3448)
	b = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	i = ak
	goto aW
cm:
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = pp
	Fn9207(m, a+8352, a+3480)
	b = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	wA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	aX = d + base.I32_trunc_sat_f64_u(wA)
	jJ = *(*int32)(unsafe.Add(b, uint32(aX)))
	if uint32(jJ) < 3 {
		goto S
	}
	jK = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	if uint32(jK) <= 2 {
		goto S
	}
	jL = *(*int32)(unsafe.Add(b, uint32(aX)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+jL)+16))
	if H == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(H) {
		goto cN
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = H
T:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	if 1 < uint64(eb+-1) {
		goto cO
	}
	hT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	hU = float64(0)
	if base.F64_gt(hT, hU)|base.F64_lt(hT, hU) != 1 {
		goto U
	}
	goto K
cn:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto M
S:
	ea = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = ea
	goto T
cN:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto T
U:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = pq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = wz
	cs = q
	goto cp
cO:
	if eb == 0 {
		goto U
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ps
	jM = Fn10003(m, a+3464)
	b = m.M
	if jM != 0 {
		goto K
	}
	goto U
cq:
	wC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	eh = 0
	if al == 72 {
		ay = eh
		goto V
	}
	if al == 195 {
		ay = eh
		goto V
	}
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = pE
	Fn9115(m, a+8352, a+3416)
	b = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ei
	Fn10116(m, a+3400)
	b = m.M
	wD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	ct = base.I32_trunc_sat_f64_u(wD)
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	ek = bw & 4294967295
	if ek != 0 {
		goto cP
	}
	if ct == 0 {
		ay = bw
		goto V
	}
cP:
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = pG
	Fn8912(m, a+8352, a+3368)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = pK
	Fn9207(m, a+8352, a+3352)
	b = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = pM
	cv = base.B2i32(ek == 0) | base.B2i32(ct != 0)
	et = bw
	goto ct
V:
	el = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = el
	if al != 72 {
		bx = ay
		goto cr
	}
	cu = base.I32_trunc_sat_f64_u(wC)
	aY = d + cu
	jS = *(*int32)(unsafe.Add(b, uint32(aY)))
	if uint32(jS) < 2 {
		goto W
	}
	jT = *(*int32)(unsafe.Add(b, uint32(aY)+8))
	if uint32(jT) <= 1 {
		goto W
	}
	jU = *(*int32)(unsafe.Add(b, uint32(aY)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+jU)+8))
	if I == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(I) {
		goto cQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = I
X:
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = en
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = pN
	if base.I32_wrap_i64(en) != 0 {
		goto cR
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = base.F64_convert_i32_u(cu)
	eo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = eo
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = pO
	Fn9424(m, a+8352, a+3384, 1)
	b = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = pQ
cR:
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = pS
	by = ay
	goto aZ
W:
	em = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = em
	goto X
cQ:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto X
cs:
	er = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = er
	es = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = es
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = pY
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = es
	Fn9878(m, a+8352, a+3336, a+3320)
	b = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = p0
	by = bx
	goto aZ
cw:
	if base.B2i32(ex == 0) != 0 {
		aZ = 1
		goto a0
	}
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = qd
	j2 = Fn10003(m, a+3192)
	b = m.M
	aZ = base.B2i32(j2 == 0)
	goto a0
cx:
	*(*uint16)(unsafe.Add(b, uint32(r)+6)) = uint16(cz)
	goto cy
cz:
	*(*uint16)(unsafe.Add(b, uint32(v)+6)) = uint16(cB)
	goto cA
b1:
	eC = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eC
	*(*int64)(unsafe.Add(b, uint32(l0))) = eC
	goto b2
k:
	eP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = eP
	goto l
aF:
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = qN
	Fn9207(m, a+8352, a+2936)
	b = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = qO
	wL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = wL
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = qQ
	Fn9207(m, a+8352, a+2920)
	b = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	cG = base.B2i32(eJ == 0) | base.B2i32(cD != 0)
	e1 = qR
	e2 = bC
	hY = wM
	goto bu
aD:
	if w&-129 != 67 {
		goto cS
	}
	eL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = eL
	eM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = eM
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = qH
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = qI
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = eM
	Fn9060(m, a+8352, a+2872, a+2856)
	b = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
cT:
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	wK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	eS = qL
	eT = eK
	hX = wK
	goto bq
bo:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto l
cS:
	eN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = eN
	eO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = eO
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = qJ
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = qK
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = eO
	Fn9878(m, a+8352, a+2904, a+2888)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto cT
m:
	eY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = eY
	goto n
br:
	if w&-129 != 67 {
		goto cU
	}
	eU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = eU
	eV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = eV
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = qW
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = eV
	Fn9060(m, a+8352, a+2808, a+2792)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = qX
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = qY
	goto aG
bs:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto n
cU:
	eW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = eW
	eX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = eX
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = q0
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = eX
	Fn9878(m, a+8352, a+2840, a+2824)
	b = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = q2
	goto aG
bx:
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = rb
	Fn10157(m, a+8352, a+2744, 622760, 4775856)
	b = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bE
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = e3
	e4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = e3
	e5 = bE & 4294967295
	if e5 == 72 {
		goto cV
	}
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = rd
	Fn9115(m, a+6096, a+2728)
	b = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = re
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = rf
	Fn10116(m, a+2712)
	b = m.M
cV:
	wP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	cH = base.I32_trunc_sat_f64_u(wP)
	a3 = d + cH
	av = 0
	as = Z
Y:
	l = av
a1:
	if e5 != 72 {
		goto cW
	}
	cI = *(*int32)(unsafe.Add(b, uint32(a3)))
	if cI <= l {
		goto Z
	}
	if uint32(cI) <= uint32(l) {
		goto aa
	}
	kz = *(*int32)(unsafe.Add(b, uint32(a3)+8))
	if uint32(kz) <= uint32(l) {
		goto aa
	}
	kA = *(*int32)(unsafe.Add(b, uint32(a3)+4))
	L = *(*int64)(unsafe.Add(b, uint32(d+kA+l<<3)))
	if L == 0 {
		goto aa
	}
	if 18444492273895866367 < uint64(L) {
		goto cX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = L
ab:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bF
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = rq
	if base.I32_wrap_i64(bF) != 0 {
		fa = bF
		goto cY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = base.F64_convert_i32_u(cH)
	e9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e9
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = rr
	Fn9424(m, a+6080, a+168, l)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	fa = rs
cY:
	aa = l + 1
	fb = fa
cZ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = fb
	wS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = wS
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ru
	Fn8778(m, a+5440, a+152)
	b = m.M
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	if 1 < uint64(fc+-1) {
		goto c0
	}
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	h3 = float64(0)
	if base.F64_gt(h2, h3)|base.F64_lt(h2, h3) == 1 {
		goto a2
	}
a3:
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = rG
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = rI
	Fn8803(m, a+8352, a+40, a+24)
	b = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = rK
c1:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if 1 < uint64(fh+-1) {
		goto c2
	}
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	h5 = float64(0)
	if base.F64_gt(h4, h5)|base.F64_lt(h4, h5) == 1 {
		l = aa
		goto a1
	}
	av = aa
	as = float64(1)
	goto Y
aa:
	e8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = e8
	goto ab
Z:
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if rn != 0 {
		goto c3
	}
	wR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(wR) == 0 {
		b7 = as
		goto aH
	}
c3:
	Fn10117(m)
	b = m.M
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ro
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = rp
	Fn9116(m, a+8352, a+2664)
	b = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	b7 = as
	goto aH
cW:
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = rg
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = rh
	Fn9207(m, a+8352, a+2696)
	b = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ri
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = rj
	wQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	a4 = d + base.I32_trunc_sat_f64_u(wQ)
	kC = *(*int32)(unsafe.Add(b, uint32(a4)))
	if uint32(kC) < 3 {
		goto ac
	}
	kD = *(*int32)(unsafe.Add(b, uint32(a4)+8))
	if uint32(kD) <= 2 {
		goto ac
	}
	kE = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	N = *(*int64)(unsafe.Add(b, uint32(d+kE)+16))
	if N == 0 {
		goto ac
	}
	if 18444492273895866367 < uint64(N) {
		goto c4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = N
ad:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	if 1 < uint64(e7+-1) {
		goto c5
	}
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	h1 = float64(0)
	if base.F64_gt(h0, h1)|base.F64_lt(h0, h1) != 1 {
		goto ae
	}
	goto Z
cX:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto ab
ac:
	e6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = e6
	goto ad
c4:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto ad
ae:
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	aa = l
	fb = rm
	goto cZ
c5:
	if e7 == 0 {
		goto ae
	}
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = rl
	kF = Fn10003(m, a+2680)
	b = m.M
	if kF != 0 {
		goto Z
	}
	goto ae
a2:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = fe
	ff = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fg
	Fn9303(m, a+6032, a+120, a+104, -1535856657)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ry
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = rC
	Fn9870(m, a+8352, a+88, a+72, a+56)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = rD
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = rE
	goto c1
c0:
	if fc == 0 {
		goto a3
	}
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = rw
	kI = Fn10003(m, a+136)
	b = m.M
	if kI == 0 {
		goto a3
	}
	goto a2
c2:
	h6 = float64(1)
	if fh == 0 {
		av = aa
		as = h6
		goto Y
	}
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = rM
	kM = Fn10003(m, a+8)
	b = m.M
	if kM == 0 {
		av = aa
		as = h6
		goto Y
	}
	l = aa
	goto a1
aI:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fk
	fl = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = fl
	fm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fm
	Fn9303(m, a+8352, a+2616, a+2600, -130334799)
	b = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fn
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = rS
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = rU
	Fn9870(m, a+8352, a+2584, a+2568, a+2552)
	b = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = rV
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = rW
	goto bz
by:
	if fi == 0 {
		goto aJ
	}
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = rQ
	kN = Fn10003(m, a+2632)
	b = m.M
	if kN == 0 {
		goto aJ
	}
	goto aI
p:
	gz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = gz
	goto q
o:
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if se != 0 {
		goto c6
	}
	wV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(wV) == 0 {
		goto c7
	}
c6:
	Fn10117(m)
	b = m.M
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = sg
	Fn9116(m, a+8352, a+2424)
	b = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
c7:
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = si
	Fn10157(m, a+8352, a+2408, 622176, 4777224)
	b = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bH
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fw
	fx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fw
	fy = bH & 4294967295
	if fy == 72 {
		goto c8
	}
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = sj
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = sk
	Fn9115(m, a+8352, a+2392)
	b = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fz
	Fn10116(m, a+2376)
	b = m.M
c8:
	wW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	cL = base.I32_trunc_sat_f64_u(wW)
	a7 = d + cL
	j = 0
a4:
	if fy != 72 {
		goto c9
	}
	cM = *(*int32)(unsafe.Add(b, uint32(a7)))
	if cM <= j {
		goto af
	}
	if uint32(cM) <= uint32(j) {
		goto ag
	}
	k3 = *(*int32)(unsafe.Add(b, uint32(a7)+8))
	if uint32(k3) <= uint32(j) {
		goto ag
	}
	k4 = *(*int32)(unsafe.Add(b, uint32(a7)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(d+k4+j<<3)))
	if Q == 0 {
		goto ag
	}
	if 18444492273895866367 < uint64(Q) {
		goto da
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = Q
ah:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bM
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = sV
	if base.I32_wrap_i64(bM) != 0 {
		fO = bM
		goto db
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = base.F64_convert_i32_u(cL)
	fM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fM
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = sW
	Fn9424(m, a+8352, a+2056, j)
	b = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = fN
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = sX
	fO = fN
db:
	w3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	f = w3
	am = j + 1
	S = fO
ai:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = f
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = S
	aC = S + -1
	cN = base.I32_wrap_i64(aC)
	lr = *(*int32)(unsafe.Add(b, uint32(k)))
	ls = base.B2i32(3 < uint64(aC))
	if 3 < uint64(aC) {
		goto aj
	}
	switch cN {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto dc
	}
	fP = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(fP) {
		goto dd
	}
	fQ = fP
de:
	bN = fQ
a5:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = bN
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = s3
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = s4
	Fn9927(m, a+8352, 2, ah+7349, a+2040, lr, a+2024, a+2008, 1, a+5112)
	b = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fR
	Fn9115(m, a+8352, a+1992)
	b = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fT
	Fn10116(m, a+1976)
	b = m.M
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aD
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = s5
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = s6
	lv = Fn9956(m, a+1960, a+1944, 0)
	b = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if lv != 0 {
		goto df
	}
dg:
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = s8
	Fn9957(m, a+5984, a+1928)
	b = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ta
	ly = Fn9958(m, a+1912)
	b = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly == 0 {
		goto dh
	}
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = tc
	Fn9477(m, a+8352, a+1896)
	b = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = td
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = te
dh:
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fV
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = tf
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = tg
	Fn5727(m, a+8352, a+1880, a+1864)
	b = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aE
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ti
	lC = Fn9956(m, a+1848, a+1832, 0)
	b = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC == 0 {
		goto dg
	}
df:
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if tj != 0 {
		goto di
	}
	w4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(w4) == 0 {
		goto dj
	}
di:
	Fn10117(m)
	b = m.M
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = tk
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = tl
	Fn9116(m, a+8352, a+1816)
	b = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
dj:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = ag
	lF = *(*int32)(unsafe.Add(b, uint32(k)))
	if 3 < uint64(aC) {
		goto ak
	}
	switch cN {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto dk
	}
	fX = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(fX) {
		goto dl
	}
	fY = fX
dm:
	bO = fY
a6:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = bO
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = to
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = tq
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ts
	Fn9927(m, a+8352, 2, ah+7351, a+1800, lF, a+1784, a+1768, 1, a+5040)
	b = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fZ
	Fn9115(m, a+8352, a+1752)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = f1
	Fn10116(m, a+1736)
	b = m.M
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aF
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = tu
	lI = Fn9956(m, a+1720, a+1704, 0)
	b = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if lI != 0 {
		goto dn
	}
do:
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = tv
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = tw
	Fn9957(m, a+8352, a+1688)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = tz
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = tA
	lL = Fn9958(m, a+1672)
	b = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if lL == 0 {
		goto dp
	}
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = tC
	Fn9477(m, a+8352, a+1656)
	b = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = tD
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = tE
dp:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = f3
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = tG
	Fn5727(m, a+8352, a+1640, a+1624)
	b = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aG
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = tH
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = tI
	lP = Fn9956(m, a+1608, a+1592, 0)
	b = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP == 0 {
		goto do
	}
dn:
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if tJ != 0 {
		goto dq
	}
	w5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(w5) == 0 {
		goto dr
	}
dq:
	Fn10117(m)
	b = m.M
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = tK
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = tL
	Fn9116(m, a+8352, a+1576)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
dr:
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = tN
	Fn10157(m, a+8352, a+1560, 3152, 4777368)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = f5
	Fn10157(m, a+8352, a+1544, 139696, 4777440)
	b = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = f7
	lU = Fn10129(m, a+1528, 98552, 18)
	b = m.M
	if lU != 0 {
		goto ds
	}
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = tP
	Fn10157(m, a+8352, a+1512, 3152, 4777512)
	b = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f9
	Fn10157(m, a+8352, a+1496, 139696, 4777584)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gb
	lX = Fn10129(m, a+1480, 98512, 12)
	b = m.M
	if lX == 0 {
		j = am
		goto a4
	}
ds:
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = tR
	Fn10157(m, a+8352, a+1464, 3152, 4777656)
	b = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gd
	Fn10157(m, a+8352, a+1448, 597000, 4777728)
	b = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gf
	Fn10157(m, a+5968, a+1432, 596928, 4777800)
	b = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if gh == 0 {
		goto a7
	}
	if gh != 7 {
		goto dt
	}
	w6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	if base.I32_trunc_sat_f64_u(w6) == 0 {
		goto a7
	}
dt:
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = tS
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = tT
	Fn10157(m, a+8352, a+1416, 263232, 4777872)
	b = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bP
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = gi
	gj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = gi
	cO = 0
	gk = bP & 4294967295
	if gk == 72 {
		a9 = cO
		goto du
	}
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = tU
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = tV
	Fn9115(m, a+8352, a+1400)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gl
	Fn10116(m, a+1384)
	b = m.M
	w7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	a9 = base.I32_trunc_sat_f64_u(w7)
du:
	ba = d + a9
	w8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	cP = base.I32_trunc_sat_f64_u(w8)
	bb = d + cP
	s = cO
dv:
	if gk != 72 {
		goto dw
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(bb)))
	if cQ <= s {
		goto al
	}
	if uint32(cQ) <= uint32(s) {
		goto am
	}
	ma = *(*int32)(unsafe.Add(b, uint32(bb)+8))
	if uint32(ma) <= uint32(s) {
		goto am
	}
	mb = *(*int32)(unsafe.Add(b, uint32(bb)+4))
	T = *(*int64)(unsafe.Add(b, uint32(d+mb+s<<3)))
	if T == 0 {
		goto am
	}
	if 18444492273895866367 < uint64(T) {
		goto dx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = T
an:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gv
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ue
	if base.I32_wrap_i64(gv) != 0 {
		goto dy
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = base.F64_convert_i32_u(cP)
	gw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gw
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = uf
	Fn9424(m, a+5936, a+1192, s)
	b = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
dy:
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = uh
	cR = s + 1
dz:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gx
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = uj
	Fn5727(m, a+8352, a+1176, a+1160)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	s = cR
	goto dv
bB:
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = r8
	Fn9207(m, a+8352, a+2456)
	b = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = sa
	wU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	a6 = d + base.I32_trunc_sat_f64_u(wU)
	kW = *(*int32)(unsafe.Add(b, uint32(a6)))
	if uint32(kW) < 3 {
		goto ao
	}
	kX = *(*int32)(unsafe.Add(b, uint32(a6)+8))
	if uint32(kX) <= 2 {
		goto ao
	}
	kY = *(*int32)(unsafe.Add(b, uint32(a6)+4))
	P = *(*int64)(unsafe.Add(b, uint32(d+kY)+16))
	if P == 0 {
		goto ao
	}
	if 18444492273895866367 < uint64(P) {
		goto dA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = P
ap:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if 1 < uint64(fv+-1) {
		goto dB
	}
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	ia = float64(0)
	if base.F64_gt(h9, ia)|base.F64_lt(h9, ia) != 1 {
		goto aq
	}
	goto o
bC:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto q
ao:
	fu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = fu
	goto ap
dA:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto ap
aq:
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	bR = sd
	bc = n
	goto bE
dB:
	if fv == 0 {
		goto aq
	}
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = sc
	kZ = Fn10003(m, a+2440)
	b = m.M
	if kZ != 0 {
		goto o
	}
	goto aq
dC:
	Fn10017(m, 42, 96968)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = fL
	goto ah
af:
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if sp != 0 {
		goto dD
	}
	wY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(wY) == 0 {
		goto dE
	}
dD:
	Fn10117(m)
	b = m.M
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = sq
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = sr
	Fn9116(m, a+8352, a+2328)
	b = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
dE:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if fD == 0 {
		goto dF
	}
	if fD != 7 {
		goto a8
	}
	wZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	if base.I32_trunc_sat_f64_u(wZ) != 0 {
		goto a8
	}
dF:
	Fn10017(m, 42, 96968)
	b = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = sm
	Fn9207(m, a+8352, a+2360)
	b = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	wX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	a8 = d + base.I32_trunc_sat_f64_u(wX)
	k6 = *(*int32)(unsafe.Add(b, uint32(a8)))
	if uint32(k6) < 3 {
		goto ar
	}
	k7 = *(*int32)(unsafe.Add(b, uint32(a8)+8))
	if uint32(k7) <= 2 {
		goto ar
	}
	k8 = *(*int32)(unsafe.Add(b, uint32(a8)+4))
	R = *(*int64)(unsafe.Add(b, uint32(d+k8)+16))
	if R == 0 {
		goto ar
	}
	if 18444492273895866367 < uint64(R) {
		goto dG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = R
as:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	if 1 < uint64(fC+-1) {
		goto dH
	}
	ib = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	ic = float64(0)
	if base.F64_gt(ib, ic)|base.F64_lt(ib, ic) != 1 {
		f = b8
		am = j
		S = bI
		goto ai
	}
	goto af
da:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto ah
ar:
	fB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = fB
	goto as
dG:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto as
dH:
	if fC == 0 {
		f = b8
		am = j
		S = bI
		goto ai
	}
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = so
	k9 = Fn10003(m, a+2344)
	b = m.M
	if k9 == 0 {
		f = b8
		am = j
		S = bI
		goto ai
	}
	goto af
a8:
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = st
	Fn10157(m, a+8352, a+2312, 622144, 4778160)
	b = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bJ
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = su
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = ae
	at = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	ld = *(*int32)(unsafe.Add(b, uint32(k)))
	fE = bJ + -1
	if 3 < uint64(fE) {
		goto at
	}
	switch base.I32_wrap_i64(fE) {
	default:
	case 1, 2:
		goto at
	case 3:
		goto dI
	}
	fF = base.I64_reinterpret_f64(at)
	if 18444492273895866367 < uint64(fF) {
		goto dJ
	}
	fG = fF
dK:
	bK = fG
a9:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = bK
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = sz
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = sB
	Fn9927(m, a+8352, 2, ah+7374, a+2296, ld, a+2280, a+2264, 1, a+4904)
	b = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fH
	Fn9115(m, a+8352, a+2248)
	b = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fJ
	Fn10116(m, a+2232)
	b = m.M
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aA
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = sD
	lg = Fn9956(m, a+2216, a+2200, 0)
	b = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg != 0 {
		goto dL
	}
dM:
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = sE
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = sF
	Fn9957(m, a+8352, a+2184)
	b = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	w0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	lj = Fn9958(m, a+2168)
	b = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == 0 {
		bL = sI
		id = w0
		goto dN
	}
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = sJ
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = sK
	Fn9477(m, a+8352, a+2152)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	w1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	bL = sL
	id = w1
dN:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = id
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bL
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = sO
	Fn5727(m, a+8352, a+2136, a+2120)
	b = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aB
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = sP
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = sQ
	ln = Fn9956(m, a+2104, a+2088, 0)
	b = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln == 0 {
		goto dM
	}
dL:
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	if sR != 0 {
		goto dO
	}
	w2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if base.I32_trunc_sat_f64_u(w2) == 0 {
		goto dP
	}
dO:
	Fn10117(m)
	b = m.M
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = sT
	Fn9116(m, a+8352, a+2072)
	b = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
dP:
	sU = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))))
	dg = sU
	Z = b7
	o = cC
	goto bj
at:
	bK = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(at)) | -2251799813685248
	goto a9
dI:
	if base.F64_ge(at, float64(0)) == 0 {
		goto dQ
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		goto at
	}
dQ:
	sv = Fn9997(m, at)
	b = m.M
	bK = sv
	goto a9
dJ:
	fG = 9221120237041090560
	goto dK
aj:
	bN = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto a5
dc:
	if base.F64_ge(f, float64(0)) == 0 {
		goto dR
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto aj
	}
dR:
	sY = Fn9997(m, f)
	b = m.M
	bN = sY
	goto a5
dd:
	fQ = 9221120237041090560
	goto de
ak:
	bO = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto a6
dk:
	if base.F64_ge(f, float64(0)) == 0 {
		goto dS
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto ak
	}
dS:
	tm = Fn9997(m, f)
	b = m.M
	bO = tm
	goto a6
dl:
	fY = 9221120237041090560
	goto dm
a7:
	goto dC
am:
	gu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = gu
	goto an
al:
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if t1 != 0 {
		goto dT
	}
	if a9 == 0 {
		goto dU
	}
dT:
	Fn10117(m)
	b = m.M
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = t2
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = t3
	Fn9116(m, a+8352, a+1336)
	b = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
dU:
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = t4
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = t5
	Fn10157(m, a+8352, a+1320, 3152, 4777944)
	b = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gq
	Fn10157(m, a+8352, a+1304, 597000, 4778016)
	b = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gs
	Fn10157(m, a+8352, a+1288, 596928, 4778088)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = t6
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = t7
	ml = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	if ml == 6 {
		goto dV
	}
	mm = Fn10113(m, ah+7703, au)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = base.F64_convert_i32_u(mm)
dV:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = t
	mn = *(*int32)(unsafe.Add(b, uint32(k)))
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = t9
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = t
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ua
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ub
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = uc
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ud
	Fn5726(m, a+8352, a+1272, mn, a+1256, a+1240, a+1224, a+1208)
	b = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	j = am
	goto a4
dw:
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = tX
	Fn9207(m, a+8352, a+1368)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	w9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	md = *(*int32)(unsafe.Add(b, uint32(ba)))
	if uint32(md) < 3 {
		goto au
	}
	me = *(*int32)(unsafe.Add(b, uint32(ba)+8))
	if uint32(me) <= 2 {
		goto au
	}
	mf = *(*int32)(unsafe.Add(b, uint32(ba)+4))
	U = *(*int64)(unsafe.Add(b, uint32(d+mf)+16))
	if U == 0 {
		goto au
	}
	if 18444492273895866367 < uint64(U) {
		goto dW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = U
av:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	if 1 < uint64(gp+-1) {
		goto dX
	}
	ie = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[272])))
	ig = float64(0)
	if base.F64_gt(ie, ig)|base.F64_lt(ie, ig) != 1 {
		goto aw
	}
	goto al
dx:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto an
au:
	gn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = gn
	goto av
dW:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto av
aw:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = tY
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = w9
	cR = s
	goto dz
dX:
	if gp == 0 {
		goto aw
	}
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = tZ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = t0
	mg = Fn10003(m, a+1352)
	b = m.M
	if mg != 0 {
		goto al
	}
	goto aw
z:
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if vH != 0 {
		goto dY
	}
	xh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(xh) == 0 {
		goto dZ
	}
dY:
	Fn10117(m)
	b = m.M
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = vI
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = vJ
	Fn9116(m, a+8352, a+488)
	b = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
dZ:
	if bi != 0 {
		n = bc
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 37
	c1 = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(c1)
	c2 = d + c1
	hq = int64(*(*uint8)(unsafe.Add(b, uint32(c2)+1120)))
	xi = *(*float64)(unsafe.Add(b, uint32(c2)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = xi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hq
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = vK
	Fn10157(m, a+8352, a+472, 487464, 4776936)
	b = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = hr
	xj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if base.I32_trunc_sat_f64_u(xj) != 0 {
		goto d0
	}
	im = float64(0)
d1:
	nd = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if nd == 7 {
		goto d2
	}
	in = float64(1)
d3:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = in
	bj = Fn10106(m, 0, 2)
	b = m.M
	c3 = 3
	Fn9120(m, a+8352, c3)
	b = m.M
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = vM
	xk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	x = d + base.I32_trunc_sat_f64_u(xk)
	ne = 195
	*(*uint8)(unsafe.Add(b, uint32(x)+16)) = uint8(ne)
	nf = 1799
	*(*uint16)(unsafe.Add(b, uint32(x)+17)) = uint16(nf)
	*(*int64)(unsafe.Add(b, uint32(x)+24)) = 4688354277037441024
	ht = 0
	*(*int64)(unsafe.Add(b, uint32(x)+32)) = ht
	*(*int64)(unsafe.Add(b, uint32(x)+40)) = ht
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(c3)
	c4 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[273])))
	if c4 != 0 {
		goto d4
	}
	ng = Fn10115(m, 635488)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = base.F64_convert_i32_u(ng)
	hu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = hu
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hu
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = vN
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = vO
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = vP
	Fn9394(m, a+8352, a+456, 2387616, a+440)
	b = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
d5:
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = vQ
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = vR
	Fn10112(m, bj, 0, a+424)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+bj))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = 72
	io = base.F64_convert_i32_u(bj)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = io
	c5 = 4
	Fn9120(m, a+8352, c5)
	b = m.M
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = vS
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = vT
	xl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	y = d + base.I32_trunc_sat_f64_u(xl)
	*(*int32)(unsafe.Add(b, uint32(y)+16)) = 122161091
	hv = 0
	*(*int64)(unsafe.Add(b, uint32(y)+32)) = hv
	*(*int64)(unsafe.Add(b, uint32(y)+24)) = 4693705668849303552
	*(*float64)(unsafe.Add(b, uint32(y)+40)) = io
	*(*int64)(unsafe.Add(b, uint32(y)+48)) = hv
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(c5)
	c6 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[276])))
	if c6 != 0 {
		goto d6
	}
	ni = Fn10115(m, 635528)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = base.F64_convert_i32_u(ni)
	hw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hw
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = vU
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = vV
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = vW
	Fn9394(m, a+8352, a+408, 2387688, a+392)
	b = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
d7:
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = vY
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v0
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v1
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = v2
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v4
	Fn9876(m, a+8352, a+376, a+360, a+344, a+328)
	b = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = v6
	Fn10157(m, a+8352, a+312, 594416, 4777008)
	b = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hx
	Fn10157(m, a+6048, a+296, 183536, 4777080)
	b = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = v8
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = wa
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = wb
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = wc
	Fn9901(m, a+8352, a+280, a+264, a+248)
	b = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = wd
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = we
	Fn10157(m, a+8352, a+232, 623648, 4777152)
	b = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hz
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = wf
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = wg
	Fn9905(m, a+8352, a+216, a+200)
	b = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	n = bc
	goto aK
r:
	bi = 0
	goto z
aL:
	Fn10017(m, 42, 97192)
	b = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = gM
	goto t
bH:
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = uw
	Fn9207(m, a+8352, a+1032)
	b = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ux
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = uy
	xd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	be = d + base.I32_trunc_sat_f64_u(xd)
	mB = *(*int32)(unsafe.Add(b, uint32(be)))
	if uint32(mB) < 3 {
		goto ax
	}
	mC = *(*int32)(unsafe.Add(b, uint32(be)+8))
	if uint32(mC) <= 2 {
		goto ax
	}
	mD = *(*int32)(unsafe.Add(b, uint32(be)+4))
	W = *(*int64)(unsafe.Add(b, uint32(d+mD)+16))
	if W == 0 {
		goto ax
	}
	if 18444492273895866367 < uint64(W) {
		goto d8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = W
ay:
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	if 1 < uint64(gL+-1) {
		goto d9
	}
	ih = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	ii = float64(0)
	if base.F64_gt(ih, ii)|base.F64_lt(ih, ii) == 1 {
		goto r
	}
	g = e
	goto u
bI:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto t
ax:
	gK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = gK
	goto ay
d8:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto ay
d9:
	if gL == 0 {
		g = e
		goto u
	}
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = uz
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = uA
	mE = Fn10003(m, a+1016)
	b = m.M
	if mE != 0 {
		goto r
	}
	g = e
	goto u
v:
	g2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = g2
	goto w
ba:
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = uU
	if cV != 67 {
		goto ea
	}
	gY = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = gY
	gZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = gZ
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = uV
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = uW
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gZ
	Fn9060(m, a+8352, a+792, a+776)
	b = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = uX
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = uY
	bX = bW
	goto aP
eb:
	gW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = gW
	gX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = gX
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = uP
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = uQ
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gX
	Fn9060(m, a+8352, a+856, a+840)
	b = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = uR
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = uS
	goto ba
aO:
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = uI
	Fn9207(m, a+8352, a+920)
	b = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = uL
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = uM
	Fn9207(m, a+8352, a+904)
	b = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = uO
	cW = base.B2i32(gT == 0) | base.B2i32(cU != 0)
	ha = bV
	goto bO
aM:
	cV = an & -129
	if cV == 67 {
		goto eb
	}
	gU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = gU
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = uG
	gV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gU
	Fn9878(m, a+5920, a+888, a+872)
	b = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	goto ba
bK:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto w
ea:
	g0 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = g0
	g1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = g1
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = uZ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = u0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g1
	Fn9878(m, a+8352, a+824, a+808)
	b = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = u1
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = u2
	bX = bW
	goto aP
x:
	g7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = g7
	goto y
bM:
	if Y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto y
bS:
	cY = base.I32_wrap_i64(hf)
	bg = base.I32_wrap_i64(hg)
	if bg&-129 != 67 {
		goto ec
	}
	if cY&-129 == 67 {
		goto ed
	}
ec:
	if bg != cY {
		goto c
	}
	if bg != 4 {
		goto ee
	}
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = vl
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = vm
	m0 = Fn10146(m, a+696, a+680)
	b = m.M
	if m0 == 0 {
		e = g
		goto b
	}
	goto c
ed:
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = vn
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = vo
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = vp
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = vq
	m1 = Fn10130(m, a+664, a+648)
	b = m.M
	if m1 != 0 {
		e = g
		goto b
	}
	goto c
ee:
	if base.I32_trunc_sat_f64_u(ij) == base.I32_trunc_sat_f64_u(ik) {
		e = g
		goto b
	}
	goto c
bT:
	cZ = base.I32_wrap_i64(bZ)
	bh = base.I32_wrap_i64(hn)
	if bh&-129 != 67 {
		goto ef
	}
	if cZ&-129 == 67 {
		goto eg
	}
ef:
	if bh != cZ {
		goto d
	}
	if bh != 4 {
		goto eh
	}
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = vx
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = vy
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = vz
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = vA
	m7 = Fn10146(m, a+552, a+536)
	b = m.M
	if m7 == 0 {
		e = g
		goto b
	}
	goto d
eg:
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = vB
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = vD
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = vE
	m8 = Fn10130(m, a+520, a+504)
	b = m.M
	if m8 != 0 {
		e = g
		goto b
	}
	goto d
eh:
	if base.I32_trunc_sat_f64_u(il) == base.I32_trunc_sat_f64_u(b9) {
		e = g
		goto b
	}
	goto d
d0:
	im = float64(1)
	goto d1
d2:
	in = im
	goto d3
d4:
	*(*uint16)(unsafe.Add(b, uint32(x)+6)) = uint16(c4)
	goto d5
d6:
	*(*uint16)(unsafe.Add(b, uint32(y)+6)) = uint16(c6)
	goto d7
}
func Fn6813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var jN, a, jO, jP, jQ, jR, jS, jT, d, e, aV, ag, jU, aW, h, aX int32
	var jV, jW, jX, ah, jY, jZ, j0, j1, j2, j3, j4, j5, R, W, j6, aY int32
	var j7, j8, aZ, ai, j9, ka, kb, kc, kd, ke, a0, kf, kg, kh, ki, kj int32
	var a1, aj, n, a2, kk, kl, km, ak, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int32
	var kL, aa, kM, kN, kO, kP, kQ, kR, kS, kT, a3, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, a4, a5, al, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, a6, a7, am, le, lf, lg, lh, li, lj, lk, ll, lm, ln, a8 int32
	var a9, ba, lo, lp, bb, an, f, bc, lq, lr, ls, ao, lt, lu, lv, bd int32
	var lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, be, bf, ap, lH, lI int32
	var lJ, lK, lL, lM, lN, bg, bh, aq, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var lW, bi, bj, ar, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var bk, as, g, bl, md, me, mf, at, mg, mh, mi, mj, mk, ml, r, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, bm int32
	var bn, au, mC, mD, mE, mF, mG, mH, mI, bo, bp, j, mJ, mK, bq, mL int32
	var mM, mN, mO, mP, mQ, mR, mS, mT, br, bs, av, mU, mV, mW, mX, mY int32
	var mZ, m0, m1, m2, m3, bt, bu, aw, m4, m5, m6, m7, m8, m9, na, nb int32
	var bv, bw, k, nc, nd, bx, ne, nf, ng, nh, X, q, s, ni, nj, nk int32
	var by, ax, nl, nm, nn, no, np, nq, nr, ns, bz, ay, nt, nu, nv, nw int32
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, bA int32
	var S, bB, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, t, ab, bC, n5, n6, n7, n8, n9, oa, ob, oc int32
	var bD, o, bE, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op int32
	var oq, or, os, ot, ou, Y, bF, ov, ow, ox, oy, oz, oA, oB, oC, oD int32
	var bG, bH, az, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm int32
	var pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var pD, pE, pF, pG, pH, pI, bI, bJ, aA, pJ, pK, pL, pM, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, pW, pX, pY, bK, p, bL, pZ, p0, p1, p2 int32
	var p3, p4, p5, bM, p6, p7, p8, p9, qa, qb, qc, qd, qe, bN, bO, l int32
	var qf, qg, bP, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt int32
	var qu, qv, bQ, bR, aB, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, ac int32
	var qG, bS, bT, bU, i, qH, qI, bV, qJ, qK, qL int32
	var c, qM, qN, qO, qP, bW, bX, qQ, qR, qS, qT, u, qU, qV, qW, qX int64
	var v, bY, bZ, qY, qZ, q0, q1, q2, q3, q4, b0, b1, b2, b3, b4, q5 int64
	var b5, q6, q7, aC, b6, b7, q8, q9, b8, b9, aD, ca, ra, rb, rc, rd int64
	var re, ad, w, aE, cb, rf, rg, cc, cd, ce, rh, ri, rj, rk, cf, cg int64
	var rl, ch, rm, rn, ro, aF, rp, ci, cj, rq, rr, ck, T, cl, cm, cn int64
	var U, co, cp, rs, rt, aG, cq, cr, cs, ru, rv, rw, rx, ct, x, ry int64
	var rz, rA, rB, y, cu, cv, rC, rD, rE, rF, rG, cw, cx, rH, rI, cy int64
	var cz, rJ, rK, rL, rM, rN, rO, cA, cB, rP, rQ, cC, cD, rR, rS, rT int64
	var rU, rV, rW, rX, rY, rZ, r0, cE, r1, r2, r3, r4, r5, r6, r7, cF int64
	var r8, r9, sa, sb, sc, sd, se, cG, sf, cH, cI, sg, sh, si, sj, cJ int64
	var cK, sk, cL, sl, Z, aH, sm, sn, cM, cN, so, sp, sq, sr, ss, st int64
	var cO, cP, su, sv, cQ, cR, ae, sw, sx, sy, sz, sA, sB, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, cS, sK, sL, sM, sN, sO, cT, sP, sQ, sR, sS int64
	var sT, sU, sV, cU, sW, z, cV, cW, sX, sY, sZ, s0, cX, cY, s1, s2 int64
	var s3, s4, cZ, c0, s5, c1, s6, s7, s8, s9, ta, c2, c3, tb, tc, td int64
	var te, c4, c5, tf, tg, A, c6, c7, th, ti, tj, tk, c8, c9, tl, tm int64
	var tn, to, da, db, tp, dc, tq, tr, ts, tt, tu, dd, de, tv, tw, tx int64
	var ty, tz, tA, df, dg, dh, tB, tC, tD, tE, tF, tG, di, tH, dj, dk int64
	var tI, tJ, dl, dm, B, tK, tL, C, dn, do, tM, tN, tO, tP, tQ, tR int64
	var tS, dp, dq, dr, ds, tT, tU, tV, tW, tX, tY, dt, tZ, t0, t1, t2 int64
	var t3, du, t4, t5, t6, t7, t8, t9, ua, dv, ub, D, dw, dx, uc, ud int64
	var ue, uf, dy, dz, ug, uh, ui, uj, dA, dB, uk, dC, ul, um, un, uo int64
	var up, dD, uq, ur, dE, us, E, dF, dG, ut, uu, uv, uw, dH, dI, ux int64
	var uy, uz, uA, dJ, dK, uB, dL, uC, uD, uE, uF, uG, uH, uI, dM, dN int64
	var uJ, uK, dO, uL, F, dP, dQ, uM, uN, uO, uP, dR, dS, uQ, uR, uS int64
	var uT, dT, dU, uU, dV, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5 int64
	var dW, dX, u6, u7, dY, dZ, d0, d1, u8, u9, va, vb, d2, vc, vd, aI int64
	var d3, d4, d5, ve, vf, d6, d7, G, vg, vh, vi, H, d8, d9, vj, vk int64
	var vl, vm, vn, ea, eb, vo, ec, vp, vq, vr, vs, vt, ed, ee, ef, eg int64
	var vu, vv, vw, vx, vy, vz, vA, vB, eh, ei, ej, ek, vC, vD, vE, vF int64
	var el, vG, vH, em, en, eo, ep, eq, er, vI, vJ, es, vK, vL, vM, vN int64
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, et, eu, v0, v1 int64
	var ev, v2, I, ew, ex, v3, v4, v5, v6, ey, ez, v7, v8, v9, wa, eA int64
	var eB, wb, eC, wc, wd, we, wf, wg, wh, wi, eD, eE, wj, wk, wl, eF int64
	var wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, eG, wx, wy, wz, wA int64
	var wB, eH, wC, wD, wE, wF, wG, wH, wI, eI, wJ, J, eJ, eK, wK, wL int64
	var wM, wN, eL, eM, wO, wP, wQ, wR, eN, eO, wS, eP, wT, wU, wV, wW int64
	var wX, wY, wZ, eQ, eR, w0, w1, w2, w3, eS, eT, w4, w5, eU, w6, K int64
	var eV, eW, w7, w8, w9, xa, eX, eY, xb, xc, xd, xe, eZ, e0, xf, e1 int64
	var xg, xh, xi, xj, xk, xl, xm, e2, e3, e4, e5, xn, xo, xp, e6, xq int64
	var xr, xs, xt, xu, xv, xw, xx, xy, e7, e8, xz, e9, xA, xB, xC, fa int64
	var aJ, fb, xD, xE, xF, xG, xH, xI, xJ, xK, L, fc, fd, xL, xM, xN int64
	var xO, fe, ff, xP, xQ, xR, xS, fg, fh, xT, fi, xU, xV, xW, xX, xY int64
	var xZ, x0, x1, x2, x3, x4, N, fj, fk, x5, x6, x7, x8, fl, fm, x9 int64
	var ya, yb, yc, fn, fo, yd, fp, ye, yf, yg, yh, yi, yj, yk, yl, ym int64
	var yn, yo, yp, yq, yr, aK, aL, ys, yt, yu, yv, fq, yw, yx, yy, yz int64
	var yA, yB, fr, fs, yC, yD, yE, yF, ft, yG, yH, fu, fv, fw, fx, yI int64
	var yJ, yK, yL, yM, yN, yO, yP, yQ, fy, yR, yS, yT, yU, yV, yW, yX int64
	var yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, fz, fA, za, zb int64
	var fB, fC, zc, zd, ze, zf, fD, fE, zg, zh, fF, fG, zi, zj, fH, fI int64
	var zk, zl, zm, zn, zo, zp, fJ, fK, zq, zr, fL, fM, zs, zt, fN, fO int64
	var zu, zv, zw, zx, fP, fQ, fR, fS, fT, fU, zy, zz, zA, zB, zC, zD int64
	var zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, fV, zQ, zR, zS int64
	var zT, zU, zV, zW, fW, fX, zX, zY, zZ, z0, fY, fZ, z1, z2, z3, z4 int64
	var z5, z6, f0, z7, z8, z9, Aa, f1, f2, Ab, Ac, f3, f4, Ad, Ae, Af int64
	var f5, f6, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, f7, Ar, As int64
	var f8, f9, ga, gb, gc, gd, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC int64
	var AD, AE, AF, AG, AH, AI, AJ, AK, ge, gf, AL, AM, gg, gh, gi, gj int64
	var gk, gl, gm, gn, AN, AO, gp, gq, gr, gs, gt, gu, aM, AP, AQ, AR int64
	var AS, AT, AU, AV, AW, AX, AY, AZ, gv, gw, A0, A1, gx, A2, A3, A4 int64
	var A5, gy, A6, A7, A8, aN, A9, Ba, Bb, gz, Bc, O, gA, gB, Bd, Be int64
	var Bf, Bg, gC, gD, Bh, Bi, Bj, Bk, Bl, Bm, gE, gF, Bn, Bo, Bp, Bq int64
	var gG, gH, Br, Bs, gI, gJ, gK, gL, Bt, Bu, Bv, Bw, Bx, By, Bz, BA int64
	var gM, gN, BB, BC, gO, gP, BD, BE, gQ, BF, BG, gR, gS, BH, BI, BJ int64
	var BK, BL, BM, gT, gU, BN, BO, BP, BQ, gV, gW, BR, BS, gX, gY, gZ int64
	var g0, BT, BU, BV, BW, BX, BY, BZ, B0, g1, g2, B1, B2, B3, B4, g3 int64
	var g4, B5, B6, g5, g6, g7, g8, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, g9 int64
	var ha, Cf, Cg, hb, hc, hd, he, Ch, Ci, hf, hg, hh, hi, Cj, Ck, hj int64
	var hk, hl, hm, Cl, Cm, hn, ho, Cn, Co, hp, Cp, Cq, Cr, Cs, hq, Ct int64
	var Cu, hr, hs, ht, hu, Cv, Cw, Cx, Cy, hv, hw, Cz, CA, CB, CC, CD int64
	var CE, CF, CG, hx, hy, CH, CI, CJ, CK, CL, CM, hz, hA, CN, CO, CP int64
	var CQ, hB, hC, CR, CS, hD, hE, hF, hG, CT, CU, hH, hI, CV, CW, CX int64
	var CY, CZ, C0, C1, C2, hJ, hK, C3, C4, C5, C6, hL, hM, C7, C8, hN int64
	var hO, hP, hQ, C9, Da, Db, Dc, Dd, De, hR, hS, Df, hT, Dg, Dh, Di int64
	var Dj, Dk, Dl, Dm, hU, hV, Dn, Do, Dp, Dq, hW, hX, Dr, Ds, hY, Dt int64
	var P, hZ, h0, Du, Dv, Dw, Dx, h1, h2, Dy, Dz, DA, DB, h3, h4, DC int64
	var h5, DD, DE, DF, DG, DH, DI, DJ, h6, h7, h8, h9, DK, DL, DM, DN int64
	var ia, DO, DP, ib, ic, id, ie, ig, ih, DQ, DR, DS, DT, aO, aP, DU int64
	var DV, DW, DX, ii, DY, DZ, D0, D1, ij, ik, D2, D3, il, im, D4, D5 int64
	var D6, in, io, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej int64
	var ip, iq, Ek, El, ir, is, Em, En, it, iu, Eo, Ep, Eq, Er, Es, Et int64
	var Eu, Ev, Ew, iv, iw, af, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG int64
	var EH, EI, EJ, EK, ix, EL, EM, iy, iz, iA, iB, EN, EO, EP, EQ, iC int64
	var iD, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, iE, iF, E1, E2, iG int64
	var iH, E3, E4, E5, iI, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg int64
	var iJ, iK, Fh, Fi, Fj, Fk, Fl, Fm, iL, Fn, Fo, Fp, aQ, Fq, iM, iN int64
	var Fr, Fs, Ft, Fu, Fv, Fw, iO, Fx, Fy, Fz, FA, FB, iP, FC, FD, FE int64
	var FF, FG, iQ, iR, FH, FI, iS, iT, FJ, FK, iU, FL, Q, iV, iW, FM int64
	var FN, FO, FP, iX, iY, FQ, FR, FS, FT, iZ, i0, FU, i1, FV, FW, FX int64
	var FY, FZ, F0, F1, i2, i3, i4, i5, F2, F3, i6, i7, F4, F5, F6, F7 int64
	var i8, i9, F8, F9, ja, jb, aR, Ga, Gb, Gc, jc, Gd, Ge, Gf, Gg, Gh int64
	var Gi, Gj, Gk, Gl, Gm int64
	var Gn, V, Go, jd, je, Gp, Gq, Gr, Gs, Gt, jf, Gu, Gv, jg, jh, Gw float64
	var Gx, Gy, Gz, aS, ji, GA, GB, GC, GD, GE, GF, GG, jj, jk, GH, GI float64
	var GJ, GK, GL, GM, GN, GO, GP, GQ, GR, jl, jm, GS, GT, GU, GV, jn float64
	var GW, GX, GY, GZ, G1, G2, jo, G3, G4, jp, G5, G6, G7, jq, jr, G8 float64
	var G9, Ha, Hb, Hc, Hd, He, js, jt, aT, ju, jv, jw, Hf, jx, jy, jz float64
	var Hg, jA, jB, jC, jD, jE, jF, Hh, Hi, Hj, Hk, Hl, Hm, jG, jH, jI float64
	var Hn, Ho, Hp, jJ, jK, jL, Hq, Hr, Hs, aU, jM, Ht, Hu float64
	jN = m.G0
	a = jN - 12048
	m.G0 = a
	if 33030144 <= uint32(a+9936) {
		goto av
	}
	jO = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(jO-(a+9936)) < 131073 {
		goto av
	}
	Fn8678(m, a+9936)
	b = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
av:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = c
	qM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = qN
	Fn10157(m, a+9904, a+7696, 127048, 4828416)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = qP
	Fn10157(m, a+9888, a+7680, 622128, 4828488)
	b = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = bW
	Gn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	bX = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))))
	if bX == 72 {
		goto a5
	}
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = qQ
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = qR
	Fn9115(m, a+9872, a+7664)
	b = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = qS
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = qT
	Fn10116(m, a+7648)
	b = m.M
a5:
	jT = 0
	d = *(*int32)(unsafe.Add(b, _consts[89]))
	e = d + l1
	aV = base.I32_trunc_sat_f64_u(Gn)
	ag = d + aV
	V = base.F64_convert_i32_u(l1)
	jU = int32(*(*uint8)(unsafe.Add(b, _consts[407])))
	aW = 1
	h = jT
o:
	if bX != 72 {
		goto a6
	}
	aX = *(*int32)(unsafe.Add(b, uint32(ag)))
	if aX <= h {
		goto p
	}
	if uint32(aX) <= uint32(h) {
		goto q
	}
	jV = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	if uint32(jV) <= uint32(h) {
		goto q
	}
	jW = *(*int32)(unsafe.Add(b, uint32(ag)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+jW+h<<3)))
	if u == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(u) {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = u
r:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = b4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = q5
	if base.I32_wrap_i64(b4) != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(aV)
	b5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = b5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = q6
	Fn9424(m, a+9840, a+7552, h)
	b = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
a8:
	R = h + 1
s:
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = q7
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = aC
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = b6
	W = base.I32_wrap_i64(b6)
	if uint32(W+-80) < 12 {
		aE = aC
		goto aw
	}
	Gq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	b7 = 0
	if W == 72 {
		ad = b7
		goto t
	}
	if W == 195 {
		ad = b7
		goto t
	}
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = q8
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = q9
	Fn9115(m, a+12032, a+7536)
	b = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = b8
	Fn10116(m, a+7520)
	b = m.M
	Gr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	aY = base.I32_trunc_sat_f64_u(Gr)
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	ca = aD & 4294967295
	if ca != 0 {
		goto a9
	}
	if aY == 0 {
		ad = aD
		goto t
	}
a9:
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = rb
	Fn8912(m, a+12032, a+7488)
	b = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = rd
	Fn9207(m, a+12032, a+7472)
	b = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	Gs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	jf = Gs
	a0 = base.B2i32(ca == 0) | base.B2i32(aY != 0)
	ci = re
	cj = aD
ba:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = ci
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = jf
	if cj != 0 {
		goto bb
	}
	if a0 == 0 {
		goto bc
	}
bb:
	Fn10117(m)
	b = m.M
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = rr
	Fn9116(m, a+12032, a+7392)
	b = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
bc:
	ck = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = ck
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = T
	cl = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = T
	cm = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = T
	Fn9121(m, a+9776, a+7376, a+7360, a+7344)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	cn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = cn
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = U
	co = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = U
	cp = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = U
	Fn8869(m, a+9760, a+7328, a+7312, a+7296)
	b = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = rt
	Fn10157(m, a+12032, a+7280, 622176, 4828560)
	b = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = aG
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = cq
	cr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = cq
	cs = aG & 4294967295
	if cs == 72 {
		goto bd
	}
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = rv
	Fn9115(m, a+9744, a+7264)
	b = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = rx
	Fn10116(m, a+7248)
	b = m.M
bd:
	Gu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	a1 = base.I32_trunc_sat_f64_u(Gu)
	aj = d + a1
	ct = cs
	n = 0
be:
	if base.I32_wrap_i64(ct) != 72 {
		goto bf
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(aj)))
	if a2 <= n {
		goto u
	}
	if uint32(a2) <= uint32(n) {
		goto v
	}
	kk = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	if uint32(kk) <= uint32(n) {
		goto v
	}
	kl = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+kl+n<<3)))
	if x == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(x) {
		goto bg
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = x
w:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = cK
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = sk
	if base.I32_wrap_i64(cK) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = base.F64_convert_i32_u(a1)
	cL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = cL
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = sl
	Fn9424(m, a+9696, a+6880, n)
	b = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
bh:
	aa = n + 1
x:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = Z
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = Z
	if Z == 0 {
		goto ax
	}
	if Z != 7 {
		goto bi
	}
	Gz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	if base.I32_trunc_sat_f64_u(Gz) == 0 {
		goto ax
	}
bi:
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = sm
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = sn
	Fn10157(m, a+12032, a+6864, 3152, 4828632)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = cM
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = so
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = sp
	Fn10157(m, a+9632, a+6848, 594632, 4828704)
	b = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = sq
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = sr
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = st
	Fn10157(m, a+12032, a+6832, 139696, 4828776)
	b = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = cO
	kP = Fn10129(m, a+6816, 98904, 14)
	b = m.M
	if kP == 0 {
		goto g
	}
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = su
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = sv
	Fn10157(m, a+12032, a+6800, 129200, 4829136)
	b = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = cQ
	Fn10157(m, a+9616, a+6784, 183536, 4829208)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = ae
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = sx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = ae
	Fn10157(m, a+12032, a+6768, 97528, 4828848)
	b = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = sz
	Fn10157(m, a+12016, a+6752, 139696, 4828920)
	b = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = sB
	a3 = Fn10129(m, a+6736, 135696, 8)
	b = m.M
	if a3 != 0 {
		goto bj
	}
	aS = base.F64_convert_i32_u(a3)
bk:
	ji = float64(0)
	if base.F64_gt(aS, ji)|base.F64_lt(aS, ji) != 1 {
		goto g
	}
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = sJ
	Fn10157(m, a+12032, a+6672, 459608, 4829280)
	b = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = cS
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = sK
	if base.I32_wrap_i64(cS) != 72 {
		goto bl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = 1
	GA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	kY = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(GA))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = base.F64_convert_i32_u(kY)
bm:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 0
	cT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cT
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	if sP != cT {
		goto bn
	}
	GB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	if base.F64_gt(GB, float64(0)) != 0 {
		goto ay
	}
g:
	AJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = AJ
	AK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = AK
	Fn10157(m, a+12032, a+3088, 139696, 4837200)
	b = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = ge
	ol = Fn10129(m, a+3072, 98904, 14)
	b = m.M
	if ol == 0 {
		goto c
	}
	AL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = AL
	AM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = AM
	Fn10157(m, a+12032, a+3056, 129200, 4837272)
	b = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gg
	Fn10157(m, a+12032, a+3040, 183536, 4837344)
	b = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = gi
	Fn10157(m, a+12032, a+3024, 97528, 4837416)
	b = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gk
	Fn10157(m, a+12032, a+3008, 139696, 4837488)
	b = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gm
	oq = Fn10129(m, a+2992, 135696, 8)
	b = m.M
	if oq == 0 {
		goto c
	}
	AN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = AN
	AO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = AO
	Fn10157(m, a+12032, a+2976, 129200, 4837560)
	b = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gp
	Fn10157(m, a+12032, a+2960, 183536, 4837632)
	b = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gr
	Fn10157(m, a+12032, a+2944, 97528, 4837704)
	b = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gt
	Fn10157(m, a+12032, a+2928, 607976, 4837776)
	b = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = aM
	AP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = AP
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = 37
	aT = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[484])))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[485]))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = base.I64_extend_i32_u(Y)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = aT
	ju = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	if aM != 1 {
		goto bo
	}
	if Y != 1 {
		goto c
	}
	if base.F64_eq(ju, aT) != 0 {
		goto h
	}
c:
	Bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = Bl
	Bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = Bm
	Fn10157(m, a+12032, a+1280, 139696, 4839864)
	b = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gE
	oK = Fn10129(m, a+1264, 98904, 14)
	b = m.M
	if oK == 0 {
		goto bp
	}
	Bn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = Bn
	Bo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = Bo
	Bp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Bp
	Bq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = Bq
	Fn10157(m, a+12032, a+1248, 643576, 4839936)
	b = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = gG
	Br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = Br
	Bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Bs
	Fn10157(m, a+12032, a+1232, 183536, 4840008)
	b = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gI
	Fn10157(m, a+12032, a+1216, 111736, 4840080)
	b = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = gL
	Bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = Bt
	Bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = Bu
	Bv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Bw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = Bw
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Bv
	Bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = Bx
	By = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = By
	Fn9876(m, a+12032, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
b:
	Gm = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))))
	ct = Gm
	n = aa
	goto be
a:
	return
q:
	b3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = b3
	goto r
p:
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	if q0 != 0 {
		goto bq
	}
	Gp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if base.I32_trunc_sat_f64_u(Gp) == 0 {
		goto br
	}
bq:
	Fn10117(m)
	b = m.M
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = q2
	Fn9116(m, a+12032, a+7600)
	b = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
br:
	if aW&1 != 0 {
		goto bs
	}
	q3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = q4
	Fn10157(m, a+12032, a+7584, 127048, 4843104)
	b = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = b0
	Fn5741(m, a+12032, l1, a+7568)
	b = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
bs:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b2
	*(*int64)(unsafe.Add(b, uint32(l0))) = b2
	m.G0 = a + 12048
	return
a6:
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = qV
	Fn9207(m, a+12032, a+7632)
	b = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = qX
	Go = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	ah = d + base.I32_trunc_sat_f64_u(Go)
	jY = *(*int32)(unsafe.Add(b, uint32(ah)))
	if uint32(jY) < 3 {
		goto y
	}
	jZ = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if uint32(jZ) <= 2 {
		goto y
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+j0)+16))
	if v == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(v) {
		goto bt
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = v
z:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	if 1 < uint64(bZ+-1) {
		goto bu
	}
	jd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	je = float64(0)
	if base.F64_gt(jd, je)|base.F64_lt(jd, je) != 1 {
		R = h
		goto s
	}
	goto p
a7:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto r
y:
	bY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = bY
	goto z
bt:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto z
bu:
	if bZ == 0 {
		R = h
		goto s
	}
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = qZ
	j1 = Fn10003(m, a+7616)
	b = m.M
	if j1 == 0 {
		R = h
		goto s
	}
	goto p
A:
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	Gt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	jf = Gt
	a0 = 0
	ci = rp
	cj = aF
	goto ba
i:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = cg
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = rl
	if base.I32_wrap_i64(cg) != 0 {
		goto bv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[498]))) = base.F64_convert_i32_u(aZ)
	ch = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[500]))) = ch
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = rm
	Fn9424(m, a+9792, a+7504, 1)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
bv:
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = ro
	aF = ad
	goto A
B:
	cf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = cf
	goto i
aw:
	if W&-129 != 67 {
		goto bw
	}
	cb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = cb
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503]))) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = rg
	cc = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[507]))) = cb
	Fn9060(m, a+9808, a+7424, a+7408)
	b = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	aF = aE
	goto A
t:
	if W != 72 {
		aE = ad
		goto aw
	}
	aZ = base.I32_trunc_sat_f64_u(Gq)
	ai = d + aZ
	j9 = *(*int32)(unsafe.Add(b, uint32(ai)))
	if uint32(j9) < 2 {
		goto B
	}
	ka = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if uint32(ka) <= 1 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+kb)+8))
	if w == 0 {
		goto B
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = w
		goto i
	}
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto i
bw:
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[508]))) = cd
	ce = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509]))) = ce
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = ri
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513]))) = ce
	Fn9878(m, a+12032, a+7456, a+7440)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = rk
	aF = aE
	goto A
v:
	cJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = cJ
	goto w
u:
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	if rE != 0 {
		goto bx
	}
	Gw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	if base.I32_trunc_sat_f64_u(Gw) == 0 {
		goto by
	}
bx:
	Fn10117(m)
	b = m.M
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = rG
	Fn9116(m, a+12032, a+7200)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
by:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = cx
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = rI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = cw
	Fn10157(m, a+12032, a+7184, 622176, 4842384)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = cz
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = rK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = cy
	Fn6814(m, a+9728, a+7168, a+7152)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	if ku == 0 {
		goto bz
	}
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = rM
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = rO
	Fn9166(m, a+9712, a+7136, 622176, a+7120, 4842456, 1)
	b = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = cB
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = rQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = cA
	Fn10157(m, a+12032, a+7104, 622176, 4842816)
	b = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = cD
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528]))) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = rS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = cC
	Fn6815(m, a+9728, a+7088, a+7072)
	b = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	if ky == 0 {
		goto bA
	}
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533]))) = rU
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534]))) = rV
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[535]))) = rW
	Fn9166(m, a+12032, a+7056, 622176, a+7040, 4842888, 1)
	b = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = rX
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = rZ
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = r0
	Fn8760(m, a+7744, a+7024)
	b = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 0
	cE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cE
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538])))
	if r1 != cE {
		goto bB
	}
	Gx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[539])))
	if base.F64_gt(Gx, float64(0)) == 0 {
		goto az
	}
C:
	sd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = sd
	se = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541]))) = se
	Fn10157(m, a+12032, a+6928, 316048, 4842960)
	b = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = cG
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = sf
	if base.I32_wrap_i64(cG) == 0 {
		goto bC
	}
	cH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = cH
	cI = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = cI
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544]))) = sg
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545]))) = sh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[546]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[547]))) = cI
	Fn9166(m, a+12032, a+6912, 643712, a+6896, 4843032, 1)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = si
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = sj
	aW = 0
	h = R
	goto o
bf:
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548]))) = ry
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549]))) = rz
	Fn9207(m, a+12032, a+7232)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = rB
	Gv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	ak = d + base.I32_trunc_sat_f64_u(Gv)
	kn = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(kn) < 3 {
		goto D
	}
	ko = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(ko) <= 2 {
		goto D
	}
	kp = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+kp)+16))
	if y == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(y) {
		goto bD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = y
E:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550])))
	if 1 < uint64(cv+-1) {
		goto bE
	}
	jg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[551])))
	jh = float64(0)
	if base.F64_gt(jg, jh)|base.F64_lt(jg, jh) != 1 {
		aa = n
		goto x
	}
	goto u
bg:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto w
D:
	cu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = cu
	goto E
bD:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto E
bE:
	if cv == 0 {
		aa = n
		goto x
	}
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = rD
	kq = Fn10003(m, a+7216)
	b = m.M
	if kq == 0 {
		aa = n
		goto x
	}
	goto u
bC:
	Fn10017(m, 42, 96824)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn10017(m, 42, 96824)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn10017(m, 42, 96824)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[554]))) = r6
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555]))) = r7
	Fn8796(m, a+7728, a+6976)
	b = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 0
	cF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cF
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556])))
	if r8 != cF {
		goto bF
	}
	Gy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[557])))
	if base.F64_gt(Gy, float64(0)) == 0 {
		h = R
		goto o
	}
	goto C
bB:
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = r4
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = r5
	kB = Fn10149(m, a+7008, a+6992)
	b = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if kB == 1 {
		goto C
	}
	goto az
bF:
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562]))) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563]))) = sa
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564]))) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[565]))) = sc
	kE = Fn10149(m, a+6960, a+6944)
	b = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE != 1 {
		h = R
		goto o
	}
	goto C
F:
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = ta
	Fn10157(m, a+12032, a+6512, 139696, 4829424)
	b = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = c2
	lb = Fn10129(m, a+6496, 102208, 10)
	b = m.M
	if lb == 0 {
		goto g
	}
	tb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = tc
	td = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570]))) = td
	te = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[571]))) = te
	Fn10157(m, a+12032, a+6480, 641424, 4829496)
	b = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = c4
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[572]))) = tf
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[573]))) = tg
	Fn10157(m, a+9568, a+6464, 459608, 4829568)
	b = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	if a6 != 72 {
		goto bG
	}
	GD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	a7 = base.I32_trunc_sat_f64_u(GD)
	am = d + a7
	le = *(*int32)(unsafe.Add(b, uint32(am)))
	if le == 0 {
		goto G
	}
	lf = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if lf == 0 {
		goto G
	}
	lg = *(*int32)(unsafe.Add(b, uint32(am)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+lg)))
	if A == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(A) {
		goto bH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = A
H:
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = db
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = tp
	if base.I32_wrap_i64(db) != 0 {
		goto bI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[574]))) = base.F64_convert_i32_u(a7)
	dc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[575]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[576]))) = dc
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = tq
	Fn9424(m, a+9536, a+6384, 0)
	b = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
bI:
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = ts
aA:
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578]))) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579]))) = tu
	Fn10157(m, a+12032, a+6368, 183536, 4829640)
	b = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[580]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[581]))) = dd
	Fn10157(m, a+9520, a+6352, 111736, 4829712)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582]))) = tv
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[586]))) = tz
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = tA
	Fn9870(m, a+9584, a+6336, a+6320, a+6304)
	b = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331])))
	if df == 0 {
		goto b
	}
	if df != 7 {
		goto bJ
	}
	GE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[332])))
	if base.I32_trunc_sat_f64_u(GE) == 0 {
		goto b
	}
bJ:
	dg = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588]))) = dg
	dh = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589]))) = dh
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[590]))) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[591]))) = tC
	tD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	tE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = tE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = tD
	Fn6816(m, a+9504, l1, a+6288, a+6272, a+6256)
	b = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	a8 = 0
	a9 = Fn10106(m, a8, 2)
	b = m.M
	ba = d + a9
	*(*int32)(unsafe.Add(b, uint32(ba))) = a8
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = base.F64_convert_i32_u(a9)
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = tG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = 72
	Fn9934(m, a+12032, a+6240)
	b = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = di
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = tH
	dj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = dj
	dk = di & 4294967295
	if dk == 72 {
		goto bK
	}
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = tJ
	Fn9115(m, a+12032, a+6224)
	b = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = dl
	Fn10116(m, a+6208)
	b = m.M
bK:
	GF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	bb = base.I32_trunc_sat_f64_u(GF)
	an = d + bb
	f = 0
f:
	if dk != 72 {
		goto bL
	}
	bc = *(*int32)(unsafe.Add(b, uint32(an)))
	if bc <= f {
		goto I
	}
	if uint32(bc) <= uint32(f) {
		goto J
	}
	lq = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(lq) <= uint32(f) {
		goto J
	}
	lr = *(*int32)(unsafe.Add(b, uint32(an)+4))
	B = *(*int64)(unsafe.Add(b, uint32(d+lr+f<<3)))
	if B == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(B) {
		goto bM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = B
K:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = e8
	xz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = xz
	if base.I32_wrap_i64(e8) != 0 {
		goto bN
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[592]))) = base.F64_convert_i32_u(bb)
	e9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = e9
	xA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[592])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = xA
	Fn9424(m, a+12032, a+4592, f)
	b = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = xB
	xC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = xC
bN:
	X = a + 9552
	q = f + 1
L:
	fa = *(*int64)(unsafe.Add(b, uint32(X)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = fa
	aJ = *(*int64)(unsafe.Add(b, uint32(X)+8))
	fb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = aJ
	jp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	s = base.I32_wrap_i64(aJ)
	if uint32(s+-80) < 12 {
		goto M
	}
	if s == 72 {
		goto aB
	}
	if s == 195 {
		goto M
	}
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = xD
	xE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = xE
	Fn9115(m, a+9552, a+4576)
	b = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = xF
	xG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = xG
	Fn10116(m, a+4560)
	b = m.M
	nj = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	if nj != 0 {
		goto bO
	}
	G5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	if base.I32_trunc_sat_f64_u(G5) == 0 {
		goto bP
	}
bO:
	xH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = xH
	xI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = xI
	Fn9207(m, a+12032, a+4528)
	b = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = xJ
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = xK
bQ:
	nr = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	if nr != 0 {
		goto bR
	}
	G6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	if base.I32_trunc_sat_f64_u(G6) == 0 {
		goto bS
	}
bR:
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = x1
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = x2
	Fn9207(m, a+12032, a+4448)
	b = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = x3
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = x4
bT:
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = yj
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = yk
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	if yl != 0 {
		goto bU
	}
	G7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	if base.I32_trunc_sat_f64_u(G7) == 0 {
		goto bV
	}
bU:
	Fn10117(m)
	b = m.M
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = ym
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = yn
	Fn9116(m, a+12032, a+4352)
	b = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
bV:
	yo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = yo
	yp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = yp
	yq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = yq
	yr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = yr
	Fn10157(m, a+12032, a+4336, 641568, 4831152)
	b = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = aL
	ys = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = ys
	yt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = yt
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = yu
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = yv
	Fn9870(m, a+8592, a+4320, a+4304, a+4288)
	b = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594])))
	if 1 < uint64(fq+-1) {
		goto bW
	}
	jq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[595])))
	jr = float64(0)
	if base.F64_gt(jq, jr)|base.F64_lt(jq, jr) == 1 {
		f = q
		goto f
	}
aC:
	yy = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = yy
	yz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = yz
	yA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = yA
	yB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = yB
	Fn10157(m, a+9392, a+4256, 641600, 4831224)
	b = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fr
	yC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	yD = *(*int64)(unsafe.Add(b, uint32(l3)))
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = yE
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = yF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = yD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = yC
	Fn9870(m, a+12032, a+4240, a+4224, a+4208)
	b = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289])))
	if ft == 0 {
		goto bX
	}
	if ft != 7 {
		goto aD
	}
	G8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	if base.I32_trunc_sat_f64_u(G8) != 0 {
		goto aD
	}
bX:
	yG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = yG
	yH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = yH
	Fn10157(m, a+12032, a+4192, 316048, 4831296)
	b = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = fu
	Fn10157(m, a+9376, a+4176, 641632, 4831368)
	b = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = fw
	Fn10157(m, a+9344, a+4160, 641656, 4831440)
	b = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = yI
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = yJ
	yK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = yK
	yL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = yL
	Fn10157(m, a+9312, a+4144, 316048, 4831512)
	b = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = yM
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = yN
	Fn10157(m, a+9296, a+4128, 641632, 4831584)
	b = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	yO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = yO
	yP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = yP
	Fn10157(m, a+12032, a+4112, 641680, 4831656)
	b = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	G9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	Ha = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[596])))
	nL = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[597]))))
	bA = 2
	Fn9120(m, a+9280, bA)
	b = m.M
	Hb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[370])))
	S = d + base.I32_trunc_sat_f64_u(Hb)
	*(*uint8)(unsafe.Add(b, uint32(S)+16)) = uint8(yQ)
	*(*uint8)(unsafe.Add(b, uint32(S)+17)) = uint8(nL)
	*(*float64)(unsafe.Add(b, uint32(S)+32)) = Ha
	*(*float64)(unsafe.Add(b, uint32(S)+24)) = G9
	*(*uint16)(unsafe.Add(b, uint32(S))) = uint16(bA)
	bB = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[598])))
	if bB != 0 {
		goto bY
	}
	nM = Fn10115(m, 641728)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[599]))) = base.F64_convert_i32_u(nM)
	fy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[600]))) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = fy
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = yR
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = yS
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = yT
	Fn9394(m, a+12032, a+4096, 2394888, a+4080)
	b = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
bZ:
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = yU
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = yV
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = yW
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = yX
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = yY
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = yZ
	Fn9870(m, a+9920, a+4064, a+4048, a+4032)
	b = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
aD:
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = y0
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = y1
	y2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = y2
	y3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = y3
	Fn10157(m, a+9408, a+4016, 316048, 4831944)
	b = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = y4
	y5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = y5
	y6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = y6
	y7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = y7
	Fn6818(m, a+9264, l1, a+4000, a+3984)
	b = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	y8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = y8
	y9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = y9
	Fn10157(m, a+12032, a+3968, 316048, 4832088)
	b = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = fz
	za = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = za
	zb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = zb
	Fn10157(m, a+12032, a+3952, 642008, 4832160)
	b = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = fC
	zc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = zc
	zd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = zd
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = fC
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = fB
	Fn6819(m, a+9248, l1, a+3936, a+3920)
	b = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	ze = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = ze
	zf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = zf
	Fn10157(m, a+12032, a+3904, 316048, 4832304)
	b = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = fD
	zg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = zg
	zh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = zh
	Fn10157(m, a+12032, a+3888, 594632, 4832376)
	b = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = fF
	zi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = zi
	zj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = zj
	Fn10157(m, a+12032, a+3872, 594632, 4832448)
	b = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = fI
	zk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = zk
	zl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = zl
	zm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = zm
	zn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = zn
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = fH
	Fn6820(m, a+9232, l1, a+3856, a+3840, a+3824)
	b = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	zo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = zo
	zp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = zp
	Fn10157(m, a+12032, a+3808, 316048, 4832592)
	b = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = fJ
	zq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = zq
	zr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = zr
	Fn10157(m, a+12032, a+3792, 594632, 4832664)
	b = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = fL
	zs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = zs
	zt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = zt
	Fn10157(m, a+12032, a+3776, 641512, 4832736)
	b = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = fO
	zu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = zu
	zv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = zv
	zw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = zw
	zx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = zx
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = fN
	Fn5698(m, a+9216, l1, a+3760, a+3744, a+3728)
	b = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = *(*int32)(unsafe.Add(b, uint32(ba)+12))
	if n2 == 0 {
		goto b0
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = fQ
	fR = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[601]))) = fR
	fS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[602]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = fS
	Fn9303(m, a+12032, a+3712, a+3696, -378767545)
	b = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = fT
	zy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = zy
	zz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = zz
	zA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = zA
	zB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = zB
	zC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = zC
	zD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = zD
	zE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = zE
	zF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = zF
	zG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = zG
	zH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = zH
	Fn9924(m, a+12032, a+3680, a+3664, a+3648, a+3632, a+3616, a+3600)
	b = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
b1:
	zT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = zT
	zU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = zU
	zV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = zV
	zW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = zW
	Fn10157(m, a+12032, a+3488, 642288, 4832808)
	b = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = fW
	zX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = zX
	zY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = zY
	Fn10157(m, a+9360, a+3472, 129200, 4832880)
	b = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	zZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = zZ
	z0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = z0
	Fn10157(m, a+12032, a+3456, 183536, 4832952)
	b = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = fY
	Fn10157(m, a+9328, a+3440, 111736, 4833024)
	b = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	z1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = z1
	z2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = z2
	z3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	z4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	z5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = z5
	z6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = z6
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = z4
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = z3
	Fn9870(m, a+9200, a+3424, a+3408, a+3392)
	b = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379])))
	if f0 == 0 {
		goto b2
	}
	if f0 != 7 {
		goto aE
	}
	Hc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[380])))
	if base.I32_trunc_sat_f64_u(Hc) != 0 {
		goto aE
	}
b2:
	z7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = z7
	z8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = z8
	z9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = z9
	Aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = Aa
	Fn10157(m, a+12032, a+3200, 642312, 4833096)
	b = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = f1
	Ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = Ab
	Ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = Ac
	Fn10157(m, a+12032, a+3184, 128032, 4833168)
	b = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = f3
	bD = 5
	Fn9120(m, a+12032, bD)
	b = m.M
	Ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = Ad
	Ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = Ae
	Hd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[364])))
	o = d + base.I32_trunc_sat_f64_u(Hd)
	He = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*float64)(unsafe.Add(b, uint32(o)+24)) = He
	Af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(Af)
	*(*int32)(unsafe.Add(b, uint32(o)+17)) = 130269959
	f5 = 0
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = f5
	*(*int64)(unsafe.Add(b, uint32(o)+40)) = 4693343929523765248
	*(*int64)(unsafe.Add(b, uint32(o)+48)) = 4693764767599296512
	*(*int64)(unsafe.Add(b, uint32(o)+56)) = f5
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(bD)
	bE = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[603])))
	if bE != 0 {
		goto b3
	}
	od = Fn10115(m, 642384)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[604]))) = base.F64_convert_i32_u(od)
	f6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = f6
	Ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = Ag
	Ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = Ah
	Ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = Ai
	Fn9394(m, a+12032, a+3168, 2395680, a+3152)
	b = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
b4:
	Aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = Aj
	Ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = Ak
	Al = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Am = *(*int64)(unsafe.Add(b, uint32(l3)))
	An = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = An
	Ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = Ao
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = Am
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = Al
	Fn9870(m, a+12032, a+3136, a+3120, a+3104)
	b = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	f = q
	goto f
j:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = c0
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = s5
	if base.I32_wrap_i64(c0) != 0 {
		goto b5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[606]))) = base.F64_convert_i32_u(a5)
	c1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608]))) = c1
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609]))) = s6
	Fn9424(m, a+9600, a+6528, 0)
	b = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
b5:
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = s8
	goto F
N:
	cZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = cZ
	goto j
ax:
	Fn10017(m, 42, 96968)
	b = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[610]))) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[611]))) = sD
	Fn10157(m, a+12000, a+6720, 97528, 4828992)
	b = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[612]))) = sE
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613]))) = sF
	Fn10157(m, a+11984, a+6704, 607976, 4829064)
	b = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[614]))) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[615]))) = sH
	kW = Fn10129(m, a+6688, 641400, 20)
	b = m.M
	aS = base.F64_convert_i32_s(kW)
	goto bk
bl:
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[616]))) = sL
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[617]))) = sM
	Fn9872(m, a+12032, a+6656)
	b = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = sO
	goto bm
ay:
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[618]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[619]))) = sV
	Fn10157(m, a+12032, a+6608, 459608, 4829352)
	b = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = cU
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = sW
	a4 = base.I32_wrap_i64(cU)
	if a4 != 72 {
		goto b6
	}
	GC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	a5 = base.I32_trunc_sat_f64_u(GC)
	al = d + a5
	k3 = *(*int32)(unsafe.Add(b, uint32(al)))
	if k3 == 0 {
		goto N
	}
	k4 = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if k4 == 0 {
		goto N
	}
	k5 = *(*int32)(unsafe.Add(b, uint32(al)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+k5)))
	if z == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(z) {
		goto b7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = z
	goto j
bn:
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[620]))) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[621]))) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[622]))) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[623]))) = sT
	k0 = Fn10149(m, a+6640, a+6624)
	b = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if k0 != 1 {
		goto g
	}
	goto ay
b6:
	if a4&-129 != 67 {
		goto b8
	}
	cV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[624]))) = cV
	cW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[625]))) = cW
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[626]))) = sX
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = sY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[629]))) = cW
	Fn9060(m, a+12032, a+6560, a+6544)
	b = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = s0
	goto F
b7:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto j
b8:
	cX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[630]))) = cX
	cY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[631]))) = cY
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[632]))) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[633]))) = s2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[634]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[635]))) = cY
	Fn9878(m, a+12032, a+6592, a+6576)
	b = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = s3
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = s4
	goto F
G:
	da = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = da
	goto H
bG:
	if a6&-129 != 67 {
		goto b9
	}
	c6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[636]))) = c6
	c7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[637]))) = c7
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[638]))) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[639]))) = ti
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[640]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[641]))) = c7
	Fn9060(m, a+12032, a+6416, a+6400)
	b = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = tk
	goto aA
bH:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto H
b9:
	c8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[642]))) = c8
	c9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[643]))) = c9
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[644]))) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[645]))) = tm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[646]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[647]))) = c9
	Fn9878(m, a+12032, a+6448, a+6432)
	b = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = to
	goto aA
J:
	e7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = e7
	goto K
I:
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	if tO != 0 {
		goto ca
	}
	GH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	if base.I32_trunc_sat_f64_u(GH) == 0 {
		goto cb
	}
ca:
	Fn10117(m)
	b = m.M
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = tQ
	Fn9116(m, a+12032, a+6160)
	b = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
cb:
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = tS
	Fn10157(m, a+12032, a+6144, 597000, 4835040)
	b = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = dp
	Fn10157(m, a+12032, a+6128, 596928, 4835112)
	b = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dr
	tT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	tU = *(*int64)(unsafe.Add(b, uint32(l3)))
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = tV
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = tW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = tU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = tT
	Fn6817(m, a+12032, l1, a+6112, a+6096, a+6080)
	b = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = tX
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = tY
	Fn10157(m, a+12032, a+6064, 459608, 4835184)
	b = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = dt
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = tZ
	if base.I32_wrap_i64(dt) != 72 {
		goto cc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = 1
	GI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	lC = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(GI))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = base.F64_convert_i32_u(lC)
cd:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 4607182418800017408
	du = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = du
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	if t4 != du {
		goto ce
	}
	GJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	if base.F64_gt(GJ, float64(1)) != 0 {
		goto aF
	}
k:
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = wv
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = ww
	Fn10157(m, a+12032, a+5008, 459608, 4836696)
	b = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = eG
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = wx
	if base.I32_wrap_i64(eG) != 72 {
		goto cf
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = 1
	GY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	mP = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(GY))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = base.F64_convert_i32_u(mP)
cg:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 4607182418800017408
	eH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = eH
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	if wC != eH {
		goto ch
	}
	GZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	if base.F64_gt(GZ, float64(1)) != 0 {
		goto aG
	}
	goto b
bL:
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = tK
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = tL
	Fn9207(m, a+9472, a+6192)
	b = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	GG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	ao = d + base.I32_trunc_sat_f64_u(GG)
	lt = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(lt) < 3 {
		goto O
	}
	lu = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(lu) <= 2 {
		goto O
	}
	lv = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	C = *(*int64)(unsafe.Add(b, uint32(d+lv)+16))
	if C == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(C) {
		goto ci
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[649]))) = C
P:
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648])))
	if 1 < uint64(do+-1) {
		goto cj
	}
	jj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[649])))
	jk = float64(0)
	if base.F64_gt(jj, jk)|base.F64_lt(jj, jk) != 1 {
		X = a + 9472
		q = f
		goto L
	}
	goto I
bM:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto K
O:
	dn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[649]))) = dn
	goto P
ci:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[649]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[649]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto P
cj:
	bd = a + 9472
	if do == 0 {
		X = bd
		q = f
		goto L
	}
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = tN
	lw = Fn10003(m, a+6176)
	b = m.M
	if lw == 0 {
		X = bd
		q = f
		goto L
	}
	goto I
cc:
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = t0
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = t1
	Fn9872(m, a+12032, a+6048)
	b = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = t2
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = t3
	goto cd
aF:
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ua
	Fn10157(m, a+12032, a+6000, 459608, 4835256)
	b = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = dv
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = ub
	be = base.I32_wrap_i64(dv)
	if be != 72 {
		goto ck
	}
	GK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	bf = base.I32_trunc_sat_f64_u(GK)
	ap = d + bf
	lH = *(*int32)(unsafe.Add(b, uint32(ap)))
	if uint32(lH) < 2 {
		goto Q
	}
	lI = *(*int32)(unsafe.Add(b, uint32(ap)+8))
	if uint32(lI) <= 1 {
		goto Q
	}
	lJ = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	D = *(*int64)(unsafe.Add(b, uint32(d+lJ)+8))
	if D == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(D) {
		goto cl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = D
R:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dB
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = uk
	if base.I32_wrap_i64(dB) != 0 {
		goto cm
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[650]))) = base.F64_convert_i32_u(bf)
	dC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[651]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dC
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ul
	Fn9424(m, a+12032, a+5920, 1)
	b = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = um
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = un
cm:
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = up
aH:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	if dD == 0 {
		goto k
	}
	if dD != 7 {
		goto cn
	}
	GL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	if base.I32_trunc_sat_f64_u(GL) == 0 {
		goto k
	}
cn:
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = uq
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ur
	Fn10157(m, a+12032, a+5904, 459608, 4835328)
	b = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = dE
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = us
	bg = base.I32_wrap_i64(dE)
	if bg != 72 {
		goto co
	}
	GM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	bh = base.I32_trunc_sat_f64_u(GM)
	aq = d + bh
	lO = *(*int32)(unsafe.Add(b, uint32(aq)))
	if uint32(lO) < 2 {
		goto S
	}
	lP = *(*int32)(unsafe.Add(b, uint32(aq)+8))
	if uint32(lP) <= 1 {
		goto S
	}
	lQ = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	E = *(*int64)(unsafe.Add(b, uint32(d+lQ)+8))
	if E == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(E) {
		goto cp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = E
T:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dK
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = uB
	if base.I32_wrap_i64(dK) != 0 {
		goto cq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[652]))) = base.F64_convert_i32_u(bh)
	dL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[653]))) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = dL
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = uC
	Fn9424(m, a+12032, a+5824, 1)
	b = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = uD
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = uE
cq:
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uG
aI:
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = uI
	Fn10157(m, a+12032, a+5808, 139696, 4835400)
	b = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = dM
	lV = Fn10129(m, a+5792, 102208, 10)
	b = m.M
	if lV == 0 {
		goto k
	}
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = uK
	Fn10157(m, a+12032, a+5776, 459608, 4835472)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = dO
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = uL
	bi = base.I32_wrap_i64(dO)
	if bi != 72 {
		goto cr
	}
	GN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	bj = base.I32_trunc_sat_f64_u(GN)
	ar = d + bj
	lX = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(lX) < 2 {
		goto U
	}
	lY = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if uint32(lY) <= 1 {
		goto U
	}
	lZ = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+lZ)+8))
	if F == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(F) {
		goto cs
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = F
V:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dU
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = uU
	if base.I32_wrap_i64(dU) != 0 {
		goto ct
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[654]))) = base.F64_convert_i32_u(bj)
	dV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[655]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = dV
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = uV
	Fn9424(m, a+12032, a+5696, 1)
	b = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = uW
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = uX
ct:
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uY
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uZ
aJ:
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = u0
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = u1
	u2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = u2
	u3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = u3
	u4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = u4
	u5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = u5
	Fn10157(m, a+12032, a+5680, 642704, 4835544)
	b = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dW
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = u6
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = u7
	Fn10157(m, a+12032, a+5664, 183536, 4835616)
	b = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = dY
	Fn10157(m, a+12032, a+5648, 111736, 4835688)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = d1
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = u8
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = u9
	va = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	vb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = vb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = va
	Fn9870(m, a+9168, a+5632, a+5616, a+5600)
	b = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	if d2 == 0 {
		goto aK
	}
	if d2 != 7 {
		goto cu
	}
	GO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	if base.I32_trunc_sat_f64_u(GO) == 0 {
		goto aK
	}
cu:
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = vc
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = vd
	Fn10157(m, a+12032, a+5584, 130952, 4835760)
	b = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = aI
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = d3
	d4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = d3
	d5 = aI & 4294967295
	if d5 == 72 {
		goto cv
	}
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = ve
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = vf
	Fn9115(m, a+12032, a+5568)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = d6
	Fn10116(m, a+5552)
	b = m.M
cv:
	GP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	bk = base.I32_trunc_sat_f64_u(GP)
	as = d + bk
	g = 0
d:
	if d5 != 72 {
		goto cw
	}
	bl = *(*int32)(unsafe.Add(b, uint32(as)))
	if bl <= g {
		goto W
	}
	if uint32(bl) <= uint32(g) {
		goto X
	}
	md = *(*int32)(unsafe.Add(b, uint32(as)+8))
	if uint32(md) <= uint32(g) {
		goto X
	}
	me = *(*int32)(unsafe.Add(b, uint32(as)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+me+g<<3)))
	if G == 0 {
		goto X
	}
	if 18444492273895866367 < uint64(G) {
		goto cx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = G
Y:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = eb
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = vo
	if base.I32_wrap_i64(eb) != 0 {
		goto cy
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = base.F64_convert_i32_u(bk)
	ec = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = ec
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = vp
	Fn9424(m, a+12032, a+5488, g)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = vq
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = vr
cy:
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = vs
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = vt
	r = g + 1
cz:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = ed
	Fn10157(m, a+12032, a+5472, 139696, 4835832)
	b = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = ef
	mn = Fn10129(m, a+5456, 102208, 10)
	b = m.M
	if mn == 0 {
		g = r
		goto d
	}
	vu = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = vu
	vv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = vw
	vx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = vx
	Fn10157(m, a+9424, a+5440, 642728, 4835904)
	b = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = vy
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = vz
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = vA
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = vB
	Fn10157(m, a+12032, a+5424, 183536, 4835976)
	b = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = eh
	Fn10157(m, a+12032, a+5408, 111736, 4836048)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = ek
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = vD
	vE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	vF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = vF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = vE
	Fn9870(m, a+9152, a+5392, a+5376, a+5360)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	if el == 0 {
		g = r
		goto d
	}
	if el != 7 {
		goto cA
	}
	GT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[386])))
	if base.I32_trunc_sat_f64_u(GT) == 0 {
		g = r
		goto d
	}
cA:
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = vG
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = vH
	Fn10157(m, a+12032, a+5344, 594416, 4836120)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = en
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = en
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = em
	Fn10157(m, a+12032, a+5328, 183536, 4836192)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = eo
	Fn10157(m, a+12032, a+5312, 111736, 4836264)
	b = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = er
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = vI
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = vJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = eq
	Fn9900(m, a+9136, a+5296, a+5280)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	if es == 0 {
		g = r
		goto d
	}
	if es != 7 {
		goto cB
	}
	GU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[388])))
	if base.I32_trunc_sat_f64_u(GU) == 0 {
		g = r
		goto d
	}
cB:
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = vK
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = vM
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = vN
	Fn10157(m, a+12032, a+5264, 641512, 4836336)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = vO
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = vP
	mx = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	if mx == 0 {
		goto cC
	}
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = vQ
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = vR
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = vS
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = vT
	Fn9166(m, a+12032, a+5248, 594416, a+5232, 4836408, 1)
	b = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = vU
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = vV
	g = r
	goto d
ce:
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = t6
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = t7
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = t8
	lE = Fn10149(m, a+6032, a+6016)
	b = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE != 1 {
		goto k
	}
	goto aF
Q:
	dA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = dA
	goto R
ck:
	if be&-129 != 67 {
		goto cD
	}
	dw = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[656]))) = dw
	dx = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[657]))) = dx
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = uc
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ud
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dx
	Fn9060(m, a+12032, a+5952, a+5936)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uf
	goto aH
cl:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto R
cD:
	dy = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[658]))) = dy
	dz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[659]))) = dz
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = uh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dz
	Fn9878(m, a+12032, a+5984, a+5968)
	b = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uj
	goto aH
S:
	dJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = dJ
	goto T
co:
	if bg&-129 != 67 {
		goto cE
	}
	dF = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660]))) = dF
	dG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[661]))) = dG
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = uu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = dG
	Fn9060(m, a+12032, a+5856, a+5840)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uw
	goto aI
cp:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto T
cE:
	dH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[662]))) = dH
	dI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[663]))) = dI
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ux
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = uy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = dI
	Fn9878(m, a+12032, a+5888, a+5872)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uz
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uA
	goto aI
U:
	dT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = dT
	goto V
cr:
	if bi&-129 != 67 {
		goto cF
	}
	dP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[664]))) = dP
	dQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[665]))) = dQ
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = uM
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = uN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dQ
	Fn9060(m, a+12032, a+5728, a+5712)
	b = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uO
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uP
	goto aJ
cs:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto V
cF:
	dR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = dR
	dS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dS
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = uR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = dS
	Fn9878(m, a+12032, a+5760, a+5744)
	b = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = uS
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = uT
	goto aJ
aK:
	vW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = vW
	vX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = vY
	vZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = vZ
	Fn10157(m, a+12032, a+5216, 642312, 4836480)
	b = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = et
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = v0
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = v1
	Fn10157(m, a+12032, a+5200, 459608, 4836552)
	b = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = ev
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = v2
	bm = base.I32_wrap_i64(ev)
	if bm != 72 {
		goto cG
	}
	GV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	bn = base.I32_trunc_sat_f64_u(GV)
	au = d + bn
	mC = *(*int32)(unsafe.Add(b, uint32(au)))
	if uint32(mC) < 2 {
		goto Z
	}
	mD = *(*int32)(unsafe.Add(b, uint32(au)+8))
	if uint32(mD) <= 1 {
		goto Z
	}
	mE = *(*int32)(unsafe.Add(b, uint32(au)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+mE)+8))
	if I == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(I) {
		goto cH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = I
aa:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = eB
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = wb
	if base.I32_wrap_i64(eB) != 0 {
		goto cI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[666]))) = base.F64_convert_i32_u(bn)
	eC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[667]))) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = eC
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = wc
	Fn9424(m, a+12032, a+5120, 1)
	b = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = wd
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = we
cI:
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = wf
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = wg
aL:
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = wh
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = wi
	Fn10157(m, a+12032, a+5104, 128032, 4836624)
	b = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = eE
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[668]))))
	jn = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[669])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.I64_extend_i32_u(bo) & 255
	bp = 5
	Fn9120(m, a+12032, bp)
	b = m.M
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = wj
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = wk
	GW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	j = d + base.I32_trunc_sat_f64_u(GW)
	GX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = GX
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*uint8)(unsafe.Add(b, uint32(j)+19)) = uint8(bo)
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(wl)
	mJ = 50115
	*(*uint16)(unsafe.Add(b, uint32(j)+17)) = uint16(mJ)
	mK = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+20)) = uint8(mK)
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = 4693768409731563520
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 4693767447658889216
	*(*float64)(unsafe.Add(b, uint32(j)+48)) = jn
	*(*int64)(unsafe.Add(b, uint32(j)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[670])))
	if bq != 0 {
		goto cJ
	}
	mL = Fn10115(m, 642848)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[671]))) = base.F64_convert_i32_u(mL)
	eF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[672]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = eF
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = wm
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = wn
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[671])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = wo
	Fn9394(m, a+12032, a+5088, 2395824, a+5072)
	b = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
cK:
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = wp
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = wq
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = ws
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = wu
	Fn9870(m, a+12032, a+5056, a+5040, a+5024)
	b = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto b
cC:
	Fn10017(m, 42, 96824)
	b = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ea = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = ea
	goto Y
W:
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	if vl != 0 {
		goto cL
	}
	GS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	if base.I32_trunc_sat_f64_u(GS) == 0 {
		goto b
	}
cL:
	Fn10117(m)
	b = m.M
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = vm
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = vn
	Fn9116(m, a+12032, a+5504)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto b
cw:
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = vg
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = vh
	Fn9207(m, a+12032, a+5536)
	b = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	GQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	GR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	at = d + base.I32_trunc_sat_f64_u(GR)
	mg = *(*int32)(unsafe.Add(b, uint32(at)))
	if uint32(mg) < 3 {
		goto ab
	}
	mh = *(*int32)(unsafe.Add(b, uint32(at)+8))
	if uint32(mh) <= 2 {
		goto ab
	}
	mi = *(*int32)(unsafe.Add(b, uint32(at)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+mi)+16))
	if H == 0 {
		goto ab
	}
	if 18444492273895866367 < uint64(H) {
		goto cM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[674]))) = H
ac:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673])))
	if 1 < uint64(d9+-1) {
		goto cN
	}
	jl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[674])))
	jm = float64(0)
	if base.F64_gt(jl, jm)|base.F64_lt(jl, jm) != 1 {
		goto ad
	}
	goto W
cx:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto Y
ab:
	d8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[674]))) = d8
	goto ac
cM:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[674]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[674]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto ac
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = vi
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = GQ
	r = g
	goto cz
cN:
	if d9 == 0 {
		goto ad
	}
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[674])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = vk
	mj = Fn10003(m, a+5520)
	b = m.M
	if mj != 0 {
		goto W
	}
	goto ad
Z:
	eA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = eA
	goto aa
cG:
	if bm&-129 != 67 {
		goto cO
	}
	ew = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[675]))) = ew
	ex = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[676]))) = ex
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = v4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = ex
	Fn9060(m, a+12032, a+5152, a+5136)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = v6
	goto aL
cH:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto aa
cO:
	ey = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[677]))) = ey
	ez = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[678]))) = ez
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = v8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = ez
	Fn9878(m, a+12032, a+5184, a+5168)
	b = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = wa
	goto aL
cJ:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(bq)
	goto cK
cf:
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = wy
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = wz
	Fn9872(m, a+12032, a+4992)
	b = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = wA
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = wB
	goto cg
aG:
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = wH
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = wI
	Fn10157(m, a+12032, a+4944, 459608, 4836768)
	b = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = eI
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = wJ
	br = base.I32_wrap_i64(eI)
	if br != 72 {
		goto cP
	}
	G1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	bs = base.I32_trunc_sat_f64_u(G1)
	av = d + bs
	mU = *(*int32)(unsafe.Add(b, uint32(av)))
	if uint32(mU) < 2 {
		goto ae
	}
	mV = *(*int32)(unsafe.Add(b, uint32(av)+8))
	if uint32(mV) <= 1 {
		goto ae
	}
	mW = *(*int32)(unsafe.Add(b, uint32(av)+4))
	J = *(*int64)(unsafe.Add(b, uint32(d+mW)+8))
	if J == 0 {
		goto ae
	}
	if 18444492273895866367 < uint64(J) {
		goto cQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = J
af:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = eO
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = wS
	if base.I32_wrap_i64(eO) != 0 {
		goto cR
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[679]))) = base.F64_convert_i32_u(bs)
	eP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[680]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = eP
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[679])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = wT
	Fn9424(m, a+12032, a+4864, 1)
	b = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = wV
cR:
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = wW
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = wX
aM:
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = wY
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = wZ
	Fn10157(m, a+12032, a+4848, 139696, 4836840)
	b = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = eQ
	m1 = Fn10129(m, a+4832, 596568, 6)
	b = m.M
	if m1 == 0 {
		goto b
	}
	w0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = w0
	w1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = w1
	w2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = w2
	w3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = w3
	Fn10157(m, a+12032, a+4816, 642312, 4836912)
	b = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = eS
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = w4
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = w5
	Fn10157(m, a+12032, a+4800, 459608, 4836984)
	b = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = eU
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = w6
	bt = base.I32_wrap_i64(eU)
	if bt != 72 {
		goto cS
	}
	G2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	bu = base.I32_trunc_sat_f64_u(G2)
	aw = d + bu
	m4 = *(*int32)(unsafe.Add(b, uint32(aw)))
	if uint32(m4) < 2 {
		goto ag
	}
	m5 = *(*int32)(unsafe.Add(b, uint32(aw)+8))
	if uint32(m5) <= 1 {
		goto ag
	}
	m6 = *(*int32)(unsafe.Add(b, uint32(aw)+4))
	K = *(*int64)(unsafe.Add(b, uint32(d+m6)+8))
	if K == 0 {
		goto ag
	}
	if 18444492273895866367 < uint64(K) {
		goto cT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = K
ah:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = e0
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = xf
	if base.I32_wrap_i64(e0) != 0 {
		goto cU
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[681]))) = base.F64_convert_i32_u(bu)
	e1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[682]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = e1
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[681])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = xg
	Fn9424(m, a+12032, a+4720, 1)
	b = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = xh
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = xi
cU:
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = xj
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = xk
aN:
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = xl
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = xm
	Fn10157(m, a+12032, a+4704, 594416, 4837056)
	b = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = e2
	Fn10157(m, a+12032, a+4688, 128032, 4837128)
	b = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = e5
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[668]))))
	jo = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[669])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = base.I64_extend_i32_u(bv) & 255
	bw = 5
	Fn9120(m, a+12032, bw)
	b = m.M
	xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = xn
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = xo
	G3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	k = d + base.I32_trunc_sat_f64_u(G3)
	G4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*float64)(unsafe.Add(b, uint32(k)+24)) = G4
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*uint8)(unsafe.Add(b, uint32(k)+19)) = uint8(bv)
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(xp)
	nc = 50115
	*(*uint16)(unsafe.Add(b, uint32(k)+17)) = uint16(nc)
	nd = 7
	*(*uint8)(unsafe.Add(b, uint32(k)+20)) = uint8(nd)
	*(*int64)(unsafe.Add(b, uint32(k)+32)) = 4693768409731563520
	*(*int64)(unsafe.Add(b, uint32(k)+40)) = 4693767447658889216
	*(*float64)(unsafe.Add(b, uint32(k)+48)) = jo
	*(*int64)(unsafe.Add(b, uint32(k)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(bw)
	bx = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[683])))
	if bx != 0 {
		goto cV
	}
	ne = Fn10115(m, 642904)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[684]))) = base.F64_convert_i32_u(ne)
	e6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[685]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = e6
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = xq
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = xr
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[684])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = xs
	Fn9394(m, a+12032, a+4672, 2395896, a+4656)
	b = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
cW:
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = xt
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = xu
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = xv
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = xw
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = xx
	xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = xy
	Fn9870(m, a+12032, a+4640, a+4624, a+4608)
	b = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	goto b
ch:
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = wD
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = wE
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = wF
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = wG
	mR = Fn10149(m, a+4976, a+4960)
	b = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if mR != 1 {
		goto b
	}
	goto aG
ae:
	eN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = eN
	goto af
cP:
	if br&-129 != 67 {
		goto cX
	}
	eJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[686]))) = eJ
	eK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[687]))) = eK
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = wK
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = wL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = eK
	Fn9060(m, a+12032, a+4896, a+4880)
	b = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = wM
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = wN
	goto aM
cQ:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto af
cX:
	eL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[688]))) = eL
	eM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[689]))) = eM
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = wO
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = wP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = eM
	Fn9878(m, a+12032, a+4928, a+4912)
	b = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = wQ
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = wR
	goto aM
ag:
	eZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = eZ
	goto ah
cS:
	if bt&-129 != 67 {
		goto cY
	}
	eV = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[690]))) = eV
	eW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[691]))) = eW
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = w7
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = w8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = eW
	Fn9060(m, a+12032, a+4752, a+4736)
	b = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = w9
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = xa
	goto aN
cT:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto ah
cY:
	eX = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[692]))) = eX
	eY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[693]))) = eY
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = xb
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = xc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = eY
	Fn9878(m, a+12032, a+4784, a+4768)
	b = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = xd
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = xe
	goto aN
cV:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(bx)
	goto cW
ai:
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = xZ
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = x0
	goto bQ
l:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = fh
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = xT
	if base.I32_wrap_i64(fh) != 0 {
		goto cZ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[694]))) = base.F64_convert_i32_u(by)
	fi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[695]))) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = fi
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[694])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = xU
	Fn9424(m, a+12032, a+4544, 0)
	b = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = xV
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = xW
cZ:
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = xX
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = xY
	goto ai
aj:
	fg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = fg
	goto l
M:
	if s&-129 != 67 {
		goto c0
	}
	fc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[696]))) = fc
	fd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[697]))) = fd
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = xL
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = xM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = fd
	Fn9060(m, a+12032, a+4480, a+4464)
	b = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = xN
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = xO
	goto ai
aB:
	by = base.I32_trunc_sat_f64_u(jp)
	ax = d + by
	nl = *(*int32)(unsafe.Add(b, uint32(ax)))
	if nl == 0 {
		goto aj
	}
	nm = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if nm == 0 {
		goto aj
	}
	nn = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	L = *(*int64)(unsafe.Add(b, uint32(d+nn)))
	if L == 0 {
		goto aj
	}
	if 18444492273895866367 < uint64(L) {
		goto c1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = L
	goto l
bP:
	if s != 72 {
		goto M
	}
	goto aB
c1:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto l
c0:
	fe = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[698]))) = fe
	ff = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[699]))) = ff
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = xP
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = xQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ff
	Fn9878(m, a+12032, a+4512, a+4496)
	b = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = xR
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = xS
	goto ai
bS:
	if s != 72 {
		goto c2
	}
	bz = base.I32_trunc_sat_f64_u(jp)
	ay = d + bz
	nt = *(*int32)(unsafe.Add(b, uint32(ay)))
	if uint32(nt) < 2 {
		goto ak
	}
	nu = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if uint32(nu) <= 1 {
		goto ak
	}
	nv = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	N = *(*int64)(unsafe.Add(b, uint32(d+nv)+8))
	if N == 0 {
		goto ak
	}
	if 18444492273895866367 < uint64(N) {
		goto c3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = N
al:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = fo
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = yd
	if base.I32_wrap_i64(fo) != 0 {
		goto c4
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[700]))) = base.F64_convert_i32_u(bz)
	fp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[701]))) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = fp
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[700])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = ye
	Fn9424(m, a+9440, a+4368, 1)
	b = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
c4:
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = yg
aO:
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = yh
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = yi
	goto bT
ak:
	fn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = fn
	goto al
c2:
	if s&-129 != 67 {
		goto c5
	}
	fj = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[702]))) = fj
	fk = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[703]))) = fk
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = x5
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = x6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = fk
	Fn9060(m, a+12032, a+4400, a+4384)
	b = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = x7
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = x8
	goto aO
c3:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto al
c5:
	fl = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[704]))) = fl
	fm = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[705]))) = fm
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = ya
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = fm
	Fn9878(m, a+12032, a+4432, a+4416)
	b = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = yc
	goto aO
bW:
	if fq == 0 {
		goto aC
	}
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = yw
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = yx
	nC = Fn10003(m, a+4272)
	b = m.M
	if nC != 0 {
		f = q
		goto f
	}
	goto aC
bY:
	*(*uint16)(unsafe.Add(b, uint32(S)+6)) = uint16(bB)
	goto bZ
b0:
	t = Fn10049(m, jU, 72)
	b = m.M
	ab = d + t
	*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(ab)+4)) = t + 16
	bC = 0
	*(*int32)(unsafe.Add(b, uint32(ab))) = bC
	zI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = zI
	zJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = zJ
	Fn10109(m, t, bC, a+3584)
	b = m.M
	zK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = zK
	zL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = zL
	Fn10109(m, t, 1, a+3568)
	b = m.M
	zM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = zM
	zN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = zN
	Fn10109(m, t, 2, a+3552)
	b = m.M
	zO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = zO
	zP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = zP
	Fn10109(m, t, 3, a+3536)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ab))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[706]))) = base.F64_convert_i32_u(t)
	fV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[707]))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = fV
	zQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = zQ
	zR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = zR
	zS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[706])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = zS
	Fn9301(m, a+12032, a+3520, a+3504)
	b = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto b1
aE:
	Ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = Ap
	Aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Aq
	Fn8778(m, a+8512, a+3376)
	b = m.M
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[708])))
	if 1 < uint64(f7+-1) {
		goto c6
	}
	js = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[709])))
	jt = float64(0)
	if base.F64_gt(js, jt)|base.F64_lt(js, jt) == 1 {
		goto aP
	}
aQ:
	AB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = AB
	AC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = AC
	AD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = AD
	AE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = AE
	AF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = AF
	AG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = AG
	Fn8759(m, a+12032, a+3248, a+3232, a+3216)
	b = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	AH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = AH
	AI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = AI
	f = q
	goto f
b3:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(bE)
	goto b4
aP:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = f9
	ga = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[710]))) = ga
	gb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[711]))) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = gb
	Fn9303(m, a+12032, a+3344, a+3328, 1512546099)
	b = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = gc
	At = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = At
	Au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = Au
	Av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = Av
	Aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = Aw
	Ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = Ax
	Ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = Ay
	Fn9876(m, a+12032, a+3312, a+3296, a+3280, a+3264)
	b = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	Az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = Az
	AA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = AA
	f = q
	goto f
c6:
	if f7 == 0 {
		goto aQ
	}
	Ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[708])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = Ar
	As = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[709])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = As
	og = Fn10003(m, a+3360)
	b = m.M
	if og == 0 {
		goto aQ
	}
	goto aP
m:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = 4693773494972841984
	Fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = Fl
	Fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = Fm
	Fn10157(m, a+12032, a+1712, 459608, 4839432)
	b = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = iL
	Fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = Fn
	if base.I32_wrap_i64(iL) != 72 {
		goto c7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = 1
	Hp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	qo = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(Hp))))
	jJ = base.F64_convert_i32_u(qo)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = jJ
	jL = jJ
c8:
	if base.F64_eq(jL, float64(0)) != 0 {
		goto aR
	}
aS:
	Fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = Fv
	Fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = Fw
	Fn10157(m, a+12032, a+1680, 459608, 4839504)
	b = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = iO
	Fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = Fx
	if base.I32_wrap_i64(iO) != 72 {
		goto c9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = 1
	Hq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	qr = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(Hq))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = base.F64_convert_i32_u(qr)
da:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 4607182418800017408
	iP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = iP
	FC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	if FC != iP {
		goto db
	}
	Hr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	if base.F64_gt(Hr, float64(1)) != 0 {
		goto aT
	}
dc:
	FJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = FJ
	FK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = FK
	Fn10157(m, a+12032, a+1616, 459608, 4839576)
	b = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = iU
	FL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = FL
	bQ = base.I32_wrap_i64(iU)
	if bQ != 72 {
		goto dd
	}
	Hs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	bR = base.I32_trunc_sat_f64_u(Hs)
	aB = d + bR
	qw = *(*int32)(unsafe.Add(b, uint32(aB)))
	if qw == 0 {
		goto am
	}
	qx = *(*int32)(unsafe.Add(b, uint32(aB)+8))
	if qx == 0 {
		goto am
	}
	qy = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(d+qy)))
	if Q == 0 {
		goto am
	}
	if 18444492273895866367 < uint64(Q) {
		goto de
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = Q
an:
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = i0
	FU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = FU
	if base.I32_wrap_i64(i0) != 0 {
		goto df
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[712]))) = base.F64_convert_i32_u(bR)
	i1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[713]))) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = i1
	FV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[712])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = FV
	Fn9424(m, a+12032, a+1536, 0)
	b = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	FW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = FW
	FX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = FX
df:
	FY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = FY
	FZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = FZ
aU:
	F0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = F0
	F1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = F1
	Fn10157(m, a+12032, a+1520, 139696, 4839648)
	b = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = i2
	qD = Fn10129(m, a+1504, 596568, 6)
	b = m.M
	if qD == 0 {
		goto ao
	}
	i4 = 4693774663203946496
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[714]))) = i4
	i5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[715]))) = i5
	F2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = F2
	F3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = F3
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = i5
	Fn10122(m, a+12032, a+1488, a+1472)
	b = m.M
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = i6
ao:
	F4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = F4
	F5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = F5
	F6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = F6
	F7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = F7
	Fn10157(m, a+12032, a+1392, 642312, 4839720)
	b = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = i8
	F8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = F8
	F9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = F9
	Fn10157(m, a+12032, a+1376, 128032, 4839792)
	b = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = ja
	aU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	if aR&-129 != 67 {
		goto dg
	}
	ac = -32
dh:
	qG = *(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[716])))
	if qG != base.I32_trunc_sat_f64_u(aU) {
		goto di
	}
	*(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[717]))) = 0
di:
	bS = ac + 4
	if bS != 0 {
		ac = bS
		goto dh
	}
dg:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = aR
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = aU
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = V
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[668]))))
	jM = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[669])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = jM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = base.I64_extend_i32_u(bT) & 255
	bU = 5
	Fn9120(m, a+12032, bU)
	b = m.M
	Ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = Ga
	Gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = Gb
	Ht = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	i = d + base.I32_trunc_sat_f64_u(Ht)
	Hu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = Hu
	Gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*uint8)(unsafe.Add(b, uint32(i)+19)) = uint8(bT)
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(Gc)
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(aR)
	qH = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(qH)
	qI = 7
	*(*uint8)(unsafe.Add(b, uint32(i)+20)) = uint8(qI)
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = aU
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = 4693767447658889216
	*(*float64)(unsafe.Add(b, uint32(i)+48)) = jM
	*(*int64)(unsafe.Add(b, uint32(i)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bU)
	bV = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[718])))
	if bV != 0 {
		goto dj
	}
	qJ = Fn10115(m, 643520)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[719]))) = base.F64_convert_i32_u(qJ)
	jc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[720]))) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = jc
	Gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Gd
	Ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = Ge
	Gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[719])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = Gf
	Fn9394(m, a+12032, a+1360, 2396112, a+1344)
	b = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
dk:
	Gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = Gg
	Gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = Gh
	Gi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Gj = *(*int64)(unsafe.Add(b, uint32(l3)))
	Gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = Gk
	Gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Gl
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = Gj
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = Gi
	Fn9870(m, a+12032, a+1328, a+1312, a+1296)
	b = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto b
ap:
	Dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = Dl
	Dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = Dm
	Fn10157(m, a+12032, a+2656, 139696, 4838064)
	b = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hU
	pG = Fn10129(m, a+2640, 102208, 10)
	b = m.M
	if pG == 0 {
		goto m
	}
	Dn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = Dn
	Do = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = Do
	Dp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = Dp
	Dq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = Dq
	Fn10157(m, a+12032, a+2624, 642984, 4838136)
	b = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = hW
	Dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = Dr
	Ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = Ds
	Fn10157(m, a+12032, a+2608, 459608, 4838208)
	b = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = hY
	Dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = Dt
	bI = base.I32_wrap_i64(hY)
	if bI != 72 {
		goto dl
	}
	Hh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	bJ = base.I32_trunc_sat_f64_u(Hh)
	aA = d + bJ
	pJ = *(*int32)(unsafe.Add(b, uint32(aA)))
	if pJ == 0 {
		goto aq
	}
	pK = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if pK == 0 {
		goto aq
	}
	pL = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	P = *(*int64)(unsafe.Add(b, uint32(d+pL)))
	if P == 0 {
		goto aq
	}
	if 18444492273895866367 < uint64(P) {
		goto dm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = P
ar:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = h4
	DC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = DC
	if base.I32_wrap_i64(h4) != 0 {
		goto dn
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[721]))) = base.F64_convert_i32_u(bJ)
	h5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[722]))) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = h5
	DD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[721])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = DD
	Fn9424(m, a+12032, a+2528, 0)
	b = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	DE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = DE
	DF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = DF
dn:
	DG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = DG
	DH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = DH
aV:
	DI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = DI
	DJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = DJ
	Fn10157(m, a+12032, a+2512, 183536, 4838280)
	b = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = h6
	Fn10157(m, a+12032, a+2496, 111736, 4838352)
	b = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = h9
	DK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = DK
	DL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = DL
	DM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = DM
	DN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = DN
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = h8
	Fn9870(m, a+9120, a+2480, a+2464, a+2448)
	b = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389])))
	if ia == 0 {
		goto aW
	}
	if ia != 7 {
		goto do
	}
	Hi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	if base.I32_trunc_sat_f64_u(Hi) == 0 {
		goto aW
	}
do:
	DO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = DO
	DP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = DP
	Fn10157(m, a+12032, a+2432, 129200, 4838424)
	b = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ib
	Fn10157(m, a+12032, a+2416, 183536, 4838496)
	b = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = id
	Fn10157(m, a+12032, a+2400, 111736, 4838568)
	b = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ih
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = ih
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = ig
	DQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = DQ
	DR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = DR
	DS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = DS
	DT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = DT
	Fn10157(m, a+12032, a+2384, 642728, 4838640)
	b = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aP
	DU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = DU
	DV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = DV
	DW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = DW
	DX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = DX
	Fn9870(m, a+9088, a+2368, a+2352, a+2336)
	b = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	if ii == 0 {
		goto dp
	}
	if ii != 7 {
		goto aX
	}
	Hj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	if base.I32_trunc_sat_f64_u(Hj) != 0 {
		goto aX
	}
dp:
	DY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = DY
	DZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = DZ
	D0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = D0
	D1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = D1
	Fn10157(m, a+12032, a+1936, 642312, 4838712)
	b = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = ij
	D2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = D2
	D3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = D3
	Fn10157(m, a+12032, a+1920, 128032, 4838784)
	b = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = im
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = im
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = il
	bK = 5
	Fn9120(m, a+12032, bK)
	b = m.M
	D4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = D4
	D5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = D5
	Hk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	p = d + base.I32_trunc_sat_f64_u(Hk)
	Hl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*float64)(unsafe.Add(b, uint32(p)+24)) = Hl
	D6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(D6)
	*(*int32)(unsafe.Add(b, uint32(p)+17)) = 130269959
	in = 0
	*(*int64)(unsafe.Add(b, uint32(p)+32)) = in
	*(*int64)(unsafe.Add(b, uint32(p)+40)) = 4693343929523765248
	*(*int64)(unsafe.Add(b, uint32(p)+48)) = 4693770608754819072
	*(*int64)(unsafe.Add(b, uint32(p)+56)) = in
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(bK)
	bL = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[723])))
	if bL != 0 {
		goto dq
	}
	pZ = Fn10115(m, 643072)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[724]))) = base.F64_convert_i32_u(pZ)
	io = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[725]))) = io
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = io
	D7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = D7
	D8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = D8
	D9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[724])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = D9
	Fn9394(m, a+12032, a+1904, 2395968, a+1888)
	b = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
dr:
	Ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = Ea
	Eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = Eb
	Ec = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Ed = *(*int64)(unsafe.Add(b, uint32(l3)))
	Ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = Ee
	Ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = Ef
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = Ed
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Ec
	Fn9870(m, a+12032, a+1872, a+1856, a+1840)
	b = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto b
n:
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = hS
	Df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = Df
	if base.I32_wrap_i64(hS) != 0 {
		goto ds
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[726]))) = base.F64_convert_i32_u(bH)
	hT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[727]))) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hT
	Dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[726])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = Dg
	Fn9424(m, a+12032, a+2672, 0)
	b = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	Dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = Dh
	Di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = Di
ds:
	Dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = Dj
	Dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = Dk
	goto ap
as:
	hR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = hR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = hR
	goto n
h:
	AY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = AY
	AZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = AZ
	Fn10157(m, a+12032, a+2848, 642960, 4837848)
	b = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gv
	A0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = A0
	A1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = A1
	Fn9881(m, a+8128, a+2832, a+2816)
	b = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[728])))
	if 1 < uint64(gx+-1) {
		goto dt
	}
	jv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[729])))
	jw = float64(0)
	if base.F64_gt(jv, jw)|base.F64_lt(jv, jw) == 1 {
		goto aY
	}
	goto c
bo:
	bF = base.I32_wrap_i64(aM)
	if bF&-129 != 67 {
		goto du
	}
	if Y&127 == 67 {
		goto dv
	}
du:
	if bF != Y {
		goto c
	}
	if Y != 4 {
		goto dw
	}
	AQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = AQ
	AR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = AR
	AS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = AS
	AT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = AT
	ov = Fn10146(m, a+2912, a+2896)
	b = m.M
	if ov == 0 {
		goto h
	}
	goto c
dw:
	if base.I32_trunc_sat_f64_u(ju) != base.I32_trunc_sat_f64_u(aT) {
		goto c
	}
	goto h
dv:
	AU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = AU
	AV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = AV
	AW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = AW
	AX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = AX
	ow = Fn10130(m, a+2880, a+2864)
	b = m.M
	if ow == 0 {
		goto c
	}
	goto h
aY:
	A4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = A4
	A5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = A5
	Fn10157(m, a+12032, a+2784, 459608, 4837920)
	b = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = gy
	A6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = A6
	if base.I32_wrap_i64(gy) != 72 {
		goto dx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = 1
	Hf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	oB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(Hf))))
	jx = base.F64_convert_i32_u(oB)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = jx
	jz = jx
dy:
	if base.F64_eq(jz, float64(1)) != 0 {
		goto aZ
	}
	goto m
dt:
	if gx == 0 {
		goto c
	}
	A2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[728])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = A2
	A3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[729])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = A3
	oz = Fn10003(m, a+2800)
	b = m.M
	if oz == 0 {
		goto c
	}
	goto aY
aZ:
	Ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = Ba
	Bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = Bb
	Fn10157(m, a+12032, a+2752, 459608, 4837992)
	b = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gz
	Bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = Bc
	bG = base.I32_wrap_i64(gz)
	if bG != 72 {
		goto dz
	}
	Hg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	bH = base.I32_trunc_sat_f64_u(Hg)
	az = d + bH
	oE = *(*int32)(unsafe.Add(b, uint32(az)))
	if oE == 0 {
		goto as
	}
	oF = *(*int32)(unsafe.Add(b, uint32(az)+8))
	if oF == 0 {
		goto as
	}
	oG = *(*int32)(unsafe.Add(b, uint32(az)+4))
	O = *(*int64)(unsafe.Add(b, uint32(d+oG)))
	if O == 0 {
		goto as
	}
	if 18444492273895866367 < uint64(O) {
		goto dA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = O
	goto n
dB:
	if base.I32_wrap_i64(aN) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(jy) != 1 {
		goto m
	}
	goto aZ
dx:
	A7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = A7
	A8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = A8
	Fn9872(m, a+12032, a+2768)
	b = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = aN
	A9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = A9
	jy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	if aN != 1 {
		goto dB
	}
	jz = jy
	goto dy
dz:
	if bG&-129 != 67 {
		goto dC
	}
	gA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[730]))) = gA
	gB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[731]))) = gB
	Bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = Bd
	Be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = Be
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gB
	Fn9060(m, a+12032, a+2704, a+2688)
	b = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	Bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = Bf
	Bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = Bg
	goto ap
dA:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto n
dC:
	gC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[732]))) = gC
	gD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[733]))) = gD
	Bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = Bh
	Bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = Bi
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = gD
	Fn9878(m, a+12032, a+2736, a+2720)
	b = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	Bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = Bj
	Bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = Bk
	goto ap
bp:
	Bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Bz
	BA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = BA
	Fn10157(m, a+12032, a+1136, 139696, 4840152)
	b = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gM
	oQ = Fn10129(m, a+1120, 98552, 18)
	b = m.M
	if oQ == 0 {
		goto at
	}
	BB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = BB
	BC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = BC
	Fn10157(m, a+12032, a+1104, 642960, 4840224)
	b = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gO
	BD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = BD
	BE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = BE
	Fn9881(m, a+7824, a+1088, a+1072)
	b = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[734])))
	if 1 < uint64(gQ+-1) {
		goto dD
	}
	jA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[735])))
	jB = float64(0)
	if base.F64_gt(jA, jB)|base.F64_lt(jA, jB) == 1 {
		goto a0
	}
at:
	BL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = BL
	BM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = BM
	Fn10157(m, a+12032, a+992, 139696, 4840296)
	b = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gT
	oW = Fn10129(m, a+976, 98552, 18)
	b = m.M
	if oW == 0 {
		goto dE
	}
	BN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = BN
	BO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = BO
	BP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = BP
	BQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = BQ
	Fn10157(m, a+12032, a+960, 643600, 4840368)
	b = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = gV
	BR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = BR
	BS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = BS
	Fn10157(m, a+12032, a+944, 183536, 4840440)
	b = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gX
	Fn10157(m, a+12032, a+928, 111736, 4840512)
	b = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = g0
	BT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = BT
	BU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = BU
	BV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = BV
	BW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = BW
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gZ
	BX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = BX
	BY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = BY
	Fn9876(m, a+12032, a+912, a+896, a+880, a+864)
	b = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto b
a0:
	gR = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[736]))) = gR
	gS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[737]))) = gS
	BH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = BH
	BI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = BI
	BJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	BK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = BK
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = BJ
	Fn6816(m, a+12032, l1, a+1040, a+1024, a+1008)
	b = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto b
dD:
	if gQ == 0 {
		goto at
	}
	BF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[734])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = BF
	BG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[735])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = BG
	oT = Fn10003(m, a+1056)
	b = m.M
	if oT == 0 {
		goto at
	}
	goto a0
dE:
	BZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = BZ
	B0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = B0
	Fn10157(m, a+12032, a+848, 139696, 4840584)
	b = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = g1
	o2 = Fn10129(m, a+832, 594400, 9)
	b = m.M
	if o2 == 0 {
		goto dF
	}
	B1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = B1
	B2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = B2
	B3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = B3
	B4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B4
	Fn10157(m, a+12032, a+816, 643632, 4840656)
	b = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = g3
	B5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = B5
	B6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = B6
	Fn10157(m, a+12032, a+800, 183536, 4840728)
	b = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g5
	Fn10157(m, a+12032, a+784, 111736, 4840800)
	b = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = g8
	B7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = B7
	B8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = B8
	B9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Ca
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = B9
	Cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Cb
	Cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Cc
	Fn9876(m, a+12032, a+768, a+752, a+736, a+720)
	b = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	goto b
dF:
	Cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Cd
	Ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Ce
	Fn10157(m, a+12032, a+704, 139696, 4840872)
	b = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = g9
	o8 = Fn10129(m, a+688, 595816, 10)
	b = m.M
	if o8 == 0 {
		goto e
	}
	Cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Cf
	Cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Cg
	Fn10157(m, a+12032, a+672, 430200, 4840944)
	b = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hb
	Fn10157(m, a+12032, a+656, 139696, 4841016)
	b = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = he
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hd
	pb = Fn10129(m, a+640, 104712, 15)
	b = m.M
	if pb == 0 {
		goto e
	}
	Ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = Ch
	Ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = Ci
	Fn10157(m, a+12032, a+624, 430200, 4841088)
	b = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hf
	Fn10157(m, a+12032, a+608, 139328, 4841160)
	b = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hh
	pe = Fn10129(m, a+592, 216696, 5)
	b = m.M
	if pe == 0 {
		goto e
	}
	Cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = Cj
	Ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Ck
	Fn10157(m, a+12032, a+576, 430200, 4841232)
	b = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hj
	Fn10157(m, a+12032, a+560, 136616, 4841304)
	b = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hl
	ph = Fn10129(m, a+544, 643656, 4)
	b = m.M
	if ph == 0 {
		goto e
	}
	Cl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Cl
	Cm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Cm
	Fn10157(m, a+12032, a+528, 642960, 4841376)
	b = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hn
	Cn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Cn
	Co = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Co
	Fn9881(m, a+7792, a+512, a+496)
	b = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[738])))
	if 1 < uint64(hp+-1) {
		goto dG
	}
	jC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[739])))
	jD = float64(0)
	if base.F64_gt(jC, jD)|base.F64_lt(jC, jD) == 1 {
		goto a1
	}
e:
	CL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = CL
	CM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = CM
	Fn10157(m, a+12032, a+288, 139696, 4841592)
	b = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hz
	ps = Fn10129(m, a+272, 595816, 10)
	b = m.M
	if ps == 0 {
		goto dH
	}
	CN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = CN
	CO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = CO
	CP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = CP
	CQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = CQ
	Fn10157(m, a+12032, a+256, 643664, 4841664)
	b = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = hB
	CR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = CR
	CS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = CS
	Fn10157(m, a+12032, a+240, 183536, 4841736)
	b = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hD
	Fn10157(m, a+12032, a+224, 111736, 4841808)
	b = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = hF
	CT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = CT
	CU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = CU
	Fn10157(m, a+12032, a+208, 111736, 4841880)
	b = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = hI
	CV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = CV
	CW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = CW
	CX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	CY = *(*int64)(unsafe.Add(b, uint32(l3)))
	CZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = CZ
	C0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = CY
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = CX
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hH
	Fn9876(m, a+12032, a+192, a+176, a+160, a+144)
	b = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto b
a1:
	Cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = Cr
	Cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Cs
	Fn8778(m, a+7776, a+464)
	b = m.M
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[740])))
	if 1 < uint64(hq+-1) {
		goto dI
	}
	jE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[741])))
	jF = float64(0)
	if base.F64_gt(jE, jF)|base.F64_lt(jE, jF) == 1 {
		goto a2
	}
a3:
	CF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = CF
	CG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = CG
	Fn10157(m, a+12032, a+336, 111736, 4841520)
	b = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = hy
	CH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = CH
	CI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = CI
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = hx
	Fn8871(m, a+12032, a+320, a+304)
	b = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	CJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = CJ
	CK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = CK
	goto b
dG:
	if hp == 0 {
		goto e
	}
	Cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[738])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = Cp
	Cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[739])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Cq
	pk = Fn10003(m, a+480)
	b = m.M
	if pk == 0 {
		goto e
	}
	goto a1
a2:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = hs
	ht = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[742]))) = ht
	hu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[743]))) = hu
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hu
	Fn9303(m, a+12032, a+432, a+416, -130334799)
	b = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	Cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = Cv
	Cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = Cw
	Cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Cx
	Cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Cy
	Fn10157(m, a+12032, a+400, 111736, 4841448)
	b = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = hw
	Cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Cz
	CA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = CA
	CB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = CB
	CC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = CC
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = hv
	Fn9870(m, a+12032, a+384, a+368, a+352)
	b = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	CD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = CD
	CE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = CE
	goto b
dI:
	if hq == 0 {
		goto a3
	}
	Ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[740])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Ct
	Cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[741])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Cu
	pl = Fn10003(m, a+448)
	b = m.M
	if pl == 0 {
		goto a3
	}
	goto a2
dH:
	C1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C1
	C2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C2
	Fn10157(m, a+12032, a+128, 139696, 4841952)
	b = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = hK
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hK
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hJ
	pz = Fn10129(m, a+112, 97696, 15)
	b = m.M
	if pz == 0 {
		goto b
	}
	C3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = C3
	C4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = C4
	C5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C5
	C6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C6
	Fn10157(m, a+12032, a+96, 643688, 4842024)
	b = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = hL
	C7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = C7
	C8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C8
	Fn10157(m, a+12032, a+80, 183536, 4842096)
	b = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hN
	Fn10157(m, a+12032, a+64, 111736, 4842168)
	b = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = hQ
	C9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C9
	Da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Da
	Db = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Dc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hP
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Dc
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Db
	Dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a))) = Dd
	De = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = De
	Fn9876(m, a+12032, a+48, a+32, a+16, a)
	b = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto b
aq:
	h3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = h3
	goto ar
dl:
	if bI&-129 != 67 {
		goto dJ
	}
	hZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[744]))) = hZ
	h0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[745]))) = h0
	Du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = Du
	Dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = Dv
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = h0
	Fn9060(m, a+12032, a+2560, a+2544)
	b = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	Dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = Dw
	Dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = Dx
	goto aV
dm:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto ar
dJ:
	h1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[746]))) = h1
	h2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[747]))) = h2
	Dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = Dy
	Dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = Dz
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = h1
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = h2
	Fn9878(m, a+12032, a+2592, a+2576)
	b = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	DA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = DA
	DB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = DB
	goto aV
au:
	Ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = Ff
	Fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = Fg
	Fn10157(m, a+12032, a+1984, 111736, 4839216)
	b = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = iK
	Fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = Fh
	Fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = Fi
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = iK
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = iJ
	Fn8871(m, a+12032, a+1968, a+1952)
	b = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	Fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = Fj
	Fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = Fk
	goto b
dK:
	Fn10017(m, 42, 96824)
	b = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	EX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = EX
	EY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = EY
	EZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = EZ
	E0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = E0
	Fn10157(m, a+12032, a+1824, 642312, 4839288)
	b = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = iE
	E1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = E1
	E2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = E2
	Fn10157(m, a+12032, a+1808, 128032, 4839360)
	b = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = iG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = iH
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[668]))))
	jI = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[669])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = base.I64_extend_i32_u(bN) & 255
	bO = 5
	Fn9120(m, a+12032, bO)
	b = m.M
	E3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = E3
	E4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = E4
	Hn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	l = d + base.I32_trunc_sat_f64_u(Hn)
	Ho = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*float64)(unsafe.Add(b, uint32(l)+24)) = Ho
	E5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*uint8)(unsafe.Add(b, uint32(l)+19)) = uint8(bN)
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(E5)
	qf = 50115
	*(*uint16)(unsafe.Add(b, uint32(l)+17)) = uint16(qf)
	qg = 7
	*(*uint8)(unsafe.Add(b, uint32(l)+20)) = uint8(qg)
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = 4693771983144353792
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = 4693767447658889216
	*(*float64)(unsafe.Add(b, uint32(l)+48)) = jI
	*(*int64)(unsafe.Add(b, uint32(l)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bO)
	bP = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[748])))
	if bP != 0 {
		goto dL
	}
	qh = Fn10115(m, 643288)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[749]))) = base.F64_convert_i32_u(qh)
	iI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[750]))) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = iI
	E6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = E6
	E7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = E7
	E8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = E8
	Fn9394(m, a+12032, a+1792, 2396040, a+1776)
	b = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
dM:
	E9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = E9
	Fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = Fa
	Fb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Fc = *(*int64)(unsafe.Add(b, uint32(l3)))
	Fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = Fd
	Fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = Fe
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = Fc
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = Fb
	Fn9870(m, a+12032, a+1760, a+1744, a+1728)
	b = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	goto b
aX:
	Eg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = Eg
	Eh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = Eh
	Ei = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = Ei
	Ej = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = Ej
	Fn10157(m, a+12032, a+2320, 643128, 4838856)
	b = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = iq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = iq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = ip
	Ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = Ek
	El = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = El
	Fn10157(m, a+12032, a+2304, 594416, 4838928)
	b = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = is
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = is
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = ir
	Em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = Em
	En = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = En
	Fn10157(m, a+12032, a+2288, 128032, 4839000)
	b = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = iu
	Eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = Eo
	Ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = Ep
	Eq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	Er = *(*int64)(unsafe.Add(b, uint32(l3)))
	Es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = Es
	Et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = Et
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = Er
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = Eq
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = iu
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = it
	Fn9876(m, a+9072, a+2272, a+2256, a+2240, a+2224)
	b = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = V
	Eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = Eu
	Ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = Ev
	Ew = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	Hm = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = Hm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = Ew
	bM = a + 12032
	Fn9120(m, bM, 2)
	b = m.M
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = iw
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[751]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[752]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = af
	Ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = Ex
	Ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = Ey
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = iw
	Ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = Ez
	EA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = EA
	Fn9876(m, bM, a+2208, a+2192, a+2176, a+2160)
	b = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	EB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = EB
	EC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = EC
	p7 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	if p7 == 0 {
		goto dK
	}
	ED = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ED
	EE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = EE
	EF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = EF
	EG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = EG
	Fn9166(m, a+12032, a+2144, 594416, a+2128, 4839072, 1)
	b = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	EH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = EH
	EI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = EI
	EJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = EJ
	EK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = EK
	Fn8778(m, a+7984, a+2112)
	b = m.M
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[753])))
	if 1 < uint64(ix+-1) {
		goto dN
	}
	jG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[754])))
	jH = float64(0)
	if base.F64_gt(jG, jH)|base.F64_lt(jG, jH) == 1 {
		goto a4
	}
	goto au
dq:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(bL)
	goto dr
a4:
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = iz
	iA = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[755]))) = iA
	iB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[756]))) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = iz
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = iB
	Fn9303(m, a+12032, a+2080, a+2064, -130334799)
	b = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	EN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = EN
	EO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = EO
	EP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = EP
	EQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = EQ
	Fn10157(m, a+12032, a+2048, 111736, 4839144)
	b = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = iD
	ER = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ER
	ES = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ES
	ET = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ET
	EU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = EU
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = iD
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = iC
	Fn9870(m, a+12032, a+2032, a+2016, a+2000)
	b = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	EV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = EV
	EW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = EW
	goto b
dN:
	if ix == 0 {
		goto au
	}
	EL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = EL
	EM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[754])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = EM
	p9 = Fn10003(m, a+2096)
	b = m.M
	if p9 == 0 {
		goto au
	}
	goto a4
dL:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(bP)
	goto dM
aR:
	iM = 4693774113448132608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[757]))) = iM
	iN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[758]))) = iN
	Fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Fr
	Fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = Fs
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = iM
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = iN
	Fn10122(m, a+12032, a+1424, a+1408)
	b = m.M
	Ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = Ft
	Fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = Fu
	goto ao
dO:
	if base.I32_wrap_i64(aQ) != 1 {
		goto aS
	}
	if base.I32_trunc_sat_f64_u(jK) != 0 {
		goto aS
	}
	goto aR
c7:
	Fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = Fo
	Fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = Fp
	Fn9872(m, a+12032, a+1696)
	b = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = aQ
	Fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = Fq
	jK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	if aQ != 1 {
		goto dO
	}
	jL = jK
	goto c8
c9:
	Fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = Fy
	Fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = Fz
	Fn9872(m, a+12032, a+1664)
	b = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	FA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = FA
	FB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = FB
	goto da
aT:
	iQ = 4693774319606562816
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[759]))) = iQ
	iR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[760]))) = iR
	FH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = FH
	FI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = FI
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = iQ
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = iR
	Fn10122(m, a+12032, a+1456, a+1440)
	b = m.M
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = iT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = iT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = iS
	goto ao
db:
	FD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = FD
	FE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = FE
	FF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = FF
	FG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = FG
	qt = Fn10149(m, a+1648, a+1632)
	b = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt != 1 {
		goto dc
	}
	goto aT
am:
	iZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = iZ
	goto an
dd:
	if bQ&-129 != 67 {
		goto dP
	}
	iV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[761]))) = iV
	iW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[762]))) = iW
	FM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = FM
	FN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = FN
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = iV
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = iW
	Fn9060(m, a+12032, a+1568, a+1552)
	b = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	FO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = FO
	FP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = FP
	goto aU
de:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto an
dP:
	iX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[763]))) = iX
	iY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[764]))) = iY
	FQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = FQ
	FR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = FR
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = iY
	Fn9878(m, a+12032, a+1600, a+1584)
	b = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	FS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = FS
	FT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = FT
	goto aU
dj:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(bV)
	goto dk
}
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, s, J, b, t, u, K, c, e, L, N, O, k, P, v int32
	var l, g, Q, R, w, S, T, U, V, x, y, n, h, W, X, Y int32
	var z, Z, d, f, aa, ab, ac, o, ad, A, p, i, ae, af, B, ag int32
	var ah, ai, aj, j, C, D, E, F, G int32
	var ak float64
	var al, am, H, an, ao, ap, aq, I, ar, as int64
	_, _, _, _, _, _ = N, S, V, ab, ag, aj
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(ak)
	s = q + r
	if l2 != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if l3 == J {
		G = r
		goto b
	}
g:
	b = l3 - l2
	t = b + 6
	if uint32(t) < 8193 {
		goto h
	}
	u = 195
	K = m.G0
	c = K - 32
	m.G0 = c
	e = t
c:
	L = *(*int32)(unsafe.Add(a, _consts[765]))
	if L != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
a:
	C = q + j
	if b == 0 {
		goto j
	}
	D = 4
	base.MemoryCopy(m, C+D, s+l2+D, b)
j:
	E = 0
	if E < b {
		goto k
	}
	F = E
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	G = j
	goto b
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[766]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[767]))))
	n = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[768])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[769])))
	if uint32(W) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[768]))) = h + y
	X = *(*int32)(unsafe.Add(a, _consts[770]))
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(Y)
	j = h
	goto a
n:
	j = w
	goto a
o:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[771]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ao = *(*int64)(unsafe.Add(a, _consts[772]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(ao) >> 20)
	U = *(*int32)(unsafe.Add(a, _consts[773]))
	V = Fn9991(m, U, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[768]))) = g + v
	R = *(*int32)(unsafe.Add(a, _consts[770]))
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(g)>>4)))) = uint8(u)
	w = g
	goto d
i:
	N = 0
	al = *(*int64)(unsafe.Add(a, _consts[774]))
	am = *(*int64)(unsafe.Add(a, _consts[775]))
	H = al + am
	an = Fn10050(m)
	a = m.M
	if H < an {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[774])) = 0
	Fn10051(m, H)
	a = m.M
q:
	if !(uint32(e) < 8193) {
		O = Fn10052(m, e, u)
		a = m.M
		w = O
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[766]))))
	P = Fn10048(m, k)
	a = m.M
	if P == 0 {
		goto o
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[767]))))
	l = k * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[768])))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[769])))
	if uint32(Q) <= uint32(g) {
		e = v
		goto c
	}
	goto p
m:
	z = 195
	Z = m.G0
	d = Z - 32
	m.G0 = d
	f = y
e:
	aa = *(*int32)(unsafe.Add(a, _consts[765]))
	if aa != 0 {
		goto r
	}
	Fn10023(m)
	a = m.M
	goto e
s:
	j = B
	goto a
t:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[771]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	as = *(*int64)(unsafe.Add(a, _consts[772]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(as) >> 20)
	ai = *(*int32)(unsafe.Add(a, _consts[773]))
	aj = Fn9991(m, ai, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[768]))) = i + A
	af = *(*int32)(unsafe.Add(a, _consts[770]))
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(i)>>4)))) = uint8(z)
	B = i
	goto f
r:
	ab = 0
	ap = *(*int64)(unsafe.Add(a, _consts[774]))
	aq = *(*int64)(unsafe.Add(a, _consts[775]))
	I = ap + aq
	ar = Fn10050(m)
	a = m.M
	if I < ar {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[774])) = 0
	Fn10051(m, I)
	a = m.M
v:
	if !(uint32(f) < 8193) {
		ac = Fn10052(m, f, z)
		a = m.M
		B = ac
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[766]))))
	ad = Fn10048(m, o)
	a = m.M
	if ad == 0 {
		goto t
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[767]))))
	p = o * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[768])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[769])))
	if uint32(ae) <= uint32(i) {
		f = A
		goto e
	}
	goto u
k:
	F = b
	goto l
}
