package p39

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p38"
	"unsafe"
)

func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h2, a, h3, h4, W, h5, h6, d, h, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, a3, aj, a4, e, ii, a5, ij, ik, il, ak, im, in, io int32
	var ip, iq, ir, is, it, iu, a6, iv, al, am, a7, a8, an, r, a9, iw int32
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, iT, ba, bb, iU, iV, iW, iX, n, iY, iZ int32
	var i0, i1, i2, i3, i4, i5, i6, i7, bc, bd, v, be, ao, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, bf, f, bg, kF int32
	var kG, kH, kI, kJ, kK, bh, kL, kM, ap, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, bi, i, bj, bk, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, bl, aq, q, bm, k9, la, lb, ar, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, bn, as, o, bo, lm, ln, lo, at, lp, lq, lr int32
	var bp, ls, lt, lu, S, X, w, lv, bq, br, au, lw, lx, ly, lz, lA int32
	var lB, lC, lD, bs, av, lE, lF, lG, lH, lI, lJ, bt, lK, lL, lM, lN int32
	var lO, lP, lQ, aw, lR, lS, lT, lU, bu, lV, lW, lX, lY, lZ, l3, l4 int32
	var l5, l6, bv, s, l7, bw, l8, l9, bx, j, ma, by, mb, mc, md, me int32
	var mf, Y, Z, bz, mg, mh, mi, mj, mk, ml, mm, bA, k, bB, bC, mn int32
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, bD int32
	var l, mD, bE, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, bF, ax, p, bG, mW, mX, mY, ay, mZ, m0, m1 int32
	var bH, m2, m3, m4, T, aa, x, m5, bI, bJ, az, m6, m7, m8, m9, na int32
	var nb, nc, nd, bK, aA, ne, nf, ng, nh, ni, nj, bL, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, nw, nx, ab, ac, bM, ny, nz, nA int32
	var nB, nC, nD, nE, nF int32
	var c, bN, bO, bP, bQ, O, bR, bS, bT, nG, nH, nI, nJ, nK, nL, bU int64
	var t, nM, nN, nO, bV, bW, nP, nQ, nR, bX, bY, y, nS, nT, nU, nV int64
	var z, bZ, b0, nW, nX, nY, nZ, n0, n1, n2, b1, n3, n4, b2, b3, b4 int64
	var b5, b6, n5, b7, b8, n6, n7, n8, n9, A, oa, ob, oc, od, B, b9 int64
	var ca, oe, of, og, oh, oi, oj, ok, ol, aB, cb, om, on, oo, op, oq int64
	var or, cc, cd, os, ot, ce, cf, u, ou, ov, ow, ox, cg, aC, oy, ch int64
	var oz, ci, oA, cj, aD, oB, ck, cl, cm, oC, oD, oE, cn, co, cp, oF int64
	var cq, oG, ad, ae, cr, cs, ct, oH, oI, oJ, oK, oL, oM, cu, oN, oO int64
	var oP, oQ, oR, oS, oT, C, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3 int64
	var o4, o5, o6, o7, o8, o9, cv, cw, pa, cx, pb, pc, pd, cy, cz, cA int64
	var cB, pe, pf, pg, ph, pi, pj, aE, pk, P, cC, pl, pm, cD, cE, cF int64
	var cG, pn, po, cH, pp, pq, cI, cJ, cK, cL, pr, ps, pt, pu, pv, pw int64
	var px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, cM, cN int64
	var cO, pL, pM, pN, aF, pO, pP, pQ, cP, pR, pS, cQ, cR, cS, cT, pT int64
	var pU, pV, pW, cU, cV, cW, cX, cY, cZ, c0, c1, pX, pY, pZ, p0, p1 int64
	var p2, c2, c3, p3, aG, p4, p5, p6, p7, p8, p9, c4, c5, c6, c7, af int64
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var c8, qq, qr, c9, da, db, dc, qs, qt, qu, qv, dd, de, df, dg, qw int64
	var qx, qy, qz, qA, qB, qC, qD, dh, di, dj, dk, qE, qF, qG, qH, ag int64
	var qI, qJ, qK, qL, qM, qN, qO, dl, dm, dn, do, dp, dq, dr, ds, qP int64
	var qQ, qR, qS, qT, qU, qV, qW, dt, du, dv, dw, dx, qX, qY, qZ, q0 int64
	var q1, dy, q2, q3, q4, q5, q6, q7, q8, dz, dA, dB, dC, aH, q9, ra int64
	var rb, rc, rd, dD, dE, dF, dG, aI, re, rf, rg, rh, ri, dH, rj, rk int64
	var dI, dJ, dK, dL, rl, rm, rn, ro, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var rp, rq, rr, rs, rt, ru, rv, rw, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var rx, ry, rz, rA, rB, rC, d2, d3, aJ, aK, rD, rE, d4, d5, d6, rF int64
	var rG, rH, rI, rJ, d7, d8, d9, ea, Q, eb, rK, rL, ec, ed, R, ee int64
	var rM, rN, rO, rP, ef, eg, rQ, rR, rS, rT, rU, rV, rW, rX, eh, rY int64
	var rZ, r0, r1, r2, r3, r4, ei, ej, ek, el, r5, r6, r7, r8, r9, sa int64
	var aL, em, en, eo, ep, eq, sb, sc, sd, se, sf, sg, sh, si, sj, sk int64
	var sl, sm, er, es, et, eu, ev, sn, so, sp, sq, sr, ss, ew, ex, ey int64
	var ez, eA, eB, eC, eD, st, su, eE, eF, sv, sw, sx, sy, sz, sA, sB int64
	var sC, sD, sE, sF, eG, sG, sH, sI, sJ, sK, sL, sM, sN, sO, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, sP, eQ, eR, sQ, sR, eS, eT, D, sS int64
	var sT, sU, E, eU, eV, sV, sW, sX, sY, sZ, s0, s1, eW, eX, eY, eZ int64
	var e0, e1, aM, e2, e3, e4, s2, s3, e5, e6, F, s4, s5, G, e7, e8 int64
	var s6, s7, s8, s9, ta, e9, fa, tb, fb, tc, td, te, fc, aN, aO, fd int64
	var tf, tg, fe, ff, aP, fg, ah, H, aQ, fh, fi, th, ti, tj, tk, fj int64
	var fk, tl, tm, tn, to, tp, tq, fl, fm, tr, ts, tt, tu, fn, fo, tv int64
	var fp, tw, tx, ty, aR, fq, fr, I, fs, ft, tz, tA, tB, tC, fu, fv int64
	var tD, tE, tF, tG, fw, fx, tH, fy, tI, tJ, tK, tL, tM, tN, tO, fz int64
	var tP, tQ, tR, tS, fA, fB, tT, tU, fC, fD, fE, fF, tV, tW, tX, tY int64
	var fG, fH, tZ, fI, t0, t1, t2, t3, t4, aS, aT, fJ, fK, fL, fM, t5 int64
	var t6, U, fN, fO, fP, t7, t8, t9, ua, fQ, fR, fS, ub, uc, ud, ue int64
	var uf, ug, uh, ui, uj, uk, ul, um, un, fT, uo, up, uq, ur, us, fU int64
	var ut, uu, uv, uw, ux, fV, fW, uy, uz, uA, uB, uC, uD, fX, uE, uF int64
	var uG, fY, fZ, uH, uI, uJ, uK, uL, uM, f0, f1, uN, uO, f2, f3, f4 int64
	var uP, uQ, uR, uS, uT, uU, uV, uW, uX, f5, uY, uZ, u0, u1, u2, u3 int64
	var u4, u5, u6, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, u7, u8, u9 int64
	var va, vb, vc, gg, gh, gi, gj, vd, ve, vf, vg, vh, vi, gk, vj, vk int64
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, gl, gm, vu, vv, gn, gp, vw int64
	var vx, vy, vz, vA, vB, gq, gr, aU, vC, vD, vE, gs, gt, vF, vG, gu int64
	var gv, gw, gx, gy, gz, aV, gA, gB, gC, vH, vI, gD, gE, J, vJ, vK int64
	var vL, vM, K, gF, gG, vN, vO, vP, vQ, vR, gH, gI, vS, gJ, vT, vU int64
	var vV, gK, aW, aX, gL, vW, vX, gM, gN, aY, gO, ai, L, aZ, gP, gQ int64
	var vY, vZ, v0, v1, gR, gS, v2, v3, v4, v5, v6, v7, gT, gU, v8, v9 int64
	var wa, wb, gV, gW, wc, gX, wd, we, wf, wg, wh, a0, gY, gZ, N, g0 int64
	var g1, wi, wj, wk, wl, g2, g3, wm, wn, wo, wp, g4, g5, wq, g6, wr int64
	var ws, wt, wu, wv, ww, wx, g7, wy, wz, wA, wB, g8, g9, wC, wD, ha int64
	var hb, wE, wF, wG, wH, wI, wJ, wK, wL, hc, hd, he, hf, wM, wN, wO int64
	var wP, hg, hh, a1, a2, wQ, wR, wS, wT, wU, wV, wW, wX, hi, wY, wZ int64
	var w0, w1, w2, w3, w4, hj, hk, hl, hm, w5, w6, w7, w8, w9, xa, xb int64
	var xc, xd, xe, hn, ho, hp, hq, xf, xg, hr, hs, xh, xi, xj, xk, xl int64
	var xm int64
	var xn, ht, xo, xp, hu, hv, xq, hw, xr, xs, hx, hy, xt, hz, hA, g float64
	var xu, xv, xw, V, xx, hB, hC, xy, hD, hE, hF, hG, hH, hI, hJ, xz float64
	var xA, xB, xC, hK, hL, hM, hN, hO, hP, xD, xE, xF, xG, xH, xI, xJ float64
	var xK, hQ, hR, xL, xM, xN, xO, xP, xQ, xR, hS, hT, xS, xT, xU, hU float64
	var hV, xV, hW, xW, xX, hX, xY, xZ, x0, hY, x1, x2, x3, x4, x5, x6 float64
	var x7, x8, x9, ya, yb, yc, yd, ye, hZ, h0, yf, h1, yg, yh float64
	h2 = m.G0
	a = h2 - 9488
	m.G0 = a
	if 33030144 <= uint32(a+7408) {
		goto Z
	}
	h3 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h3-(a+7408)) < 131073 {
		goto Z
	}
	Fn8678(m, a+7408)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
Z:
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
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	W = Fn10114(m, l1, 1)
	b = m.M
	bN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	bO = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	bP = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c
	Fn9121(m, a+7392, a+5608, a+5592, a+5576)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = bQ
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = O
	bR = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = O
	bS = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = O
	Fn8869(m, a+7376, a+5560, a+5544, a+5528)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[117]))
	h = W + d
	xn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(h)+8)) = xn
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(bT)
	if uint32(base.I32_wrap_i64(bT)) < 3 {
		goto aC
	}
	Fn10056(m, W)
	b = m.M
aC:
	nG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = nH
	Fn10157(m, a+7344, a+5512, 127048, 4747056)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = nJ
	Fn10157(m, a+7328, a+5496, 622128, 4747128)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = nL
	Fn9920(m, a+7312, a+5480)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(b, _consts[124]))
	if ia != 0 {
		ht = float64(87744)
		goto aD
	}
	ib = Fn9340(m)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ht = base.F64_convert_i32_u(ib)
aD:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ht
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = bU
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = bU
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = nN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = t
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = nO
	Fn9128(m, a+7360, a+5464, a+5448, a+5432, a+5416)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	bV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bW
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = nP
	if base.I32_wrap_i64(bW) == 72 {
		goto aE
	}
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = nR
	Fn9115(m, a+9472, a+5400)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = bX
	Fn10116(m, a+5384)
	b = m.M
aE:
	ig = 0
	ih = *(*int32)(unsafe.Add(b, _consts[145]))
	xo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	a3 = base.I32_trunc_sat_f64_u(xo)
	aj = d + a3
	a4 = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	e = ig
c:
	ii = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if ii != 72 {
		goto aF
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(aj)))
	if a5 <= e {
		goto e
	}
	if uint32(a5) <= uint32(e) {
		goto f
	}
	ij = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	if uint32(ij) <= uint32(e) {
		goto f
	}
	ik = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+ik+e<<3)))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = y
g:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = cp
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = oF
	if base.I32_wrap_i64(cp) != 0 {
		goto aH
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = base.F64_convert_i32_u(a3)
	cq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = cq
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = oG
	Fn9424(m, a+7280, a+4920, e)
	b = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
aH:
	n = e + 1
h:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = ad
	Fn10157(m, a+9472, a+4904, 139696, 4747200)
	b = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = cr
	Fn5668(m, a+9472, a+4888)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	if 1 < uint64(ct+-1) {
		goto aI
	}
	hz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	hA = float64(0)
	if base.F64_gt(hz, hA)|base.F64_lt(hz, hA) != 1 {
		e = n
		goto c
	}
aJ:
	g = float64(0)
aK:
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = oK
	Fn10157(m, a+7248, a+4856, 622176, 4747272)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if i2 != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	xu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	i3 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(xu))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_convert_i32_u(i3)
aM:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = g
	cu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = cu
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	if oN != cu {
		goto aN
	}
	xv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if base.F64_lt(g, xv) == 0 {
		e = n
		goto c
	}
aO:
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = oT
	Fn10157(m, a+7200, a+4792, 622176, 4747344)
	b = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = g
	bc = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if bc != 72 {
		goto aP
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	v = base.I32_trunc_sat_f64_u(g)
aQ:
	if 2147483646 < uint32(v) {
		goto ab
	}
	if base.F64_ne(g, base.F64_convert_i32_u(v)) != 0 {
		goto ab
	}
	xw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	be = base.I32_trunc_sat_f64_u(xw)
	ao = d + be
	i8 = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(i8) <= uint32(v) {
		goto i
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(i9) <= uint32(v) {
		goto i
	}
	ja = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	C = *(*int64)(unsafe.Add(b, uint32(d+ja+v<<3)))
	if C == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(C) {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = C
j:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cw
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = pa
	if base.I32_wrap_i64(cw) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = base.F64_convert_i32_u(be)
	cx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = cx
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = pb
	Fn9424(m, a+7152, a+4680, v)
	b = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
aS:
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = pd
k:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = cy
	Fn10157(m, a+9472, a+4664, 3152, 4747416)
	b = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = cA
	Fn10157(m, a+7184, a+4648, 139696, 4747488)
	b = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = pf
	jh = Fn10129(m, a+4632, 98552, 18)
	b = m.M
	if jh != 0 {
		goto aT
	}
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = ph
	ji = Fn10129(m, a+4264, 98904, 14)
	b = m.M
	if ji != 0 {
		goto aU
	}
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = pj
	Fn10157(m, a+9472, a+424, 3152, 4756848)
	b = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aE
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = pk
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = P
	jk = *(*int32)(unsafe.Add(b, uint32(h)))
	V = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	cC = aE + -1
	if 3 < uint64(cC) {
		goto l
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aV
	}
	c2 = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(c2) {
		goto aW
	}
	c3 = c2
aX:
	aG = c3
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = aG
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p7
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = p9
	Fn9927(m, a+9472, 2, ih+7352, a+408, jk, a+392, a+376, 1, a+5752)
	b = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c4
	Fn9115(m, a+9472, a+360)
	b = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c6
	Fn10116(m, a+344)
	b = m.M
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = qb
	jJ = Fn9956(m, a+328, a+312, 0)
	b = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if jJ != 0 {
		goto aY
	}
aZ:
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = qd
	Fn9957(m, a+9472, a+296)
	b = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = qg
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = qh
	jM = Fn9958(m, a+280)
	b = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if jM == 0 {
		goto a0
	}
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = qj
	Fn9477(m, a+9472, a+264)
	b = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ql
a0:
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = qm
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = qo
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = qp
	Fn8778(m, a+5720, a+248)
	b = m.M
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	if 1 < uint64(c8+-1) {
		goto a1
	}
	hI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	hJ = float64(0)
	if base.F64_gt(hI, hJ)|base.F64_lt(hI, hJ) == 1 {
		goto ad
	}
ae:
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = qD
	Fn10157(m, a+9472, a+104, 183536, 4757064)
	b = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dh
	Fn10157(m, a+9472, a+88, 111736, 4757136)
	b = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dk
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = qE
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = qF
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dj
	Fn8754(m, a+9472, a+72, a+56)
	b = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = qH
a2:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = ag
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = qJ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ag
	jX = Fn9956(m, a+40, a+24, 0)
	b = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX == 0 {
		goto aZ
	}
aY:
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if qK != 0 {
		goto a3
	}
	xz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(xz) == 0 {
		goto b
	}
a3:
	Fn10117(m)
	b = m.M
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = qM
	Fn9116(m, a+9472, a+8)
	b = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
b:
	g = base.F64_add(g, float64(1))
	goto aK
a:
	return
f:
	co = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = co
	goto g
e:
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if nY != 0 {
		goto a4
	}
	xq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(xq) == 0 {
		goto a5
	}
a4:
	Fn10117(m)
	b = m.M
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = n0
	Fn9116(m, a+9472, a+5336)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
a5:
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = n2
	Fn8796(m, a+5688, a+5320)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	hw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[186])))
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187])))
	if b1 != 1 {
		goto a6
	}
	if base.F64_ne(hw, float64(0)) != 0 {
		goto m
	}
af:
	cn = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cn
	*(*int64)(unsafe.Add(b, uint32(l0))) = cn
	m.G0 = a + 9488
	return
aF:
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = nS
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = nT
	Fn9207(m, a+9472, a+5368)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = nV
	xp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	ak = d + base.I32_trunc_sat_f64_u(xp)
	im = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(im) < 3 {
		goto n
	}
	in = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(in) <= 2 {
		goto n
	}
	io = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+io)+16))
	if z == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(z) {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = z
o:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	if 1 < uint64(b0+-1) {
		goto a8
	}
	hu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	hv = float64(0)
	if base.F64_gt(hu, hv)|base.F64_lt(hu, hv) != 1 {
		n = e
		goto h
	}
	goto e
aG:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
n:
	bZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = bZ
	goto o
a7:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto o
a8:
	if b0 == 0 {
		n = e
		goto h
	}
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = nX
	ip = Fn10003(m, a+5352)
	b = m.M
	if ip == 0 {
		n = e
		goto h
	}
	goto e
m:
	n3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = n4
	Fn10157(m, a+9472, a+5304, 127048, 4757208)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = b2
	Fn10157(m, a+9472, a+5288, 622128, 4757280)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = b4
	Fn9920(m, a+9472, a+5272)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = b6
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = n5
	b7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = b7
	a6 = 0
	b8 = b6 & 4294967295
	if b8 == 72 {
		al = a6
		goto a9
	}
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = n7
	Fn9115(m, a+7296, a+5256)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = n9
	Fn10116(m, a+5240)
	b = m.M
	xr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	al = base.I32_trunc_sat_f64_u(xr)
a9:
	am = d + al
	a7 = *(*int32)(unsafe.Add(b, _consts[145]))
	xs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	a8 = base.I32_trunc_sat_f64_u(xs)
	an = d + a8
	r = a6
ba:
	if b8 != 72 {
		goto bb
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(an)))
	if a9 <= r {
		goto p
	}
	if uint32(a9) <= uint32(r) {
		goto q
	}
	iw = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(iw) <= uint32(r) {
		goto q
	}
	ix = *(*int32)(unsafe.Add(b, uint32(an)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+ix+r<<3)))
	if A == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(A) {
		goto bc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = A
r:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = aC
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = oy
	if base.I32_wrap_i64(aC) != 0 {
		cj = aC
		goto bd
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = base.F64_convert_i32_u(a8)
	ch = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = ch
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = oz
	Fn9424(m, a+9472, a+4984, r)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ci
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = oA
	cj = ci
bd:
	ba = r + 1
	aD = cj
	bb = a + 7248
be:
	xt = *(*float64)(unsafe.Add(b, uint32(bb)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = xt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = aD
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = oB
	Fn10157(m, a+9472, a+4968, 622176, 4757424)
	b = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = ck
	iV = Fn10113(m, a7+8157, W)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(iV)
	cm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = cm
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = oE
	Fn5667(m, a+9472, a+4952, a+4936)
	b = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	r = ba
	goto ba
a6:
	if base.I32_wrap_i64(b1) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto af
	}
	goto m
q:
	cg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = cg
	goto r
p:
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if oh != 0 {
		goto bf
	}
	if al == 0 {
		goto bg
	}
bf:
	Fn10117(m)
	b = m.M
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = oi
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = oj
	Fn9116(m, a+9472, a+5192)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
bg:
	ok = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ol
	Fn10157(m, a+9472, a+5176, 127048, 4757712)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = aB
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = cb
	iF = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = aB
	Fn5003(m, a+9472, iF, a+5160)
	b = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if base.I32_wrap_i64(aB) == 0 {
		goto bh
	}
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = op
	Fn9166(m, a+9456, a+5144, 622128, a+5128, 4647840, 1)
	b = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = oq
	or = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = or
	Fn10157(m, a+9472, a+5112, 127048, 4757784)
	b = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = cd
	iJ = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = cc
	Fn5746(m, a+9472, iJ, a+5096)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	os = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = os
	ot = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = ot
	Fn10157(m, a+9472, a+5080, 127048, 4757856)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = cf
	iM = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = ce
	Fn5747(m, a+9472, iM, a+5064)
	b = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	if iO == 6 {
		goto bi
	}
	iP = Fn10113(m, a7+7657, W)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = base.F64_convert_i32_u(iP)
bi:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = u
	iQ = *(*int32)(unsafe.Add(b, uint32(h)))
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = ov
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = u
	ow = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = ox
	Fn5550(m, a+9472, a+5048, iQ, a+5032, a+5016, a+5000)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto af
bb:
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = ob
	Fn9207(m, a+9472, a+5224)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = od
	iz = *(*int32)(unsafe.Add(b, uint32(am)))
	if uint32(iz) < 3 {
		goto s
	}
	iA = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if uint32(iA) <= 2 {
		goto s
	}
	iB = *(*int32)(unsafe.Add(b, uint32(am)+4))
	B = *(*int64)(unsafe.Add(b, uint32(d+iB)+16))
	if B == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(B) {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = B
t:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	if 1 < uint64(ca+-1) {
		goto bk
	}
	hx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	hy = float64(0)
	if base.F64_gt(hx, hy)|base.F64_lt(hx, hy) != 1 {
		goto u
	}
	goto p
bc:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto r
s:
	b9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = b9
	goto t
bj:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto t
u:
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	ba = r
	aD = og
	bb = a + 6752
	goto be
bk:
	if ca == 0 {
		goto u
	}
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = of
	iC = Fn10003(m, a+5208)
	b = m.M
	if iC != 0 {
		goto p
	}
	goto u
bh:
	Fn10017(m, 42, 96824)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if ct == 0 {
		e = n
		goto c
	}
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = oI
	i0 = Fn10003(m, a+4872)
	b = m.M
	if i0 == 0 {
		e = n
		goto c
	}
	goto aJ
aL:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = oM
	Fn9872(m, a+7232, a+4840)
	b = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto aM
aN:
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = oR
	i5 = Fn10149(m, a+4824, a+4808)
	b = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if i5 != -1 {
		e = n
		goto c
	}
	goto aO
i:
	cv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = cv
	goto j
aP:
	if bc&-129 != 67 {
		goto bl
	}
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = o1
	Fn9060(m, a+9472, a+4744, a+4728)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = o3
	goto k
aa:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bm
	}
	bd = 0
bn:
	v = bd
	goto aQ
bm:
	bd = -1
	goto bn
ab:
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = oX
	Fn9878(m, a+7168, a+4712, a+4696)
	b = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto k
aR:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto j
bl:
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = o6
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = o7
	Fn9878(m, a+9472, a+4776, a+4760)
	b = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = o9
	goto k
v:
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = xb
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = xc
	Fn10157(m, a+7104, a+4376, 594632, 4748064)
	b = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = xd
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = xe
	Fn10157(m, a+9472, a+4360, 183536, 4748136)
	b = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = hn
	Fn10157(m, a+9472, a+4344, 111736, 4748208)
	b = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hp
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = xf
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = xg
	Fn10157(m, a+9472, a+4328, 3152, 4748280)
	b = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = hs
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = xh
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = xj
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = xk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = hr
	Fn8759(m, a+9472, a+4312, a+4296, a+4280)
	b = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = xl
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = xm
	goto b
ag:
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = qU
	j5 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if j5 != 0 {
		goto bo
	}
	xA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(xA) == 0 {
		goto b
	}
bo:
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = qW
	Fn10157(m, a+9472, a+3928, 597000, 4749072)
	b = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dt
	Fn10157(m, a+9472, a+3912, 596928, 4749144)
	b = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = dv
	Fn10157(m, a+9472, a+3896, 135176, 4749216)
	b = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = dx
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = qX
	if base.I32_wrap_i64(dx) != 72 {
		goto bp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	xB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	j9 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(xB))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(j9)
bq:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = 0
	dy = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = dy
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if q2 != dy {
		goto br
	}
	xC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if base.F64_gt(xC, float64(0)) == 0 {
		goto ah
	}
	goto b
w:
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = qO
	Fn10157(m, a+9472, a+4024, 3152, 4748784)
	b = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = dl
	Fn10157(m, a+9472, a+4008, 129200, 4748856)
	b = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = dn
	Fn10157(m, a+9472, a+3992, 183536, 4748928)
	b = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dp
	Fn10157(m, a+9472, a+3976, 111736, 4749000)
	b = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ds
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = qQ
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dr
	Fn8757(m, a+9472, a+3960, a+3944)
	b = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = qS
	goto ag
l:
	aG = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto ac
aV:
	if base.F64_ge(V, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto l
	}
bs:
	p3 = Fn9997(m, V)
	b = m.M
	aG = p3
	goto ac
aU:
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = pK
	Fn10157(m, a+9472, a+4248, 3152, 4748352)
	b = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = cM
	Fn10157(m, a+9472, a+4232, 459608, 4748424)
	b = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cO
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = pL
	if base.I32_wrap_i64(cO) != 72 {
		goto bt
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 1
	xy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	jy = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(xy))))
	hD = base.F64_convert_i32_u(jy)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = hD
	hF = hD
bu:
	if base.F64_eq(hF, float64(0)) != 0 {
		goto ai
	}
	goto b
aT:
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = pm
	Fn10157(m, a+9472, a+4616, 594632, 4747560)
	b = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = cD
	Fn10157(m, a+9472, a+4600, 183536, 4747632)
	b = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = cF
	Fn10157(m, a+7136, a+4584, 368, 4747704)
	b = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if jo != 7 {
		goto b
	}
	xx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(xx) != 0 {
		goto b
	}
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = po
	Fn8778(m, a+6464, a+4568)
	b = m.M
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if 1 < uint64(cH+-1) {
		goto bv
	}
	hB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	hC = float64(0)
	if base.F64_gt(hB, hC)|base.F64_lt(hB, hC) != 1 {
		goto v
	}
bw:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cJ
	cK = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = cK
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = cL
	Fn9303(m, a+7088, a+4536, a+4520, 1512546099)
	b = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = ps
	Fn10157(m, a+7072, a+4504, 594632, 4747776)
	b = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = pu
	Fn10157(m, a+7056, a+4488, 183536, 4747848)
	b = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = pw
	Fn10157(m, a+7040, a+4472, 111736, 4747920)
	b = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = pA
	Fn10157(m, a+7008, a+4456, 3152, 4747992)
	b = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = pI
	Fn9876(m, a+7120, a+4440, a+4424, a+4408, a+4392)
	b = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto b
bv:
	if cH == 0 {
		goto v
	}
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = pq
	jp = Fn10003(m, a+4552)
	b = m.M
	if jp == 0 {
		goto v
	}
	goto bw
ai:
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = pQ
	Fn8778(m, a+6432, a+4200)
	b = m.M
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	if 1 < uint64(cP+-1) {
		goto bx
	}
	hG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	hH = float64(0)
	if base.F64_gt(hG, hH)|base.F64_lt(hG, hH) == 1 {
		goto aj
	}
	goto w
by:
	if base.I32_wrap_i64(aF) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(hE) != 0 {
		goto b
	}
	goto ai
bt:
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = pN
	Fn9872(m, a+9472, a+4216)
	b = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aF
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pO
	hE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if aF != 1 {
		goto by
	}
	hF = hE
	goto bu
aj:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cR
	cS = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = cS
	cT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = cT
	Fn9303(m, a+9472, a+4168, a+4152, -1892672149)
	b = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = pV
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = pW
	Fn10157(m, a+9472, a+4136, 3152, 4748496)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = cU
	Fn10157(m, a+9472, a+4120, 129200, 4748568)
	b = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = cW
	Fn10157(m, a+9472, a+4104, 183536, 4748640)
	b = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = cY
	Fn10157(m, a+9472, a+4088, 111736, 4748712)
	b = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c1
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = p0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c0
	Fn9870(m, a+9472, a+4072, a+4056, a+4040)
	b = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = p2
	goto ag
bx:
	if cP == 0 {
		goto w
	}
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = pS
	jA = Fn10003(m, a+4184)
	b = m.M
	if jA == 0 {
		goto w
	}
	goto aj
aW:
	c3 = 9221120237041090560
	goto aX
ad:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = da
	db = 4683253780035141632
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = db
	dc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dc
	Fn9303(m, a+9472, a+216, a+200, 310556291)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = qu
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = qv
	Fn10157(m, a+9472, a+184, 183536, 4756920)
	b = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dd
	Fn10157(m, a+9472, a+168, 111736, 4756992)
	b = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = dg
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = qw
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = qy
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = qz
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = df
	Fn9870(m, a+9472, a+152, a+136, a+120)
	b = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = qA
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = qB
	goto a2
a1:
	if c8 == 0 {
		goto ae
	}
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = qq
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = qr
	jP = Fn10003(m, a+232)
	b = m.M
	if jP == 0 {
		goto ae
	}
	goto ad
bp:
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = qZ
	Fn9872(m, a+9472, a+3880)
	b = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = q1
	goto bq
ah:
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = q8
	Fn10157(m, a+9472, a+3832, 597000, 4749288)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = dz
	Fn10157(m, a+9472, a+3816, 596928, 4749360)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = dB
	Fn10157(m, a+9472, a+3800, 135208, 4749432)
	b = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aH
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = q9
	if 1 < uint64(aH+-1) {
		goto bz
	}
	hK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	hL = float64(0)
	if base.F64_gt(hK, hL)|base.F64_lt(hK, hL) != 1 {
		goto x
	}
	goto b
br:
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = q6
	kb = Fn10149(m, a+3864, a+3848)
	b = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb == 1 {
		goto b
	}
	goto ah
x:
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = rd
	Fn10157(m, a+9472, a+3768, 597000, 4749504)
	b = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = dD
	Fn10157(m, a+9472, a+3752, 596928, 4749576)
	b = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = dF
	Fn10157(m, a+9472, a+3736, 135192, 4749648)
	b = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aI
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = re
	if 1 < uint64(aI+-1) {
		goto bA
	}
	hM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	hN = float64(0)
	if base.F64_gt(hM, hN)|base.F64_lt(hM, hN) != 1 {
		goto y
	}
	goto b
bz:
	if aH == 0 {
		goto x
	}
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = rb
	kg = Fn10003(m, a+3784)
	b = m.M
	if kg != 0 {
		goto b
	}
	goto x
y:
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ri
	Fn8778(m, a+6400, a+3704)
	b = m.M
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	if 1 < uint64(dH+-1) {
		goto bB
	}
	hO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	hP = float64(0)
	if base.F64_gt(hO, hP)|base.F64_lt(hO, hP) == 1 {
		goto ak
	}
al:
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = rw
	Fn10157(m, a+9472, a+3528, 3152, 4750008)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = dU
	Fn10157(m, a+9472, a+3512, 129200, 4750080)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = dW
	Fn10157(m, a+9472, a+3496, 183536, 4750152)
	b = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = dY
	Fn10157(m, a+9472, a+3480, 111736, 4750224)
	b = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = d1
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = ry
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = d0
	Fn8871(m, a+9472, a+3464, a+3448)
	b = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = rA
bC:
	rB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = rC
	Fn10157(m, a+9472, a+3432, 316048, 4750296)
	b = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = d2
	Fn10157(m, a+9472, a+3416, 633880, 4750368)
	b = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aJ
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = rD
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = rE
	Fn10157(m, a+9472, a+3400, 622176, 4750440)
	b = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_add(g, float64(1))
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = d5
	d6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = d4
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = rF
	Fn9877(m, a+9472, a+3384, a+3368)
	b = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = rG
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = rI
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = rJ
	Fn10157(m, a+9472, a+3352, 139696, 4750512)
	b = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = d7
	d9 = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = d9
	ea = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = ea
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = Q
	eb = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = Q
	Fn8869(m, a+9472, a+3336, a+3320, a+3304)
	b = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = rK
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = rL
	ec = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = ec
	ed = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = ed
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = R
	ee = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = R
	Fn8869(m, a+9472, a+3288, a+3272, a+3256)
	b = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = rM
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = rP
	Fn10157(m, a+9472, a+3240, 622144, 4750584)
	b = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ef
	bf = 6
	Fn9120(m, a+9472, bf)
	b = m.M
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = rQ
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = rR
	xD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	f = d + base.I32_trunc_sat_f64_u(xD)
	xE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = xE
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(rS)
	xF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = xF
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(rT)
	xG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = xG
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(rU)
	xH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(f)+48)) = xH
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(rV)
	xI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(f)+56)) = xI
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(f)+20)) = uint8(rW)
	xJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(f)+64)) = xJ
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*uint8)(unsafe.Add(b, uint32(f)+21)) = uint8(rX)
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[359])))
	if bg != 0 {
		goto bD
	}
	kF = Fn10115(m, 633896)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = base.F64_convert_i32_u(kF)
	eh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = eh
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = rZ
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = r0
	Fn9394(m, a+9472, a+3224, 2385888, a+3208)
	b = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
bE:
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = r1
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = r4
	Fn10157(m, a+9472, a+3192, 127048, 4750656)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ei
	Fn10157(m, a+9472, a+3176, 622128, 4750728)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ek
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = r5
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = r6
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = r8
	Fn9901(m, a+9472, a+3160, a+3144, a+3128)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = sa
	Fn10157(m, a+9472, a+3112, 622176, 4750800)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aL
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = em
	bh = base.I32_wrap_i64(aL)
	if bh != 72 {
		goto bF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = g
	xK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(xK))
	en = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = en
	eo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = eo
	ep = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = ep
	eq = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = eq
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = sc
	Fn9083(m, a+9472, a+3064, a+3048, a+3032)
	b = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	ap = a + 7120
bG:
	sj = *(*int64)(unsafe.Add(b, uint32(ap)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = sj
	sk = *(*int64)(unsafe.Add(b, uint32(ap)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = sk
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = sm
	Fn10157(m, a+9472, a+3016, 597000, 4751520)
	b = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = es
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = er
	Fn10157(m, a+9472, a+3000, 596928, 4751592)
	b = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = et
	Fn5672(m, a+9472, a+2984)
	b = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	if 1 < uint64(ev+-1) {
		goto bH
	}
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	hR = float64(0)
	if base.F64_gt(hQ, hR)|base.F64_lt(hQ, hR) == 1 {
		goto am
	}
an:
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = u5
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = u6
	Fn10157(m, a+9472, a+1512, 597000, 4754256)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f6
	Fn10157(m, a+9472, a+1496, 596928, 4754328)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = f8
	Fn10157(m, a+9472, a+1480, 127048, 4754400)
	b = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ga
	Fn10157(m, a+9472, a+1464, 622488, 4754472)
	b = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = gc
	ge = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = ge
	gf = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = gf
	mz = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gf
	Fn3492(m, a+9472, mz, a+1448)
	b = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = u7
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = u8
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = va
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = vb
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = vc
	Fn10157(m, a+9472, a+1432, 622144, 4754544)
	b = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gg
	Fn10157(m, a+9472, a+1416, 128032, 4754616)
	b = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = gi
	bD = 5
	Fn9120(m, a+9472, bD)
	b = m.M
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = ve
	x7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	l = d + base.I32_trunc_sat_f64_u(x7)
	x8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(l)+24)) = x8
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(vf)
	x9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = x9
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = 4683786218540892160
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(vg)
	mD = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(mD)
	ya = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(l)+48)) = ya
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*uint8)(unsafe.Add(b, uint32(l)+19)) = uint8(vh)
	yb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(b, uint32(l)+56)) = yb
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(b, uint32(l)+20)) = uint8(vi)
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bD)
	bE = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[368])))
	if bE != 0 {
		goto bI
	}
	mE = Fn10115(m, 634168)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = base.F64_convert_i32_u(mE)
	gk = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gk
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = vl
	Fn9394(m, a+9472, a+1400, 2386248, a+1384)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
bJ:
	mG = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if mG == 0 {
		goto bK
	}
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = vm
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = vn
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = vo
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = vp
	Fn9166(m, a+9472, a+1368, 622144, a+1352, 4754688, 1)
	b = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = vq
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = vs
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = vt
	Fn10157(m, a+9472, a+1336, 594632, 4754760)
	b = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = gl
	vu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = vu
	vv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = vv
	Fn10157(m, a+9472, a+1320, 316048, 4755120)
	b = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = gp
	mK = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gn
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = vw
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = vx
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = vy
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = vz
	Fn5673(m, a+9472, mK, a+1304, a+1288, a+1272)
	b = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = vA
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = vB
	Fn10157(m, a+9472, a+1256, 183536, 4755192)
	b = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gq
	Fn10157(m, a+9472, a+1240, 368, 4755264)
	b = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aU
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = vC
	if aU == 0 {
		goto bL
	}
	if aU != 7 {
		goto ao
	}
	yc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if base.I32_trunc_sat_f64_u(yc) != 0 {
		goto ao
	}
bL:
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = vD
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = vE
	Fn10157(m, a+9472, a+1224, 183536, 4755336)
	b = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gt
	mP = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gs
	Fn5680(m, a+9472, mP, a+1208)
	b = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
ao:
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = vF
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = vG
	Fn10157(m, a+9472, a+1192, 597000, 4755408)
	b = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gu
	Fn10157(m, a+9472, a+1176, 596928, 4755480)
	b = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gw
	Fn10157(m, a+9472, a+1160, 127048, 4755552)
	b = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gy
	Fn10157(m, a+9472, a+1144, 622128, 4755624)
	b = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aV
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gA
	gB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = gA
	gC = aV & 4294967295
	if gC == 72 {
		goto bM
	}
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = vH
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = vI
	Fn9115(m, a+9472, a+1128)
	b = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gD
	Fn10116(m, a+1112)
	b = m.M
bM:
	yd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	bF = base.I32_trunc_sat_f64_u(yd)
	ax = d + bF
	p = 0
bN:
	if gC != 72 {
		goto bO
	}
	bG = *(*int32)(unsafe.Add(b, uint32(ax)))
	if bG <= p {
		goto z
	}
	if uint32(bG) <= uint32(p) {
		goto A
	}
	mW = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if uint32(mW) <= uint32(p) {
		goto A
	}
	mX = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	J = *(*int64)(unsafe.Add(b, uint32(d+mX+p<<3)))
	if J == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(J) {
		goto bP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = J
B:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = gI
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = vS
	if base.I32_wrap_i64(gI) != 0 {
		goto bQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = base.F64_convert_i32_u(bF)
	gJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gJ
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = vT
	Fn9424(m, a+9472, a+872, p)
	b = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = vU
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = vV
bQ:
	T = a + 7008
	aa = p + 1
C:
	gK = *(*int64)(unsafe.Add(b, uint32(T)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = gK
	aW = *(*int64)(unsafe.Add(b, uint32(T)+8))
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = aW
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	x = base.I32_wrap_i64(aW)
	if uint32(x+-80) < 12 {
		aZ = aX
		goto ap
	}
	gL = 0
	if x == 72 {
		ai = gL
		goto aq
	}
	if x == 195 {
		ai = gL
		goto aq
	}
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = vW
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = vX
	Fn9115(m, a+9472, a+856)
	b = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gM
	Fn10116(m, a+840)
	b = m.M
	yg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	bI = base.I32_trunc_sat_f64_u(yg)
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	gO = aY & 4294967295
	if gO != 0 {
		goto ar
	}
	if bI != 0 {
		goto ar
	}
	ai = aY
aq:
	if x != 72 {
		aZ = ai
		goto ap
	}
	bJ = base.I32_trunc_sat_f64_u(h1)
	az = d + bJ
	m6 = *(*int32)(unsafe.Add(b, uint32(az)))
	if m6 == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(b, uint32(az)+8))
	if m7 == 0 {
		goto D
	}
	m8 = *(*int32)(unsafe.Add(b, uint32(az)+4))
	L = *(*int64)(unsafe.Add(b, uint32(d+m8)))
	if L == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(L) {
		goto bR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = L
E:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = gW
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = wc
	if base.I32_wrap_i64(gW) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = base.F64_convert_i32_u(bJ)
	gX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gX
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = wd
	Fn9424(m, a+9472, a+824, 0)
	b = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = we
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = wf
bS:
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = wg
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = wh
	a0 = ai
as:
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = gY
	if x != 72 {
		goto bT
	}
	bK = base.I32_trunc_sat_f64_u(h1)
	aA = d + bK
	ne = *(*int32)(unsafe.Add(b, uint32(aA)))
	if uint32(ne) < 2 {
		goto F
	}
	nf = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(nf) <= 1 {
		goto F
	}
	ng = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	N = *(*int64)(unsafe.Add(b, uint32(d+ng)+8))
	if N == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(N) {
		goto bU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = N
G:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = g5
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = wq
	if base.I32_wrap_i64(g5) != 0 {
		goto bV
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = base.F64_convert_i32_u(bK)
	g6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = g6
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = wr
	Fn9424(m, a+9472, a+648, 1)
	b = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = ws
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = wt
bV:
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = wu
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = wv
at:
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = ww
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = wx
	bL = 0
	g7 = a0
bW:
	if g7 != 0 {
		goto bX
	}
	if bL == 0 {
		goto bY
	}
bX:
	Fn10117(m)
	b = m.M
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = wy
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = wz
	Fn9116(m, a+9472, a+632)
	b = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
bY:
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = wA
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = wB
	Fn10157(m, a+9472, a+616, 622760, 4755696)
	b = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = g8
	Fn9908(m, a+9472, a+600)
	b = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = wC
	wD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = wD
	Fn10157(m, a+9472, a+584, 316048, 4756560)
	b = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = hb
	no = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ha
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = wE
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = wF
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = wG
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = wH
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = wI
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = wJ
	Fn5674(m, a+9472, no, a+568, a+552, a+536, a+520)
	b = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	wK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = wK
	wL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = wL
	Fn10157(m, a+9472, a+504, 127048, 4756632)
	b = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hc
	Fn10157(m, a+9472, a+488, 622128, 4756704)
	b = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = he
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = wM
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = wN
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = wO
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = wP
	Fn9901(m, a+9472, a+472, a+456, a+440)
	b = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	p = aa
	goto bN
bA:
	if aI == 0 {
		goto y
	}
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = rg
	kk = Fn10003(m, a+3720)
	b = m.M
	if kk != 0 {
		goto b
	}
	goto y
ak:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dJ
	dK = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = dK
	dL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = dL
	Fn9303(m, a+9472, a+3672, a+3656, -130334799)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = ro
	Fn10157(m, a+9472, a+3640, 3152, 4749720)
	b = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = dM
	Fn10157(m, a+9472, a+3624, 129200, 4749792)
	b = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = dO
	Fn10157(m, a+9472, a+3608, 183536, 4749864)
	b = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = dQ
	Fn10157(m, a+9472, a+3592, 111736, 4749936)
	b = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dT
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = rr
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = rs
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = dS
	Fn9870(m, a+9472, a+3576, a+3560, a+3544)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ru
	goto bC
bB:
	if dH == 0 {
		goto al
	}
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = rk
	kl = Fn10003(m, a+3688)
	b = m.M
	if kl == 0 {
		goto al
	}
	goto ak
bD:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(bg)
	goto bE
d:
	nu = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if nu != 72 {
		goto bZ
	}
	yh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	nv = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(yh))+12))
	if nv == 0 {
		goto b0
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hg
	Fn10157(m, a+9472, a+984, 111680, 4756776)
	b = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = a1
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = wQ
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = wR
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = wS
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = wT
	Fn9870(m, a+9472, a+968, a+952, a+936)
	b = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = wV
b1:
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = w3
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = w4
	e = n
	goto c
b2:
	Fn10017(m, 42, 96824)
	b = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = g
	if bh == 0 {
		goto b2
	}
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = se
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = sg
	Fn9166(m, a+9472, a+3096, 352, a+3080, 4750872, 1)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = si
	ap = a + 7104
	goto bG
am:
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = sp
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = sq
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = sr
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ss
	Fn10157(m, a+9472, a+2952, 597000, 4751664)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ew
	Fn10157(m, a+9472, a+2936, 596928, 4751736)
	b = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ey
	Fn10157(m, a+9472, a+2920, 127048, 4751808)
	b = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = eA
	Fn10157(m, a+9472, a+2904, 622488, 4751880)
	b = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eC
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = st
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = su
	Fn10157(m, a+9472, a+2888, 622144, 4751952)
	b = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = eE
	Fn10157(m, a+7024, a+2872, 111736, 4752024)
	b = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = sy
	Fn10157(m, a+6944, a+2856, 622144, 4752096)
	b = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = sz
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = sA
	Fn10157(m, a+6928, a+2840, 128032, 4752168)
	b = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = sB
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = sC
	bi = 5
	Fn9120(m, a+6896, bi)
	b = m.M
	xL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	i = d + base.I32_trunc_sat_f64_u(xL)
	bj = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(bj)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4686656218767294464
	xM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = xM
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(sD)
	xN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = xN
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(sE)
	xO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(i)+48)) = xO
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(b, uint32(i)+19)) = uint8(sF)
	*(*uint8)(unsafe.Add(b, uint32(i)+20)) = uint8(bj)
	*(*int64)(unsafe.Add(b, uint32(i)+56)) = 4693384474015039488
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bi)
	bk = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[379])))
	if bk != 0 {
		goto b3
	}
	kZ = Fn10115(m, 633960)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = base.F64_convert_i32_u(kZ)
	eG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = eG
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = sI
	Fn9394(m, a+9472, a+2824, 2385960, a+2808)
	b = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
b4:
	k1 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if k1 == 0 {
		goto b5
	}
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = sJ
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = sL
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = sM
	Fn9166(m, a+6880, a+2792, 622144, a+2776, 4752240, 1)
	b = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = sO
	Fn10157(m, a+9472, a+2760, 597000, 4752312)
	b = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = eH
	Fn10157(m, a+9472, a+2744, 596928, 4752384)
	b = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = eJ
	Fn10157(m, a+9472, a+2728, 127048, 4752456)
	b = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = eL
	Fn10157(m, a+9472, a+2712, 622128, 4752528)
	b = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = eN
	Fn9920(m, a+9472, a+2696)
	b = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = eP
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = sP
	eQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eQ
	eR = eP & 4294967295
	if eR == 72 {
		goto b6
	}
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = sR
	Fn9115(m, a+9472, a+2680)
	b = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = eS
	Fn10116(m, a+2664)
	b = m.M
b6:
	xP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	bl = base.I32_trunc_sat_f64_u(xP)
	aq = d + bl
	q = 0
au:
	if eR != 72 {
		goto b7
	}
	bm = *(*int32)(unsafe.Add(b, uint32(aq)))
	if bm <= q {
		goto H
	}
	if uint32(bm) <= uint32(q) {
		goto I
	}
	k9 = *(*int32)(unsafe.Add(b, uint32(aq)+8))
	if uint32(k9) <= uint32(q) {
		goto I
	}
	la = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	D = *(*int64)(unsafe.Add(b, uint32(d+la+q<<3)))
	if D == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(D) {
		goto b8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = D
J:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = fH
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = tZ
	if base.I32_wrap_i64(fH) != 0 {
		goto b9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = base.F64_convert_i32_u(bl)
	fI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fI
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = t0
	Fn9424(m, a+9472, a+2088, q)
	b = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = t1
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = t2
b9:
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = t3
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = t4
	aw = q + 1
ca:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aS
	Fn10157(m, a+9472, a+2072, 622144, 4752600)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fJ
	Fn10157(m, a+9472, a+2056, 139696, 4752672)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fL
	lT = Fn10129(m, a+2040, 5712, 6)
	b = m.M
	if lT == 0 {
		q = aw
		goto au
	}
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = t6
	Fn10157(m, a+9472, a+2024, 622176, 4752744)
	b = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = U
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = fN
	if U == 0 {
		goto av
	}
	xX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	bu = base.I32_trunc_sat_f64_u(xX)
	if U != 7 {
		goto cb
	}
	if bu == 0 {
		goto av
	}
cb:
	fO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = fO
	fP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = fP
	lV = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fP
	Fn3492(m, a+9472, lV, a+2008)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = t7
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ua
	Fn10157(m, a+9472, a+1992, 622144, 4752816)
	b = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fQ
	Fn10157(m, a+9472, a+1976, 128032, 4752888)
	b = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = fS
	hX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = hX
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ub
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = uc
	Fn10157(m, a+9472, a+1960, 594632, 4752960)
	b = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ud
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	xY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	Fn10157(m, a+6832, a+1944, 622144, 4753032)
	b = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = uh
	Fn10157(m, a+9472, a+1928, 128032, 4753104)
	b = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = uj
	xZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	Fn10157(m, a+6816, a+1912, 622144, 4753176)
	b = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ul
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = um
	Fn10157(m, a+9472, a+1896, 3152, 4753248)
	b = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	x0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	bv = 3
	Fn9120(m, a+6800, bv)
	b = m.M
	hY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	s = d + base.I32_trunc_sat_f64_u(hY)
	*(*uint8)(unsafe.Add(b, uint32(s)+17)) = uint8(uk)
	l7 = 195
	*(*uint8)(unsafe.Add(b, uint32(s)+16)) = uint8(l7)
	*(*uint8)(unsafe.Add(b, uint32(s)+18)) = uint8(un)
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = 4693353069214171136
	*(*float64)(unsafe.Add(b, uint32(s)+32)) = xZ
	*(*float64)(unsafe.Add(b, uint32(s)+40)) = x0
	*(*uint16)(unsafe.Add(b, uint32(s))) = uint16(bv)
	bw = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[386])))
	if bw != 0 {
		goto cc
	}
	l8 = Fn10115(m, 634016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = base.F64_convert_i32_u(l8)
	fT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fT
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = up
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = uq
	Fn9394(m, a+9472, a+1880, 2386032, a+1864)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
cd:
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	bx = 5
	Fn9120(m, a+6784, bx)
	b = m.M
	x1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	j = d + base.I32_trunc_sat_f64_u(x1)
	x2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = x2
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(b, uint32(j)+19)) = uint8(ur)
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(us)
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(fS)
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(uf)
	ma = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+20)) = uint8(ma)
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = hX
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = xY
	*(*float64)(unsafe.Add(b, uint32(j)+48)) = hY
	*(*int64)(unsafe.Add(b, uint32(j)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(bx)
	by = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[389])))
	if by != 0 {
		goto ce
	}
	mb = Fn10115(m, 634056)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = base.F64_convert_i32_u(mb)
	fU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fU
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = uu
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = uv
	Fn9394(m, a+9472, a+1848, 2386104, a+1832)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
cf:
	if base.I32_wrap_i64(U) != 72 {
		goto cg
	}
	md = *(*int32)(unsafe.Add(b, uint32(d+bu)+12))
	if md == 0 {
		goto ch
	}
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = uw
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ux
	Fn10157(m, a+6768, a+1752, 111680, 4753320)
	b = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fV
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = uy
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = uz
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = uA
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = uB
	Fn9870(m, a+9472, a+1736, a+1720, a+1704)
	b = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
aw:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = f1
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = uO
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f1
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = f0
	Fn10157(m, a+9472, a+1640, 622144, 4753392)
	b = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f2
	Fn10157(m, a+9472, a+1624, 111736, 4753464)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = f4
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = uP
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = uR
	x3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	Fn10157(m, a+6848, a+1608, 622144, 4753536)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = uS
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = uT
	Fn10157(m, a+9472, a+1592, 128032, 4753608)
	b = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	x4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	bA = 5
	Fn9120(m, a+9472, bA)
	b = m.M
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = uV
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = uW
	x5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	k = d + base.I32_trunc_sat_f64_u(x5)
	bB = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(bB)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4686656218767294464
	x6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = x6
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(b, uint32(k)+19)) = uint8(uU)
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(uX)
	*(*uint8)(unsafe.Add(b, uint32(k)+18)) = uint8(f4)
	*(*uint8)(unsafe.Add(b, uint32(k)+20)) = uint8(bB)
	*(*float64)(unsafe.Add(b, uint32(k)+40)) = x3
	*(*float64)(unsafe.Add(b, uint32(k)+48)) = x4
	*(*int64)(unsafe.Add(b, uint32(k)+56)) = 4693384474015039488
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(bA)
	bC = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[392])))
	if bC != 0 {
		goto ci
	}
	mn = Fn10115(m, 634112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = base.F64_convert_i32_u(mn)
	f5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = f5
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = uY
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = uZ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = u0
	Fn9394(m, a+9472, a+1576, 2386176, a+1560)
	b = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
cj:
	mp = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	if mp == 0 {
		goto ck
	}
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = u1
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = u2
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = u3
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = u4
	Fn9166(m, a+9472, a+1544, 622144, a+1528, 4753680, 1)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	q = aw
	goto au
bH:
	if ev == 0 {
		goto an
	}
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = so
	kQ = Fn10003(m, a+2968)
	b = m.M
	if kQ == 0 {
		goto an
	}
	goto am
b3:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(bk)
	goto b4
b5:
	Fn10017(m, 42, 96824)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn10017(m, 42, 96824)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn10017(m, 42, 97192)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fG
	goto J
H:
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if sX != 0 {
		goto cm
	}
	xS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	if base.I32_trunc_sat_f64_u(xS) == 0 {
		goto cn
	}
cm:
	Fn10117(m)
	b = m.M
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = sY
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = sZ
	Fn9116(m, a+9472, a+2616)
	b = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
cn:
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = s1
	Fn10157(m, a+9472, a+2600, 597000, 4753752)
	b = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = eW
	Fn10157(m, a+9472, a+2584, 596928, 4753824)
	b = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eY
	Fn10157(m, a+9472, a+2568, 127048, 4753896)
	b = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = e0
	Fn10157(m, a+9472, a+2552, 622128, 4753968)
	b = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aM
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = e2
	e3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = e2
	e4 = aM & 4294967295
	if e4 == 72 {
		goto co
	}
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = s3
	Fn9115(m, a+9472, a+2536)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = e5
	Fn10116(m, a+2520)
	b = m.M
co:
	xT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	bn = base.I32_trunc_sat_f64_u(xT)
	as = d + bn
	o = 0
cp:
	if e4 != 72 {
		goto cq
	}
	bo = *(*int32)(unsafe.Add(b, uint32(as)))
	if bo <= o {
		goto K
	}
	if uint32(bo) <= uint32(o) {
		goto L
	}
	lm = *(*int32)(unsafe.Add(b, uint32(as)+8))
	if uint32(lm) <= uint32(o) {
		goto L
	}
	ln = *(*int32)(unsafe.Add(b, uint32(as)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+ln+o<<3)))
	if F == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(F) {
		goto cr
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = F
M:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = fa
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = tb
	if base.I32_wrap_i64(fa) != 0 {
		goto cs
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = base.F64_convert_i32_u(bn)
	fb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = tc
	Fn9424(m, a+9472, a+2456, o)
	b = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = td
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = te
cs:
	S = a + 7008
	X = o + 1
N:
	fc = *(*int64)(unsafe.Add(b, uint32(S)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = fc
	aN = *(*int64)(unsafe.Add(b, uint32(S)+8))
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = aN
	hW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	w = base.I32_wrap_i64(aN)
	if uint32(w+-80) < 12 {
		aQ = aO
		goto ax
	}
	fd = 0
	if w == 72 {
		ah = fd
		goto ay
	}
	if w == 195 {
		ah = fd
		goto ay
	}
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = tf
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = tg
	Fn9115(m, a+9472, a+2440)
	b = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fe
	Fn10116(m, a+2424)
	b = m.M
	xW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	bq = base.I32_trunc_sat_f64_u(xW)
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	fg = aP & 4294967295
	if fg != 0 {
		goto az
	}
	if bq != 0 {
		goto az
	}
	ah = aP
ay:
	if w != 72 {
		aQ = ah
		goto ax
	}
	br = base.I32_trunc_sat_f64_u(hW)
	au = d + br
	lw = *(*int32)(unsafe.Add(b, uint32(au)))
	if lw == 0 {
		goto O
	}
	lx = *(*int32)(unsafe.Add(b, uint32(au)+8))
	if lx == 0 {
		goto O
	}
	ly = *(*int32)(unsafe.Add(b, uint32(au)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+ly)))
	if H == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(H) {
		goto ct
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = H
P:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = fo
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = tv
	if base.I32_wrap_i64(fo) != 0 {
		goto cu
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = base.F64_convert_i32_u(br)
	fp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fp
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = tw
	Fn9424(m, a+6912, a+2408, 0)
	b = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
cu:
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = ty
	aR = ah
aA:
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = fq
	if w != 72 {
		goto cv
	}
	bs = base.I32_trunc_sat_f64_u(hW)
	av = d + bs
	lE = *(*int32)(unsafe.Add(b, uint32(av)))
	if uint32(lE) < 2 {
		goto Q
	}
	lF = *(*int32)(unsafe.Add(b, uint32(av)+8))
	if uint32(lF) <= 1 {
		goto Q
	}
	lG = *(*int32)(unsafe.Add(b, uint32(av)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+lG)+8))
	if I == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(I) {
		goto cw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = I
R:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = fx
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = tH
	if base.I32_wrap_i64(fx) != 0 {
		goto cx
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = base.F64_convert_i32_u(bs)
	fy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fy
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = tI
	Fn9424(m, a+9472, a+2232, 1)
	b = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = tK
cx:
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = tL
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = tM
aB:
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tN
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = tO
	bt = 0
	fz = aR
cy:
	if fz != 0 {
		goto cz
	}
	if bt == 0 {
		goto cA
	}
cz:
	Fn10117(m)
	b = m.M
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = tQ
	Fn9116(m, a+9472, a+2216)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
cA:
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = tS
	Fn10157(m, a+9472, a+2200, 622760, 4754040)
	b = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fA
	Fn9908(m, a+9472, a+2184)
	b = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	tT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = tT
	tU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = tU
	Fn10157(m, a+9472, a+2168, 127048, 4754112)
	b = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fC
	Fn10157(m, a+9472, a+2152, 622128, 4754184)
	b = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fE
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = tV
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = tX
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = tY
	Fn9901(m, a+9472, a+2136, a+2120, a+2104)
	b = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	o = X
	goto cp
b7:
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = sT
	Fn9207(m, a+9472, a+2648)
	b = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	xQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	xR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	ar = d + base.I32_trunc_sat_f64_u(xR)
	lc = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(lc) < 3 {
		goto S
	}
	ld = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if uint32(ld) <= 2 {
		goto S
	}
	le = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	E = *(*int64)(unsafe.Add(b, uint32(d+le)+16))
	if E == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(E) {
		goto cB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = E
T:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	if 1 < uint64(eV+-1) {
		goto cC
	}
	hS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	hT = float64(0)
	if base.F64_gt(hS, hT)|base.F64_lt(hS, hT) != 1 {
		goto U
	}
	goto H
b8:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto J
S:
	eU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = eU
	goto T
cB:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto T
U:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = sU
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = xQ
	aw = q
	goto ca
cC:
	if eV == 0 {
		goto U
	}
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = sV
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = sW
	lf = Fn10003(m, a+2632)
	b = m.M
	if lf != 0 {
		goto H
	}
	goto U
L:
	e9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = e9
	goto M
K:
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if s8 != 0 {
		goto cD
	}
	xV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	if base.I32_trunc_sat_f64_u(xV) == 0 {
		goto d
	}
cD:
	Fn10117(m)
	b = m.M
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ta
	Fn9116(m, a+9472, a+2472)
	b = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	goto d
cq:
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = s5
	Fn9207(m, a+6752, a+2504)
	b = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	xU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	at = d + base.I32_trunc_sat_f64_u(xU)
	lp = *(*int32)(unsafe.Add(b, uint32(at)))
	if uint32(lp) < 3 {
		goto V
	}
	lq = *(*int32)(unsafe.Add(b, uint32(at)+8))
	if uint32(lq) <= 2 {
		goto V
	}
	lr = *(*int32)(unsafe.Add(b, uint32(at)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+lr)+16))
	if G == 0 {
		goto V
	}
	if 18444492273895866367 < uint64(G) {
		goto cE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = G
W:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	if 1 < uint64(e8+-1) {
		goto cF
	}
	hU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	hV = float64(0)
	if base.F64_gt(hU, hV)|base.F64_lt(hU, hV) != 1 {
		S = a + 6752
		X = o
		goto N
	}
	goto K
cr:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto M
V:
	e7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = e7
	goto W
cE:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto W
cF:
	bp = a + 6752
	if e8 == 0 {
		S = bp
		X = o
		goto N
	}
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = s6
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = s7
	ls = Fn10003(m, a+2488)
	b = m.M
	if ls == 0 {
		S = bp
		X = o
		goto N
	}
	goto K
O:
	fn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fn
	goto P
az:
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = tq
	Fn9207(m, a+9472, a+2392)
	b = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = fl
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ts
	Fn9207(m, a+9472, a+2376)
	b = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = tu
	bt = base.B2i32(fg == 0) | base.B2i32(bq != 0)
	fz = aP
	goto cy
ax:
	if w&-129 != 67 {
		goto cG
	}
	fh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = fh
	fi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = fi
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ti
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = fi
	Fn9060(m, a+9472, a+2328, a+2312)
	b = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = tk
	aR = aQ
	goto aA
ct:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto P
cG:
	fj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = fj
	fk = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = fk
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = tm
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fk
	Fn9878(m, a+9472, a+2360, a+2344)
	b = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = to
	aR = aQ
	goto aA
Q:
	fw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fw
	goto R
cv:
	if w&-129 != 67 {
		goto cH
	}
	fs = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = fs
	ft = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = ft
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = tz
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = tA
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ft
	Fn9060(m, a+9472, a+2264, a+2248)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = tC
	goto aB
cw:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto R
cH:
	fu = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = fu
	fv = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = fv
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = tD
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = tE
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fv
	Fn9878(m, a+9472, a+2296, a+2280)
	b = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = tG
	goto aB
av:
	goto cl
cc:
	*(*uint16)(unsafe.Add(b, uint32(s)+6)) = uint16(bw)
	goto cd
ce:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(by)
	goto cf
cg:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fY
	Fn10157(m, a+6672, a+1816, 111680, 6271944)
	b = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = uI
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = uL
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = uM
	Fn9870(m, a+9472, a+1800, a+1784, a+1768)
	b = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto aw
ch:
	Y = Fn10049(m, a4, 72)
	b = m.M
	Z = d + Y
	*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(Z)+4)) = Y + 16
	bz = 0
	*(*int32)(unsafe.Add(b, uint32(Z))) = bz
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = uC
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = uD
	Fn10109(m, Y, bz, a+1688)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(Z))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = base.F64_convert_i32_u(Y)
	fX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fX
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = uE
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = uG
	Fn9301(m, a+9472, a+1672, a+1656)
	b = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto aw
ci:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(bC)
	goto cj
bI:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(bE)
	goto bJ
bK:
	Fn10017(m, 42, 96824)
	b = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = gH
	goto B
z:
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if vP != 0 {
		goto cI
	}
	yf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	if base.I32_trunc_sat_f64_u(yf) == 0 {
		goto d
	}
cI:
	Fn10117(m)
	b = m.M
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = vQ
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = vR
	Fn9116(m, a+9472, a+1064)
	b = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto d
bO:
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = vJ
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = vK
	Fn9207(m, a+9472, a+1096)
	b = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = vM
	ye = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	ay = d + base.I32_trunc_sat_f64_u(ye)
	mZ = *(*int32)(unsafe.Add(b, uint32(ay)))
	if uint32(mZ) < 3 {
		goto X
	}
	m0 = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if uint32(m0) <= 2 {
		goto X
	}
	m1 = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	K = *(*int64)(unsafe.Add(b, uint32(d+m1)+16))
	if K == 0 {
		goto X
	}
	if 18444492273895866367 < uint64(K) {
		goto cJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = K
Y:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	if 1 < uint64(gG+-1) {
		goto cK
	}
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	h0 = float64(0)
	if base.F64_gt(hZ, h0)|base.F64_lt(hZ, h0) != 1 {
		T = a + 6752
		aa = p
		goto C
	}
	goto z
bP:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto B
X:
	gF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = gF
	goto Y
cJ:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto Y
cK:
	bH = a + 6752
	if gG == 0 {
		T = bH
		aa = p
		goto C
	}
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = vN
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = vO
	m2 = Fn10003(m, a+1080)
	b = m.M
	if m2 == 0 {
		T = bH
		aa = p
		goto C
	}
	goto z
D:
	gV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = gV
	goto E
ar:
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = v6
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = v7
	Fn9207(m, a+9472, a+808)
	b = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = gT
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = v8
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = v9
	Fn9207(m, a+9472, a+792)
	b = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = wa
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = wb
	bL = base.B2i32(gO == 0) | base.B2i32(bI != 0)
	g7 = aY
	goto bW
ap:
	if x&-129 != 67 {
		goto cL
	}
	gP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = gP
	gQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = gQ
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = vY
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = vZ
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gQ
	Fn9060(m, a+9472, a+744, a+728)
	b = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = v0
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = v1
	a0 = aZ
	goto as
bR:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto E
cL:
	gR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = gR
	gS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = gS
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = v2
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = v3
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gS
	Fn9878(m, a+9472, a+776, a+760)
	b = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = v4
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = v5
	a0 = aZ
	goto as
F:
	g4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = g4
	goto G
bT:
	if x&-129 != 67 {
		goto cM
	}
	g0 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = g0
	g1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = g1
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = wi
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = wj
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = g1
	Fn9060(m, a+9472, a+680, a+664)
	b = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = wk
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = wl
	goto at
bU:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto G
cM:
	g2 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = g2
	g3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = g3
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = wm
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = wn
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = g3
	Fn9878(m, a+9472, a+712, a+696)
	b = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = wo
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = wp
	goto at
bZ:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hj
	Fn10157(m, a+9472, a+1048, 111680, 6272160)
	b = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hl
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = w5
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = w6
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w7
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = w8
	Fn9870(m, a+9472, a+1032, a+1016, a+1000)
	b = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = w9
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = xa
	e = n
	goto c
b0:
	ab = Fn10049(m, a4, 72)
	b = m.M
	ac = d + ab
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ac)+4)) = ab + 16
	bM = 0
	*(*int32)(unsafe.Add(b, uint32(ac))) = bM
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = wW
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = wX
	Fn10109(m, ab, bM, a+920)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ac))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = base.F64_convert_i32_u(ab)
	hi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hi
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = wY
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = wZ
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = w0
	Fn9301(m, a+9472, a+904, a+888)
	b = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = w1
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = w2
	goto b1
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var lu, a, lv, lw, aj, lx, ly, lz, aX, c, ac, ci, aY, j, cj, lA int32
	var lB, lC, aZ, lD, lE, lF, lG, lH, ak, a0, lI, lJ, lK, ck, a1, cl int32
	var lL, cm, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, cn, a2, lX int32
	var lY, co, a3, t, cp, lZ, l5, l6, l7, a4, l8, l9, ma, mb, a5, cq int32
	var mc, cr, a6, cs, md, ct, me, mf, mg, mh, mi, mj, mk, ml, mm, mn int32
	var mo, cu, a7, mp, mq, mr, ms, cv, a8, u, cw, mt, mu, mv, mw, a9 int32
	var mx, my, mz, mA, ba, mB, mC, cx, bb, mD, cy, bc, mE, mF, cz, cA int32
	var mG, mH, mI, mJ, mK, mL, cB, bd, mM, k, mN, cC, mO, mP, mQ, be int32
	var mR, mS, mT, cD, mU, mV, al, am, mW, mX, cE, bf, l, cF, mY, mZ int32
	var m0, bg, m1, m2, m3, cG, m4, m5, an, ao, m6, m7, m8, m9, cH, cI int32
	var na, aA, nb, bh, nc, nd, cJ, bi, h, cK, ne, nf, ng, bj, nh, ni int32
	var nj, cL, nk, nl, nm, nn, cM, bk, s, cN, no, np, nq, bl, nr, ns int32
	var nt, cO, nu, nv, ap, aB, nw, nx, f, v, g, ny, nz, nA, cP, nB int32
	var nC, cQ, nD, nE, nF, cR, nG, nH, nI, nJ, cS, cT, nK, nL, nM, nN int32
	var cU, nO, nP, nQ, cV, nR, nS, nT, cW, nU, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og int32
	var oh, oi, oj, ok, ol, bm, cX, om, bn, bo, bp, n, cY, on, oo, op int32
	var oq, or, os, cZ, ot, ou, ov, aq, ar, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8 int32
	var o9, pa, c0, c1, bq, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int32
	var pm, c2, c3, br, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, c4 int32
	var c5, bs, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL int32
	var c6, bt, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, aC, aD, c7 int32
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int32
	var e, qd, qe, qf, qg, qh, c8, qi, qj, qk, ql, qm, qn, qo, qp, qq int32
	var qr, qs, qt, qu, qv, c9, qw, da, qx, qy, aE, qz, qA, qB, qC, qD int32
	var qE, qF, qG, as, B, qH, qI, qJ, qK, db, bu, i, dc, qL, qM, qN int32
	var bv, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2 int32
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, C, rd, re, rf, rg, rh int32
	var ri, rj, rk, bw, dd, rl, bx, by, bz, o, de, rm, rn, ro, rp, rq int32
	var rr, df, rs, rt, ru, at, au, rv, rw, rx, ry, aF, rz, dg, aG, dh int32
	var rA, di, av, bA, rB, rC, rD, rE, rF, rG, dj, p, rH, rI, rJ, dk int32
	var rK, rL, rM, dl, q, rN, rO, rP, dm, rQ, rR, aH, aI, dn, rS, rT int32
	var do, r, rU, rV, rW, dp, rX, rY, rZ, dq, dr int32
	var d, r0, r1, ds, dt, r2, du, r3, r4, r5, r6, dv, bB, bC, D, r7 int64
	var r8, r9, sa, E, dw, dx, sb, sc, sd, dy, bD, se, dz, sf, sg, dA int64
	var bE, sh, si, dB, dC, dD, sj, sk, sl, w, sm, sn, so, sp, dE, dF int64
	var sq, sr, ss, st, aJ, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, dG int64
	var sE, sF, sG, sH, sI, sJ, bF, bG, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, dH, dI, sU, sV, sW, sX, aK, sY, sZ, s0, s1, s2, s3, s4 int64
	var s5, dJ, bH, bI, bJ, s6, s7, s8, dK, dL, s9, dM, ta, tb, tc, td int64
	var bK, F, te, bL, dN, tf, tg, bM, th, ti, G, dO, dP, tj, tk, tl int64
	var tm, tn, bN, to, tp, aL, dQ, dR, dS, dT, tq, tr, ts, tt, tu, tv int64
	var aM, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, dU, tG, tH, dV, dW int64
	var bO, bP, tI, tJ, tK, tL, tM, tN, dX, dY, bQ, bR, tO, tP, tQ, tR int64
	var aN, tS, tT, tU, tV, tW, tX, tY, tZ, dZ, bS, bT, t0, t1, t2, d0 int64
	var ad, d1, d2, d3, ae, d4, d5, d6, d7, t3, d8, t4, t5, d9, ea, H int64
	var t6, bU, eb, t7, t8, bV, t9, ua, ub, uc, I, ec, ed, ud, ue, uf int64
	var ug, uh, ui, uj, uk, ee, ul, um, ef, eg, eh, ei, un, uo, up, uq int64
	var ej, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, ek, uC, uD, uE int64
	var uF, uG, uH, uI, uJ, uK, uL, el, em, en, eo, ep, uM, eq, uN, uO int64
	var uP, uQ, J, uR, uS, uT, uU, K, er, es, uV, uW, et, eu, uX, ev int64
	var uY, uZ, u0, u1, bW, u2, bX, ew, ex, ey, u3, u4, ez, eA, L, u5 int64
	var u6, u7, u8, N, eB, eC, u9, va, eD, eE, vb, eF, vc, vd, ve, eG int64
	var eH, vf, vg, eI, vh, vi, eJ, eK, eL, eM, eN, eO, vj, vk, vl, vm int64
	var vn, vo, vp, vq, vr, vs, vt, vu, eP, vv, vw, vx, vy, vz, vA, vB int64
	var bY, eQ, eR, eS, vC, vD, eT, eU, O, vE, vF, vG, vH, P, eV, eW int64
	var vI, vJ, vK, vL, vM, vN, vO, bZ, eX, eY, eZ, vP, vQ, e0, e1, e2 int64
	var Q, vR, vS, vT, vU, R, e3, e4, vV, vW, e5, e6, vX, e7, vY, vZ int64
	var v0, aO, aP, e8, e9, fa, v1, fb, v2, v3, fc, fd, v4, v5, fe, ff int64
	var v6, v7, fg, fh, v8, v9, fi, fj, wa, wb, fk, fl, wc, wd, fm, fn int64
	var we, wf, fo, fp, wg, wh, fq, fr, af, fs, ft, wi, wj, b0, wk, ag int64
	var fu, fv, wl, wm, fw, wn, wo, fx, wp, wq, fy, fz, fA, fB, wr, ws int64
	var wt, wu, fC, fD, fE, fF, fG, fH, fI, fJ, wv, ww, wx, wy, wz, wA int64
	var fK, fL, wB, b1, wC, wD, wE, wF, wG, wH, fM, fN, fO, fP, aQ, wI int64
	var wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, fQ int64
	var wY, wZ, fR, fS, fT, fU, w0, w1, w2, w3, fV, fW, fX, fY, w4, w5 int64
	var w6, w7, w8, w9, xa, xb, fZ, f0, f1, f2, xc, xd, xe, xf, b2, f3 int64
	var f4, xg, xh, f5, f6, S, xi, xj, T, f7, f8, xk, xl, xm, xn, xo int64
	var f9, ga, xp, gb, xq, xr, xs, gc, gd, xt, xu, ge, xv, xw, gf, gg int64
	var gh, gi, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK int64
	var aR, xL, xM, xN, xO, xP, xQ, xR, gj, gk, gl, gm, xS, xT, gn, gp int64
	var gq, gr, xU, xV, gs, gt, gu, gv, gw, gx, gy, x, xW, xX, xY, gz int64
	var gA, xZ, x0, x1, x2, x3, x4, x5, x6, gB, x7, x8, gC, x9, ya, gD int64
	var gE, gF, gG, gH, gI, gJ, y, yb, yc, yd, gK, gL, ye, yf, yg, yh int64
	var yi, yj, yk, yl, gM, gN, gO, gP, ym, yn, gQ, gR, gS, gT, gU, gV int64
	var gW, yo, yp, yq, yr, gX, gY, gZ, ys, yt, yu, b3, yv, yw, yx, g0 int64
	var g1, g2, yy, U, g3, g4, yz, yA, yB, yC, g5, g6, yD, yE, yF, yG int64
	var g7, g8, yH, g9, yI, yJ, yK, yL, yM, yN, yO, ha, hb, yP, yQ, hc int64
	var yR, yS, hd, he, hf, hg, yT, yU, yV, yW, hh, hi, hj, yX, V, hk int64
	var hl, yY, yZ, y0, y1, hm, hn, y2, y3, y4, y5, ho, hp, y6, hq, y7 int64
	var y8, y9, za, zb, zc, zd, hr, hs, ht, hu, ze, zf, zg, zh, zi, zj int64
	var zk, zl, hv, hw, hx, zm, W, hy, hz, zn, zo, zp, zq, hA, hB, zr int64
	var zs, zt, zu, hC, hD, zv, hE, zw, zx, zy, zz, zA, zB, zC, hF, hG int64
	var hH, hI, zD, zE, zF, zG, hJ, hK, hL, hM, hN, zH, zI, hO, hP, zJ int64
	var zK, zL, zM, zN, zO, hQ, hR, zP, zQ, zR, zS, zT, zU, zV, zW, hS int64
	var hT, hU, hV, zX, zY, zZ, z0, hW, hX, hY, hZ, h0, h1, z1, z2, z3 int64
	var z4, z5, z6, z7, z8, h2, h3, h4, h5, z9, Aa, Ab, Ac, h6, Ad, Ae int64
	var Af, Ag, Ah, Ai, Aj, h7, h8, h9, ia, ib, ic, id, ie, Ak, Al, Am int64
	var An, ig, Ao, Ap, ih, Aq, Ar, ii, ij, ik, il, As, At, Au, Av, im int64
	var in, io, ip, iq, ir, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, is int64
	var it, iu, iv, iw, ix, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ int64
	var AR, b4, AS, ah, iy, iz, iA, AT, b5, AU, AV, AW, AX, AY, AZ, A0 int64
	var A1, iB, iC, aS, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd int64
	var Be, Bf, Bg, Bh, iD, Bi, Bj, iE, iF, iG, iH, Bk, Bl, Bm, Bn, iI int64
	var iJ, iK, iL, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, iM, iN, iO, iP, Bw int64
	var Bx, By, Bz, iQ, BA, BB, aT, BC, BD, BE, BF, BG, BH, BI, iR, BJ int64
	var BK, iS, iT, iU, iV, BL, BM, BN, BO, iW, iX, BP, BQ, BR, BS, BT int64
	var BU, BV, BW, iY, iZ, BX, BY, BZ, B0, i0, i1, B1, i2, B2, B3, B4 int64
	var i3, i4, ai, i5, b6, b7, B5, B6, i6, i7, i8, B7, i9, ja, B8, B9 int64
	var jb, jc, X, Ca, Cb, Cc, Cd, Y, jd, je, Ce, Cf, Cg, Ch, Ci, Cj int64
	var Ck, jf, jg, jh, ji, Cl, Cm, jj, jk, jl, jm, Cn, Co, jn, jo, jp int64
	var jq, jr, js, jt, z, Cp, Cq, Cr, ju, jv, Cs, Ct, Cu, Cv, Cw, Cx int64
	var Cy, Cz, CA, CB, jw, jx, jy, jz, CC, CD, jA, A, CE, CF, CG, jB int64
	var jC, CH, CI, CJ, CK, CL, CM, jD, jE, CN, jF, CO, jG, jH, CP, CQ int64
	var jI, CR, CS, jJ, jK, jL, jM, CT, CU, CV, CW, CX, CY, CZ, C0, C1 int64
	var C2, C3, C4, C5, C6, C7, C8, jN, jO, C9, Da, Db, Dc, b8, jP, jQ int64
	var Dd, De, jR, jS, Z, Df, Dg, aa, jT, jU, Dh, Di, Dj, Dk, Dl, jV int64
	var jW, Dm, jX, Dn, Do, Dp, jY, jZ, Dq, Dr, j0, Ds, Dt, j1, j2, j3 int64
	var j4, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI int64
	var DJ, DK, DL, DM, ab, j5, j6, DN, j7, DO, DP, DQ, DR, aw, DS, DT int64
	var DU, DV, j8, j9, DW, DX, ka, kb, DY, DZ, D0, D1, D2, D3, D4, D5 int64
	var D6, D7, D8, kc, kd, D9, Ea, Eb, Ec, Ed, ke, Ee, Ef, Eg, Eh, Ei int64
	var Ej, Ek, El, Em, En, kf, kg, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew int64
	var Ex, Ey, kh int64
	var Ez, ki, b9, ca, EA, kj, kk, cb, kl, km, ax, kn, ko, aU, EB, cc float64
	var cd, EC, ED, ce, EE, kp, EF, cf, EG, kq, kr, ks, kt, ku, kv, aV float64
	var EH, cg, EI, EJ, EK, kw, EL, ch, EM, kx, ky, kz, kA, EN, EO, EP float64
	var kB, kC, EQ, ER, ES, kD, kE, kF, kG, kH, kI, ET, EU, EV, kJ, kK float64
	var EW, EX, EY, kL, kM, EZ, ay, kN, kO, kP, kQ, E0, E1, kR, kS, kT float64
	var kU, E2, kV, kW, kX, kY, kZ, k0, k1, E3, k2, k3, k4, E4, k5, k6 float64
	var E5, E6, E7, E8, k7, k8, E9, Fa, k9, la, Fb, az, lb, lc, ld, le float64
	var Fc, lf, lg, Fd, Fe, lh, li, Ff, lj, lk, ll, lm, ln, lo, lp, Fg float64
	var Fh, lq, lr, ls, lt, Fi, Fj, aW, Fk, Fl, Fm, Fn, Fo float64
	lu = m.G0
	a = lu - 11424
	m.G0 = a
	if 33030144 <= uint32(a+9360) {
		goto aI
	}
	lv = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(lv-(a+9360)) < 131073 {
		goto aI
	}
	Fn8678(m, a+9360)
	b = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
aI:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = d
	aj = Fn10114(m, l1, 2)
	b = m.M
	r0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = r1
	Fn10157(m, a+9344, a+7008, 263232, 5052264)
	b = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ds = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = dt
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = r2
	du = dt & 4294967295
	if du == 72 {
		goto bC
	}
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = r4
	Fn9115(m, a+9312, a+6992)
	b = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = r5
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = r6
	Fn10116(m, a+6976)
	b = m.M
bC:
	lz = 0
	aX = *(*int32)(unsafe.Add(b, _consts[145]))
	c = *(*int32)(unsafe.Add(b, _consts[117]))
	ac = c + aj
	Ez = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	ci = base.I32_trunc_sat_f64_u(Ez)
	aY = c + ci
	dv = 0
	ki = float64(0)
	j = lz
	bB = dv
	b9 = ki
	bC = dv
	ca = ki
f:
	if du != 72 {
		goto bD
	}
	cj = *(*int32)(unsafe.Add(b, uint32(aY)))
	if cj <= j {
		goto o
	}
	if uint32(cj) <= uint32(j) {
		goto p
	}
	lA = *(*int32)(unsafe.Add(b, uint32(aY)+8))
	if uint32(lA) <= uint32(j) {
		goto p
	}
	lB = *(*int32)(unsafe.Add(b, uint32(aY)+4))
	D = *(*int64)(unsafe.Add(b, uint32(c+lB+j<<3)))
	if D == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(D) {
		goto bE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = D
q:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = bD
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = se
	if base.I32_wrap_i64(bD) != 0 {
		dA = bD
		goto bF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_convert_i32_u(ci)
	dz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = dz
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = sf
	Fn9424(m, a+9280, a+6928, j)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	dA = sg
bF:
	ak = j + 1
	bE = dA
bG:
	cb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = cb
	*(*float64)(unsafe.Add(b, uint32(ac)+8)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = bE
	a0 = base.I32_wrap_i64(bE)
	*(*uint8)(unsafe.Add(b, uint32(ac)+16)) = uint8(a0)
	if uint32(a0) < 3 {
		goto bH
	}
	Fn10056(m, aj)
	b = m.M
bH:
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = si
	Fn10157(m, a+11408, a+6912, 183536, 5052336)
	b = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = dB
	Fn5798(m, a+11408, a+6896)
	b = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	if 1 < uint64(dD+-1) {
		goto bI
	}
	kl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	km = float64(0)
	if base.F64_gt(kl, km)|base.F64_lt(kl, km) == 1 {
		j = ak
		goto f
	}
aJ:
	sl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = sl
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = w
	if w == 0 {
		goto aK
	}
	ax = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	ck = base.I32_trunc_sat_f64_u(ax)
	if w != 7 {
		goto bJ
	}
	if ck == 0 {
		goto aK
	}
bJ:
	a1 = Fn10114(m, aj, 1)
	b = m.M
	cl = c + a1
	*(*uint8)(unsafe.Add(b, uint32(cl)+16)) = uint8(a0)
	*(*float64)(unsafe.Add(b, uint32(cl)+8)) = cb
	lL = Fn10113(m, aX+8491, a1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = base.F64_convert_i32_u(lL)
	cm = base.I32_wrap_i64(w)
	if cm == 81 {
		goto bK
	}
	if cm != 72 {
		goto bL
	}
	lM = *(*int32)(unsafe.Add(b, uint32(c+ck)+12))
	if lM == 0 {
		goto bM
	}
	sm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = sm
	sn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = sn
	so = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = so
	sp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = sp
	Fn10157(m, a+9168, a+6720, 296120, 5052552)
	b = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = dF
	sq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	sr = *(*int64)(unsafe.Add(b, uint32(l3)))
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = st
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = sr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = sq
	Fn9870(m, a+9200, a+6704, a+6688, a+6672)
	b = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
bN:
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = sB
aL:
	aU = base.F64_convert_i32_u(a1)
	cn = 1
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	if base.B2i32(dJ == 0) == 0 {
		goto bO
	}
	a2 = cn
	bI = w
	cc = ax
	bJ = 37
	cd = aU
aM:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = bJ
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	if s6 != 0 {
		goto bP
	}
	EC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	if base.I32_trunc_sat_f64_u(EC) == 0 {
		goto bQ
	}
bP:
	Fn10117(m)
	b = m.M
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = s8
	Fn9116(m, a+11408, a+6544)
	b = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
bQ:
	if a2 != 0 {
		goto e
	}
	dK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = dL
	s9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = s9
	dM = dL & 4294967295
	if dM == 72 {
		goto bR
	}
	ta = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = ta
	tb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = tb
	Fn9115(m, a+9328, a+6528)
	b = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = td
	Fn10116(m, a+6512)
	b = m.M
bR:
	ED = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[491])))
	co = base.I32_trunc_sat_f64_u(ED)
	a3 = c + co
	t = 0
	bK = bI
	ce = cc
aN:
	if dM != 72 {
		goto bS
	}
	cp = *(*int32)(unsafe.Add(b, uint32(a3)))
	if cp <= t {
		goto r
	}
	if uint32(cp) <= uint32(t) {
		goto g
	}
	lZ = *(*int32)(unsafe.Add(b, uint32(a3)+8))
	if uint32(lZ) <= uint32(t) {
		goto g
	}
	l5 = *(*int32)(unsafe.Add(b, uint32(a3)+4))
	F = *(*int64)(unsafe.Add(b, uint32(c+l5+t<<3)))
	if F == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(F) {
		goto bT
	}
	bM = 1
	cf = base.F64_reinterpret_i64(F)
aO:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = bM
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = cf
	a5 = t + 1
bU:
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = tn
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = bN
	ks = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*uint8)(unsafe.Add(b, uint32(ac)+32)) = uint8(bN)
	*(*float64)(unsafe.Add(b, uint32(ac)+24)) = ks
	cq = base.I32_wrap_i64(bN)
	if uint32(cq) < 3 {
		goto bV
	}
	Fn10056(m, aj)
	b = m.M
bV:
	to = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = to
	tp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = tp
	Fn10157(m, a+11408, a+6448, 263232, 5052696)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = aL
	kt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = kt
	if aL == 0 {
		goto aP
	}
	cr = base.I32_trunc_sat_f64_u(kt)
	if aL != 7 {
		goto bW
	}
	if cr == 0 {
		goto aP
	}
bW:
	a6 = Fn10114(m, aj, 1)
	b = m.M
	cs = c + a6
	*(*uint8)(unsafe.Add(b, uint32(cs)+16)) = uint8(cq)
	*(*float64)(unsafe.Add(b, uint32(cs)+8)) = ks
	md = Fn10113(m, aX+8492, a6)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = base.F64_convert_i32_u(md)
	ct = base.I32_wrap_i64(aL)
	if ct == 81 {
		goto bX
	}
	if ct != 72 {
		goto bY
	}
	me = *(*int32)(unsafe.Add(b, uint32(c+cr)+12))
	if me == 0 {
		goto bZ
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = dQ
	Fn10157(m, a+9184, a+6288, 296120, 5052912)
	b = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = dS
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = tq
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = ts
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = tt
	Fn9870(m, a+11408, a+6272, a+6256, a+6240)
	b = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = tu
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = tv
b0:
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = tC
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = tD
aQ:
	aV = base.F64_convert_i32_u(a6)
	cu = 1
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	if base.B2i32(dZ == 0) == 0 {
		goto b1
	}
	a7 = cu
	bT = 37
	cg = aV
aR:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = bT
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	if t0 != 0 {
		goto b2
	}
	EI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	if base.I32_trunc_sat_f64_u(EI) == 0 {
		goto b3
	}
b2:
	Fn10117(m)
	b = m.M
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = t1
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = t2
	Fn9116(m, a+11408, a+6112)
	b = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
b3:
	if a7 != 0 {
		goto e
	}
	d0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = d0
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498]))) = ad
	d1 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499]))) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[500]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = ad
	d2 = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = ad
	Fn8869(m, a+9136, a+6096, a+6080, a+6064)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	d3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503]))) = d3
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = ae
	d4 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[507]))) = ae
	d5 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[508]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = ae
	Fn9121(m, a+9120, a+6048, a+6032, a+6016)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	d6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = d7
	t3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = t3
	d8 = d7 & 4294967295
	if d8 == 72 {
		goto b4
	}
	t4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = t4
	t5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = t5
	Fn9115(m, a+11408, a+6000)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = d9
	Fn10116(m, a+5984)
	b = m.M
b4:
	EJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[491])))
	cv = base.I32_trunc_sat_f64_u(EJ)
	a8 = c + cv
	u = 0
aS:
	if d8 != 72 {
		goto b5
	}
	cw = *(*int32)(unsafe.Add(b, uint32(a8)))
	if cw <= u {
		goto s
	}
	if uint32(cw) <= uint32(u) {
		goto h
	}
	mt = *(*int32)(unsafe.Add(b, uint32(a8)+8))
	if uint32(mt) <= uint32(u) {
		goto h
	}
	mu = *(*int32)(unsafe.Add(b, uint32(a8)+4))
	H = *(*int64)(unsafe.Add(b, uint32(c+mu+u<<3)))
	if H == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(H) {
		goto b6
	}
	bV = 1
	ch = base.F64_reinterpret_i64(H)
aT:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = bV
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = ch
	ba = u + 1
b7:
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = uh
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = uj
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = uk
	Fn8778(m, a+8528, a+192)
	b = m.M
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509])))
	if 1 < uint64(ee+-1) {
		goto b8
	}
	kz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[510])))
	kA = float64(0)
	if base.F64_gt(kz, kA)|base.F64_lt(kz, kA) == 1 {
		goto aU
	}
aV:
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = uy
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = uz
	cy = 0
	bc = Fn10106(m, cy, 2)
	b = m.M
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = uA
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = uB
	Fn10109(m, bc, cy, a+48)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+bc))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = base.F64_convert_i32_u(bc)
	ek = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ek
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = uC
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = uD
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = uE
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a))) = uG
	Fn8759(m, a+11408, a+32, a+16, a)
	b = m.M
	mE = m.ExcPending
	if mE == 0 {
		u = ba
		goto aS
	}
a:
	return
o:
	a2 = 0
	bI = bB
	cc = b9
	bJ = bC
	cd = ca
	goto aM
p:
	dy = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = dy
	goto q
bD:
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = r8
	Fn9207(m, a+11408, a+6960)
	b = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = sa
	EA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	aZ = c + base.I32_trunc_sat_f64_u(EA)
	lD = *(*int32)(unsafe.Add(b, uint32(aZ)))
	if uint32(lD) < 3 {
		goto t
	}
	lE = *(*int32)(unsafe.Add(b, uint32(aZ)+8))
	if uint32(lE) <= 2 {
		goto t
	}
	lF = *(*int32)(unsafe.Add(b, uint32(aZ)+4))
	E = *(*int64)(unsafe.Add(b, uint32(c+lF)+16))
	if E == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(E) {
		goto b9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = E
u:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511])))
	if 1 < uint64(dx+-1) {
		goto ca
	}
	kj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[512])))
	kk = float64(0)
	if base.F64_gt(kj, kk)|base.F64_lt(kj, kk) == 1 {
		goto o
	}
aW:
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	ak = j
	bE = sd
	goto bG
bE:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto q
t:
	dw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = dw
	goto u
b9:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto u
ca:
	if dx == 0 {
		goto aW
	}
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = sc
	lG = Fn10003(m, a+6944)
	b = m.M
	if lG != 0 {
		goto o
	}
	goto aW
bI:
	if dD == 0 {
		goto aJ
	}
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = sj
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = sk
	lK = Fn10003(m, a+6880)
	b = m.M
	if lK != 0 {
		j = ak
		goto f
	}
	goto aJ
aX:
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = s5
	goto aL
v:
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = aK
	sY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = sY
	sZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = s1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = aK
	Fn9626(m, a+11408, a+6768, a+6752, a+6736)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = s3
	goto aX
aK:
	Fn10017(m, 42, 97192)
	b = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	sQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = sT
	Fn10157(m, a+9040, a+6608, 296120, 6277704)
	b = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = dI
	sU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	sV = *(*int64)(unsafe.Add(b, uint32(l3)))
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = sW
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = sX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = sV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = sU
	Fn9870(m, a+9216, a+6592, a+6576, a+6560)
	b = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto aL
bK:
	sC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = sD
	Fn8778(m, a+8768, a+6864)
	b = m.M
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515])))
	if 1 < uint64(dG+-1) {
		goto cb
	}
	kn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[516])))
	ko = float64(0)
	if base.F64_gt(kn, ko)|base.F64_lt(kn, ko) == 1 {
		goto aY
	}
	goto v
bM:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = aJ
	su = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = su
	sv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = sx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = aJ
	Fn8725(m, a+11408, a+6656, a+6640, a+6624)
	b = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = sz
	goto bN
aY:
	sG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = sJ
	Fn10157(m, a+11408, a+6832, 296120, 5052624)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = bF
	sK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = sL
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = sN
	Fn9870(m, a+11408, a+6816, a+6800, a+6784)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = sP
	goto aX
cb:
	if dG == 0 {
		goto v
	}
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = sE
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = sF
	lQ = Fn10003(m, a+6848)
	b = m.M
	if lQ == 0 {
		goto v
	}
	goto aY
bO:
	EB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	bH = 37
	if dJ != 7 {
		j = ak
		bB = w
		b9 = ax
		bC = bH
		ca = aU
		goto f
	}
	if base.I32_trunc_sat_f64_u(EB) != 0 {
		j = ak
		bB = w
		b9 = ax
		bC = bH
		ca = aU
		goto f
	}
	a2 = cn
	bI = w
	cc = ax
	bJ = bH
	cd = aU
	goto aM
e:
	kh = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kh
	*(*int64)(unsafe.Add(b, uint32(l0))) = kh
	m.G0 = a + 11424
	return
r:
	a7 = 0
	bT = bK
	cg = ce
	goto aR
bS:
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = ti
	Fn9207(m, a+9152, a+6496)
	b = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	EG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	a4 = c + base.I32_trunc_sat_f64_u(EG)
	l8 = *(*int32)(unsafe.Add(b, uint32(a4)))
	if uint32(l8) < 3 {
		goto w
	}
	l9 = *(*int32)(unsafe.Add(b, uint32(a4)+8))
	if uint32(l9) <= 2 {
		goto w
	}
	ma = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	G = *(*int64)(unsafe.Add(b, uint32(c+ma)+16))
	if G == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(G) {
		goto cc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = G
x:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519])))
	if 1 < uint64(dP+-1) {
		goto cd
	}
	kq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[520])))
	kr = float64(0)
	if base.F64_gt(kq, kr)|base.F64_lt(kq, kr) == 1 {
		goto r
	}
aZ:
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = tm
	a5 = t
	goto bU
g:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = base.F64_convert_i32_u(co)
	dN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = dN
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = tf
	Fn9424(m, a+11408, a+6464, t)
	b = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	EF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	bM = tg
	cf = EF
	goto aO
bT:
	if F&4398046511104 == 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	EE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	bL = te
	kp = EE
cf:
	if base.I32_wrap_i64(bL) != 0 {
		bM = bL
		cf = kp
		goto aO
	}
	goto g
ce:
	bL = int64(uint64(F)>>43) & 255
	kp = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto cf
w:
	dO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = dO
	goto x
cc:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto x
cd:
	if dP == 0 {
		goto aZ
	}
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = tk
	mb = Fn10003(m, a+6480)
	b = m.M
	if mb != 0 {
		goto r
	}
	goto aZ
a0:
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = tY
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = tZ
	goto aQ
y:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = aN
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = tS
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = tT
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = tU
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = tV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = aN
	Fn9626(m, a+11408, a+6336, a+6320, a+6304)
	b = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = tX
	goto a0
aP:
	Fn10017(m, 42, 97192)
	b = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = dX
	Fn10157(m, a+11408, a+6176, 296120, 6277776)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = bQ
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = tR
	Fn9870(m, a+9232, a+6160, a+6144, a+6128)
	b = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto aQ
bX:
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = tE
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = tF
	Fn8778(m, a+8688, a+6432)
	b = m.M
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525])))
	if 1 < uint64(dU+-1) {
		goto cg
	}
	ku = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[526])))
	kv = float64(0)
	if base.F64_gt(ku, kv)|base.F64_lt(ku, kv) == 1 {
		goto a1
	}
	goto y
bZ:
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528]))) = aM
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = tz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = aM
	Fn8725(m, a+11408, a+6224, a+6208, a+6192)
	b = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = tA
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = tB
	goto b0
a1:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = dV
	Fn10157(m, a+11408, a+6400, 296120, 5052984)
	b = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = bO
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = tK
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = tL
	Fn9870(m, a+11408, a+6384, a+6368, a+6352)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = tN
	goto a0
cg:
	if dU == 0 {
		goto y
	}
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = tG
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = tH
	mi = Fn10003(m, a+6416)
	b = m.M
	if mi == 0 {
		goto y
	}
	goto a1
b1:
	EH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	bS = 37
	if dZ != 7 {
		t = a5
		bK = bS
		ce = aV
		goto aN
	}
	if base.I32_trunc_sat_f64_u(EH) != 0 {
		t = a5
		bK = bS
		ce = aV
		goto aN
	}
	a7 = cu
	bT = bS
	cg = aV
	goto aR
s:
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	if uH != 0 {
		goto ch
	}
	EN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	if base.I32_trunc_sat_f64_u(EN) == 0 {
		goto ci
	}
ch:
	Fn10117(m)
	b = m.M
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = uI
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = uJ
	Fn9116(m, a+11408, a+5936)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
ci:
	cz = 0
	cA = Fn10106(m, cz, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cA))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = base.F64_convert_i32_u(cA)
	uK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = uL
	Fn10157(m, a+11408, a+5920, 127048, 5053056)
	b = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = el
	Fn10157(m, a+11408, a+5904, 622128, 5053128)
	b = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = en
	Fn9920(m, a+11408, a+5888)
	b = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = ep
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = uM
	eq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = eq
	if base.I32_wrap_i64(ep) == 72 {
		goto cj
	}
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = uO
	Fn9115(m, a+9296, a+5872)
	b = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = uP
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = uQ
	Fn10116(m, a+5856)
	b = m.M
cj:
	mK = 0
	mL = *(*int32)(unsafe.Add(b, _consts[145]))
	EO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	cB = base.I32_trunc_sat_f64_u(EO)
	bd = c + cB
	mM = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	k = mK
a2:
	mN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	if mN != 72 {
		goto ck
	}
	cC = *(*int32)(unsafe.Add(b, uint32(bd)))
	if cC <= k {
		goto z
	}
	if uint32(cC) <= uint32(k) {
		goto A
	}
	mO = *(*int32)(unsafe.Add(b, uint32(bd)+8))
	if uint32(mO) <= uint32(k) {
		goto A
	}
	mP = *(*int32)(unsafe.Add(b, uint32(bd)+4))
	J = *(*int64)(unsafe.Add(b, uint32(c+mP+k<<3)))
	if J == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(J) {
		goto cl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = J
B:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = eu
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = uX
	if base.I32_wrap_i64(eu) != 0 {
		goto cm
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = base.F64_convert_i32_u(cB)
	ev = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = ev
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = uY
	Fn9424(m, a+11408, a+5808, k)
	b = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = uZ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = u0
cm:
	al = a + 9264
	am = k + 1
C:
	u1 = *(*int64)(unsafe.Add(b, uint32(al)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = u1
	EQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = EQ
	bW = *(*int64)(unsafe.Add(b, uint32(al)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = bW
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = u2
	Fn10157(m, a+11408, a+5792, 622760, 5053200)
	b = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = bX
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = ew
	ex = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = ew
	ey = bX & 4294967295
	if ey == 72 {
		goto cn
	}
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = u3
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = u4
	Fn9115(m, a+11408, a+5776)
	b = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = ez
	Fn10116(m, a+5760)
	b = m.M
cn:
	ER = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	cE = base.I32_trunc_sat_f64_u(ER)
	bf = c + cE
	l = 0
a3:
	if ey != 72 {
		goto co
	}
	cF = *(*int32)(unsafe.Add(b, uint32(bf)))
	if cF <= l {
		goto D
	}
	if uint32(cF) <= uint32(l) {
		goto E
	}
	mY = *(*int32)(unsafe.Add(b, uint32(bf)+8))
	if uint32(mY) <= uint32(l) {
		goto E
	}
	mZ = *(*int32)(unsafe.Add(b, uint32(bf)+4))
	L = *(*int64)(unsafe.Add(b, uint32(c+mZ+l<<3)))
	if L == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(L) {
		goto cp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = L
F:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = eE
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = vb
	if base.I32_wrap_i64(eE) != 0 {
		goto cq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = base.F64_convert_i32_u(cE)
	eF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = eF
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = vc
	Fn9424(m, a+11408, a+5712, l)
	b = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = ve
cq:
	an = a + 9184
	ao = l + 1
G:
	eG = *(*int64)(unsafe.Add(b, uint32(an)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(an)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = eG
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = vf
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = vg
	Fn8778(m, a+8432, a+5696)
	b = m.M
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533])))
	if 1 < uint64(eI+-1) {
		goto cr
	}
	kF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[534])))
	kG = float64(0)
	if base.F64_gt(kF, kG)|base.F64_lt(kF, kG) == 1 {
		goto a4
	}
a5:
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = vp
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = vq
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = vs
	Fn8803(m, a+11408, a+5584, a+5568)
	b = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = vt
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = vu
cs:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	if 1 < uint64(eP+-1) {
		goto ct
	}
	cH = 1
	kH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	kI = float64(0)
	if base.F64_gt(kH, kI)|base.F64_lt(kH, kI) == cH {
		l = ao
		goto a3
	}
	aA = cH
H:
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	if vx != 0 {
		goto cu
	}
	ET = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	if base.I32_trunc_sat_f64_u(ET) == 0 {
		goto cv
	}
cu:
	Fn10117(m)
	b = m.M
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = vy
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = vz
	Fn9116(m, a+11408, a+5536)
	b = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
cv:
	bh = 1
	if aA != 0 {
		aF = bh
		goto i
	}
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = vA
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = vB
	Fn10157(m, a+11408, a+5520, 623648, 5053272)
	b = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = bY
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = eQ
	eR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = eQ
	eS = bY & 4294967295
	if eS == 72 {
		goto cw
	}
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = vD
	Fn9115(m, a+11408, a+5504)
	b = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = eT
	Fn10116(m, a+5488)
	b = m.M
cw:
	EU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	cJ = base.I32_trunc_sat_f64_u(EU)
	bi = c + cJ
	h = 0
j:
	if eS != 72 {
		goto cx
	}
	cK = *(*int32)(unsafe.Add(b, uint32(bi)))
	if cK <= h {
		goto I
	}
	if uint32(cK) <= uint32(h) {
		goto J
	}
	ne = *(*int32)(unsafe.Add(b, uint32(bi)+8))
	if uint32(ne) <= uint32(h) {
		goto J
	}
	nf = *(*int32)(unsafe.Add(b, uint32(bi)+4))
	O = *(*int64)(unsafe.Add(b, uint32(c+nf+h<<3)))
	if O == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(O) {
		goto cy
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = O
K:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = i1
	B1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = B1
	if base.I32_wrap_i64(i1) != 0 {
		goto cz
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[535]))) = base.F64_convert_i32_u(cJ)
	i2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = i2
	B2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = B2
	Fn9424(m, a+11408, a+1552, h)
	b = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	B3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = B3
	B4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = B4
cz:
	as = a + 9184
	B = h + 1
L:
	i3 = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = i3
	i4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538]))) = i4
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539]))) = ai
	i5 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = ai
	b6 = *(*int64)(unsafe.Add(b, uint32(as)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(as)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ai
	Fn8869(m, a+9056, a+1536, a+1520, a+1504)
	b = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	B5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = B5
	B6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = B6
	Fn10157(m, a+11408, a+1488, 623672, 5053344)
	b = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = i6
	Fn9920(m, a+11408, a+1472)
	b = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = i8
	B7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = B7
	i9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = i9
	ja = i8 & 4294967295
	if ja == 72 {
		goto cA
	}
	B8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = B8
	B9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = B9
	Fn9115(m, a+11408, a+1456)
	b = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = jb
	Fn10116(m, a+1440)
	b = m.M
cA:
	Fd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	db = base.I32_trunc_sat_f64_u(Fd)
	bu = c + db
	i = 0
k:
	if ja != 72 {
		goto cB
	}
	dc = *(*int32)(unsafe.Add(b, uint32(bu)))
	if dc <= i {
		goto M
	}
	if uint32(dc) <= uint32(i) {
		goto N
	}
	qL = *(*int32)(unsafe.Add(b, uint32(bu)+8))
	if uint32(qL) <= uint32(i) {
		goto N
	}
	qM = *(*int32)(unsafe.Add(b, uint32(bu)+4))
	X = *(*int64)(unsafe.Add(b, uint32(c+qM+i<<3)))
	if X == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(X) {
		goto cC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = X
O:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = jE
	CN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = CN
	if base.I32_wrap_i64(jE) != 0 {
		goto cD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(db)
	jF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544]))) = jF
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = jF
	CO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = CO
	Fn9424(m, a+9008, a+976, i)
	b = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
cD:
	C = i + 1
P:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = jH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = jH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = jG
	CP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = CP
	CQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = CQ
	Fn8778(m, a+8288, a+960)
	b = m.M
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545])))
	if 1 < uint64(jI+-1) {
		goto cE
	}
	lo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[546])))
	lp = float64(0)
	if base.F64_gt(lo, lp)|base.F64_lt(lo, lp) == 1 {
		goto a6
	}
a7:
	C5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = C5
	C6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = C6
	Fn10157(m, a+8992, a+816, 183536, 5053560)
	b = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	C7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = C7
	C8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = C8
	Fn10157(m, a+11408, a+800, 111736, 5053632)
	b = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = jO
	C9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = C9
	Da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Da
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = jO
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = jN
	Fn8757(m, a+11408, a+784, a+768)
	b = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	Db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = Db
	Dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = Dc
cF:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	if b8 == 0 {
		i = C
		goto k
	}
	Fg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	bw = base.I32_trunc_sat_f64_u(Fg)
	if b8 != 7 {
		goto cG
	}
	if bw == 0 {
		i = C
		goto k
	}
cG:
	jP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = jP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = jP
	dd = 0
	jQ = b8 & 4294967295
	if jQ == 72 {
		bx = dd
		goto cH
	}
	Dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Dd
	De = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = De
	Fn9115(m, a+11408, a+752)
	b = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = jS
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = jS
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = jR
	Fn10116(m, a+736)
	b = m.M
	Fh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	bx = base.I32_trunc_sat_f64_u(Fh)
cH:
	by = c + bx
	bz = c + bw
	o = dd
a8:
	if jQ != 72 {
		goto cI
	}
	de = *(*int32)(unsafe.Add(b, uint32(bz)))
	if de <= o {
		goto Q
	}
	if uint32(de) <= uint32(o) {
		goto R
	}
	rm = *(*int32)(unsafe.Add(b, uint32(bz)+8))
	if uint32(rm) <= uint32(o) {
		goto R
	}
	rn = *(*int32)(unsafe.Add(b, uint32(bz)+4))
	Z = *(*int64)(unsafe.Add(b, uint32(c+rn+o<<3)))
	if Z == 0 {
		goto R
	}
	if 18444492273895866367 < uint64(Z) {
		goto cJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = Z
S:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = jW
	Dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = Dm
	if base.I32_wrap_i64(jW) != 0 {
		goto cK
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[547]))) = base.F64_convert_i32_u(bw)
	jX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548]))) = jX
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = jX
	Dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Dn
	Fn9424(m, a+11408, a+672, o)
	b = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	Do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = Do
	Dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = Dp
cK:
	at = a + 8944
	au = o + 1
T:
	jY = *(*int64)(unsafe.Add(b, uint32(at)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(at)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = jZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = jZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = jY
	Dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Dq
	Dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Dr
	Fn8778(m, a+8224, a+656)
	b = m.M
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549])))
	if 1 < uint64(j0+-1) {
		goto cL
	}
	ls = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[550])))
	lt = float64(0)
	if base.F64_gt(ls, lt)|base.F64_lt(ls, lt) == 1 {
		goto a9
	}
ba:
	DC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = DC
	DD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = DD
	DE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = DE
	DF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = DF
	Fn8871(m, a+11408, a+544, a+528)
	b = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	DG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = DG
	DH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = DH
	o = au
	goto a8
b5:
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = ua
	Fn9207(m, a+11408, a+5968)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = ub
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = uc
	EM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	a9 = c + base.I32_trunc_sat_f64_u(EM)
	mx = *(*int32)(unsafe.Add(b, uint32(a9)))
	if uint32(mx) < 3 {
		goto U
	}
	my = *(*int32)(unsafe.Add(b, uint32(a9)+8))
	if uint32(my) <= 2 {
		goto U
	}
	mz = *(*int32)(unsafe.Add(b, uint32(a9)+4))
	I = *(*int64)(unsafe.Add(b, uint32(c+mz)+16))
	if I == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(I) {
		goto cM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = I
V:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551])))
	if 1 < uint64(ed+-1) {
		goto cN
	}
	kx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[552])))
	ky = float64(0)
	if base.F64_gt(kx, ky)|base.F64_lt(kx, ky) != 1 {
		goto W
	}
	goto s
h:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = base.F64_convert_i32_u(cv)
	eb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[554]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eb
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t7
	Fn9424(m, a+11408, a+208, u)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	EL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	bV = t8
	ch = EL
	goto aT
b6:
	if H&4398046511104 == 0 {
		goto cO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	EK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	bU = t6
	kw = EK
cP:
	if base.I32_wrap_i64(bU) != 0 {
		bV = bU
		ch = kw
		goto aT
	}
	goto h
cO:
	bU = int64(uint64(H)>>43) & 255
	kw = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto cP
U:
	ec = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = ec
	goto V
cM:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto V
W:
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = uf
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = ug
	ba = u
	goto b7
cN:
	if ed == 0 {
		goto W
	}
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = ud
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = ue
	mA = Fn10003(m, a+5952)
	b = m.M
	if mA != 0 {
		goto s
	}
	goto W
aU:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = eg
	eh = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555]))) = eh
	ei = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ei
	Fn9303(m, a+9264, a+160, a+144, 1512546099)
	b = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = un
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = uo
	cx = 0
	bb = Fn10106(m, cx, 2)
	b = m.M
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = up
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = uq
	Fn10109(m, bb, cx, a+128)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+bb))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = base.F64_convert_i32_u(bb)
	ej = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ej
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ur
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = us
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = uu
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = uw
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ux
	Fn9876(m, a+11408, a+112, a+96, a+80, a+64)
	b = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	u = ba
	goto aS
b8:
	if ee == 0 {
		goto aV
	}
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ul
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = um
	mB = Fn10003(m, a+176)
	b = m.M
	if mB == 0 {
		goto aV
	}
	goto aU
i:
	DI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	if DI != 0 {
		goto cQ
	}
	Fi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	if base.I32_trunc_sat_f64_u(Fi) == 0 {
		goto cR
	}
cQ:
	Fn10117(m)
	b = m.M
	DJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = DJ
	DK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = DK
	Fn9116(m, a+11408, a+512)
	b = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
cR:
	if aF != 0 {
		goto e
	}
	DL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = DL
	DM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = DM
	Fj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[491])))
	dg = base.I32_trunc_sat_f64_u(Fj)
	aG = c + dg
	dh = *(*int32)(unsafe.Add(b, uint32(aG)))
	if dh < 1 {
		goto e
	}
	rA = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	di = dh
	av = 0
	bA = c
cS:
	if uint32(di) <= uint32(av) {
		goto X
	}
	rB = *(*int32)(unsafe.Add(b, uint32(aG)+8))
	if uint32(rB) <= uint32(av) {
		goto X
	}
	rC = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	ab = *(*int64)(unsafe.Add(b, uint32(bA+rC)))
	if ab == 0 {
		goto X
	}
	if 18444492273895866367 < uint64(ab) {
		goto cT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = ab
Y:
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = j6
	DN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = DN
	if base.I32_wrap_i64(j6) != 0 {
		goto cU
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = base.F64_convert_i32_u(dg)
	j7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j7
	DO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = DO
	Fn9424(m, a+11408, a+496, av)
	b = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	DP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = DP
	DQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = DQ
cU:
	DR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = DR
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = aw
	aW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	rE = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if rE != 72 {
		goto cV
	}
	Fk = *(*float64)(unsafe.Add(b, uint32(l4)))
	rF = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Fk))+12))
	if rF == 0 {
		goto cW
	}
	DS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = DS
	DT = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = DT
	DU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = DU
	DV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = DV
	Fn10157(m, a+11408, a+384, 111680, 5058528)
	b = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = j9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = j9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = j8
	dj = 5
	Fn9120(m, a+11408, dj)
	b = m.M
	DW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = DW
	DX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = DX
	Fl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	p = c + base.I32_trunc_sat_f64_u(Fl)
	*(*uint8)(unsafe.Add(b, uint32(p)+19)) = uint8(aw)
	rH = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(rH)
	rI = 1987
	*(*uint16)(unsafe.Add(b, uint32(p)+17)) = uint16(rI)
	rJ = 7
	*(*uint8)(unsafe.Add(b, uint32(p)+20)) = uint8(rJ)
	*(*int64)(unsafe.Add(b, uint32(p)+32)) = 4694006797596360704
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4694006522718453760
	ka = 0
	*(*int64)(unsafe.Add(b, uint32(p)+40)) = ka
	*(*float64)(unsafe.Add(b, uint32(p)+48)) = aW
	*(*int64)(unsafe.Add(b, uint32(p)+56)) = ka
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(dj)
	dk = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[557])))
	if dk != 0 {
		goto cX
	}
	rK = Fn10115(m, 670696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(rK)
	kb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = kb
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = kb
	DY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = DY
	DZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = DZ
	D0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = D0
	Fn9394(m, a+11408, a+368, 2427504, a+352)
	b = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
cY:
	D1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = D1
	D2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = D2
	D3 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	D4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	D5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D5
	D6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D6
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = D4
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = D3
	Fn9870(m, a+11408, a+336, a+320, a+304)
	b = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
cZ:
	Fn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	Eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = Eh
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = Fn
c0:
	dq = av + 1
	dr = *(*int32)(unsafe.Add(b, uint32(aG)))
	if dq < dr {
		di = dr
		av = dq
		bA = bA + 8
		goto cS
	}
	goto e
z:
	aF = 0
	goto i
A:
	et = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = et
	goto B
ck:
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = uR
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = uS
	Fn9207(m, a+11408, a+5840)
	b = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = uU
	EP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	be = c + base.I32_trunc_sat_f64_u(EP)
	mR = *(*int32)(unsafe.Add(b, uint32(be)))
	if uint32(mR) < 3 {
		goto Z
	}
	mS = *(*int32)(unsafe.Add(b, uint32(be)+8))
	if uint32(mS) <= 2 {
		goto Z
	}
	mT = *(*int32)(unsafe.Add(b, uint32(be)+4))
	K = *(*int64)(unsafe.Add(b, uint32(c+mT)+16))
	if K == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(K) {
		goto c1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = K
aa:
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558])))
	if 1 < uint64(es+-1) {
		goto c2
	}
	kB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[559])))
	kC = float64(0)
	if base.F64_gt(kB, kC)|base.F64_lt(kB, kC) == 1 {
		goto z
	}
	al = a + 9152
	am = k
	goto C
cl:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto B
Z:
	er = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = er
	goto aa
c1:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto aa
c2:
	cD = a + 9152
	if es == 0 {
		al = cD
		am = k
		goto C
	}
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = uV
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = uW
	mU = Fn10003(m, a+5824)
	b = m.M
	if mU != 0 {
		goto z
	}
	al = cD
	am = k
	goto C
D:
	aA = 0
	goto H
E:
	eD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = eD
	goto F
co:
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = u5
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = u6
	Fn9207(m, a+11408, a+5744)
	b = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = u7
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = u8
	ES = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	bg = c + base.I32_trunc_sat_f64_u(ES)
	m1 = *(*int32)(unsafe.Add(b, uint32(bg)))
	if uint32(m1) < 3 {
		goto ab
	}
	m2 = *(*int32)(unsafe.Add(b, uint32(bg)+8))
	if uint32(m2) <= 2 {
		goto ab
	}
	m3 = *(*int32)(unsafe.Add(b, uint32(bg)+4))
	N = *(*int64)(unsafe.Add(b, uint32(c+m3)+16))
	if N == 0 {
		goto ab
	}
	if 18444492273895866367 < uint64(N) {
		goto c3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = N
ac:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560])))
	if 1 < uint64(eC+-1) {
		goto c4
	}
	kD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[561])))
	kE = float64(0)
	if base.F64_gt(kD, kE)|base.F64_lt(kD, kE) == 1 {
		goto D
	}
	an = a + 9152
	ao = l
	goto G
cp:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto F
ab:
	eB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = eB
	goto ac
c3:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto ac
c4:
	cG = a + 9152
	if eC == 0 {
		an = cG
		ao = l
		goto G
	}
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = va
	m4 = Fn10003(m, a+5728)
	b = m.M
	if m4 != 0 {
		goto D
	}
	an = cG
	ao = l
	goto G
a4:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = eK
	eL = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562]))) = eL
	eM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563]))) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = eM
	Fn9303(m, a+11408, a+5664, a+5648, -1535856657)
	b = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = eN
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = vl
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = vm
	Fn9870(m, a+11408, a+5632, a+5616, a+5600)
	b = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = vn
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = vo
	goto cs
cr:
	if eI == 0 {
		goto a5
	}
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = vh
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = vi
	m6 = Fn10003(m, a+5680)
	b = m.M
	if m6 == 0 {
		goto a5
	}
	goto a4
ct:
	cI = 1
	if eP == 0 {
		aA = cI
		goto H
	}
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = vw
	na = Fn10003(m, a+5552)
	b = m.M
	if na != 0 {
		l = ao
		goto a3
	}
	aA = cI
	goto H
J:
	i0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = i0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = i0
	goto K
I:
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	if vK != 0 {
		goto c5
	}
	EW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	if base.I32_trunc_sat_f64_u(EW) == 0 {
		goto c6
	}
c5:
	Fn10117(m)
	b = m.M
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = vM
	Fn9116(m, a+11408, a+5440)
	b = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
c6:
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = vN
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = vO
	Fn10157(m, a+11408, a+5424, 622176, 5054208)
	b = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = bZ
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = eX
	eY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = eX
	eZ = bZ & 4294967295
	if eZ == 72 {
		goto c7
	}
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = vP
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = vQ
	Fn9115(m, a+11408, a+5408)
	b = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = e0
	Fn10116(m, a+5392)
	b = m.M
c7:
	EX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	cM = base.I32_trunc_sat_f64_u(EX)
	bk = c + cM
	e2 = eZ
	s = 0
c8:
	if base.I32_wrap_i64(e2) != 72 {
		goto c9
	}
	cN = *(*int32)(unsafe.Add(b, uint32(bk)))
	if cN <= s {
		goto ad
	}
	if uint32(cN) <= uint32(s) {
		goto ae
	}
	no = *(*int32)(unsafe.Add(b, uint32(bk)+8))
	if uint32(no) <= uint32(s) {
		goto ae
	}
	np = *(*int32)(unsafe.Add(b, uint32(bk)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(c+np+s<<3)))
	if Q == 0 {
		goto ae
	}
	if 18444492273895866367 < uint64(Q) {
		goto da
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = Q
af:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = e6
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = vX
	if base.I32_wrap_i64(e6) != 0 {
		goto db
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[564]))) = base.F64_convert_i32_u(cM)
	e7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[565]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = e7
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = vY
	Fn9424(m, a+11408, a+5344, s)
	b = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = v0
db:
	ap = a + 9184
	aB = s + 1
ag:
	aO = *(*int64)(unsafe.Add(b, uint32(ap)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(ap)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = aO
	Fn10157(m, a+11408, a+5328, 3152, 5054280)
	b = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = e8
	Fn10157(m, a+11408, a+5312, 139696, 5054352)
	b = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = fa
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = v1
	f = 1
	v = base.I32_wrap_i64(fa)
	if v|128 != 195 {
		e = f
		goto b
	}
	EZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	g = c + base.I32_trunc_sat_f64_u(EZ)
	ny = *(*int32)(unsafe.Add(b, uint32(g)))
	switch ny + -7 {
	case 0:
		goto dc
	default:
		e = f
	case 2:
		goto dd
	case 3:
		goto de
	case 5:
		goto df
	case 7:
		goto dg
	case 8:
		goto dh
	case 9:
		goto di
	}
b:
	AN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	if AN != 0 {
		goto dj
	}
	Fb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	if base.I32_trunc_sat_f64_u(Fb) == 0 {
		goto dk
	}
dj:
	Fn10117(m)
	b = m.M
	AO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = AO
	AP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = AP
	Fn9116(m, a+11408, a+2192)
	b = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
dk:
	if e != 0 {
		aF = bh
		goto i
	}
	AQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = AQ
	AR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = AR
	Fn10157(m, a+11408, a+2176, 622144, 5058024)
	b = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = b4
	AS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = AS
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = ah
	qf = *(*int32)(unsafe.Add(b, uint32(ac)))
	az = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	iy = b4 + -1
	if 3 < uint64(iy) {
		goto ah
	}
	switch base.I32_wrap_i64(iy) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto dl
	}
	iz = base.I64_reinterpret_f64(az)
	if 18444492273895866367 < uint64(iz) {
		goto dm
	}
	iA = iz
dn:
	b5 = iA
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = b5
	AU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = AU
	AV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = AV
	AW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = AW
	AX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = AX
	AY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = AY
	AZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = AZ
	Fn9927(m, a+9248, 2, mL+7374, a+2160, qf, a+2144, a+2128, 1, a+7184)
	b = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	A0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = A0
	A1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = A1
	Fn9115(m, a+11408, a+2112)
	b = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = iB
	Fn10116(m, a+2096)
	b = m.M
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aS
	A2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = A2
	A3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = A3
	c8 = 0
	qi = Fn9956(m, a+2080, a+2064, c8)
	b = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	if qi != 0 {
		aE = c8
		goto ai
	}
do:
	A4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = A4
	A5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = A5
	Fn9957(m, a+11408, a+2048)
	b = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	A6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = A6
	A7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = A7
	A8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = A8
	A9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = A9
	ql = Fn9958(m, a+2032)
	b = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql == 0 {
		goto dp
	}
	Ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = Ba
	Bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = Bb
	Fn9477(m, a+11408, a+2016)
	b = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	Bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = Bc
	Bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = Bd
dp:
	Be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = Be
	Bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = Bf
	Bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = Bg
	Bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = Bh
	Fn8778(m, a+7152, a+2000)
	b = m.M
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if 1 < uint64(iD+-1) {
		goto dq
	}
	lb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	lc = float64(0)
	if base.F64_gt(lb, lc)|base.F64_lt(lb, lc) == 1 {
		goto bc
	}
bd:
	Bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = Bu
	Bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Bv
	Fn10157(m, a+11408, a+1856, 183536, 5058240)
	b = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = iM
	Fn10157(m, a+11408, a+1840, 111736, 5058312)
	b = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = iP
	Bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = Bw
	Bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = Bx
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = iP
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = iO
	Fn8758(m, a+11408, a+1824, a+1808)
	b = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	By = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = By
	Bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = Bz
dr:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	if 1 < uint64(iQ+-1) {
		goto ds
	}
	c9 = 1
	ld = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	le = float64(0)
	if base.F64_gt(ld, le)|base.F64_lt(ld, le) == c9 {
		aE = c9
		goto ai
	}
be:
	aT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aT
	BC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = BC
	BD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = BD
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aT
	da = 0
	qx = Fn9956(m, a+1776, a+1760, da)
	b = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	if qx == 0 {
		goto do
	}
	aE = da
ai:
	BE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	if BE != 0 {
		goto dt
	}
	Fc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	if base.I32_trunc_sat_f64_u(Fc) == 0 {
		goto du
	}
dt:
	Fn10117(m)
	b = m.M
	BF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = BF
	BG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = BG
	Fn9116(m, a+11408, a+1744)
	b = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
du:
	if aE != 0 {
		aF = bh
		goto i
	}
	BH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = BH
	BI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = BI
	Fn8778(m, a+7120, a+1728)
	b = m.M
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if 1 < uint64(iR+-1) {
		goto dv
	}
	lf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	lg = float64(0)
	if base.F64_gt(lf, lg)|base.F64_lt(lf, lg) == 1 {
		goto bf
	}
bg:
	BV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = BV
	BW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = BW
	Fn10157(m, a+11408, a+1600, 111736, 5058456)
	b = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = iZ
	BX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = BX
	BY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = BY
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = iY
	Fn8871(m, a+11408, a+1584, a+1568)
	b = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	BZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = BZ
	B0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = B0
	k = am
	goto a2
cx:
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = vE
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = vF
	Fn9207(m, a+11408, a+5472)
	b = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = vG
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = vH
	EV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	bj = c + base.I32_trunc_sat_f64_u(EV)
	nh = *(*int32)(unsafe.Add(b, uint32(bj)))
	if uint32(nh) < 3 {
		goto aj
	}
	ni = *(*int32)(unsafe.Add(b, uint32(bj)+8))
	if uint32(ni) <= 2 {
		goto aj
	}
	nj = *(*int32)(unsafe.Add(b, uint32(bj)+4))
	P = *(*int64)(unsafe.Add(b, uint32(c+nj)+16))
	if P == 0 {
		goto aj
	}
	if 18444492273895866367 < uint64(P) {
		goto dw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = P
ak:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566])))
	if 1 < uint64(eW+-1) {
		goto dx
	}
	kJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[567])))
	kK = float64(0)
	if base.F64_gt(kJ, kK)|base.F64_lt(kJ, kK) != 1 {
		as = a + 9152
		B = h
		goto L
	}
	goto I
cy:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto K
aj:
	eV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = eV
	goto ak
dw:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto ak
dx:
	cL = a + 9152
	if eW == 0 {
		as = cL
		B = h
		goto L
	}
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = vI
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = vJ
	nk = Fn10003(m, a+5456)
	b = m.M
	if nk == 0 {
		as = cL
		B = h
		goto L
	}
	goto I
ad:
	e = 0
	goto b
ae:
	e5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = e5
	goto af
c9:
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = vR
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = vS
	Fn9207(m, a+11408, a+5376)
	b = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = vT
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = vU
	EY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	bl = c + base.I32_trunc_sat_f64_u(EY)
	nr = *(*int32)(unsafe.Add(b, uint32(bl)))
	if uint32(nr) < 3 {
		goto al
	}
	ns = *(*int32)(unsafe.Add(b, uint32(bl)+8))
	if uint32(ns) <= 2 {
		goto al
	}
	nt = *(*int32)(unsafe.Add(b, uint32(bl)+4))
	R = *(*int64)(unsafe.Add(b, uint32(c+nt)+16))
	if R == 0 {
		goto al
	}
	if 18444492273895866367 < uint64(R) {
		goto dy
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = R
am:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568])))
	if 1 < uint64(e4+-1) {
		goto dz
	}
	kL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[569])))
	kM = float64(0)
	if base.F64_gt(kL, kM)|base.F64_lt(kL, kM) == 1 {
		goto ad
	}
	ap = a + 8928
	aB = s
	goto ag
da:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto af
al:
	e3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = e3
	goto am
dy:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto am
dz:
	cO = a + 8928
	if e4 == 0 {
		ap = cO
		aB = s
		goto ag
	}
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = vV
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = vW
	nu = Fn10003(m, a+5360)
	b = m.M
	if nu != 0 {
		goto ad
	}
	ap = cO
	aB = s
	goto ag
c:
	AM = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))))
	e2 = AM
	s = aB
	goto c8
bh:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	if ig == 0 {
		goto c
	}
	if ig != 7 {
		goto dA
	}
	Fa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	if base.I32_trunc_sat_f64_u(Fa) == 0 {
		goto c
	}
dA:
	Ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = Ao
	Ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = Ap
	Fn8778(m, a+7840, a+2496)
	b = m.M
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570])))
	if 1 < uint64(ih+-1) {
		goto dB
	}
	k9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[571])))
	la = float64(0)
	if base.F64_gt(k9, la)|base.F64_lt(k9, la) == 1 {
		goto bi
	}
bj:
	AE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = AE
	AF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = AF
	Fn10157(m, a+11408, a+2320, 594632, 5055216)
	b = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = it
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = it
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = is
	Fn10157(m, a+11408, a+2304, 183536, 5055288)
	b = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = iu
	Fn10157(m, a+11408, a+2288, 111736, 5055360)
	b = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = ix
	AG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = AG
	AH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = AH
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = iw
	AI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = AI
	AJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = AJ
	Fn8759(m, a+11408, a+2272, a+2256, a+2240)
	b = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	AK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = AK
	AL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = AL
	goto c
an:
	Ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = Ai
	Aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = Aj
	Fn10157(m, a+11408, a+2592, 3152, 5054712)
	b = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = h7
	Fn10157(m, a+11408, a+2576, 594416, 5054784)
	b = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = h9
	Fn10157(m, a+11408, a+2560, 183536, 5054856)
	b = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ib
	Fn10157(m, a+11408, a+2544, 111736, 5054928)
	b = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = ie
	Ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = Ak
	Al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = Al
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = id
	Fn8757(m, a+11408, a+2528, a+2512)
	b = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	Am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = Am
	An = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = An
	goto bh
l:
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = yk
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = yl
	Fn10157(m, a+11408, a+3984, 3152, 5056296)
	b = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = gM
	Fn10157(m, a+11408, a+3968, 139696, 5056368)
	b = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = gO
	oZ = Fn10129(m, a+3952, 98904, 14)
	b = m.M
	if oZ == 0 {
		goto c
	}
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = ym
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = yn
	Fn10157(m, a+11408, a+3936, 3152, 5056440)
	b = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = gQ
	Fn10157(m, a+11408, a+3920, 129200, 5056512)
	b = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = gS
	Fn10157(m, a+11408, a+3904, 183536, 5056584)
	b = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = gU
	Fn5798(m, a+11408, a+3888)
	b = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	if 1 < uint64(gW+-1) {
		goto dC
	}
	k0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	k1 = float64(0)
	if base.F64_gt(k0, k1)|base.F64_lt(k0, k1) == 1 {
		goto bk
	}
	goto c
ao:
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = ya
	Fn10157(m, a+11408, a+4144, 594632, 5056080)
	b = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = gD
	Fn10157(m, a+11408, a+4128, 183536, 5056152)
	b = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = gF
	Fn10157(m, a+11408, a+4112, 111736, 5056224)
	b = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = gH
	oS = *(*int32)(unsafe.Add(b, _consts[124]))
	if oS != 0 {
		kZ = float64(87744)
		goto dD
	}
	oT = Fn9340(m)
	b = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	kZ = base.F64_convert_i32_u(oT)
dD:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[572]))) = kZ
	gJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[573]))) = gJ
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[574]))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[575]))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[576]))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = gJ
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = yc
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = y
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = yd
	Fn9128(m, a+11408, a+4096, a+4080, a+4064, a+4048)
	b = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = gL
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ye
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = yg
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = yh
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = gK
	Fn8759(m, a+11408, a+4032, a+4016, a+4000)
	b = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = yi
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = yj
	goto l
dE:
	gB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578]))) = gB
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = x7
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = x8
	gC = 4693366194634227712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579]))) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gB
	oO = Fn10130(m, a+2224, a+2208)
	b = m.M
	if oO != 0 {
		goto c
	}
	e = f
	goto b
ap:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[580]))) = b1
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = wC
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = wD
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = wE
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = wF
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = wG
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = wH
	Fn9927(m, a+11408, 2, aX+7352, a+5040, nX, a+5024, a+5008, 1, a+7720)
	b = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = fM
	Fn9115(m, a+11408, a+4992)
	b = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = fO
	Fn10116(m, a+4976)
	b = m.M
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = aQ
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = wI
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = wJ
	n8 = Fn9956(m, a+4960, a+4944, 0)
	b = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	if n8 != 0 {
		goto bl
	}
dF:
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = wK
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = wL
	Fn9957(m, a+11408, a+4928)
	b = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = wM
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = wN
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = wO
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = wP
	ob = Fn9958(m, a+4912)
	b = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	if ob == 0 {
		goto dG
	}
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = wQ
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = wR
	Fn9477(m, a+11408, a+4896)
	b = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = wS
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = wT
dG:
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = wV
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = wW
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = wX
	Fn8778(m, a+7688, a+4880)
	b = m.M
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589])))
	if 1 < uint64(fQ+-1) {
		goto dH
	}
	kP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[590])))
	kQ = float64(0)
	if base.F64_gt(kP, kQ)|base.F64_lt(kP, kQ) == 1 {
		goto bm
	}
bn:
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = xa
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = xb
	Fn10157(m, a+11408, a+4736, 183536, 5055648)
	b = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = fZ
	Fn10157(m, a+11408, a+4720, 111736, 5055720)
	b = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = f2
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = xc
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = xd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = f1
	Fn8757(m, a+11408, a+4704, a+4688)
	b = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = xe
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = xf
dI:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	if b2 == 0 {
		goto m
	}
	E0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	bm = base.I32_trunc_sat_f64_u(E0)
	if b2 != 7 {
		goto dJ
	}
	if bm == 0 {
		goto m
	}
dJ:
	f3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = f3
	cX = 0
	f4 = b2 & 4294967295
	if f4 == 72 {
		bn = cX
		goto dK
	}
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = xg
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = xh
	Fn9115(m, a+11408, a+4672)
	b = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = f5
	Fn10116(m, a+4656)
	b = m.M
	E1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	bn = base.I32_trunc_sat_f64_u(E1)
dK:
	bo = c + bn
	bp = c + bm
	n = cX
bo:
	if f4 != 72 {
		goto dL
	}
	cY = *(*int32)(unsafe.Add(b, uint32(bp)))
	if cY <= n {
		goto aq
	}
	if uint32(cY) <= uint32(n) {
		goto ar
	}
	on = *(*int32)(unsafe.Add(b, uint32(bp)+8))
	if uint32(on) <= uint32(n) {
		goto ar
	}
	oo = *(*int32)(unsafe.Add(b, uint32(bp)+4))
	S = *(*int64)(unsafe.Add(b, uint32(c+oo+n<<3)))
	if S == 0 {
		goto ar
	}
	if 18444492273895866367 < uint64(S) {
		goto dM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = S
as:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = ga
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = xp
	if base.I32_wrap_i64(ga) != 0 {
		goto dN
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[591]))) = base.F64_convert_i32_u(bm)
	gb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[592]))) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = gb
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = xq
	Fn9424(m, a+11408, a+4592, n)
	b = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = xr
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = xs
dN:
	aq = a + 8912
	ar = n + 1
at:
	gc = *(*int64)(unsafe.Add(b, uint32(aq)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(aq)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = gc
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = xt
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = xu
	Fn8778(m, a+7624, a+4576)
	b = m.M
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593])))
	if 1 < uint64(ge+-1) {
		goto dO
	}
	kT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[594])))
	kU = float64(0)
	if base.F64_gt(kT, kU)|base.F64_lt(kT, kU) == 1 {
		goto bp
	}
bq:
	xF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = xF
	xG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = xG
	xH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = xH
	xI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = xI
	Fn8871(m, a+11408, a+4464, a+4448)
	b = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = xJ
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = xK
	n = ar
	goto bo
au:
	b1 = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ay)) | -2251799813685248
	goto ap
dP:
	if base.F64_ge(ay, float64(0)) == 0 {
		goto dQ
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) != 0 {
		goto au
	}
dQ:
	wB = Fn9997(m, ay)
	b = m.M
	b1 = wB
	goto ap
dR:
	fK = base.I64_reinterpret_f64(ay)
	if 18444492273895866367 < uint64(fK) {
		goto dS
	}
	fL = fK
dT:
	b1 = fL
	goto ap
dU:
	fv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[595]))) = fv
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = wl
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = wm
	fw = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[596]))) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = fv
	nY = Fn10130(m, a+2800, a+2784)
	b = m.M
	if nY == 0 {
		e = f
		goto b
	}
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = wn
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = wo
	Fn8778(m, a+7872, a+2768)
	b = m.M
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[597])))
	if 1 < uint64(fx+-1) {
		goto dV
	}
	kN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[598])))
	kO = float64(0)
	if base.F64_gt(kN, kO)|base.F64_lt(kN, kO) == 1 {
		goto br
	}
	goto an
d:
	fr = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[599]))) = fr
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[600]))) = af
	fs = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[601]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[602]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[603]))) = af
	ft = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604]))) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = af
	Fn8869(m, a+8880, a+5104, a+5088, a+5072)
	b = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = wi
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = wj
	Fn10157(m, a+11408, a+5056, 3152, 5055432)
	b = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = b0
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = wk
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[581]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[586]))) = ag
	nX = *(*int32)(unsafe.Add(b, uint32(ac)))
	ay = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	fu = b0 + -1
	if 3 < uint64(fu) {
		goto au
	}
	switch base.I32_wrap_i64(fu) {
	default:
		goto dR
	case 1, 2:
		goto au
	case 3:
		goto dP
	}
dg:
	if v != 195 {
		goto dW
	}
	nS = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cW = nS
dX:
	if cW != 67 {
		e = f
		goto b
	}
	fp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605]))) = fp
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = wg
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = wh
	fq = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = fp
	nU = Fn10130(m, a+5296, a+5280)
	b = m.M
	if nU == 0 {
		e = f
		goto b
	}
	goto d
dh:
	if v != 195 {
		goto dY
	}
	nP = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cV = nP
dZ:
	if cV != 84 {
		e = f
		goto b
	}
	fn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607]))) = fn
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = we
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = wf
	fo = 4681729856919044096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = fn
	nR = Fn10130(m, a+5264, a+5248)
	b = m.M
	if nR != 0 {
		goto d
	}
	e = f
	goto b
di:
	if v != 195 {
		goto d0
	}
	nM = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cU = nM
d1:
	if cU != 66 {
		e = f
		goto b
	}
	fl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609]))) = fl
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = wc
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = wd
	fm = 4681477519000469504
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[610]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = fl
	nO = Fn10130(m, a+5232, a+5216)
	b = m.M
	if nO != 0 {
		goto d
	}
	e = f
	goto b
df:
	if v != 195 {
		goto d2
	}
	nI = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cS = nI
d3:
	cT = cS & 65535
	if cT == 80 {
		goto d4
	}
	if cT != 67 {
		e = f
		goto b
	}
	fh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[611]))) = fh
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = v8
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = v9
	fi = 4693393338827538432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[612]))) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = fh
	nK = Fn10130(m, a+5168, a+5152)
	b = m.M
	if nK != 0 {
		goto d
	}
	e = f
	goto b
de:
	if v != 195 {
		goto d5
	}
	nE = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cR = nE
d6:
	switch cR&65535 + -76 {
	case 0:
		goto d7
	case 1:
		goto d8
	default:
		e = f
		goto b
	}
dc:
	if v != 195 {
		goto d9
	}
	nB = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cQ = nB
ea:
	if cQ != 74 {
		e = f
		goto b
	}
	fb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613]))) = fb
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = v2
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = v3
	fc = 4681907428046929920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[614]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = fb
	nD = Fn10130(m, a+2832, a+2816)
	b = m.M
	if nD != 0 {
		goto c
	}
	e = f
	goto b
dd:
	if v != 195 {
		goto eb
	}
	nz = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	cP = nz
ec:
	switch cP&65535 + -76 {
	case 0:
		goto dU
	default:
		e = f
		goto b
	case 4:
		goto dE
	}
eb:
	nA = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cP = nA
	goto ec
d9:
	nC = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cQ = nC
	goto ea
d5:
	nF = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cR = nF
	goto d6
d8:
	ff = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[615]))) = ff
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = v6
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = v7
	fg = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[616]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ff
	nH = Fn10130(m, a+5136, a+5120)
	b = m.M
	if nH != 0 {
		goto d
	}
	e = f
	goto b
d7:
	fd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[617]))) = fd
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = v4
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = v5
	fe = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[618]))) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = fd
	nG = Fn10130(m, a+2864, a+2848)
	b = m.M
	if nG != 0 {
		goto c
	}
	e = f
	goto b
d2:
	nJ = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cS = nJ
	goto d3
d4:
	fj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[619]))) = fj
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = wa
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = wb
	fk = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[620]))) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = fj
	nL = Fn10130(m, a+5200, a+5184)
	b = m.M
	if nL != 0 {
		goto d
	}
	e = f
	goto b
d0:
	nN = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cU = nN
	goto d1
dY:
	nQ = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cV = nQ
	goto dZ
dW:
	nT = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	cW = nT
	goto dX
br:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = fz
	fA = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[621]))) = fA
	fB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[622]))) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fB
	Fn9303(m, a+11408, a+2736, a+2720, -1892672149)
	b = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = ws
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = wu
	Fn10157(m, a+11408, a+2704, 3152, 5054424)
	b = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = fC
	Fn10157(m, a+11408, a+2688, 594416, 5054496)
	b = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = fE
	Fn10157(m, a+11408, a+2672, 183536, 5054568)
	b = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = fG
	Fn10157(m, a+11408, a+2656, 111736, 5054640)
	b = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = fJ
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = wv
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ww
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = wx
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = wy
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fI
	Fn9870(m, a+11408, a+2640, a+2624, a+2608)
	b = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = wz
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = wA
	goto bh
dV:
	if fx == 0 {
		goto an
	}
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = wp
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = wq
	nZ = Fn10003(m, a+2752)
	b = m.M
	if nZ == 0 {
		goto an
	}
	goto br
dS:
	fL = 9221120237041090560
	goto dT
bl:
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	if xN != 0 {
		goto ed
	}
	E2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	if base.I32_trunc_sat_f64_u(E2) == 0 {
		goto ee
	}
ed:
	Fn10117(m)
	b = m.M
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = xO
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = xP
	Fn9116(m, a+11408, a+4400)
	b = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
ee:
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = xQ
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = xR
	Fn8796(m, a+7592, a+4384)
	b = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	kV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[623])))
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[624])))
	if gj != 1 {
		goto ef
	}
	if base.F64_ne(kV, float64(0)) != 0 {
		goto av
	}
	goto l
bm:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = fS
	fT = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[625]))) = fT
	fU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[626]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = fU
	Fn9303(m, a+11408, a+4848, a+4832, -1892672149)
	b = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = w0
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = w1
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = w2
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = w3
	Fn10157(m, a+11408, a+4816, 183536, 5055504)
	b = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = fV
	Fn10157(m, a+11408, a+4800, 111736, 5055576)
	b = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = fY
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = w4
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = w5
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = w6
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = w7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = fX
	Fn9870(m, a+11408, a+4784, a+4768, a+4752)
	b = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = w8
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = w9
	goto dI
dH:
	if fQ == 0 {
		goto bn
	}
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = wY
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = wZ
	oe = Fn10003(m, a+4864)
	b = m.M
	if oe == 0 {
		goto bn
	}
	goto bm
m:
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588]))) = aR
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = xL
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = xM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = aR
	oA = Fn9956(m, a+4432, a+4416, 0)
	b = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA == 0 {
		goto dF
	}
	goto bl
ar:
	f9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = f9
	goto as
aq:
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	if xm != 0 {
		goto eg
	}
	if bn == 0 {
		goto m
	}
eg:
	Fn10117(m)
	b = m.M
	xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = xn
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = xo
	Fn9116(m, a+11408, a+4608)
	b = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	goto m
dL:
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = xj
	Fn9207(m, a+8864, a+4640)
	b = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(b, uint32(bo)))
	if uint32(oq) < 3 {
		goto aw
	}
	or = *(*int32)(unsafe.Add(b, uint32(bo)+8))
	if uint32(or) <= 2 {
		goto aw
	}
	os = *(*int32)(unsafe.Add(b, uint32(bo)+4))
	T = *(*int64)(unsafe.Add(b, uint32(c+os)+16))
	if T == 0 {
		goto aw
	}
	if 18444492273895866367 < uint64(T) {
		goto eh
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = T
ax:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627])))
	if 1 < uint64(f8+-1) {
		goto ei
	}
	kR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[628])))
	kS = float64(0)
	if base.F64_gt(kR, kS)|base.F64_lt(kR, kS) != 1 {
		aq = a + 8864
		ar = n
		goto at
	}
	goto aq
dM:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto as
aw:
	f7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = f7
	goto ax
eh:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto ax
ei:
	cZ = a + 8864
	if f8 == 0 {
		aq = cZ
		ar = n
		goto at
	}
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = xk
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = xl
	ot = Fn10003(m, a+4624)
	b = m.M
	if ot == 0 {
		aq = cZ
		ar = n
		goto at
	}
	goto aq
bp:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = gg
	gh = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[629]))) = gh
	gi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[630]))) = gi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = gi
	Fn9303(m, a+8848, a+4544, a+4528, -130334799)
	b = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = xx
	xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = xy
	xz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = xz
	xA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = xA
	xB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = xB
	xC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = xC
	Fn9870(m, a+11408, a+4512, a+4496, a+4480)
	b = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = xD
	xE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = xE
	n = ar
	goto bo
dO:
	if ge == 0 {
		goto bq
	}
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = xv
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = xw
	ow = Fn10003(m, a+4560)
	b = m.M
	if ow == 0 {
		goto bq
	}
	goto bp
av:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = gk
	Fn8778(m, a+7576, a+4368)
	b = m.M
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[631])))
	if 1 < uint64(gm+-1) {
		goto ej
	}
	kW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[632])))
	kX = float64(0)
	if base.F64_gt(kW, kX)|base.F64_lt(kW, kX) == 1 {
		goto bs
	}
	goto ao
ef:
	if base.I32_wrap_i64(gj) != 1 {
		goto av
	}
	if base.I32_trunc_sat_f64_u(kV) == 0 {
		goto l
	}
	goto av
bs:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = gn
	Fn10157(m, a+11408, a+4336, 3128, 5055792)
	b = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = gq
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = xU
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = xV
	Fn10157(m, a+11408, a+4320, 594632, 5055864)
	b = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = gs
	Fn10157(m, a+11408, a+4304, 183536, 5055936)
	b = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = gu
	Fn10157(m, a+11408, a+4288, 111736, 5056008)
	b = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = gw
	oJ = *(*int32)(unsafe.Add(b, _consts[124]))
	if oJ != 0 {
		kY = float64(87744)
		goto ek
	}
	oK = Fn9340(m)
	b = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	kY = base.F64_convert_i32_u(oK)
ek:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[633]))) = kY
	gy = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[634]))) = gy
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[635]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[636]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[637]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[638]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = gy
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = xW
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = xX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = x
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = xY
	Fn9128(m, a+11408, a+4272, a+4256, a+4240, a+4224)
	b = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = gA
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = xZ
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = x0
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = x1
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = x2
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = x3
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = x4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = gA
	Fn9876(m, a+11408, a+4208, a+4192, a+4176, a+4160)
	b = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = x5
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = x6
	goto l
ej:
	if gm == 0 {
		goto ao
	}
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = xS
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = xT
	oE = Fn10003(m, a+4352)
	b = m.M
	if oE == 0 {
		goto ao
	}
	goto bs
bk:
	yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = yq
	yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = yr
	Fn10157(m, a+11408, a+3856, 3152, 5056656)
	b = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = gX
	Fn10157(m, a+11408, a+3840, 459608, 5056728)
	b = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = gZ
	ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = ys
	if base.I32_wrap_i64(gZ) != 72 {
		goto el
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = 1
	E3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	o7 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(E3))))
	k2 = base.F64_convert_i32_u(o7)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = k2
	k4 = k2
em:
	if base.F64_eq(k4, float64(1)) != 0 {
		goto bt
	}
	goto c
dC:
	if gW == 0 {
		goto c
	}
	yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = yo
	yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = yp
	o4 = Fn10003(m, a+3872)
	b = m.M
	if o4 == 0 {
		goto c
	}
	goto bk
bt:
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = yw
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = yx
	Fn10157(m, a+11408, a+3808, 3152, 5056800)
	b = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = g0
	Fn10157(m, a+11408, a+3792, 459608, 5056872)
	b = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = g2
	yy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = yy
	c0 = base.I32_wrap_i64(g2)
	if c0 != 72 {
		goto en
	}
	E4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	c1 = base.I32_trunc_sat_f64_u(E4)
	bq = c + c1
	pb = *(*int32)(unsafe.Add(b, uint32(bq)))
	if pb == 0 {
		goto ay
	}
	pc = *(*int32)(unsafe.Add(b, uint32(bq)+8))
	if pc == 0 {
		goto ay
	}
	pd = *(*int32)(unsafe.Add(b, uint32(bq)+4))
	U = *(*int64)(unsafe.Add(b, uint32(c+pd)))
	if U == 0 {
		goto ay
	}
	if 18444492273895866367 < uint64(U) {
		goto eo
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = U
az:
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = g8
	yH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = yH
	if base.I32_wrap_i64(g8) != 0 {
		goto ep
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[639]))) = base.F64_convert_i32_u(c1)
	g9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[640]))) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = g9
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = yI
	Fn9424(m, a+11408, a+3712, 0)
	b = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = yJ
	yK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = yK
ep:
	yL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = yL
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = yM
bu:
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = yN
	yO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = yO
	Fn10157(m, a+11408, a+3696, 139696, 5056944)
	b = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ha
	pi = Fn10129(m, a+3680, 102208, 10)
	b = m.M
	if pi == 0 {
		goto c
	}
	yP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = yP
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = yQ
	Fn8778(m, a+7416, a+3664)
	b = m.M
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[641])))
	if 1 < uint64(hc+-1) {
		goto eq
	}
	k5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[642])))
	k6 = float64(0)
	if base.F64_gt(k5, k6)|base.F64_lt(k5, k6) == 1 {
		goto bv
	}
bw:
	zk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = zk
	zl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = zl
	Fn10157(m, a+11408, a+3408, 3152, 5057304)
	b = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = hv
	Fn10157(m, a+11408, a+3392, 459608, 5057376)
	b = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = hx
	zm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = zm
	c4 = base.I32_wrap_i64(hx)
	if c4 != 72 {
		goto er
	}
	E6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	c5 = base.I32_trunc_sat_f64_u(E6)
	bs = c + c5
	py = *(*int32)(unsafe.Add(b, uint32(bs)))
	if py == 0 {
		goto aA
	}
	pz = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	if pz == 0 {
		goto aA
	}
	pA = *(*int32)(unsafe.Add(b, uint32(bs)+4))
	W = *(*int64)(unsafe.Add(b, uint32(c+pA)))
	if W == 0 {
		goto aA
	}
	if 18444492273895866367 < uint64(W) {
		goto es
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = W
aB:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = hD
	zv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = zv
	if base.I32_wrap_i64(hD) != 0 {
		goto et
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = base.F64_convert_i32_u(c5)
	hE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = hE
	zw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = zw
	Fn9424(m, a+11408, a+3312, 0)
	b = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	zx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = zx
	zy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = zy
et:
	zz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = zz
	zA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = zA
bx:
	zB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = zB
	zC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = zC
	Fn10157(m, a+11408, a+3296, 183536, 5057448)
	b = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = hF
	Fn10157(m, a+11408, a+3280, 111736, 5057520)
	b = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = hI
	zD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = zD
	zE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = zE
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = hH
	Fn8757(m, a+11408, a+3264, a+3248)
	b = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = zF
	zG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = zG
eu:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	if hJ == 0 {
		e = f
		goto b
	}
	if hJ != 7 {
		goto ev
	}
	E7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	if base.I32_trunc_sat_f64_u(E7) == 0 {
		e = f
		goto b
	}
ev:
	hK = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hK
	hL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hL
	hM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hM
	hN = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = hK
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = hL
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = hN
	zH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = zH
	zI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = zI
	Fn8869(m, a+11408, a+3232, a+3216, a+3200)
	b = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = hP
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = hP
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = hO
	Fn8796(m, a+11408, a+3184)
	b = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	zJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = zJ
	zK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = zK
	pJ = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if pJ != 72 {
		goto ew
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = 1
	E8 = *(*float64)(unsafe.Add(b, uint32(l3)))
	pK = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(E8))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = base.F64_convert_i32_u(pK)
ex:
	k7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	k8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	if hR != 1 {
		goto ey
	}
	if hQ != 1 {
		e = f
		goto b
	}
	if base.F64_eq(k7, k8) != 0 {
		goto n
	}
	e = f
	goto b
ez:
	if base.I32_wrap_i64(b3) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k3) != 1 {
		goto c
	}
	goto bt
el:
	yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = yt
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = yu
	Fn9872(m, a+11408, a+3824)
	b = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = b3
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = yv
	k3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	if b3 != 1 {
		goto ez
	}
	k4 = k3
	goto em
ay:
	g7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = g7
	goto az
en:
	if c0&-129 != 67 {
		goto eA
	}
	g3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[643]))) = g3
	g4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[644]))) = g4
	yz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = yz
	yA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = yA
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = g3
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = g4
	Fn9060(m, a+11408, a+3744, a+3728)
	b = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	yB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = yB
	yC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = yC
	goto bu
eo:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto az
eA:
	g5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[645]))) = g5
	g6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[646]))) = g6
	yD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = yD
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = yE
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = g5
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = g6
	Fn9878(m, a+11408, a+3776, a+3760)
	b = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = yF
	yG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = yG
	goto bu
bv:
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = he
	hf = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = hf
	hg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[647]))) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hg
	Fn9303(m, a+11408, a+3632, a+3616, -1892672149)
	b = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = yT
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = yU
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = yV
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = yW
	Fn10157(m, a+11408, a+3600, 3152, 5057016)
	b = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = hi
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = hh
	Fn10157(m, a+11408, a+3584, 459608, 5057088)
	b = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = hj
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = yX
	c2 = base.I32_wrap_i64(hj)
	if c2 != 72 {
		goto eB
	}
	E5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	c3 = base.I32_trunc_sat_f64_u(E5)
	br = c + c3
	pn = *(*int32)(unsafe.Add(b, uint32(br)))
	if pn == 0 {
		goto aC
	}
	po = *(*int32)(unsafe.Add(b, uint32(br)+8))
	if po == 0 {
		goto aC
	}
	pp = *(*int32)(unsafe.Add(b, uint32(br)+4))
	V = *(*int64)(unsafe.Add(b, uint32(c+pp)))
	if V == 0 {
		goto aC
	}
	if 18444492273895866367 < uint64(V) {
		goto eC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = V
aD:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = hp
	y6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = y6
	if base.I32_wrap_i64(hp) != 0 {
		goto eD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = base.F64_convert_i32_u(c3)
	hq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = hq
	y7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = y7
	Fn9424(m, a+11408, a+3504, 0)
	b = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	y8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = y8
	y9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = y9
eD:
	za = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = za
	zb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = zb
by:
	zc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = zc
	zd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = zd
	Fn10157(m, a+11408, a+3488, 183536, 5057160)
	b = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = hr
	Fn10157(m, a+11408, a+3472, 111736, 5057232)
	b = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = hu
	ze = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ze
	zf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = zf
	zg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = zg
	zh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = zh
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = hu
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ht
	Fn9870(m, a+11408, a+3456, a+3440, a+3424)
	b = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	zi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = zi
	zj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = zj
	goto eu
eq:
	if hc == 0 {
		goto bw
	}
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = yR
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = yS
	pj = Fn10003(m, a+3648)
	b = m.M
	if pj == 0 {
		goto bw
	}
	goto bv
aC:
	ho = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = ho
	goto aD
eB:
	if c2&-129 != 67 {
		goto eE
	}
	hk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = hk
	hl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = hl
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = yY
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = yZ
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = hl
	Fn9060(m, a+11408, a+3536, a+3520)
	b = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = y0
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = y1
	goto by
eC:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto aD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto aD
eE:
	hm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = hm
	hn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = hn
	y2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = y2
	y3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = y3
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = hn
	Fn9878(m, a+11408, a+3568, a+3552)
	b = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = y4
	y5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = y5
	goto by
aA:
	hC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = hC
	goto aB
er:
	if c4&-129 != 67 {
		goto eF
	}
	hy = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hy
	hz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hz
	zn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = zn
	zo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = zo
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = hz
	Fn9060(m, a+11408, a+3344, a+3328)
	b = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	zp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = zp
	zq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = zq
	goto bx
es:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto aB
eF:
	hA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hA
	hB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = hB
	zr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = zr
	zs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = zs
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = hB
	Fn9878(m, a+11408, a+3376, a+3360)
	b = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	zt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = zt
	zu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = zu
	goto bx
ew:
	zL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = zL
	zM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = zM
	Fn9872(m, a+11408, a+3168)
	b = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	zN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = zN
	zO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = zO
	goto ex
n:
	E9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	pO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(E9))+12))
	if pO == 0 {
		goto eG
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = hT
	hU = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = hU
	hV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = hV
	Fn9303(m, a+11408, a+3088, a+3072, -378767545)
	b = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	zX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = zX
	zY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = zY
	zZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = zZ
	z0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = z0
	Fn10157(m, a+11408, a+3056, 3152, 5057592)
	b = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hW
	Fn10157(m, a+11408, a+3040, 129200, 5057664)
	b = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hY
	Fn10157(m, a+11408, a+3024, 128032, 5057736)
	b = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = h1
	z1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = z1
	z2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = z2
	z3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = z3
	z4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = z4
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = h1
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = h0
	Fn9870(m, a+11408, a+3008, a+2992, a+2976)
	b = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	z5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = z5
	z6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = z6
	goto c
ey:
	c6 = base.I32_wrap_i64(hQ)
	bt = base.I32_wrap_i64(hR)
	if bt&-129 != 67 {
		goto eH
	}
	if c6&-129 == 67 {
		goto eI
	}
eH:
	if bt != c6 {
		e = f
		goto b
	}
	if bt != 4 {
		goto eJ
	}
	zP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = zP
	zQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = zQ
	zR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = zR
	zS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = zS
	pM = Fn10146(m, a+3152, a+3136)
	b = m.M
	if pM == 0 {
		goto n
	}
	e = f
	goto b
eI:
	zT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = zT
	zU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = zU
	zV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = zV
	zW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = zW
	pN = Fn10130(m, a+3120, a+3104)
	b = m.M
	if pN == 0 {
		e = f
		goto b
	}
	goto n
eJ:
	if base.I32_trunc_sat_f64_u(k7) == base.I32_trunc_sat_f64_u(k8) {
		goto n
	}
	e = f
	goto b
eG:
	z7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = z7
	z8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = z8
	Fn10157(m, a+11408, a+2960, 3152, 5057808)
	b = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = h2
	Fn10157(m, a+11408, a+2944, 129200, 5057880)
	b = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = h4
	Fn10157(m, a+11408, a+2928, 128032, 5057952)
	b = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	z9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = z9
	Aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = Aa
	aC = Fn10049(m, mM, 72)
	b = m.M
	aD = c + aC
	*(*int64)(unsafe.Add(b, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(aD)+4)) = aC + 16
	c7 = 0
	*(*int32)(unsafe.Add(b, uint32(aD))) = c7
	Ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = Ab
	Ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = Ac
	Fn10109(m, aC, c7, a+2912)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(aD))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = base.F64_convert_i32_u(aC)
	h6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = h6
	Ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = Ad
	Ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Ae
	Af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = Af
	Fn9301(m, a+11408, a+2896, a+2880)
	b = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	Ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = Ag
	Ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = Ah
	goto c
bi:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = ij
	ik = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[648]))) = ik
	il = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[649]))) = il
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ii
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = il
	Fn9303(m, a+11408, a+2464, a+2448, 1512546099)
	b = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	As = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = As
	At = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = At
	Au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = Au
	Av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = Av
	Fn10157(m, a+11408, a+2432, 594632, 5055000)
	b = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = in
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = in
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = im
	Fn10157(m, a+11408, a+2416, 183536, 5055072)
	b = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = ip
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ip
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = io
	Fn10157(m, a+11408, a+2400, 111736, 5055144)
	b = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = ir
	Aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = Aw
	Ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = Ax
	Ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = Ay
	Az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = Az
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ir
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = iq
	AA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = AA
	AB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = AB
	Fn9876(m, a+11408, a+2384, a+2368, a+2352, a+2336)
	b = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	AC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = AC
	AD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = AD
	goto c
dB:
	if ih == 0 {
		goto bj
	}
	Aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = Aq
	Ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = Ar
	p3 = Fn10003(m, a+2480)
	b = m.M
	if p3 == 0 {
		goto bj
	}
	goto bi
ah:
	b5 = b4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(az)) | -2251799813685248
	goto bb
dl:
	if base.F64_ge(az, float64(0)) == 0 {
		goto eK
	}
	if base.F64_lt(az, float64(4.294967296e+09)) != 0 {
		goto ah
	}
eK:
	AT = Fn9997(m, az)
	b = m.M
	b5 = AT
	goto bb
dm:
	iA = 9221120237041090560
	goto dn
bc:
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = iF
	iG = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = iG
	iH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = iG
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = iH
	Fn9303(m, a+11408, a+1968, a+1952, -1535856657)
	b = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	Bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = Bk
	Bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = Bl
	Bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = Bm
	Bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = Bn
	Fn10157(m, a+11408, a+1936, 183536, 5058096)
	b = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = iJ
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = iJ
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = iI
	Fn10157(m, a+11408, a+1920, 111736, 5058168)
	b = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = iL
	Bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = Bo
	Bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = Bp
	Bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = Bq
	Br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Br
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = iL
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = iK
	Fn9870(m, a+11408, a+1904, a+1888, a+1872)
	b = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	Bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = Bs
	Bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = Bt
	goto dr
dq:
	if iD == 0 {
		goto bd
	}
	Bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = Bi
	Bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = Bj
	qo = Fn10003(m, a+1984)
	b = m.M
	if qo == 0 {
		goto bd
	}
	goto bc
ds:
	if iQ == 0 {
		goto be
	}
	BA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = BA
	BB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = BB
	qw = Fn10003(m, a+1792)
	b = m.M
	if qw == 0 {
		goto be
	}
	aE = 1
	goto ai
bf:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = iT
	iU = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = iU
	iV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = iV
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = iT
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = iS
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = iU
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = iV
	Fn9303(m, a+11408, a+1696, a+1680, -130334799)
	b = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	BL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = BL
	BM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = BM
	BN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = BN
	BO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = BO
	Fn10157(m, a+11408, a+1664, 111736, 5058384)
	b = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = iX
	BP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = BP
	BQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = BQ
	BR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = BR
	BS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = BS
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = iW
	Fn9870(m, a+11408, a+1648, a+1632, a+1616)
	b = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	BT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = BT
	BU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = BU
	k = am
	goto a2
dv:
	if iR == 0 {
		goto bg
	}
	BJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = BJ
	BK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = BK
	qA = Fn10003(m, a+1712)
	b = m.M
	if qA == 0 {
		goto bg
	}
	goto bf
N:
	jD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = jD
	goto O
M:
	Cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	if Cg != 0 {
		goto eL
	}
	Ff = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	if base.I32_trunc_sat_f64_u(Ff) == 0 {
		goto eM
	}
eL:
	Fn10117(m)
	b = m.M
	Ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = Ch
	Ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Ci
	Fn9116(m, a+11408, a+1392)
	b = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
eM:
	Cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = Cj
	Ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = Ck
	Fn8796(m, a+8192, a+1376)
	b = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	lj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[650])))
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[651])))
	if jf != 1 {
		goto eN
	}
	if base.F64_eq(lj, float64(0)) != 0 {
		h = B
		goto j
	}
bz:
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = jg
	Fn8778(m, a+8176, a+1360)
	b = m.M
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[652])))
	if 1 < uint64(ji+-1) {
		goto eO
	}
	lk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[653])))
	ll = float64(0)
	if base.F64_gt(lk, ll)|base.F64_lt(lk, ll) == 1 {
		goto bA
	}
bB:
	CA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = CA
	CB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = CB
	Fn10157(m, a+11408, a+1136, 594416, 5053992)
	b = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = jw
	Fn10157(m, a+11408, a+1120, 183536, 5054064)
	b = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = jy
	Fn10157(m, a+9024, a+1104, 111736, 5054136)
	b = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	CC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = CC
	CD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = CD
	q7 = *(*int32)(unsafe.Add(b, _consts[124]))
	if q7 != 0 {
		ln = float64(87744)
		goto eP
	}
	q8 = Fn9340(m)
	b = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ln = base.F64_convert_i32_u(q8)
eP:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[654]))) = ln
	jA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[655]))) = jA
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[656]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[657]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[658]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[659]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = jA
	CE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = CE
	CF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = CF
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = A
	CG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = CG
	Fn9128(m, a+11408, a+1088, a+1072, a+1056, a+1040)
	b = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = jC
	CH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = CH
	CI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = CI
	CJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = CJ
	CK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = CK
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = jC
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = jB
	Fn8759(m, a+11408, a+1024, a+1008, a+992)
	b = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	CL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = CL
	CM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = CM
	h = B
	goto j
cB:
	Ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Ca
	Cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = Cb
	Fn9207(m, a+11408, a+1424)
	b = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	Cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = Cc
	Cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = Cd
	Fe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	bv = c + base.I32_trunc_sat_f64_u(Fe)
	qO = *(*int32)(unsafe.Add(b, uint32(bv)))
	if uint32(qO) < 3 {
		goto aE
	}
	qP = *(*int32)(unsafe.Add(b, uint32(bv)+8))
	if uint32(qP) <= 2 {
		goto aE
	}
	qQ = *(*int32)(unsafe.Add(b, uint32(bv)+4))
	Y = *(*int64)(unsafe.Add(b, uint32(c+qQ)+16))
	if Y == 0 {
		goto aE
	}
	if 18444492273895866367 < uint64(Y) {
		goto eQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[661]))) = Y
aF:
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660])))
	if 1 < uint64(je+-1) {
		goto eR
	}
	lh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[661])))
	li = float64(0)
	if base.F64_gt(lh, li)|base.F64_lt(lh, li) != 1 {
		C = i
		goto P
	}
	goto M
cC:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto O
aE:
	jd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660]))) = jd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[661]))) = jd
	goto aF
eQ:
	if Y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[661]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto aF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660]))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[661]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto aF
eR:
	if je == 0 {
		C = i
		goto P
	}
	Ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Ce
	Cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = Cf
	qR = Fn10003(m, a+1408)
	b = m.M
	if qR == 0 {
		C = i
		goto P
	}
	goto M
eN:
	if base.I32_wrap_i64(jf) != 1 {
		goto bz
	}
	if base.I32_trunc_sat_f64_u(lj) == 0 {
		h = B
		goto j
	}
	goto bz
bA:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = jj
	Fn10157(m, a+11408, a+1328, 3128, 5053704)
	b = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = jl
	Cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = Cn
	Co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = Co
	Fn10157(m, a+11408, a+1312, 594416, 5053776)
	b = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = jn
	Fn10157(m, a+11408, a+1296, 183536, 5053848)
	b = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = jp
	Fn10157(m, a+11408, a+1280, 111736, 5053920)
	b = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = js
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = js
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = jr
	qZ = *(*int32)(unsafe.Add(b, _consts[124]))
	if qZ != 0 {
		lm = float64(87744)
		goto eS
	}
	q0 = Fn9340(m)
	b = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	lm = base.F64_convert_i32_u(q0)
eS:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[662]))) = lm
	jt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[663]))) = jt
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[664]))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[665]))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[666]))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[667]))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = jt
	Cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Cp
	Cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = Cq
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = z
	Cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = Cr
	Fn9128(m, a+11408, a+1264, a+1248, a+1232, a+1216)
	b = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = jv
	Cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = Cs
	Ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = Ct
	Cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = Cu
	Cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Cv
	Cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = Cw
	Cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = Cx
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ju
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = jv
	Fn9876(m, a+11408, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	Cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = Cy
	Cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = Cz
	h = B
	goto j
eO:
	if ji == 0 {
		goto bB
	}
	Cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = Cl
	Cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = Cm
	qU = Fn10003(m, a+1344)
	b = m.M
	if qU == 0 {
		goto bB
	}
	goto bA
a6:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = jK
	jL = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[668]))) = jL
	jM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[669]))) = jM
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = jK
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = jM
	Fn9303(m, a+8976, a+928, a+912, -1892672149)
	b = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	CT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = CT
	CU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = CU
	Fn10157(m, a+8960, a+896, 183536, 5053416)
	b = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	CV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = CV
	CW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = CW
	Fn10157(m, a+8944, a+880, 111736, 5053488)
	b = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	CX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = CX
	CY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = CY
	CZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = CZ
	C0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = C0
	C1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = C1
	C2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = C2
	Fn9870(m, a+11408, a+864, a+848, a+832)
	b = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	C3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = C3
	C4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = C4
	goto cF
cE:
	if jI == 0 {
		goto a7
	}
	CR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = CR
	CS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = CS
	rd = Fn10003(m, a+944)
	b = m.M
	if rd == 0 {
		goto a7
	}
	goto a6
R:
	jV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = jV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = jV
	goto S
Q:
	Dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	if Dj != 0 {
		goto eT
	}
	if bx == 0 {
		i = C
		goto k
	}
eT:
	Fn10117(m)
	b = m.M
	Dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Dk
	Dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Dl
	Fn9116(m, a+11408, a+688)
	b = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	i = C
	goto k
cI:
	Df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Df
	Dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Dg
	Fn9207(m, a+8928, a+720)
	b = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	rp = *(*int32)(unsafe.Add(b, uint32(by)))
	if uint32(rp) < 3 {
		goto aG
	}
	rq = *(*int32)(unsafe.Add(b, uint32(by)+8))
	if uint32(rq) <= 2 {
		goto aG
	}
	rr = *(*int32)(unsafe.Add(b, uint32(by)+4))
	aa = *(*int64)(unsafe.Add(b, uint32(c+rr)+16))
	if aa == 0 {
		goto aG
	}
	if 18444492273895866367 < uint64(aa) {
		goto eU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[671]))) = aa
aH:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670])))
	if 1 < uint64(jU+-1) {
		goto eV
	}
	lq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[671])))
	lr = float64(0)
	if base.F64_gt(lq, lr)|base.F64_lt(lq, lr) != 1 {
		at = a + 8928
		au = o
		goto T
	}
	goto Q
cJ:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto S
aG:
	jT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670]))) = jT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[671]))) = jT
	goto aH
eU:
	if aa&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[671]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[671]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto aH
eV:
	df = a + 8928
	if jU == 0 {
		at = df
		au = o
		goto T
	}
	Dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Dh
	Di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[671])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Di
	rs = Fn10003(m, a+704)
	b = m.M
	if rs == 0 {
		at = df
		au = o
		goto T
	}
	goto Q
a9:
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = j2
	j3 = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[672]))) = j3
	j4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[673]))) = j4
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = j2
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = j1
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = j3
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j4
	Fn9303(m, a+8912, a+624, a+608, -130334799)
	b = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	Du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Du
	Dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Dv
	Dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = Dw
	Dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Dx
	Dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = Dy
	Dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = Dz
	Fn9870(m, a+11408, a+592, a+576, a+560)
	b = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	DA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = DA
	DB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = DB
	o = au
	goto a8
cL:
	if j0 == 0 {
		goto ba
	}
	Ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Ds
	Dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = Dt
	rv = Fn10003(m, a+640)
	b = m.M
	if rv == 0 {
		goto ba
	}
	goto a9
X:
	j5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = j5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = j5
	goto Y
cT:
	if ab&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto Y
cV:
	Ei = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = Ei
	Ej = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = Ej
	Ek = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Ek
	El = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = El
	Fn10157(m, a+11408, a+480, 111680, 6277848)
	b = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	Em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = Em
	En = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = En
	do = 5
	Fn9120(m, a+8832, do)
	b = m.M
	Fo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[488])))
	r = c + base.I32_trunc_sat_f64_u(Fo)
	*(*uint8)(unsafe.Add(b, uint32(r)+19)) = uint8(aw)
	rU = 195
	*(*uint8)(unsafe.Add(b, uint32(r)+16)) = uint8(rU)
	rV = 1987
	*(*uint16)(unsafe.Add(b, uint32(r)+17)) = uint16(rV)
	rW = 7
	*(*uint8)(unsafe.Add(b, uint32(r)+20)) = uint8(rW)
	*(*int64)(unsafe.Add(b, uint32(r)+32)) = 4694006797596360704
	*(*int64)(unsafe.Add(b, uint32(r)+24)) = 4694006522718453760
	kf = 0
	*(*int64)(unsafe.Add(b, uint32(r)+40)) = kf
	*(*float64)(unsafe.Add(b, uint32(r)+48)) = aW
	*(*int64)(unsafe.Add(b, uint32(r)+56)) = kf
	*(*uint16)(unsafe.Add(b, uint32(r))) = uint16(do)
	dp = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[674])))
	if dp != 0 {
		goto eW
	}
	rX = Fn10115(m, 905856)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = base.F64_convert_i32_u(rX)
	kg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kg
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = kg
	Eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Eo
	Ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = Ep
	Eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Eq
	Fn9394(m, a+11408, a+464, 5058600, a+448)
	b = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
eX:
	Er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Er
	Es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Es
	Et = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	Eu = *(*int64)(unsafe.Add(b, uint32(l4)))
	Ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Ev
	Ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Ew
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Eu
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = Et
	Fn9870(m, a+11408, a+432, a+416, a+400)
	b = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	Ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = Ex
	Ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = Ey
	goto c0
cW:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = aw
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = aW
	dl = 5
	Fn9120(m, a+11408, dl)
	b = m.M
	D7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = D7
	D8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = D8
	Fm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	q = c + base.I32_trunc_sat_f64_u(Fm)
	*(*uint8)(unsafe.Add(b, uint32(q)+19)) = uint8(aw)
	rN = 195
	*(*uint8)(unsafe.Add(b, uint32(q)+16)) = uint8(rN)
	rO = 1987
	*(*uint16)(unsafe.Add(b, uint32(q)+17)) = uint16(rO)
	rP = 7
	*(*uint8)(unsafe.Add(b, uint32(q)+20)) = uint8(rP)
	*(*int64)(unsafe.Add(b, uint32(q)+32)) = 4694006797596360704
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = 4694006522718453760
	kc = 0
	*(*int64)(unsafe.Add(b, uint32(q)+40)) = kc
	*(*float64)(unsafe.Add(b, uint32(q)+48)) = aW
	*(*int64)(unsafe.Add(b, uint32(q)+56)) = kc
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(dl)
	dm = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[675])))
	if dm != 0 {
		goto eY
	}
	rQ = Fn10115(m, 670752)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = base.F64_convert_i32_u(rQ)
	kd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = kd
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = kd
	D9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D9
	Ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Ea
	Eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = Eb
	Fn9394(m, a+11408, a+288, 2427576, a+272)
	b = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
eZ:
	aH = Fn10049(m, rA, 72)
	b = m.M
	aI = c + aH
	*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(aI)+4)) = aH + 16
	dn = 0
	*(*int32)(unsafe.Add(b, uint32(aI))) = dn
	Ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Ec
	Ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Ed
	Fn10109(m, aH, dn, a+256)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(aI))) = 1
	ke = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = ke
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(aH)
	Ee = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	Ef = *(*int64)(unsafe.Add(b, uint32(l4)))
	Eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Eg
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ke
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Ef
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Ee
	Fn9301(m, a+11408, a+240, a+224)
	b = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto cZ
cX:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(dk)
	goto cY
eY:
	*(*uint16)(unsafe.Add(b, uint32(q)+6)) = uint16(dm)
	goto eZ
eW:
	*(*uint16)(unsafe.Add(b, uint32(r)+6)) = uint16(dp)
	goto eX
}
func Fn10079(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, o, p, q, r, e, s, t, u, f, v, w, i, x int32
	var y, z, A, B, b, C, D, E, g, F, G, H, h, I, J, j int32
	var K, L, N, O int32
	var P, d, Q, k int64
	if l0 == 0 {
		goto a
	}
	if 1 <= l0 {
		goto f
	}
g:
	if l0 < 1 {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[679]))
	if q == p {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[680]))
	e = int32(uint32(l0) >> 13)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	switch s + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[117]))
	b = *(*int32)(unsafe.Add(a, uint32(B+l0)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[679]))
	if D == C {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[680]))
	g = int32(uint32(b) >> 13)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+g))))
	switch F + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	return
f:
	l = *(*int32)(unsafe.Add(a, _consts[676]))
	c = l + int32(uint32(l0)>>5)&67108832
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if P&d == 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[677]))
	if o == n {
		goto l
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if Q&d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[678])) = 1
l:
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if k&d != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k | d
c:
	goto g
d:
	z = *(*int32)(unsafe.Add(a, _consts[681]))
	A = 246
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(l0)>>4)))) = uint8(A)
	goto b
i:
	if l0&8191 != 0 {
		goto b
	}
	goto d
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[682]))
	f = u + e*12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if v&8 == t {
		i = e
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = w
m:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	y = base.I32_rem_u_s(l0-i<<13, x)
	if y == 0 {
		goto d
	}
	goto b
e:
	N = *(*int32)(unsafe.Add(a, _consts[681]))
	O = 246
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(b)>>4)))) = uint8(O)
	goto a
k:
	if b&8191 != 0 {
		goto a
	}
	goto e
j:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[682]))
	h = H + g*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if I&8 == G {
		j = g
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = J
n:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	L = base.I32_rem_u_s(b-j<<13, K)
	if L == 0 {
		goto e
	}
	goto a
	goto a
}
