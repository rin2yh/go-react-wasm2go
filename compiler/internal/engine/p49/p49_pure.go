package p49

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p48"
	"unsafe"
)

func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var je, a, jf, jg, jh, ji, jj, jk, jl, L, d, y, aR, aS, aa, h int32
	var aT, jm, jn, jo, ab, jp, jq, jr, js, jt, N, G, ju, aU, jv, jw int32
	var aV, ac, jx, jy, jz, jA, jB, jC, ad, jD, jE, jF, aW, ae, i, aX int32
	var jG, jH, jI, jJ, af, jK, jL, jM, jN, O, aY, jO, jP, jQ, z, f int32
	var jR, jS, jT, aZ, jU, jV, jW, a0, jX, jY, a1, jZ, j0, j1, a2, j2 int32
	var j3, j4, a3, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, ag, kM int32
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, a4, a5, ah int32
	var P, k0, k1, k2, k3, A, a6, k4, Q, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, li, ai, lj, aj, lk, ll, a7, ak, e, a8 int32
	var lm, ln, lo, al, lp, lq, lr, a9, ls, lt, H, B, lu, lv, lw, am int32
	var lx, ba, k, bb, bc, ly, lz, bd, p, lA, lB, be, lC, lD, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var lW, lX, lY, lZ, l9, ma, mb, mc, md, me, mf, mg, mh, bf, mi, an int32
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int32
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, R, n3, g, bg int32
	var n4, n5, n6, n7, bh, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, ol, om, on, bi, q, oo, op, bj, oq, or, os, ot, ou, ov int32
	var ao, l, ow, bk, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int32
	var oJ, oK, bl, oL, oM, oN, oO, bm, oP, oQ, oR, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, bn, o3 int32
	var c, bo, bp, bq, o4, o5, o6, o7, br, bs, o8, o9, pa, pb, bt, r int64
	var pc, pd, pe, pf, s, bu, bv, pg, ph, bw, bx, pi, by, pj, pk, ap int64
	var bz, bA, pl, pm, bB, bC, aq, bD, pn, po, pp, pq, pr, S, t, bE int64
	var bF, bG, ps, pt, bH, bI, pu, pv, pw, bJ, ar, px, bK, py, pz, bL int64
	var as, at, pA, pB, pC, pD, bM, au, pE, pF, pG, pH, bN, u, pI, av int64
	var bO, pJ, pK, aw, pL, pM, ax, v, bP, bQ, pN, pO, n, pP, pQ, pR int64
	var pS, pT, bR, bS, bT, bU, pU, pV, bV, bW, pW, pX, bX, pY, pZ, bY int64
	var bZ, p0, p1, b0, p2, p3, b1, b2, p4, p5, b3, b4, p6, p7, b5, b6 int64
	var b7, b8, p8, p9, qa, qb, b9, ca, cb, cc, cd, ce, qc, qd, qe, qf int64
	var qg, qh, qi, qj, cf, cg, ch, ci, qk, ql, qm, qn, cj, ck, cl, cm int64
	var cn, co, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, cp, cq, cr, cs int64
	var ct, cu, cv, cw, qy, qz, cx, qA, qB, cy, cz, qC, qD, qE, qF, cA int64
	var cB, cC, cD, cE, cF, cG, cH, qG, qH, cI, qI, qJ, qK, qL, cJ, cK int64
	var qM, qN, cL, qO, qP, cM, C, cN, cO, cP, cQ, qQ, ay, qR, qS, qT int64
	var qU, qV, qW, qX, qY, T, cR, cS, qZ, q0, cT, cU, q1, q2, cV, cW int64
	var cX, cY, cZ, c0, c1, q3, q4, c2, c3, q5, q6, q7, q8, q9, ra, rb int64
	var az, c4, rc, rd, c5, c6, c7, re, rf, rg, rh, c8, c9, ri, rj, da int64
	var db, rk, rl, dc, dd, rm, rn, de, df, dg, dh, di, dj, dk, ro, rp int64
	var dl, dm, rq, rr, rs, rt, ru, rv, rw, aA, dn, rx, ry, do, dp, dq int64
	var rz, rA, rB, rC, dr, ds, rD, rE, dt, du, rF, rG, dv, dw, rH, rI int64
	var dx, dy, rJ, rK, dz, dA, dB, dC, dD, dE, dF, rL, rM, dG, dH, rN int64
	var rO, rP, rQ, rR, rS, rT, aB, dI, rU, rV, dJ, dK, dL, rW, rX, rY int64
	var rZ, dM, dN, dO, dP, dQ, r0, r1, dR, dS, aC, dT, dU, w, r2, r3 int64
	var x, dV, dW, r4, r5, dX, dY, r6, dZ, r7, r8, r9, aD, aE, d0, sa int64
	var d1, d2, sb, sc, d3, d4, sd, se, sf, sg, sh, si, sj, d5, sk, sl int64
	var sm, sn, so, d6, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA int64
	var sB, d7, sC, sD, d8, d9, ea, eb, sE, sF, sG, sH, ec, ed, ee, ef int64
	var sI, sJ, sK, sL, sM, sN, sO, sP, eg, eh, ei, ej, sQ, sR, sS, sT int64
	var sU, sV, sW, sX, ek, el, sY, sZ, D, em, s0, aF, s1, s2, s3, s4 int64
	var s5, s6, en, eo, ep, eq, U, s7, s8, s9, ta, tb, tc, td, te, tf int64
	var tg, th, ti, tj, tk, er, tl, tm, es, et, eu, ev, tn, to, tp, tq int64
	var tr, ts, ew, ex, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE int64
	var ey, ez, tF, tG, tH, tI, tJ, tK, V, tL, tM, tN, tO, tP, tQ, tR int64
	var tS, tT, tU, tV, tW, eA, eB, eC, eD, eE, eF, eG, eH, tX, tY, tZ int64
	var t0, eI, t1, t2, eJ, eK, eL, eM, t3, t4, t5, t6, eN, eO, eP, eQ int64
	var eR, eS, t7, t8, t9, ua, ub, uc, ud, ue, eT, eU, eV, eW, eX, eY int64
	var uf, ug, uh, ui, uj, uk, eZ, ul, um, e0, e1, e2, e3, un, uo, up int64
	var uq, e4, e5, e6, e7, e8, e9, fa, fb, ur, us, ut, uu, uv, uw, ux int64
	var uy, uz, uA, fc, fd, fe, ff, fg, fh, fi, fj, uB, uC, uD, uE, uF int64
	var uG, uH, uI, fk, uJ, uK, fl, fm, fn, fo, uL, uM, uN, uO, fp, fq int64
	var fr, fs, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, ft, fu, fv, fw int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, fx, fy, fz, fA, fB, fC, u7, u8 int64
	var u9, va, vb, vc, fD, vd, ve, fE, fF, fG, fH, vf, vg, vh, vi, fI int64
	var fJ, fK, fL, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, fM, fN, fO int64
	var fP, vt, vu, vv, vw, vx, vy, vz, vA, fQ, fR, fS, fT, fU, fV, vB int64
	var vC, vD, vE, vF, vG, fW, vH, vI, fX, fY, fZ, f0, vJ, vK, vL, vM int64
	var f1, f2, f3, f4, f5, f6, f7, f8, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, f9, ga, gb, gc, gd, ge, gf, gg, vX, vY, vZ, v0, v1, v2 int64
	var v3, v4, gh, v5, v6, gi, gj, gk, gl, v7, v8, v9, wa, gm, gn, gp int64
	var gq, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, gr, gs, gt, gu, wl int64
	var wm, wn, wo, wp, wq, wr, ws, gv, gw, wt, wu, wv, ww, wx, aG, wy int64
	var wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, o, gx, gy, wK, wL int64
	var wM, wN, wO, wP, E, gz, gA, gB, gC, wQ, aH, wR, wS, wT, wU, wV int64
	var wW, gD, gE, gF, gG, W, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6 int64
	var w7, w8, w9, xa, gH, xb, xc, gI, gJ, gK, gL, xd, xe, xf, xg, gM int64
	var gN, xh, xi, xj, xk, xl, xm, xn, xo, gO, gP, gQ, gR, xp, xq, xr int64
	var xs, xt, xu, xv, xw, xx, gS, xy, xz, xA, xB, gT, gU, gV, gW, gX int64
	var xC, xD, gY, xE, xF, xG, xH, xI, gZ, xJ, xK, xL, xM, xN, xO, g0 int64
	var g1, xP, xQ, g2, g3, xR, xS, xT, xU, g4, g5, g6, g7, g8, g9, xV int64
	var xW, ha, hb, hc, hd, he, hf, xX, xY, hg, hh, hi, hj, hk, xZ, x0 int64
	var x1, x2, x3, hl, hm, hn, ho, x4, x5, x6, x7, hp, hq, hr, hs, ht int64
	var x8, hu, hv, x9, ya, hw, yb, yc, yd, ye, yf, yg, yh, yi, yj, hx int64
	var hy, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, hz, hA, hB, yv int64
	var yw, hC, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK int64
	var yL, yM, yN, yO, yP, hD, yQ, yR, hE, hF, hG, hH, yS, yT, yU, yV int64
	var hI, hJ, hK, hL, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, hM, hN int64
	var hO, hP, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj int64
	var F, hQ, hR, hS, hT, zk, aI, zl, zm, zn, zo, zp, zq, hU, hV, hW int64
	var hX, X, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, hY, zB, zC, hZ int64
	var zD, zE, h0, h1, h2, h3, zF, zG, zH, zI, h4, h5, h6, h7, zJ, zK int64
	var zL, zM, zN, zO, h8, h9, ia, ib, zP, zQ, aJ, Y, zR, zS, zT, zU int64
	var zV, zW, ic, zX, zY, zZ, z0, z1, z2, id, ie, z3, z4 int64
	var z5, aK, ig, z6, ih, ii, z7, z8, z9, Aa, Ab, aL, ij, Ac, ik, Ad float64
	var aM, aN, Ae, il, im, j, Af, in, io, ip, iq, ir, is, it, iu, iv float64
	var iw, ix, I, aO, Ag, iy, iz, Ah, iA, iB, Ai, iC, iD, iE, aP, Aj float64
	var iF, iG, Ak, iH, Al, Am, iI, An, iJ, iK, Ao, iL, iM, Ap, Aq, iN float64
	var iO, Ar, iP, iQ, iR, iS, As, iT, iU, At, iV, iW, iX, iY, iZ, i0 float64
	var Au, J, i1, i2, Av, Aw, Ax, i3, i4, i5, i6, Ay, Az, i7, i8, AA float64
	var AB, AC, AD, AE, i9, ja, AF, K, AG, AH, jb, jc, jd, aQ, Z, AI float64
	var AJ float64
	je = m.G0
	a = je - 10992
	m.G0 = a
	if 33030144 <= uint32(a+8912) {
		goto P
	}
	jf = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(jf-(a+8912)) < 131073 {
		goto P
	}
	Fn8678(m, a+8912)
	b = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
P:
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
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = bo
	bp = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = bp
	bq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	Fn9121(m, a+8896, a+6936, a+6920, a+6904)
	b = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = o5
	Fn10157(m, a+8880, a+6888, 127048, 4998696)
	b = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = o6
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = o7
	Fn10157(m, a+8864, a+6872, 622128, 4998768)
	b = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = br
	z5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	bs = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))))
	if bs == 72 {
		goto aM
	}
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = o9
	Fn9115(m, a+8848, a+6856)
	b = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = pa
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = pb
	Fn10116(m, a+6840)
	b = m.M
aM:
	jl = 0
	L = *(*int32)(unsafe.Add(b, _consts[107]))
	d = *(*int32)(unsafe.Add(b, _consts[108]))
	y = d + l2
	aR = L + 7352
	aS = base.I32_trunc_sat_f64_u(z5)
	aa = d + aS
	aK = base.F64_convert_i32_u(l2)
	bt = 0
	ig = float64(0)
	h = jl
aN:
	if bs != 72 {
		goto aO
	}
	aT = *(*int32)(unsafe.Add(b, uint32(aa)))
	if aT <= h {
		goto h
	}
	if uint32(aT) <= uint32(h) {
		goto i
	}
	jm = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(jm) <= uint32(h) {
		goto i
	}
	jn = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+jn+h<<3)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = r
j:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bx
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = pi
	if base.I32_wrap_i64(bx) != 0 {
		goto aQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(aS)
	by = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = by
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = pj
	Fn9424(m, a+8800, a+6792, h)
	b = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
aQ:
	N = h + 1
k:
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = pk
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ap
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bz
	G = base.I32_wrap_i64(bz)
	if uint32(G+-80) < 12 {
		bE = ap
		goto Q
	}
	z7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	bA = 0
	if G == 72 {
		S = bA
		goto l
	}
	if G == 195 {
		S = bA
		goto l
	}
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = pm
	Fn9115(m, a+10976, a+6776)
	b = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = bB
	Fn10116(m, a+6760)
	b = m.M
	z8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	aU = base.I32_trunc_sat_f64_u(z8)
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	bD = aq & 4294967295
	if bD != 0 {
		goto aR
	}
	if aU == 0 {
		S = aq
		goto l
	}
aR:
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = po
	Fn8912(m, a+10976, a+6728)
	b = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = pq
	Fn9207(m, a+10976, a+6712)
	b = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	z9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	aL = z9
	ad = base.B2i32(bD == 0) | base.B2i32(aU != 0)
	as = pr
	at = aq
R:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = as
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = aL
	if at != 0 {
		goto aS
	}
	if ad == 0 {
		goto aT
	}
aS:
	Fn10117(m)
	b = m.M
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = pB
	Fn9116(m, a+10976, a+6632)
	b = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
aT:
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = pD
	Fn10157(m, a+10976, a+6616, 622176, 4998840)
	b = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bM
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = au
	ij = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ij
	if base.I32_wrap_i64(au) == 72 {
		goto aU
	}
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = pF
	Fn9115(m, a+8752, a+6600)
	b = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = pH
	Fn10116(m, a+6584)
	b = m.M
aU:
	aW = base.I32_trunc_sat_f64_u(ij)
	ae = d + aW
	bN = au
	i = 0
aV:
	if base.I32_wrap_i64(bN) != 72 {
		goto aW
	}
	aX = *(*int32)(unsafe.Add(b, uint32(ae)))
	if aX <= i {
		goto m
	}
	if uint32(aX) <= uint32(i) {
		goto e
	}
	jG = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if uint32(jG) <= uint32(i) {
		goto e
	}
	jH = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+jH+i<<3)))
	if u == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(u) {
		goto aX
	}
	aM = base.F64_reinterpret_i64(u)
	aw = 1
S:
	O = i + 1
	j = aM
	n = aw
n:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = n
	if n == 0 {
		goto T
	}
	aY = base.I32_trunc_sat_f64_u(j)
	if n != 7 {
		goto aY
	}
	if aY == 0 {
		goto T
	}
aY:
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = pQ
	Fn10157(m, a+10976, a+6520, 594632, 4998912)
	b = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = pR
	Af = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = Af
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = pT
	Fn10157(m, a+8672, a+6504, 3152, 4998984)
	b = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = bR
	Fn10157(m, a+10976, a+6488, 139696, 4999056)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bT
	in = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = in
	z = base.I32_wrap_i64(bT)
	if z|128 != 195 {
		goto c
	}
	f = d + base.I32_trunc_sat_f64_u(in)
	jR = *(*int32)(unsafe.Add(b, uint32(f)))
	switch jR + -9 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	case 3:
		goto a1
	case 5:
		goto a2
	case 9:
		goto a3
	}
c:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = C
	I = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	cO = cN + -1
	if 3 < uint64(cO) {
		goto o
	}
	switch base.I32_wrap_i64(cO) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto a4
	}
	cP = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(cP) {
		goto a5
	}
	cQ = cP
a6:
	ay = cQ
U:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = ay
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = qS
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = qW
	Fn9927(m, a+10976, 2, aR, a+2328, l2, a+2312, a+2296, 1, a+7288)
	b = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = qX
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = qY
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	aO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	Fn10157(m, a+10976, a+2280, 139696, 5005536)
	b = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cR
	kB = Fn10129(m, a+2264, 98904, 14)
	b = m.M
	if kB == 0 {
		goto a7
	}
	qZ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = q0
	Fn10157(m, a+10976, a+2248, 316048, 5005608)
	b = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cT
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = q2
	Fn10157(m, a+10976, a+2232, 129200, 5005680)
	b = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cV
	Fn10157(m, a+10976, a+2216, 183536, 5005752)
	b = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cX
	Fn10157(m, a+10976, a+2200, 97528, 5005824)
	b = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cZ
	c1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = c1
	Fn10157(m, a+10976, a+2184, 139696, 4859304)
	b = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = q4
	kH = Fn10129(m, a+2168, 135696, 8)
	b = m.M
	if kH != 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = 0
a9:
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = rb
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = az
	if az == 0 {
		goto ba
	}
	if az != 7 {
		goto V
	}
	Ag = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if base.I32_trunc_sat_f64_u(Ag) != 0 {
		goto V
	}
ba:
	c4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c4
bb:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if 1 < uint64(c7+-1) {
		goto bc
	}
	iy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	iz = float64(0)
	if base.F64_gt(iy, iz)|base.F64_lt(iy, iz) == 1 {
		goto W
	}
d:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aO
	dQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = T
	if base.I32_wrap_i64(T) == 72 {
		aP = aO
		aC = T
		goto X
	}
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = r1
	Fn9115(m, a+10976, a+1480)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dR
	Fn10116(m, a+1464)
	b = m.M
	aP = aO
	aC = T
X:
	dT = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dT) {
		goto bd
	}
	dU = dT
be:
	a7 = base.I32_trunc_sat_f64_u(aP)
	ak = d + a7
	e = 0
p:
	if aC&4294967295 != 72 {
		goto bf
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(ak)))
	if a8 <= e {
		goto q
	}
	if uint32(a8) <= uint32(e) {
		goto r
	}
	lm = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(lm) <= uint32(e) {
		goto r
	}
	ln = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+ln+e<<3)))
	if w == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(w) {
		goto bg
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = w
s:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dY
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = r6
	if base.I32_wrap_i64(dY) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = base.F64_convert_i32_u(a7)
	dZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dZ
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = r7
	Fn9424(m, a+10976, a+1416, e)
	b = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = r8
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = r9
bh:
	H = a + 8576
	B = e + 1
t:
	aD = *(*int64)(unsafe.Add(b, uint32(H)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(H)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = aE
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = aK
	d0 = int64(*(*uint8)(unsafe.Add(b, uint32(y)+1120)))
	Ak = *(*float64)(unsafe.Add(b, uint32(y)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = Ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = d0
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = sa
	Fn10157(m, a+10976, a+1400, 487464, 5007120)
	b = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = d1
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = sc
	Fn10157(m, a+10976, a+1384, 593144, 5007192)
	b = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d3
	lw = Fn10129(m, a+1368, 593128, 9)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 2
	if lw != 0 {
		goto bi
	}
	iH = float64(1)
bj:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = iH
	am = Fn10106(m, 0, 2)
	b = m.M
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = se
	Fn10157(m, a+8432, a+1352, 128032, 5007264)
	b = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = sg
	ba = 3
	Fn9120(m, a+10976, ba)
	b = m.M
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = si
	Al = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	k = d + base.I32_trunc_sat_f64_u(Al)
	bb = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(bb)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4688354277037441024
	Am = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = Am
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(sj)
	*(*uint8)(unsafe.Add(b, uint32(k)+18)) = uint8(bb)
	*(*int64)(unsafe.Add(b, uint32(k)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(ba)
	bc = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[150])))
	if bc != 0 {
		goto bk
	}
	ly = Fn10115(m, 666032)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(ly)
	d5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = d5
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = sk
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = sm
	Fn9394(m, a+10976, a+1336, 2422392, a+1320)
	b = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
bl:
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = so
	Fn10112(m, am, 0, a+1304)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+am))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = 72
	iI = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = iI
	bd = 3
	Fn9120(m, a+8368, bd)
	b = m.M
	An = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	p = d + base.I32_trunc_sat_f64_u(An)
	lA = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(lA)
	lB = 18439
	*(*uint16)(unsafe.Add(b, uint32(p)+17)) = uint16(lB)
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4693967627494621184
	*(*int64)(unsafe.Add(b, uint32(p)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(p)+40)) = iI
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(bd)
	be = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[153])))
	if be != 0 {
		goto bm
	}
	lC = Fn10115(m, 666072)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = base.F64_convert_i32_u(lC)
	d6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d6
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = sp
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = sq
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = sr
	Fn9394(m, a+10976, a+1288, 2422464, a+1272)
	b = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
bn:
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = st
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = su
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = sz
	Fn9876(m, a+10976, a+1256, a+1240, a+1224, a+1208)
	b = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = sB
	Fn8778(m, a+7192, a+1192)
	b = m.M
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	if 1 < uint64(d7+-1) {
		goto bo
	}
	iJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	iK = float64(0)
	if base.F64_gt(iJ, iK)|base.F64_lt(iJ, iK) == 1 {
		goto Y
	}
Z:
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = sP
	Fn10157(m, a+10976, a+1048, 183536, 5007480)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eg
	Fn10157(m, a+10976, a+1032, 111736, 5007552)
	b = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ej
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = sR
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ei
	Fn8757(m, a+10976, a+1016, a+1000)
	b = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = sT
bp:
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = sV
	lN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	if lN != 0 {
		goto bq
	}
	Ao = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(Ao) == 0 {
		e = B
		goto p
	}
bq:
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = sW
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = sX
	Fn10157(m, a+10976, a+984, 593144, 5007624)
	b = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ek
	lP = Fn10129(m, a+968, 653768, 6)
	b = m.M
	if lP == 0 {
		goto br
	}
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = sY
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = sZ
	bf = 1
bs:
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if tQ != 0 {
		goto bt
	}
	Aq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if base.I32_trunc_sat_f64_u(Aq) == 0 {
		goto bu
	}
bt:
	Fn10117(m)
	b = m.M
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = tS
	Fn9116(m, a+10976, a+952)
	b = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
bu:
	if bf == 0 {
		goto b
	}
	an = a + 8272
bv:
	tT = *(*int64)(unsafe.Add(b, uint32(an)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = tT
	tU = *(*int64)(unsafe.Add(b, uint32(an)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = tU
	bl = 1
bw:
	zd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if zd != 0 {
		goto bx
	}
	AF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	if base.I32_trunc_sat_f64_u(AF) == 0 {
		goto by
	}
bx:
	Fn10117(m)
	b = m.M
	ze = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ze
	zf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = zf
	Fn9116(m, a+10976, a+936)
	b = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
by:
	if bl == 0 {
		goto bz
	}
	zg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = zg
	zh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = zh
bA:
	bn = 1
bB:
	zU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if zU != 0 {
		goto bC
	}
	AJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.I32_trunc_sat_f64_u(AJ) == 0 {
		goto bD
	}
bC:
	Fn10117(m)
	b = m.M
	zV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = zV
	zW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = zW
	Fn9116(m, a+10976, a+520)
	b = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
bD:
	ic = int64(*(*uint32)(unsafe.Add(b, uint32(l3)+8)))
	if bn == 0 {
		goto bE
	}
	if ic == 0 {
		goto bF
	}
	zX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = zX
	zY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = zY
	zZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = zZ
	z0 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = z0
	Fn10004(m, l0, a+472, a+456)
	b = m.M
u:
	m.G0 = a + 10992
	return
a:
	return
h:
	bn = 0
	goto bB
bG:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Z
	goto bA
i:
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bw
	goto j
aO:
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = pd
	Fn9207(m, a+10976, a+6824)
	b = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = pf
	z6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	ab = d + base.I32_trunc_sat_f64_u(z6)
	jp = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(jp) < 3 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(jq) <= 2 {
		goto v
	}
	jr = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+jr)+16))
	if s == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(s) {
		goto bH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = s
w:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	if 1 < uint64(bv+-1) {
		goto bI
	}
	ih = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	ii = float64(0)
	if base.F64_gt(ih, ii)|base.F64_lt(ih, ii) == 1 {
		goto h
	}
	N = h
	goto k
aP:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
v:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = bu
	goto w
bH:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto w
bI:
	if bv == 0 {
		N = h
		goto k
	}
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = ph
	js = Fn10003(m, a+6808)
	b = m.M
	if js != 0 {
		goto h
	}
	N = h
	goto k
f:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ar
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = px
	if base.I32_wrap_i64(ar) != 0 {
		bL = ar
		goto bJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = base.F64_convert_i32_u(aV)
	bK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = bK
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = py
	Fn9424(m, a+8768, a+6744, 1)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	bL = pz
bJ:
	Ab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	aL = Ab
	ad = 0
	as = bL
	at = S
	goto R
x:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bJ
	goto f
Q:
	if G&-129 != 67 {
		goto bK
	}
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = bF
	bG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = bG
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = pt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = bG
	Fn9060(m, a+10976, a+6664, a+6648)
	b = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
bL:
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	Aa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	aL = Aa
	ad = 0
	as = pw
	at = bE
	goto R
l:
	if G != 72 {
		bE = S
		goto Q
	}
	aV = base.I32_trunc_sat_f64_u(z7)
	ac = d + aV
	jx = *(*int32)(unsafe.Add(b, uint32(ac)))
	if uint32(jx) < 2 {
		goto x
	}
	jy = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(jy) <= 1 {
		goto x
	}
	jz = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+jz)+8))
	if t == 0 {
		goto x
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = t
		goto f
	}
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
bK:
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = bH
	bI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = bI
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = pv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = bI
	Fn9878(m, a+10976, a+6696, a+6680)
	b = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto bL
m:
	bl = 0
	goto bw
aW:
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = pM
	Fn9207(m, a+10976, a+6568)
	b = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	aN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	Ae = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	af = d + base.I32_trunc_sat_f64_u(Ae)
	jK = *(*int32)(unsafe.Add(b, uint32(af)))
	if uint32(jK) < 3 {
		goto y
	}
	jL = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(jL) <= 2 {
		goto y
	}
	jM = *(*int32)(unsafe.Add(b, uint32(af)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+jM)+16))
	if v == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(v) {
		goto bM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = v
z:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	if 1 < uint64(bQ+-1) {
		goto bN
	}
	il = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[183])))
	im = float64(0)
	if base.F64_gt(il, im)|base.F64_lt(il, im) == 1 {
		goto m
	}
	O = i
	j = aN
	n = ax
	goto n
e:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = base.F64_convert_i32_u(aW)
	bO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = bO
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = pJ
	Fn9424(m, a+10976, a+6536, i)
	b = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	Ad = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	aM = Ad
	aw = pK
	goto S
aX:
	if u&4398046511104 == 0 {
		goto bO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	Ac = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	ik = Ac
	av = pI
bP:
	if base.I32_wrap_i64(av) != 0 {
		aM = ik
		aw = av
		goto S
	}
	goto e
bO:
	ik = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	av = int64(uint64(u)>>43) & 255
	goto bP
y:
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = bP
	goto z
bM:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto z
bN:
	if bQ == 0 {
		O = i
		j = aN
		n = ax
		goto n
	}
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = pO
	jN = Fn10003(m, a+6552)
	b = m.M
	if jN != 0 {
		goto m
	}
	O = i
	j = aN
	n = ax
	goto n
b:
	zc = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))))
	bN = zc
	i = O
	goto aV
aa:
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = ws
	Fn10157(m, a+10976, a+3864, 597000, 4999128)
	b = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = gv
	Fn10157(m, a+8624, a+3848, 596928, 4999200)
	b = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = wu
	wv = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = wv
	ww = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ww
	wx = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = wx
	aG = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aG
	if 1 < uint64(aG+-1) {
		goto bQ
	}
	iZ = *(*float64)(unsafe.Add(b, uint32(l8)))
	i0 = float64(0)
	if base.F64_gt(iZ, i0)|base.F64_lt(iZ, i0) != 1 {
		goto A
	}
ab:
	nB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	if nB == 6 {
		goto bR
	}
	nC = Fn10113(m, L+8415, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = base.F64_convert_i32_u(nC)
bR:
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = wI
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = wJ
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = o
	gx = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = gx
	gy = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = gy
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = wK
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = wL
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = o
	wM = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = wM
	wN = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = wN
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = gx
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = wO
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = wP
	Fn257(m, a+8640, a+3768, l2, a+3752, a+3736, a+3720, a+3704, a+3688, a+3672)
	b = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if nE != 7 {
		goto B
	}
	Au = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(Au) != 0 {
		goto B
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = E
	J = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	gA = gz + -1
	if 3 < uint64(gA) {
		goto C
	}
	switch base.I32_wrap_i64(gA) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto bS
	}
	gB = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(gB) {
		goto bT
	}
	gC = gB
bU:
	aH = gC
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = aH
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = wR
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = wS
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = wT
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = wV
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = wW
	Fn9927(m, a+10976, 2, aR, a+3656, l2, a+3640, a+3624, 1, a+7864)
	b = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = gD
	Fn9115(m, a+10976, a+3608)
	b = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = gF
	Fn10116(m, a+3592)
	b = m.M
bV:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = W
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = wX
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = wY
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = W
	nH = Fn9956(m, a+3576, a+3560, 0)
	b = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if nH != 0 {
		goto bW
	}
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = wZ
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = w0
	Fn9957(m, a+8592, a+3544)
	b = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = w1
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = w2
	nK = Fn9958(m, a+3528)
	b = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK == 0 {
		goto bX
	}
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = w3
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = w4
	Fn9477(m, a+10976, a+3512)
	b = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = w5
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = w6
bX:
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = w7
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = w8
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = w9
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = xa
	Fn8778(m, a+7832, a+3496)
	b = m.M
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	if 1 < uint64(gH+-1) {
		goto bY
	}
	i1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	i2 = float64(0)
	if base.F64_gt(i1, i2)|base.F64_lt(i1, i2) == 1 {
		goto ad
	}
ae:
	xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = xn
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = xo
	Fn10157(m, a+10976, a+3352, 183536, 4999632)
	b = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = gO
	Fn10157(m, a+10976, a+3336, 111736, 4999704)
	b = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = gR
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = xp
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = xq
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = gQ
	Fn8757(m, a+10976, a+3320, a+3304)
	b = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = xr
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = xs
bZ:
	nV = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	if nV != 0 {
		goto b0
	}
	Av = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(Av) == 0 {
		goto bV
	}
b0:
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = xt
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = xu
bW:
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if xv != 0 {
		goto b1
	}
	Aw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	if base.I32_trunc_sat_f64_u(Aw) == 0 {
		goto B
	}
b1:
	Fn10117(m)
	b = m.M
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = xw
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = xx
	Fn9116(m, a+10976, a+3288)
	b = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
B:
	nX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if nX != 7 {
		goto b2
	}
	Ax = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(Ax) == 0 {
		goto b
	}
b2:
	gS = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	if 1 < uint64(gS+-1) {
		goto b3
	}
	i3 = *(*float64)(unsafe.Add(b, uint32(l8)))
	i4 = float64(0)
	if base.F64_gt(i3, i4)|base.F64_lt(i3, i4) != 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aK
	gY = int64(*(*uint8)(unsafe.Add(b, uint32(y)+1120)))
	Ay = *(*float64)(unsafe.Add(b, uint32(y)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Ay
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = gY
	xE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = xE
	R = a + 3192
	n3 = m.G0
	g = n3 - 48
	m.G0 = g
	bg = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if bg == 6 {
		goto b4
	}
	if bg != 33 {
		goto b5
	}
	xF = *(*int64)(unsafe.Add(b, uint32(R)+8))
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = xF
	xG = *(*int64)(unsafe.Add(b, uint32(R)))
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = xG
	Fn8721(m, g+32, g+16)
	b = m.M
	xH = *(*int64)(unsafe.Add(b, uint32(g)+40))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = xH
	xI = *(*int64)(unsafe.Add(b, uint32(g)+32))
	*(*int64)(unsafe.Add(b, uint32(g))) = xI
	Fn8779(m, a+7800, g)
	b = m.M
af:
	m.G0 = g + 48
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	if 1 < uint64(gZ+-1) {
		goto b6
	}
	i7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	i8 = float64(0)
	if base.F64_gt(i7, i8)|base.F64_lt(i7, i8) == 1 {
		goto ag
	}
ah:
	Fn10017(m, 42, 243456)
	b = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	na = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if na != 0 {
		goto b7
	}
	At = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(At) == 0 {
		goto b
	}
b7:
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = vF
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = vG
	Fn8778(m, a+7568, a+5544)
	b = m.M
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	if 1 < uint64(fW+-1) {
		goto b8
	}
	iV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	iW = float64(0)
	if base.F64_gt(iV, iW)|base.F64_lt(iV, iW) == 1 {
		goto aj
	}
ak:
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = vV
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = vW
	Fn10157(m, a+10976, a+5352, 594632, 5001936)
	b = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = f9
	Fn10157(m, a+10976, a+5336, 594416, 5002008)
	b = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = gb
	Fn10157(m, a+10976, a+5320, 183536, 5002080)
	b = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = gd
	Fn10157(m, a+10976, a+5304, 111736, 5002152)
	b = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gg
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = vY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = gf
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = v0
	Fn8759(m, a+10976, a+5288, a+5272, a+5256)
	b = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = v1
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = v2
b9:
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = v4
	Fn8778(m, a+7536, a+5240)
	b = m.M
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	if 1 < uint64(gh+-1) {
		goto ca
	}
	iX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	iY = float64(0)
	if base.F64_gt(iX, iY)|base.F64_lt(iX, iY) == 1 {
		goto al
	}
am:
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = wj
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = wk
	Fn10157(m, a+10976, a+5080, 183536, 5002368)
	b = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = gr
	Fn10157(m, a+10976, a+5064, 111736, 5002440)
	b = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = gu
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = wl
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = wm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = gt
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = wn
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = wo
	Fn8759(m, a+10976, a+5048, a+5032, a+5016)
	b = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = wp
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = wq
	goto b
F:
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = vz
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = vA
	Fn10157(m, a+10976, a+5624, 3152, 5001432)
	b = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = fQ
	Fn10157(m, a+10976, a+5608, 183536, 5001504)
	b = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = fS
	Fn10157(m, a+10976, a+5592, 111736, 5001576)
	b = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fV
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = vB
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = vC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = fU
	Fn8757(m, a+10976, a+5576, a+5560)
	b = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = vD
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = vE
	goto ai
an:
	mX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if mX != 0 {
		goto cb
	}
	As = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(As) == 0 {
		goto b
	}
cb:
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = vb
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = vc
	Fn8778(m, a+7472, a+6056)
	b = m.M
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253])))
	if 1 < uint64(fD+-1) {
		goto cc
	}
	iT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	iU = float64(0)
	if base.F64_gt(iT, iU)|base.F64_lt(iT, iU) == 1 {
		goto ao
	}
ap:
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = vs
	Fn10157(m, a+10976, a+5896, 183536, 5003088)
	b = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = fM
	Fn10157(m, a+10976, a+5880, 111736, 5003160)
	b = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fP
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = vt
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = vu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = fO
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = vw
	Fn8759(m, a+10976, a+5864, a+5848, a+5832)
	b = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = vx
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = vy
	goto b
G:
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = u5
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = u6
	Fn10157(m, a+10976, a+6136, 594416, 5002728)
	b = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = fx
	Fn10157(m, a+10976, a+6120, 183536, 5002800)
	b = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = fz
	Fn10157(m, a+10976, a+6104, 111736, 5002872)
	b = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fC
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = u7
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = u8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = fC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = fB
	Fn8757(m, a+10976, a+6088, a+6072)
	b = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = va
	goto an
g:
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = tZ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = t0
	Fn8778(m, a+7424, a+4712)
	b = m.M
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	if 1 < uint64(eI+-1) {
		goto cd
	}
	iN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	iO = float64(0)
	if base.F64_gt(iN, iO)|base.F64_lt(iN, iO) == 1 {
		goto aq
	}
ar:
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = ud
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = ue
	Fn10157(m, a+10976, a+4552, 3152, 5004456)
	b = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = eT
	Fn10157(m, a+10976, a+4536, 183536, 5004528)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = eV
	Fn10157(m, a+10976, a+4520, 111736, 5004600)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eY
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = uf
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = ug
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = eX
	Fn8757(m, a+10976, a+4504, a+4488)
	b = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = uh
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ui
ce:
	my = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if my != 0 {
		goto cf
	}
	Ar = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(Ar) == 0 {
		goto b
	}
cf:
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = uj
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = uk
	Fn8778(m, a+7392, a+4472)
	b = m.M
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	if 1 < uint64(eZ+-1) {
		goto cg
	}
	iP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	iQ = float64(0)
	if base.F64_gt(iP, iQ)|base.F64_lt(iP, iQ) == 1 {
		goto as
	}
at:
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = uz
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = uA
	Fn10157(m, a+10976, a+4280, 594632, 5004960)
	b = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = fc
	Fn10157(m, a+10976, a+4264, 594416, 5005032)
	b = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = fe
	Fn10157(m, a+10976, a+4248, 183536, 5005104)
	b = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = fg
	Fn10157(m, a+10976, a+4232, 111736, 5005176)
	b = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = fj
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = uB
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = uC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = fi
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = uD
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = uE
	Fn8759(m, a+10976, a+4216, a+4200, a+4184)
	b = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = uG
ch:
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = uI
	Fn8778(m, a+7360, a+4168)
	b = m.M
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	if 1 < uint64(fk+-1) {
		goto ci
	}
	iR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	iS = float64(0)
	if base.F64_gt(iR, iS)|base.F64_lt(iR, iS) == 1 {
		goto au
	}
av:
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = uX
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = uY
	Fn10157(m, a+10976, a+4008, 183536, 5005392)
	b = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ft
	Fn10157(m, a+10976, a+3992, 111736, 5005464)
	b = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = fw
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = uZ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = u0
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = fv
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = u1
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = u2
	Fn8759(m, a+10976, a+3976, a+3960, a+3944)
	b = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = u3
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = u4
	goto b
H:
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = tV
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = tW
	Fn10157(m, a+10976, a+4808, 594632, 5003952)
	b = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = eA
	Fn10157(m, a+10976, a+4792, 594416, 5004024)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = eC
	Fn10157(m, a+10976, a+4776, 183536, 5004096)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = eE
	Fn10157(m, a+10976, a+4760, 111736, 5004168)
	b = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eH
	tX = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = tX
	tY = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = tY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = eG
	Fn9887(m, a+10976, a+4744, a+4728)
	b = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto g
T:
	Fn10017(m, 42, 96968)
	b = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = cL
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = qP
	cM = 4681506106302791680
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cL
	ky = Fn10130(m, a+3928, a+3912)
	b = m.M
	if ky != 0 {
		goto aa
	}
	goto c
ck:
	cx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = cx
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = qA
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = qB
	cy = 4693359460125507584
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = cx
	ko = Fn10130(m, a+5000, a+4984)
	b = m.M
	if ko == 0 {
		goto c
	}
	cz = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	if 1 < uint64(cz+-1) {
		goto cl
	}
	iu = *(*float64)(unsafe.Add(b, uint32(l7)))
	iv = float64(0)
	if base.F64_gt(iu, iv)|base.F64_lt(iu, iv) == 1 {
		goto aw
	}
	goto H
I:
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = qw
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = qx
	Fn10157(m, a+10976, a+6424, 594632, 5003232)
	b = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = cp
	Fn10157(m, a+10976, a+6408, 594416, 5003304)
	b = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = cr
	Fn10157(m, a+10976, a+6392, 183536, 5003376)
	b = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ct
	Fn10157(m, a+10976, a+6376, 111736, 5003448)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cw
	qy = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = qy
	qz = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = qz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = cv
	Fn9887(m, a+10976, a+6360, a+6344)
	b = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto b
cm:
	if b4 == 0 {
		goto I
	}
	qu = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = qu
	qv = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = qv
	ki = Fn10003(m, a+6440)
	b = m.M
	if ki != 0 {
		goto b
	}
	goto I
ax:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cg
	ch = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = ch
	ci = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = ci
	Fn9303(m, a+10976, a+6264, a+6248, -1892672149)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = qm
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = qn
	Fn10157(m, a+10976, a+6232, 594416, 5002512)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = cj
	Fn10157(m, a+10976, a+6216, 183536, 5002584)
	b = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = cl
	Fn10157(m, a+10976, a+6200, 111736, 5002656)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = co
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = qo
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = qq
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = qr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = cn
	Fn9870(m, a+10976, a+6184, a+6168, a+6152)
	b = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = qt
	goto an
cn:
	if b1 == 0 {
		goto G
	}
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = qj
	kc = Fn10003(m, a+6280)
	b = m.M
	if kc == 0 {
		goto G
	}
	goto ax
ay:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = b6
	b7 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = b8
	Fn9303(m, a+10976, a+5752, a+5736, -1892672149)
	b = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = p9
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = qb
	Fn10157(m, a+10976, a+5720, 3152, 5001216)
	b = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = b9
	Fn10157(m, a+10976, a+5704, 183536, 5001288)
	b = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = cb
	Fn10157(m, a+10976, a+5688, 111736, 5001360)
	b = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ce
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = qd
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = qf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = cd
	Fn9870(m, a+10976, a+5672, a+5656, a+5640)
	b = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = qg
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = qh
	goto ai
co:
	if bY == 0 {
		goto F
	}
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = p7
	j6 = Fn10003(m, a+5768)
	b = m.M
	if j6 == 0 {
		goto F
	}
	goto ay
a2:
	if z != 195 {
		goto cp
	}
	j3 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	a3 = j3
cq:
	if a3 != 68 {
		goto c
	}
	b2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = b2
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = p5
	b3 = 4693529472110952448
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = b2
	j5 = Fn10130(m, a+6472, a+6456)
	b = m.M
	if j5 == 0 {
		goto c
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	if 1 < uint64(b4+-1) {
		goto cm
	}
	is = *(*float64)(unsafe.Add(b, uint32(l7)))
	it = float64(0)
	if base.F64_gt(is, it)|base.F64_lt(is, it) == 1 {
		goto b
	}
	goto I
aZ:
	if z != 195 {
		goto cr
	}
	j0 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	a2 = j0
cs:
	if a2 != 76 {
		goto c
	}
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = bZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = p1
	b0 = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = bZ
	j2 = Fn10130(m, a+6328, a+6312)
	b = m.M
	if j2 == 0 {
		goto c
	}
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = p3
	Fn8778(m, a+7504, a+6296)
	b = m.M
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363])))
	if 1 < uint64(b1+-1) {
		goto cn
	}
	iq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[365])))
	ir = float64(0)
	if base.F64_gt(iq, ir)|base.F64_lt(iq, ir) == 1 {
		goto ax
	}
	goto G
a0:
	if z != 195 {
		goto ct
	}
	jX = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	a1 = jX
cu:
	if a1 != 83 {
		goto c
	}
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = bW
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = pX
	bX = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = bW
	jZ = Fn10130(m, a+5816, a+5800)
	b = m.M
	if jZ == 0 {
		goto c
	}
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = pZ
	Fn8778(m, a+7600, a+5784)
	b = m.M
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	if 1 < uint64(bY+-1) {
		goto co
	}
	io = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	ip = float64(0)
	if base.F64_gt(io, ip)|base.F64_lt(io, ip) == 1 {
		goto ay
	}
	goto F
a1:
	if z != 195 {
		goto cv
	}
	jV = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	a0 = jV
cw:
	switch a0&65535 + -79 {
	case 0:
		goto cj
	default:
		goto c
	case 4:
		goto ck
	}
a3:
	if z != 195 {
		goto cx
	}
	jS = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	aZ = jS
cy:
	if aZ != 70 {
		goto c
	}
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = bU
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = pV
	bV = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bU
	jU = Fn10130(m, a+3896, a+3880)
	b = m.M
	if jU == 0 {
		goto c
	}
	goto aa
cx:
	jT = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	aZ = jT
	goto cy
cv:
	jW = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	a0 = jW
	goto cw
ct:
	jY = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	a1 = jY
	goto cu
cr:
	j1 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	a2 = j1
	goto cs
cp:
	j4 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	a3 = j4
	goto cq
aw:
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = qE
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = qF
	Fn10157(m, a+10976, a+4952, 594632, 5003520)
	b = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = cA
	Fn10157(m, a+10976, a+4936, 594416, 5003592)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = cC
	Fn10157(m, a+10976, a+4920, 183536, 5003664)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = cE
	Fn10157(m, a+10976, a+4904, 111736, 5003736)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cH
	qG = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = qH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = cG
	Fn9886(m, a+7440, a+4888, a+4872)
	b = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	if 1 < uint64(cI+-1) {
		goto cz
	}
	iw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	ix = float64(0)
	if base.F64_gt(iw, ix)|base.F64_lt(iw, ix) == 1 {
		goto az
	}
	goto g
cl:
	if cz == 0 {
		goto H
	}
	qC = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = qD
	kp = Fn10003(m, a+4968)
	b = m.M
	if kp == 0 {
		goto H
	}
	goto aw
az:
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = qK
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = qL
	Fn10157(m, a+10976, a+4840, 594632, 5003808)
	b = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = cJ
	Fn10157(m, a+10976, a+4824, 594416, 5003880)
	b = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = qN
	an = a + 8560
	goto bv
cz:
	if cI == 0 {
		goto g
	}
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = qJ
	kv = Fn10003(m, a+4856)
	b = m.M
	if kv == 0 {
		goto g
	}
	goto az
o:
	ay = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto U
a4:
	if base.F64_ge(I, float64(0)) == 0 {
		goto cA
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto o
	}
cA:
	qQ = Fn9997(m, I)
	b = m.M
	ay = qQ
	goto U
a5:
	cQ = 9221120237041090560
	goto a6
J:
	dO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dO
	dP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dP
	iE = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = iE
	aP = iE
	aC = dO
	goto X
a7:
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ri
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = rj
	Fn10157(m, a+10976, a+2024, 139696, 5006040)
	b = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = da
	kO = Fn10129(m, a+2008, 599464, 10)
	b = m.M
	if kO == 0 {
		goto cB
	}
	rk = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = rl
	Fn10157(m, a+10976, a+1992, 316048, 5006112)
	b = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dc
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = rn
	Fn10157(m, a+10976, a+1976, 111688, 5006184)
	b = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = de
	Fn10157(m, a+10976, a+1960, 183536, 5006256)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dg
	Fn10157(m, a+10976, a+1944, 97528, 5006328)
	b = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = di
	dk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = dk
	Fn10157(m, a+10976, a+1928, 139696, 4859304)
	b = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ro
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = rp
	kU = Fn10129(m, a+1912, 135696, 8)
	b = m.M
	if kU != 0 {
		goto cC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = 0
cD:
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = rw
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = aA
	if aA == 0 {
		goto cE
	}
	if aA != 7 {
		goto aA
	}
	Ah = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	if base.I32_trunc_sat_f64_u(Ah) != 0 {
		goto aA
	}
cE:
	dn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dn
cF:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if 1 < uint64(dq+-1) {
		goto cG
	}
	iA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	iB = float64(0)
	if base.F64_gt(iA, iB)|base.F64_lt(iA, iB) != 1 {
		goto d
	}
cH:
	kZ = 2
	a4 = int32(*(*uint8)(unsafe.Add(b, _consts[435])))
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(a4<<1)+uint32(_consts[436]))))
	ah = a4 * 12
	P = *(*int32)(unsafe.Add(b, uint32(ah)+uint32(_consts[437])))
	k0 = *(*int32)(unsafe.Add(b, uint32(ah)+uint32(_consts[438])))
	if uint32(k0) <= uint32(P) {
		goto cI
	}
	*(*int32)(unsafe.Add(b, uint32(ah)+uint32(_consts[437]))) = P + a5
	k1 = *(*int32)(unsafe.Add(b, _consts[439]))
	k2 = 72
	*(*uint8)(unsafe.Add(b, uint32(k1+int32(uint32(P)>>4)))) = uint8(k2)
	A = P
cJ:
	a6 = 0
	k4 = *(*int32)(unsafe.Add(b, _consts[108]))
	Q = k4 + A
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = a6
	*(*int32)(unsafe.Add(b, uint32(Q)+8)) = kZ
	*(*int32)(unsafe.Add(b, uint32(Q)+4)) = A + 16
	*(*int32)(unsafe.Add(b, uint32(Q))) = a6
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = rC
	Fn10157(m, a+10976, a+1800, 599480, 5006472)
	b = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dr
	Fn10112(m, A, 0, a+1784)
	b = m.M
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = rD
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = rE
	Fn10157(m, a+10976, a+1768, 111688, 5006544)
	b = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dt
	Fn10112(m, A, 1, a+1752)
	b = m.M
	aj = A
	goto J
a8:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c2
	Fn10157(m, a+10960, a+2152, 633496, 4859376)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = q6
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = q8
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ra
	Fn9870(m, a+7272, a+2136, a+2120, a+2104)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto a9
V:
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = rd
	Fn10157(m, a+10976, a+2088, 665928, 5005896)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c5
	goto bb
W:
	ag = Fn10106(m, 0, 2)
	b = m.M
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = rg
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = rh
	Fn10157(m, a+10976, a+2056, 129200, 5005968)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c8
	Fn10112(m, ag, 0, a+2040)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ag))) = 1
	aj = ag
	goto J
bc:
	if c7 == 0 {
		goto d
	}
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = re
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = rf
	kL = Fn10003(m, a+2072)
	b = m.M
	if kL == 0 {
		goto d
	}
	goto W
cB:
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = rG
	Fn10157(m, a+10976, a+1736, 139696, 5006616)
	b = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dv
	k8 = Fn10129(m, a+1720, 102440, 24)
	b = m.M
	if k8 == 0 {
		goto d
	}
	rH = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = rI
	Fn10157(m, a+10976, a+1704, 316048, 5006688)
	b = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dx
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = rK
	Fn10157(m, a+10976, a+1688, 150880, 5006760)
	b = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dz
	Fn10157(m, a+10976, a+1672, 183536, 5006832)
	b = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dB
	Fn10157(m, a+10976, a+1656, 97528, 5006904)
	b = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dD
	dF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = dF
	Fn10157(m, a+10976, a+1640, 139696, 4859304)
	b = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = rM
	le = Fn10129(m, a+1624, 135696, 8)
	b = m.M
	if le != 0 {
		goto cK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = 0
cL:
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = rT
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = aB
	if aB == 0 {
		goto cM
	}
	if aB != 7 {
		goto aB
	}
	Ai = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if base.I32_trunc_sat_f64_u(Ai) != 0 {
		goto aB
	}
cM:
	dI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dI
cN:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if 1 < uint64(dL+-1) {
		goto cO
	}
	iC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	iD = float64(0)
	if base.F64_gt(iC, iD)|base.F64_lt(iC, iD) != 1 {
		goto d
	}
cP:
	ai = Fn10106(m, 0, 2)
	b = m.M
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = rZ
	Fn10157(m, a+10976, a+1512, 150880, 5007048)
	b = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dM
	Fn10112(m, ai, 0, a+1496)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ai))) = 1
	aj = ai
	goto J
cC:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dl
	Fn10157(m, a+10960, a+1896, 633496, 4859376)
	b = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = rr
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = rv
	Fn9870(m, a+7272, a+1880, a+1864, a+1848)
	b = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto cD
aA:
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ry
	Fn10157(m, a+10976, a+1832, 665928, 5006400)
	b = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = do
	goto cF
cG:
	if dq == 0 {
		goto d
	}
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = rA
	kY = Fn10003(m, a+1816)
	b = m.M
	if kY == 0 {
		goto d
	}
	goto cH
cI:
	k3 = Fn10019(m, a5, 72)
	b = m.M
	A = k3
	goto cJ
cK:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dG
	Fn10157(m, a+10960, a+1608, 633496, 4859376)
	b = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = rQ
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = rS
	Fn9870(m, a+7272, a+1592, a+1576, a+1560)
	b = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto cL
aB:
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = rU
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = rV
	Fn10157(m, a+10976, a+1544, 665928, 5006976)
	b = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dJ
	goto cN
cO:
	if dL == 0 {
		goto d
	}
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = rX
	li = Fn10003(m, a+1528)
	b = m.M
	if li == 0 {
		goto d
	}
	goto cP
bd:
	dU = 9221120237041090560
	goto be
q:
	bf = 0
	goto bs
r:
	dX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dX
	goto s
bf:
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = r3
	Fn9207(m, a+8400, a+1448)
	b = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	Aj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	al = d + base.I32_trunc_sat_f64_u(Aj)
	lp = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(lp) < 3 {
		goto K
	}
	lq = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(lq) <= 2 {
		goto K
	}
	lr = *(*int32)(unsafe.Add(b, uint32(al)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+lr)+16))
	if x == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(x) {
		goto cQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = x
L:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	if 1 < uint64(dW+-1) {
		goto cR
	}
	iF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	iG = float64(0)
	if base.F64_gt(iF, iG)|base.F64_lt(iF, iG) == 1 {
		goto q
	}
	H = a + 8400
	B = e
	goto t
bg:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto s
K:
	dV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = dV
	goto L
cQ:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto L
cR:
	a9 = a + 8400
	if dW == 0 {
		H = a9
		B = e
		goto t
	}
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = r4
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = r5
	ls = Fn10003(m, a+1432)
	b = m.M
	if ls != 0 {
		goto q
	}
	H = a9
	B = e
	goto t
bi:
	iH = float64(0)
	goto bj
bk:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(bc)
	goto bl
bm:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(be)
	goto bn
Y:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = d9
	ea = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = ea
	eb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eb
	Fn9303(m, a+10976, a+1160, a+1144, -1892672149)
	b = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = sE
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = sF
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = sH
	Fn10157(m, a+10976, a+1128, 183536, 5007336)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ec
	Fn10157(m, a+10976, a+1112, 111736, 5007408)
	b = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ef
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = sJ
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = sL
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ee
	Fn9870(m, a+10976, a+1096, a+1080, a+1064)
	b = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = sN
	goto bp
bo:
	if d7 == 0 {
		goto Z
	}
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = sD
	lF = Fn10003(m, a+1176)
	b = m.M
	if lF == 0 {
		goto Z
	}
	goto Y
br:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = D
	em = n + -1
	if 3 < uint64(em) {
		goto M
	}
	switch base.I32_wrap_i64(em) {
	default:
		aF = dU
	case 1, 2:
		goto M
	case 3:
		goto cS
	}
aC:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = aF
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = s3
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s5
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = s6
	Fn9927(m, a+10976, 2, L+7349, a+440, l2, a+424, a+408, 1, a+7120)
	b = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = en
	Fn9115(m, a+10976, a+392)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ep
	Fn10116(m, a+376)
	b = m.M
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = U
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s8
	lS = Fn9956(m, a+360, a+344, 0)
	b = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if lS != 0 {
		goto cT
	}
cU:
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ta
	Fn9957(m, a+8448, a+328)
	b = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = tc
	lV = Fn9958(m, a+312)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 0 {
		goto cV
	}
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = td
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = te
	Fn9477(m, a+10976, a+296)
	b = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = tf
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = tg
cV:
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = tk
	Fn8778(m, a+7088, a+280)
	b = m.M
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	if 1 < uint64(er+-1) {
		goto cW
	}
	iL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	iM = float64(0)
	if base.F64_gt(iL, iM)|base.F64_lt(iL, iM) == 1 {
		goto aD
	}
aE:
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = tC
	Fn10157(m, a+8416, a+120, 183536, 5007840)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = tD
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = tE
	Fn10157(m, a+10976, a+104, 111736, 5007912)
	b = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = ez
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = tG
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ey
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = tH
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = tI
	Fn8759(m, a+10976, a+88, a+72, a+56)
	b = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = tK
cX:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = V
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = tL
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = tM
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	mf = Fn9956(m, a+40, a+24, 0)
	b = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf == 0 {
		goto cU
	}
cT:
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if tN != 0 {
		goto cY
	}
	Ap = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	if base.I32_trunc_sat_f64_u(Ap) == 0 {
		e = B
		goto p
	}
cY:
	Fn10117(m)
	b = m.M
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = tP
	Fn9116(m, a+10976, a+8)
	b = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	e = B
	goto p
M:
	aF = n<<43 | base.I64_extend_i32_u(aY) | -2251799813685248
	goto aC
cS:
	if base.F64_ge(j, float64(0))&base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto M
	}
	s0 = Fn9997(m, j)
	b = m.M
	aF = s0
	goto aC
aD:
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = et
	eu = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = eu
	ev = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ev
	Fn9303(m, a+10976, a+248, a+232, 1512546099)
	b = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = to
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = tq
	Fn10157(m, a+8384, a+216, 183536, 5007696)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ts
	Fn10157(m, a+10976, a+200, 111736, 5007768)
	b = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = ex
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = tu
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = tv
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = tw
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ew
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ty
	Fn9876(m, a+10976, a+184, a+168, a+152, a+136)
	b = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = tz
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = tA
	goto cX
cW:
	if er == 0 {
		goto aE
	}
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = tm
	lY = Fn10003(m, a+264)
	b = m.M
	if lY == 0 {
		goto aE
	}
	goto aD
aq:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eK
	eL = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = eL
	eM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = eM
	Fn9303(m, a+10976, a+4680, a+4664, -1892672149)
	b = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = t3
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = t4
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = t6
	Fn10157(m, a+10976, a+4648, 3152, 5004240)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = eN
	Fn10157(m, a+10976, a+4632, 183536, 5004312)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = eP
	Fn10157(m, a+10976, a+4616, 111736, 5004384)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eS
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = t7
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = ua
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = eR
	Fn9870(m, a+10976, a+4600, a+4584, a+4568)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ub
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = uc
	goto ce
cd:
	if eI == 0 {
		goto ar
	}
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = t1
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = t2
	mo = Fn10003(m, a+4696)
	b = m.M
	if mo == 0 {
		goto ar
	}
	goto aq
as:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = e1
	e2 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = e2
	e3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = e3
	Fn9303(m, a+10976, a+4440, a+4424, 1512546099)
	b = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = un
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = up
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = uq
	Fn10157(m, a+10976, a+4408, 594632, 5004672)
	b = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = e4
	Fn10157(m, a+10976, a+4392, 594416, 5004744)
	b = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = e6
	Fn10157(m, a+10976, a+4376, 183536, 5004816)
	b = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = e8
	Fn10157(m, a+10976, a+4360, 111736, 5004888)
	b = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = fb
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = ur
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = us
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = uu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = fa
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498]))) = uw
	Fn9876(m, a+10976, a+4344, a+4328, a+4312, a+4296)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ux
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = uy
	goto ch
cg:
	if eZ == 0 {
		goto at
	}
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499]))) = ul
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[500]))) = um
	mz = Fn10003(m, a+4456)
	b = m.M
	if mz == 0 {
		goto at
	}
	goto as
au:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fm
	fn = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = fn
	fo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505]))) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506]))) = fo
	Fn9303(m, a+10976, a+4136, a+4120, 1512546099)
	b = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = uL
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = uM
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[507]))) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[508]))) = uO
	Fn10157(m, a+10976, a+4104, 183536, 5005248)
	b = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509]))) = fp
	Fn10157(m, a+10976, a+4088, 111736, 5005320)
	b = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = fs
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = uP
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = uR
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = uS
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = fr
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = uU
	Fn9876(m, a+10976, a+4072, a+4056, a+4040, a+4024)
	b = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = uV
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = uW
	goto b
ci:
	if fk == 0 {
		goto av
	}
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = uK
	mL = Fn10003(m, a+4152)
	b = m.M
	if mL == 0 {
		goto av
	}
	goto au
ao:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fF
	fG = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = fG
	fH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513]))) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = fH
	Fn9303(m, a+10976, a+6024, a+6008, 1512546099)
	b = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = vf
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = vg
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = vh
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = vi
	Fn10157(m, a+10976, a+5992, 183536, 5002944)
	b = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = fI
	Fn10157(m, a+10976, a+5976, 111736, 5003016)
	b = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = fL
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = vl
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = vm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = fK
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528]))) = vn
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = vo
	Fn9876(m, a+10976, a+5960, a+5944, a+5928, a+5912)
	b = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = vp
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = vq
	goto b
cc:
	if fD == 0 {
		goto ap
	}
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = ve
	mY = Fn10003(m, a+6040)
	b = m.M
	if mY == 0 {
		goto ap
	}
	goto ao
aj:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fY
	fZ = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = fZ
	f0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533]))) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534]))) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[535]))) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = f0
	Fn9303(m, a+10976, a+5512, a+5496, 1512546099)
	b = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = vJ
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = vK
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538]))) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539]))) = vM
	Fn10157(m, a+10976, a+5480, 594632, 5001648)
	b = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541]))) = f1
	Fn10157(m, a+10976, a+5464, 594416, 5001720)
	b = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = f3
	Fn10157(m, a+10976, a+5448, 183536, 5001792)
	b = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544]))) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545]))) = f5
	Fn10157(m, a+10976, a+5432, 111736, 5001864)
	b = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = f8
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[546]))) = vN
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[547]))) = vO
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548]))) = vP
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549]))) = vQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = f7
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = vR
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = vS
	Fn9876(m, a+10976, a+5416, a+5400, a+5384, a+5368)
	b = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = vT
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = vU
	goto b9
b8:
	if fW == 0 {
		goto ak
	}
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[554]))) = vH
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555]))) = vI
	nb = Fn10003(m, a+5528)
	b = m.M
	if nb == 0 {
		goto ak
	}
	goto aj
al:
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gj
	gk = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556]))) = gk
	gl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[557]))) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = gi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560]))) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = gl
	Fn9303(m, a+10976, a+5208, a+5192, 1512546099)
	b = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = v8
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562]))) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563]))) = wa
	Fn10157(m, a+10976, a+5176, 183536, 5002224)
	b = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564]))) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[565]))) = gm
	Fn10157(m, a+10976, a+5160, 111736, 5002296)
	b = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gq
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = wb
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = wc
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = wd
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = we
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570]))) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[571]))) = gp
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[572]))) = wf
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[573]))) = wg
	Fn9876(m, a+10976, a+5144, a+5128, a+5112, a+5096)
	b = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = wh
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = wi
	goto b
ca:
	if gh == 0 {
		goto am
	}
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[574]))) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[575]))) = v6
	nn = Fn10003(m, a+5224)
	b = m.M
	if nn == 0 {
		goto am
	}
	goto al
A:
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = wA
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = wB
	Fn10157(m, a+8560, a+3816, 597000, 4999272)
	b = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = wC
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = wD
	Fn10157(m, a+8544, a+3800, 596928, 4999344)
	b = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = wE
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = wF
	Fn10157(m, a+8528, a+3784, 135208, 4999416)
	b = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = wG
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = wH
	goto ab
bQ:
	if aG == 0 {
		goto A
	}
	wy = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = wy
	wz = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = wz
	nx = Fn10003(m, a+3832)
	b = m.M
	if nx != 0 {
		goto ab
	}
	goto A
C:
	aH = gz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto ac
bS:
	if base.F64_ge(J, float64(0)) == 0 {
		goto cZ
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto C
	}
cZ:
	wQ = Fn9997(m, J)
	b = m.M
	aH = wQ
	goto ac
bT:
	gC = 9221120237041090560
	goto bU
ad:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = gJ
	gK = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[576]))) = gK
	gL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = gL
	Fn9303(m, a+10976, a+3464, a+3448, -1892672149)
	b = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = xd
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = xe
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = xf
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = xg
	Fn10157(m, a+10976, a+3432, 183536, 4999488)
	b = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gM
	Fn10157(m, a+8496, a+3416, 111736, 4999560)
	b = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = xh
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = xj
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = xk
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = xl
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = xm
	Fn9870(m, a+8576, a+3400, a+3384, a+3368)
	b = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto bZ
bY:
	if gH == 0 {
		goto ae
	}
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = xb
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = xc
	nN = Fn10003(m, a+3480)
	b = m.M
	if nN == 0 {
		goto ae
	}
	goto ad
N:
	yO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = yO
	yP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = yP
	Fn8778(m, a+7632, a+2568)
	b = m.M
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578])))
	if 1 < uint64(hD+-1) {
		goto c0
	}
	i9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[579])))
	ja = float64(0)
	if base.F64_gt(i9, ja)|base.F64_lt(i9, ja) == 1 {
		goto aF
	}
aG:
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = y4
	y5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = y5
	Fn10157(m, a+10976, a+2408, 183536, 5001072)
	b = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hM
	Fn10157(m, a+10976, a+2392, 111736, 5001144)
	b = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = hP
	y6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = y6
	y7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = y7
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = hP
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = hO
	y8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = y8
	y9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = y9
	Fn8759(m, a+10976, a+2376, a+2360, a+2344)
	b = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	za = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = za
	zb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = zb
	goto b
D:
	xA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = xA
	xB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = xB
	Fn10157(m, a+10976, a+3256, 597000, 4999776)
	b = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = gT
	Fn10157(m, a+10976, a+3240, 596928, 4999848)
	b = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = gV
	Fn10157(m, a+8608, a+3224, 135208, 4999920)
	b = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if 1 < uint64(gX+-1) {
		goto c1
	}
	i5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	i6 = float64(0)
	if base.F64_gt(i5, i6)|base.F64_lt(i5, i6) == 1 {
		goto E
	}
	goto N
b3:
	if gS == 0 {
		goto D
	}
	xy = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = xy
	xz = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = xz
	nY = Fn10003(m, a+3272)
	b = m.M
	if nY != 0 {
		goto E
	}
	goto D
c1:
	if gX == 0 {
		goto N
	}
	xC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = xC
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = xD
	n2 = Fn10003(m, a+3208)
	b = m.M
	if n2 == 0 {
		goto N
	}
	goto E
b4:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = 2
	n4 = *(*int32)(unsafe.Add(b, _consts[108]))
	Az = *(*float64)(unsafe.Add(b, uint32(R)))
	n5 = *(*int32)(unsafe.Add(b, uint32(n4+base.I32_trunc_sat_f64_u(Az))))
	n6 = int32(*(*uint8)(unsafe.Add(b, uint32(n5)+uint32(_consts[580]))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = base.F64_convert_i32_u(int32(uint32(n6)>>4) & 1)
	goto af
b5:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = 0
	goto af
ag:
	bh = a + 10976
	Fn9120(m, bh, 4)
	b = m.M
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = xL
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = xM
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = xN
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = xO
	Fn10157(m, bh, a+3160, 376, 4999992)
	b = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = g1
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = xP
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = xQ
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = g0
	Fn9306(m, a+10976, a+3144, a+3128)
	b = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[581]))) = -2251799813685248
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = g3
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = xR
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = xS
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = g3
	Fn9895(m, a+8480, a+3112, a+3096, a+3080, 0, a+7792)
	b = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = xT
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = xU
	Fn10157(m, a+10976, a+3064, 183536, 5000064)
	b = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = g5
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = g5
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = g4
	Fn10157(m, a+10976, a+3048, 368, 5000136)
	b = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = g7
	g8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582]))) = g8
	g9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = g6
	od = Fn10154(m, a+3032, a+3016)
	b = m.M
	if od != 0 {
		goto aH
	}
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = xV
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = xW
	Fn10157(m, a+10976, a+3000, 183536, 5000208)
	b = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = ha
	Fn10157(m, a+10976, a+2984, 368, 5000280)
	b = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hc
	Fn10157(m, a+10976, a+2968, 139696, 5000352)
	b = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = he
	oh = Fn10129(m, a+2952, 469880, 5)
	b = m.M
	if oh == 0 {
		goto aH
	}
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = xX
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = xY
	Fn10157(m, a+10976, a+2936, 183536, 5000424)
	b = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = hg
	Fn10157(m, a+10976, a+2920, 368, 5000496)
	b = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = hi
	Fn10157(m, a+10976, a+2904, 3152, 5000568)
	b = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hk
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = xZ
	if hk&4294967167 != 67 {
		goto c2
	}
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = x0
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = x1
c3:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = hm
	hn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = hn
	ho = 4681425292198150144
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[586]))) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588]))) = hn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589]))) = ho
	Fn10143(m, a+10976, 3, a+7728)
	b = m.M
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = x4
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = x5
c4:
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = x6
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = x7
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = hq
	Fn10157(m, a+10976, a+2872, 593312, 5000640)
	b = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = hs
	ht = int64(*(*uint8)(unsafe.Add(b, uint32(y)+1104)))
	AA = *(*float64)(unsafe.Add(b, uint32(y)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = AA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ht
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = x8
	Fn10157(m, a+10976, a+2856, 465008, 5000712)
	b = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = hv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = hv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = hu
	bi = 3
	Fn9120(m, a+10976, bi)
	b = m.M
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ya
	AB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	q = d + base.I32_trunc_sat_f64_u(AB)
	oo = 195
	*(*uint8)(unsafe.Add(b, uint32(q)+16)) = uint8(oo)
	op = 50115
	*(*uint16)(unsafe.Add(b, uint32(q)+17)) = uint16(op)
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = 4693859600477192192
	*(*int64)(unsafe.Add(b, uint32(q)+32)) = 4693965016154505216
	*(*int64)(unsafe.Add(b, uint32(q)+40)) = 4693965428471365632
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[590])))
	if bj != 0 {
		goto c5
	}
	oq = Fn10115(m, 665824)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[591]))) = base.F64_convert_i32_u(oq)
	hw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[592]))) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = hw
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = yc
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = yd
	Fn9394(m, a+10976, a+2840, 2422248, a+2824)
	b = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
c6:
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ye
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = yg
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = yh
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = yi
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = yj
	Fn9870(m, a+10976, a+2808, a+2792, a+2776)
	b = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hx
	Fn10157(m, a+8448, a+2760, 593496, 5000784)
	b = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = yk
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = yl
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ym
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = yn
	Fn10157(m, a+8416, a+2744, 128032, 5000856)
	b = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = yo
	yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = yp
	yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	if yq&4294967167 != 67 {
		goto c7
	}
	yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = yr
	ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = ys
c8:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = hA
	hB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593]))) = hB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594]))) = 4693966940299853824
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[595]))) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[596]))) = hz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[597]))) = hB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[598]))) = 0
	ao = 3
	Fn10143(m, a+8368, ao, a+7664)
	b = m.M
	Fn9120(m, a+8352, ao)
	b = m.M
	AC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	l = d + base.I32_trunc_sat_f64_u(AC)
	ow = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(ow)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4688354277037441024
	AD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = AD
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(yv)
	AE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(b, uint32(l)+40)) = AE
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(yw)
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(ao)
	bk = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[599])))
	if bk != 0 {
		goto c9
	}
	ox = Fn10115(m, 665888)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[600]))) = base.F64_convert_i32_u(ox)
	hC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[601]))) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hC
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = yx
	yy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = yy
	yz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = yz
	Fn9394(m, a+10976, a+2712, 2422320, a+2696)
	b = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
da:
	yA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = yA
	yB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = yB
	yC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = yC
	yD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = yD
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = yE
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = yF
	Fn9870(m, a+8336, a+2680, a+2664, a+2648)
	b = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	yG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = yG
	yH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = yH
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = yI
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = yJ
	yK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = yK
	yL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = yL
	Fn9870(m, a+10976, a+2632, a+2616, a+2600)
	b = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = yM
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = yN
	Fn10015(m, a+2584)
	b = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	if gZ == 0 {
		goto ah
	}
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = xJ
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = xK
	n7 = Fn10003(m, a+3176)
	b = m.M
	if n7 == 0 {
		goto ah
	}
	goto ag
aH:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = 4693910521609453568
	goto c4
c2:
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = x2
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = x3
	Fn9072(m, a+10976, a+2888)
	b = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto c3
c5:
	*(*uint16)(unsafe.Add(b, uint32(q)+6)) = uint16(bj)
	goto c6
c7:
	yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = yt
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = yu
	Fn9072(m, a+10976, a+2728)
	b = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto c8
c9:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(bk)
	goto da
aF:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = hF
	hG = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[602]))) = hG
	hH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[603]))) = hH
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hF
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hH
	Fn9303(m, a+10976, a+2536, a+2520, 1512546099)
	b = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = yS
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = yT
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = yU
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = yV
	Fn10157(m, a+10976, a+2504, 183536, 5000928)
	b = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hI
	Fn10157(m, a+10976, a+2488, 111736, 5001000)
	b = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = hL
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = yW
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = yX
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = yY
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = yZ
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hL
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hK
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = y0
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = y1
	Fn9876(m, a+10976, a+2472, a+2456, a+2440, a+2424)
	b = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	y2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = y2
	y3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = y3
	goto b
c0:
	if hD == 0 {
		goto aG
	}
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = yQ
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = yR
	oD = Fn10003(m, a+2552)
	b = m.M
	if oD == 0 {
		goto aG
	}
	goto aF
bz:
	zi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = zi
	zj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = zj
	Fn10157(m, a+10976, a+920, 622144, 5007984)
	b = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609]))) = F
	K = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	hR = hQ + -1
	if 3 < uint64(hR) {
		goto O
	}
	switch base.I32_wrap_i64(hR) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto db
	}
	hS = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(hS) {
		goto dc
	}
	hT = hS
dd:
	aI = hT
aI:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[610]))) = aI
	zl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = zl
	zm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = zm
	zn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = zn
	zo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = zo
	zp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = zp
	zq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = zq
	Fn9927(m, a+10976, 2, L+7374, a+904, l2, a+888, a+872, 1, a+7016)
	b = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hU
	Fn9115(m, a+10976, a+856)
	b = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hW
	Fn10116(m, a+840)
	b = m.M
de:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[611]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[612]))) = X
	zr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = zr
	zs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = zs
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = X
	bm = Fn9956(m, a+824, a+808, 0)
	b = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	if bm == 0 {
		goto df
	}
	Z = ig
	Y = bt
aJ:
	zR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if zR != 0 {
		goto dg
	}
	AI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	if base.I32_trunc_sat_f64_u(AI) == 0 {
		goto dh
	}
dg:
	Fn10117(m)
	b = m.M
	zS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = zS
	zT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = zT
	Fn9116(m, a+10976, a+536)
	b = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
dh:
	if bm != 0 {
		bt = Y
		ig = Z
		h = N
		goto aN
	}
	goto bG
O:
	aI = hQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto aI
db:
	if base.F64_ge(K, float64(0)) == 0 {
		goto di
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto O
	}
di:
	zk = Fn9997(m, K)
	b = m.M
	aI = zk
	goto aI
dc:
	hT = 9221120237041090560
	goto dd
dj:
	Z = aQ
	Y = aJ
	goto aJ
df:
	zt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = zt
	zu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = zu
	Fn9957(m, a+10976, a+792)
	b = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	zv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = zv
	zw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = zw
	zx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	AG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	oR = Fn9958(m, a+776)
	b = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if oR == 0 {
		jb = AG
		hY = zx
		goto dk
	}
	zy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = zy
	zz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = zz
	Fn9477(m, a+10976, a+760)
	b = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	zA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	AH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	jb = AH
	hY = zA
dk:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = hY
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = jb
	zB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = zB
	zC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = zC
	Fn8778(m, a+6984, a+744)
	b = m.M
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613])))
	if 1 < uint64(hZ+-1) {
		goto dl
	}
	jc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[614])))
	jd = float64(0)
	if base.F64_gt(jc, jd)|base.F64_lt(jc, jd) == 1 {
		goto aK
	}
aL:
	zN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = zN
	zO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = zO
	Fn10157(m, a+10976, a+600, 183536, 5008200)
	b = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h8
	Fn10157(m, a+10976, a+584, 111736, 5008272)
	b = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ib
	zP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = zP
	zQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = zQ
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ib
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ia
	Fn8757(m, a+10976, a+568, a+552)
	b = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
dm:
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	if base.I32_wrap_i64(aJ) != 0 {
		Z = aQ
		Y = aJ
		goto aJ
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto de
	}
	goto dj
aK:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = h1
	h2 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[615]))) = h2
	h3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[616]))) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = h1
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = h0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = h2
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = h3
	Fn9303(m, a+10976, a+712, a+696, -1892672149)
	b = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = zF
	zG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = zG
	zH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = zH
	zI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = zI
	Fn10157(m, a+10976, a+680, 183536, 5008056)
	b = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = h4
	Fn10157(m, a+10976, a+664, 111736, 5008128)
	b = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = h7
	zJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = zJ
	zK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = zK
	zL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = zL
	zM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = zM
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h6
	Fn9870(m, a+10976, a+648, a+632, a+616)
	b = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	goto dm
dl:
	if hZ == 0 {
		goto aL
	}
	zD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = zD
	zE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = zE
	oU = Fn10003(m, a+728)
	b = m.M
	if oU == 0 {
		goto aL
	}
	goto aK
bE:
	if ic == 0 {
		goto dn
	}
	id = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[617]))) = id
	ie = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[618]))) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = id
	z3 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = z3
	z4 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z4
	Fn10004(m, l0, a+504, a+488)
	b = m.M
	goto u
bF:
	z1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z1
	z2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = z2
	goto u
dn:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto u
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, j, c, R, S, T, U, V, k, i, W, X, l int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var d, n, o, ak, al, am, an, ao, ap, aq, ar, p, as, at, q, r int64
	var e, au, av, aw, ax, s, t, ay, az, u, v, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, w, x, aK, aL, aM, aN, f, aO, aP, aQ, aR int64
	var aS, aT, y, aU, aV, aW, aX, z, A, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, B, C int64
	var D, h, bi, bj, bk, bl, E, F, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, G, H, bw, bx, I, J, by, K, L, bz, bA, N, bB, bC float64
	O = m.G0
	b = O - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+928)) < 131073 {
		goto h
	}
	Fn8678(m, b+928)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	c = j + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	bu = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bu
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[619]))))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[620])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	Fn9876(m, b+880, b+688, b+672, b+656, b+640)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	Fn9886(m, b+800, b+624, b+608)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(p+-1) {
		goto j
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+800))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto d
	}
k:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	bw = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bw
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[619]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	bx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[620])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bx
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	au = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	Fn9876(m, b+784, b+576, b+560, b+544, b+528)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	Fn9900(m, b+864, b+512, b+496)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*float64)(unsafe.Add(a, uint32(b)+864))
	v = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if v != 1 {
		goto l
	}
	if u != 1 {
		goto b
	}
	if base.F64_eq(J, I) != 0 {
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 81 {
		goto m
	}
	if l != 72 {
		goto n
	}
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(by))+12))
	if Y == 0 {
		goto o
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn10157(m, b+896, b+272, 296120, 5909352)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9870(m, b+912, b+256, b+240, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+912))
	B = bh
	N = bA
p:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	bB = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = N
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[619]))))
	bC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[620])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	bi = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	bl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn9876(m, b+784, b+96, b+80, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	Fn9901(m, b+784, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
i:
	m.G0 = b + 2976
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
j:
	if p == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	T = Fn10003(m, b+592)
	a = m.M
	if T != 0 {
		goto k
	}
	goto d
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto i
l:
	k = base.I32_wrap_i64(u)
	i = base.I32_wrap_i64(v)
	if i&-129 != 67 {
		goto q
	}
	if k&-129 == 67 {
		goto r
	}
q:
	if i != k {
		goto b
	}
	if i != 4 {
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	W = Fn10146(m, b+480, b+464)
	a = m.M
	if W == 0 {
		goto c
	}
	goto b
s:
	if base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(I) {
		goto c
	}
	goto b
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	X = Fn10130(m, b+448, b+432)
	a = m.M
	if X == 0 {
		goto b
	}
	goto c
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	Fn9626(m, b+912, b+320, b+304, b+288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn10157(m, b+832, b+160, 296120, 6316296)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn9870(m, b+784, b+144, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+784))
	B = bc
	N = bz
	goto p
m:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	Fn8778(m, b+736, b+416)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(y+-1) {
		goto t
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+736))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
	goto f
o:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	Fn8725(m, b+912, b+208, b+192, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
g:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	Fn10157(m, b+896, b+384, 296120, 5909424)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	Fn9870(m, b+912, b+368, b+352, b+336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
t:
	if y == 0 {
		goto f
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	ac = Fn10003(m, b+400)
	a = m.M
	if ac == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn8134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var iK, b, iL, iM, d, f, c, aO, n, af, aP, iN, aQ, aR, iO, iP int32
	var ag, iQ, iR, ah, ai, iS, aS, iT, iU, p, aT, aU, iV, aj, iW, aV int32
	var iX, aW, iY, iZ, aX, i0, aY, i1, i2, aZ, i3, a0, i4, i5, a1, i6 int32
	var i7, a2, i8, i9, a3, ja, a4, jb, jc, a5, jd, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, a6, jp, jq, a7, jr, a8, js, jt, a9, ju int32
	var ba, jv, jw, bb, jx, bc, jy, jz, bd, jA, jB, be, bf, jC, jD, jE int32
	var jF, jG, jH, jI, bg, bh, jJ, jK, bi, bj, jL, jM, jN, jO, jP, jQ int32
	var bk, jR, jS, bl, jT, jU, jV, bm, bn, jW, jX, jY, jZ, j0, ak, j1 int32
	var j2, al, j3, j4, j5, j6, j7, bo, bp, j8, j9, ka, kb, kc, kd, bq int32
	var ke, kf, br, bs, bt, kg, kh, ki, kj, kk, am, kl, km, an, kn, ko int32
	var bu, bv, kp, kq, kr, ks, kt, bw, ku, kv, bx, by, bz, kw, kx, ky int32
	var kz, kA, ao, kB, kC, ap, kD, kE, bA, bB, kF, kG, bC, bD, kH, kI int32
	var kJ, kK, kL, kM, kN, bE, bF, kO, kP, kQ, aq, kR, kS, kT, kU, kV int32
	var ar, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, as, k6, k7, at, k8 int32
	var k9, h, la, lb, au, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, bG, lx, ly, bH, lz, av int32
	var lA, lB, bI, bJ, lC, lD, bK, bL, lE, lF, lG, lH, lI, lJ, E, F int32
	var bM, lK, lL, lM, lN, aw, lO, lP, lQ, ax, lR, lS, lT, ay, lU, lV int32
	var bN, bO, lW, lX, az, lY, lZ, bP, bQ, l4, l5, l6, l7, l8, aA, l9 int32
	var ma, bR, bS, mb, mc, md, me, mf, mg, G, H, bT, bU, mh, bV, bW int32
	var mi, mj, mk, bX, bY, ml, mm, mn, aB, mo, mp, i, mq, mr, aC, ms int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, mM, bZ, mN, mO, b0, mP, aD, mQ, mR, mS, mT, b1, b2 int32
	var b3, b4, mU, mV, mW, b5, mX, mY, b6, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, na, b7, nb, nc, nd, ne int32
	var e, b8, nf, ng, o, b9, nh, ni, nj, nk, nl, nm, nn, ca, no, np int64
	var nq, j, nr, ns, cb, cc, nt, nu, cd, ce, nv, nw, cf, I, cg, nx int64
	var ny, nz, nA, ch, nB, ci, cj, nC, nD, ck, nE, nF, cl, cm, nG, cn int64
	var co, cp, cq, cr, nH, nI, cs, ct, nJ, cu, cv, cw, cx, cy, nK, nL int64
	var cz, cA, cB, cC, nM, nN, nO, nP, cD, nQ, cE, cF, cG, cH, cI, nR int64
	var nS, cJ, cK, nT, cL, cM, nU, nV, cN, nW, nX, cO, cP, nY, nZ, C int64
	var cQ, n0, l, n1, cR, n2, D, n3, cS, n4, n5, n6, cT, n7, cU, cV int64
	var n8, n9, cW, cX, oa, cY, cZ, c0, ob, q, oc, J, od, oe, c1, of int64
	var c2, og, c3, c4, c5, c6, c7, oh, oi, c8, c9, oj, da, db, dc, dd int64
	var de, ok, ol, df, dg, om, dh, di, dj, dk, dl, on, oo, dm, dn, op int64
	var do, dp, dq, dr, ds, oq, or, dt, os, ot, du, ou, ov, ow, ox, oy int64
	var dv, dw, K, oz, oA, dx, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK int64
	var oL, oM, oN, oO, oP, oQ, dy, L, oR, oS, oT, dz, oU, oV, dA, N int64
	var oW, oX, oY, dB, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int64
	var pb, pc, dC, pd, pe, dD, dE, pf, pg, dF, ph, pi, dG, dH, dI, pj int64
	var pk, pl, pm, dJ, dK, dL, pn, po, pp, pq, pr, dM, r, ps, pt, pu int64
	var dN, O, pv, pw, px, py, pz, dO, pA, pB, dP, pC, pD, dQ, dR, pE int64
	var pF, dS, pG, pH, dT, pI, pJ, dU, pK, pL, dV, dW, P, pM, pN, pO int64
	var dX, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, dY int64
	var p3, p4, dZ, d0, p5, p6, d1, p7, d2, s, p8, p9, qa, d3, Q, qb int64
	var qc, qd, qe, qf, d4, qg, qh, d5, qi, qj, d6, d7, qk, ql, d8, qm int64
	var qn, d9, qo, qp, ea, qq, qr, eb, ec, R, qs, qt, qu, ed, qv, qw int64
	var qx, qy, qz, qA, ee, qB, qC, ef, eg, qD, qE, eh, qF, ei, t, qG int64
	var qH, qI, ej, S, qJ, qK, qL, qM, qN, ek, qO, qP, el, qQ, qR, em int64
	var en, qS, qT, eo, qU, qV, ep, qW, qX, eq, qY, qZ, er, es, T, q0 int64
	var q1, q2, et, q3, q4, eu, ev, ew, q5, q6, q7, q8, ex, q9, ra, ey int64
	var ez, eA, rb, rc, rd, re, eB, eC, eD, rf, rg, rh, ri, eE, rj, rk int64
	var rl, rm, rn, eF, U, ro, rp, rq, rr, rs, rt, ru, rv, rw, eG, eH int64
	var eI, eJ, eK, eL, rx, ry, eM, rz, rA, eN, rB, rC, rD, rE, eO, rF int64
	var rG, eP, eQ, eR, eS, eT, eU, rH, rI, eV, eW, eX, eY, eZ, e0, rJ int64
	var rK, rL, rM, e1, rN, rO, e2, rP, rQ, e3, e4, rR, rS, rT, rU, rV int64
	var rW, e5, e6, rX, rY, e7, e8, rZ, r0, r1, r2, r3, r4, e9, r5, r6 int64
	var fa, fb, fc, fd, r7, r8, r9, sa, sb, sc, fe, ff, sd, se, sf, sg int64
	var fg, fh, sh, si, fi, sj, sk, fj, sl, sm, fk, fl, sn, so, sp, sq int64
	var sr, ss, st, su, fm, sv, sw, fn, sx, sy, fo, fp, sz, sA, sB, sC int64
	var sD, sE, sF, sG, sH, sI, fq, sJ, sK, fr, fs, sL, sM, ft, sN, sO int64
	var fu, sP, sQ, fv, fw, sR, sS, sT, sU, sV, sW, sX, sY, fx, fy, sZ int64
	var s0, fz, s1, s2, fA, s3, s4, fB, fC, s5, s6, s7, s8, s9, ta, tb int64
	var tc, fD, td, te, fE, tf, tg, fF, fG, th, ti, tj, tk, tl, tm, tn int64
	var to, tp, tq, tr, ts, tt, tu, fH, tv, tw, tx, ty, tz, tA, tB, tC int64
	var tD, tE, tF, tG, tH, tI, fI, fJ, tJ, tK, tL, tM, tN, tO, fK, tP int64
	var tQ, fL, fM, V, tR, tS, tT, fN, tU, tV, fO, W, tW, tX, tY, fP int64
	var tZ, t0, t1, t2, u, t3, t4, v, t5, t6, fQ, t7, t8, w, fR, t9 int64
	var ua, ub, fS, fT, uc, ud, ue, uf, ug, uh, ui, uj, fU, uk, ul, fV int64
	var um, un, fW, fX, uo, up, fY, fZ, uq, ur, f0, us, ut, f1, uu, uv int64
	var f2, f3, uw, ux, f4, f5, uy, uz, f6, uA, uB, f7, uC, uD, f8, f9 int64
	var uE, uF, ga, X, uG, uH, uI, gb, uJ, uK, gc, uL, uM, gd, uN, uO int64
	var ge, uP, uQ, gf, uR, uS, gg, Y, uT, uU, uV, gh, uW, uX, uY, uZ int64
	var x, u0, u1, y, u2, u3, gi, gj, u4, u5, u6, u7, gk, u8, u9, gl int64
	var gm, Z, va, vb, vc, gn, vd, ve, vf, vg, z, vh, vi, gp, vj, vk int64
	var vl, vm, vn, vo, A, gq, vp, vq, vr, gr, gs, vs, vt, gt, vu, vv int64
	var vw, gu, aa, vx, vy, vz, vA, vB, vC, vD, gv, gw, vE, vF, gx, vG int64
	var vH, gy, gz, vI, vJ, vK, vL, gA, gB, vM, vN, gC, vO, vP, gD, vQ int64
	var vR, gE, gF, vS, vT, vU, vV, vW, vX, vY, vZ, gG, v0, v1, gH, v2 int64
	var v3, gI, gJ, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, gK, we, wf int64
	var gL, gM, wg, wh, gN, wi, wj, gO, wk, wl, gP, gQ, wm, wn, wo, wp int64
	var wq, wr, ws, wt, gR, gS, wu, wv, gT, ww, wx, gU, wy, wz, gV, gW int64
	var wA, wB, wC, wD, wE, wF, wG, wH, gX, wI, wJ, gY, wK, wL, gZ, g0 int64
	var wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, g1, w0 int64
	var w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, g2, g3, xe int64
	var xf, xg, xh, xi, xj, g4, xk, xl, g5, g6, xm, aE, xn, xo, xp, xq int64
	var xr, aF, xs, xt, g7, xu, xv, xw, xx, xy, xz, xA, g8, g9, xB, xC int64
	var ha, hb, xD, xE, hc, xF, hd, ab, he, hf, hg, hh, hi, xG, xH, xI int64
	var xJ, hj, hk, xK, aG, xL, xM, xN, xO, hl, ac, hm, hn, ho, hp, hq int64
	var xP, xQ, xR, xS, hr, ad, hs, xT, xU, xV, xW, ht, xX, xY, xZ, x0 int64
	var x1, hu, hv, x2, aH, x3, x4, x5, x6, x7, x8, x9, hw, ya, yb, yc int64
	var yd, ye, aI, yf, yg int64
	var yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw float64
	var yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, hx, hy float64
	var yL, g, hz, yM, yN, hA, yO, hB, yP, yQ, yR, yS, yT, hC, aJ, yU float64
	var k, yV, ae, yW, yX, yY, yZ, y0, B, aK, aL, y1, y2, y3, y4, hD float64
	var hE, hF, y5, hG, hH, y6, hI, hJ, y7, hK, hL, hM, y8, y9, za, hN float64
	var zb, zc, zd, ze, hO, hP, zf, hQ, zg, zh, zi, zj, hR, hS, zk, zl float64
	var hT, zm, zn, zo, zp, hU, hV, hW, zq, hX, hY, zr, zs, hZ, zt, aM float64
	var h0, h1, h2, h3, h4, zu, zv, zw, h5, zx, zy, h6, h7, zz, zA, zB float64
	var zC, zD, zE, zF, h8, h9, zG, zH, zI, ia, ib, zJ, ic, id, ie, ig float64
	var zK, zL, zM, zN, ih, ii, zO, zP, ij, ik, il, zQ, zR, im, in, io float64
	var ip, iq, ir, zS, zT, aN, is, zU, it, zV, zW, iu, iv, zX, zY, zZ float64
	var z0, z1, z2, z3, iw, ix, z4, z5, z6, iy, iz, z7, z8, z9, Aa, Ab float64
	var Ac, iA, iB, Ad, iC, iD, Ae, Af, iE, iF, iG, Ag, iH, iI, iJ, Ah float64
	var Ai float64
	_ = nb
	iK = m.G0
	b = iK - 12064
	m.G0 = b
	if 33030144 <= uint32(b+10000) {
		goto ad
	}
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(iL-(b+10000)) < 131073 {
		goto ad
	}
	Fn8678(m, b+10000)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
ad:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = e
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	f = Fn10114(m, l1, 10)
	a = m.M
	c = d + f
	yh = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = yh
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(b8)
	if uint32(base.I32_wrap_i64(b8)) < 3 {
		goto bb
	}
	Fn10056(m, f)
	a = m.M
bb:
	aO = 14
	Fn9120(m, b+12048, aO)
	a = m.M
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = ng
	yi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yi))+24)) = o
	yj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yj))+16)) = uint8(n)
	yk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yk))+32)) = o
	yl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yl))+17)) = uint8(n)
	ym = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ym))+40)) = o
	yn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yn))+18)) = uint8(n)
	yo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yo))+48)) = 4688321841444421632
	yp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yp))+19)) = uint8(af)
	yq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yq))+56)) = o
	yr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yr))+20)) = uint8(n)
	ys = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ys))+64)) = o
	yt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yt))+21)) = uint8(n)
	yu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yu))+72)) = o
	yv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yv))+22)) = uint8(n)
	yw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yw))+80)) = 4607182418800017408
	yx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yx))+23)) = uint8(n)
	yy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yy))+96)) = o
	yz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yz))+88)) = uint8(n)
	yA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yA))+104)) = 4687631210703224832
	yB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yB))+89)) = uint8(af)
	yC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yC))+112)) = 4683392868256055296
	yD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	aP = d + base.I32_trunc_sat_f64_u(yD)
	*(*int64)(unsafe.Add(a, uint32(aP)+120)) = o
	*(*uint8)(unsafe.Add(a, uint32(aP)+90)) = uint8(af)
	yE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yE))+91)) = uint8(iN)
	yF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yF))+128)) = o
	yG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yG))+92)) = uint8(n)
	yH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yH))+136)) = o
	yI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	aQ = d + base.I32_trunc_sat_f64_u(yI)
	*(*uint8)(unsafe.Add(a, uint32(aQ)+93)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(aO)
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[679])))
	if aR != 0 {
		goto bc
	}
	iO = Fn10115(m, 446760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = base.F64_convert_i32_u(iO)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = b9
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = nj
	Fn9394(m, b+12048, b+6944, 2262840, b+6928)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
bd:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = nl
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yK = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = yK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = base.I64_extend_i32_u(ag) & 255
	if 1 < uint32((ag+-1)&255) {
		goto be
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	hy = float64(0)
	if base.F64_gt(hx, hy)|base.F64_lt(hx, hy) == 1 {
		goto ae
	}
g:
	g = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = g
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto bf
	}
	Fn10056(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
bg:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ns
	ai = 0
	iS = Fn10003(m, b+6880)
	a = m.M
	if iS == ai {
		p = ai
		goto h
	}
	aS = ai
bh:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = cb
	cc = 4683385171674660864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = cc
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = cb
	Fn9166(m, b+12048, b+6864, 446632, b+6848, 2262912, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = cd
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = ce
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = nw
	Fn9166(m, b+12048, b+6832, 446648, b+6816, 2262984, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	p = aS
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = base.F64_convert_i32_u(aT)
	aU = d + aT
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = cf
	yM = *(*float64)(unsafe.Add(a, uint32(aU)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = yM
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = I
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yN = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = yN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = cg
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cg
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = nA
	Fn9876(m, b+9920, b+6800, b+6784, b+6768, b+6752)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = hA
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aj)
	if uint32(aj) < 3 {
		aV = aj
		hB = hA
		goto bi
	}
	Fn10056(m, f)
	a = m.M
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yO = *(*float64)(unsafe.Add(a, uint32(c)+40))
	aV = iW
	hB = yO
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = hB
	ch = base.I64_extend_i32_u(aV) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = ch
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ch
	Fn10157(m, b+9952, b+6736, 446632, 3902064)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = ci
	cj = 4688321841444421632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ci
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = nD
	aW = Fn10151(m, b+6720, b+6704)
	a = m.M
	if aW != 2 {
		aX = aW
		goto bj
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = ck
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = nF
	cl = 4688321841444421632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ck
	iY = Fn9093(m, b+6688, b+6672)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	aX = iY
bj:
	if aX != 0 {
		goto i
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yP = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = yP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = cm
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = nG
	Fn10157(m, b+12048, b+6656, 446632, 3902136)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = co
	cp = 4683385171674660864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = cn
	aY = Fn10151(m, b+6640, b+6624)
	a = m.M
	if aY != 2 {
		aZ = aY
		goto bk
	}
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = cr
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = nI
	cs = 4683385171674660864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cr
	i1 = Fn9093(m, b+6608, b+6592)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	aZ = i1
bk:
	if aZ != 0 {
		goto i
	}
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yQ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = yQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ct
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = nJ
	Fn10157(m, b+12048, b+6576, 446632, 3902208)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = cv
	cw = 4691421089845215232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = cw
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = cu
	a0 = Fn10151(m, b+6560, b+6544)
	a = m.M
	if a0 != 2 {
		a1 = a0
		goto bl
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = cy
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = nL
	cz = 4691421089845215232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cy
	i4 = Fn9093(m, b+6528, b+6512)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	a1 = i4
bl:
	if a1 != 0 {
		goto i
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = cA
	yR = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = yR
	if cA == 0 {
		goto bm
	}
	cB = 4688321841444421632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = cC
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = cC
	Fn9166(m, b+12048, b+6496, 446632, b+6480, 3902280, 1)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = nP
i:
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yS = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = yS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = cD
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = nQ
	Fn10157(m, b+12048, b+6464, 446632, 3902352)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = cF
	cG = 4683385171674660864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = cE
	a2 = Fn10151(m, b+6448, b+6432)
	a = m.M
	if a2 != 2 {
		a3 = a2
		goto bn
	}
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = cI
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = nS
	cJ = 4683385171674660864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = cI
	i8 = Fn9093(m, b+6416, b+6400)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	a3 = i8
bn:
	if a3 == 0 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = 4683926956029247488
bp:
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = nZ
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = C
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto bq
	}
	Fn10056(m, f)
	a = m.M
bq:
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yU = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = yU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = cQ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = n0
	Fn10157(m, b+12048, b+6304, 446664, 3902496)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = l
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = n1
	k = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = k
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto br
	}
	Fn10056(m, f)
	a = m.M
br:
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = cR
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = n2
	Fn10157(m, b+12048, b+6288, 446680, 3902568)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = D
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = n3
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ae
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto bs
	}
	Fn10056(m, f)
	a = m.M
bs:
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yW = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = yW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = cS
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = n4
	Fn10157(m, b+12048, b+6272, 444304, 3902640)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = n6
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yX = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = cT
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = n7
	Fn10157(m, b+12048, b+6256, 446712, 3902712)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = cV
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = cU
	Fn9911(m, b+12048, b+6240, b+6224)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	yY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cW)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = yY
	if uint32(base.I32_wrap_i64(cW)) < 3 {
		goto bt
	}
	Fn10056(m, f)
	a = m.M
bt:
	ji = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ji)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn10056(m, f)
	a = m.M
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yZ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = cX
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = oa
	Fn10157(m, b+12048, b+6208, 446728, 3902784)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = cZ
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y0 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = y0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = c0
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = ob
	Fn10157(m, b+12048, b+6192, 446744, 3902856)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = q
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = oc
	B = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = B
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto bu
	}
	Fn10056(m, f)
	a = m.M
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = l
	J = l + -1
	if 1 < uint64(J) {
		goto bv
	}
	aK = float64(0)
	if base.F64_gt(k, aK)|base.F64_lt(k, aK) != 1 {
		goto j
	}
	aL = aK
af:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = aL
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = c1
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(jm)
	jn = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(jn)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4607182418800017408
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y1 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = y1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = of
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = c2
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = og
	Fn10157(m, b+12048, b+6160, 446696, 3902928)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = c4
	c5 = 4691421364723122176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = c3
	a6 = Fn10151(m, b+6144, b+6128)
	a = m.M
	if a6 != 2 {
		a7 = a6
		goto bw
	}
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = c7
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = oi
	c8 = 4691421364723122176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = c7
	jp = Fn9093(m, b+6112, b+6096)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	a7 = jp
bw:
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y2 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = y2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = c9
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = oj
	Fn10157(m, b+12048, b+6080, 446696, 3903000)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = db
	dc = 4691421639601029120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = da
	a8 = Fn10151(m, b+6064, b+6048)
	a = m.M
	if a8 != 2 {
		a9 = a8
		goto bx
	}
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = de
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = ol
	df = 4691421639601029120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = de
	js = Fn9093(m, b+6032, b+6016)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	a9 = js
bx:
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y3 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = y3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = dg
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = om
	Fn10157(m, b+12048, b+6000, 446696, 3903072)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = di
	dj = 4687631210703224832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = dj
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = dh
	ba = Fn10151(m, b+5984, b+5968)
	a = m.M
	if ba != 2 {
		bb = ba
		goto by
	}
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = dl
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = oo
	dm = 4687631210703224832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = dl
	jv = Fn9093(m, b+5952, b+5936)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	bb = jv
by:
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y4 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = y4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = dn
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = op
	Fn10157(m, b+12048, b+5920, 446696, 3903144)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = dp
	dq = 4691421914478936064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = do
	bc = Fn10151(m, b+5904, b+5888)
	a = m.M
	if bc != 2 {
		bd = bc
		goto bz
	}
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = ds
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = or
	dt = 4691421914478936064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ds
	jy = Fn9093(m, b+5872, b+5856)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	bd = jy
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
	if p == 0 {
		goto bA
	}
	hD = float64(0)
	if base.F64_gt(g, hD)|base.F64_lt(g, hD) == 1 {
		goto ag
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = 37
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = base.F64_convert_i32_u(bg)
	bh = d + bg
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+96)))
	y6 = *(*float64)(unsafe.Add(a, uint32(bh)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = y6
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = L
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = oT
	Fn9870(m, b+9136, b+5664, b+5648, b+5632)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	if 1 < uint64(dz+-1) {
		goto bB
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[725])))
	hJ = float64(0)
	if base.F64_gt(hI, hJ)|base.F64_lt(hI, hJ) != 1 {
		goto k
	}
bC:
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	z6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = z6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = g6
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = xm
	Fn10157(m, b+12048, b+5600, 446584, 3904800)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = aE
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = xn
	if 1 < uint64(aE+-1) {
		goto bD
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	iz = float64(0)
	if base.F64_gt(iy, iz)|base.F64_lt(iy, iz) != 1 {
		goto l
	}
bE:
	b1 = 256
	b2 = 248
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = 37
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = base.F64_convert_i32_u(b3)
	b4 = d + b3
	xq = int64(*(*uint8)(unsafe.Add(a, uint32(b4+b1))))
	z7 = *(*float64)(unsafe.Add(a, uint32(b4+b2)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = z7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = xr
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = aF
	if aF == 0 {
		goto ah
	}
	if aF != 7 {
		goto bG
	}
	z8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	if base.I32_trunc_sat_f64_u(z8) == 0 {
		goto ah
	}
bG:
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = xt
	mU = *(*int32)(unsafe.Add(a, _consts[107]))
	mV = Fn10113(m, mU+3171, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = base.F64_convert_i32_u(mV)
	g7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = g7
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = xy
	Fn9898(m, b+12048, b+5568, b+5552, b+5536)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = xA
	z9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = z9
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g8)
	if uint32(base.I32_wrap_i64(g8)) < 3 {
		goto bH
	}
	Fn10056(m, f)
	a = m.M
bH:
	g9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = g9
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = xC
	ha = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = g9
	b5 = Fn10151(m, b+5520, b+5504)
	a = m.M
	if b5 != 2 {
		b6 = b5
		goto bI
	}
	hb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = hb
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = xE
	hc = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = hb
	mX = Fn9093(m, b+5488, b+5472)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	b6 = mX
bI:
	if b6 == 0 {
		goto ai
	}
	xF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = xF
	Aa = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = Aa
	hd = 4691425350452772864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = hd
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = ab
	he = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = ab
	Fn9329(m, b+12048, b+5456, b+5440)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = hg
	hh = 4691425487891726336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = hh
	hi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = hi
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = xH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = hf
	Fn9898(m, b+12048, b+5424, b+5408, b+5392)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = xJ
	Ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = Ab
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(hj)
	if uint32(base.I32_wrap_i64(hj)) < 3 {
		goto ai
	}
	Fn10056(m, f)
	a = m.M
ai:
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Ac = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = Ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = hk
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = xK
	Fn10157(m, b+12048, b+5376, 446608, 3905376)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = aG
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = xL
	if 1 < uint64(aG+-1) {
		goto bJ
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	iB = float64(0)
	if base.F64_gt(iA, iB)|base.F64_lt(iA, iB) == 1 {
		goto aj
	}
e:
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Af = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = Af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = hv
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = x2
	Fn10157(m, b+12048, b+5168, 446648, 3905448)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = aH
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = x3
	if 1 < uint64(aH+-1) {
		goto bK
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	iF = float64(0)
	if base.F64_gt(iE, iF)|base.F64_lt(iE, iF) == 1 {
		goto ak
	}
d:
	yg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yg
	Ai = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(l0))) = Ai
b:
	m.G0 = b + 12064
	return
a:
	return
bc:
	yJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*uint16)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(yJ))+6)) = uint16(aR)
	goto bd
ae:
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yL = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = yL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ca
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = no
	Fn10157(m, b+9936, b+6896, 296112, 3901992)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = nq
	goto g
be:
	if ag&255 == 0 {
		goto g
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = nn
	iQ = Fn10003(m, b+6912)
	a = m.M
	if iQ == 0 {
		goto g
	}
	goto ae
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	if 1 < uint64(j+-1) {
		goto bL
	}
	ah = 1
	hz = float64(0)
	if base.F64_gt(g, hz)|base.F64_lt(g, hz) != ah {
		p = ah
		goto h
	}
	aS = ah
	goto bh
bL:
	if j != 0 {
		goto bg
	}
	p = 0
	goto h
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = 37
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = base.F64_convert_i32_u(bo)
	bp = d + bo
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+144)))
	ze = *(*float64)(unsafe.Add(a, uint32(bp)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = ze
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = P
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = pO
	Fn9870(m, b+8880, b+4560, b+4544, b+4528)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if 1 < uint64(dX+-1) {
		goto bM
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	hP = float64(0)
	if base.F64_gt(hO, hP)|base.F64_lt(hO, hP) == 1 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = 37
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = base.F64_convert_i32_u(bu)
	bv = d + bu
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+160)))
	zj = *(*float64)(unsafe.Add(a, uint32(bv)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = zj
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = R
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = qu
	Fn9870(m, b+8688, b+4128, b+4112, b+4096)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(ed+-1) {
		goto bN
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	hS = float64(0)
	if base.F64_gt(hR, hS)|base.F64_lt(hR, hS) == 1 {
		goto an
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = 37
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = base.F64_convert_i32_u(bA)
	bB = d + bA
	es = int64(*(*uint8)(unsafe.Add(a, uint32(bB)+176)))
	zp = *(*float64)(unsafe.Add(a, uint32(bB)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = zp
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = T
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = q2
	Fn9870(m, b+8496, b+3728, b+3712, b+3696)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 1 < uint64(et+-1) {
		goto bO
	}
	hU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	hV = float64(0)
	if base.F64_gt(hU, hV)|base.F64_lt(hU, hV) == 1 {
		goto ap
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 37
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_u(bI)
	bJ = d + bI
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+208)))
	zI = *(*float64)(unsafe.Add(a, uint32(bJ)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = zI
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = V
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = tT
	Fn9870(m, b+8000, b+2176, b+2160, b+2144)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	if 1 < uint64(fN+-1) {
		goto bP
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	ib = float64(0)
	if base.F64_gt(ia, ib)|base.F64_lt(ia, ib) != 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
	if p == 0 {
		goto bQ
	}
	ie = float64(0)
	if base.F64_gt(g, ie)|base.F64_lt(g, ie) == 1 {
		goto ar
	}
as:
	fQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = fQ
	if bb == 0 {
		goto bR
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, _consts[435])))
	E = Fn10049(m, lJ, 72)
	a = m.M
	F = d + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	t7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = t8
	Fn10109(m, E, bM, b+1936)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = base.F64_convert_i32_u(E)
	fR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = w
	t9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ua = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fR
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = t9
	Fn9185(m, b+9696, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = 37
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = base.F64_convert_i32_u(bN)
	bO = d + bN
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bO)+224)))
	zN = *(*float64)(unsafe.Add(a, uint32(bO)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = zN
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = X
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = uI
	Fn9870(m, b+7680, b+1536, b+1520, b+1504)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596])))
	if 1 < uint64(gb+-1) {
		goto bS
	}
	ih = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[595])))
	ii = float64(0)
	if base.F64_gt(ih, ii)|base.F64_lt(ih, ii) == 1 {
		goto at
	}
au:
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = uS
	goto b
bT:
	Fn10017(m, 42, 96824)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn10017(m, 42, 96824)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn10017(m, 42, 96824)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	yT = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = yT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = cK
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = nT
	Fn10157(m, b+9888, b+6384, 446632, 3902424)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = cL
	cM = 4691421089845215232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = cL
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = nV
	a4 = Fn10151(m, b+6368, b+6352)
	a = m.M
	if a4 != 2 {
		a5 = a4
		goto bV
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = cN
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = nX
	cO = 4691421089845215232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = cN
	jb = Fn9093(m, b+6336, b+6320)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	a5 = jb
bV:
	if a5 != 0 {
		goto bW
	}
	hC = float64(226024)
bX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = hC
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = cP
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = nY
	goto bp
bW:
	hC = float64(97336)
	goto bX
j:
	aL = float64(97272)
	goto af
bv:
	if l == 0 {
		goto j
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = oe
	jl = Fn10003(m, b+6176)
	a = m.M
	if jl != 0 {
		aL = float64(0)
		goto af
	}
	goto j
ag:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(du+-1) {
		goto bY
	}
	hE = *(*float64)(unsafe.Add(a, uint32(l2)))
	hF = float64(0)
	if base.F64_gt(hE, hF)|base.F64_lt(hE, hF) == 1 {
		goto av
	}
	goto c
bA:
	if j == 0 {
		goto c
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = ot
	jA = Fn10003(m, b+5840)
	a = m.M
	if jA == 0 {
		goto c
	}
	goto ag
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = 37
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = base.F64_convert_i32_u(be)
	bf = d + be
	ow = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+80)))
	y5 = *(*float64)(unsafe.Add(a, uint32(bf)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = y5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = oy
	Fn10157(m, b+12048, b+5808, 46656, 3903216)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = dw
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = K
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = dv
	Fn9870(m, b+9168, b+5792, b+5776, b+5760)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	if 1 < uint64(dx+-1) {
		goto bZ
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[733])))
	hH = float64(0)
	if base.F64_gt(hG, hH)|base.F64_lt(hG, hH) == 1 {
		goto aw
	}
	goto c
bY:
	if du == 0 {
		goto c
	}
	ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = ov
	jB = Fn10003(m, b+5824)
	a = m.M
	if jB == 0 {
		goto c
	}
	goto av
aw:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jF != 10 {
		goto b0
	}
	oD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = oE
	Fn9078(m, b+12048, b+5680)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = oG
b1:
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = oQ
	goto c
bZ:
	if dx == 0 {
		goto c
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = oC
	jE = Fn10003(m, b+5744)
	a = m.M
	if jE == 0 {
		goto c
	}
	goto aw
b0:
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = oI
	Fn10157(m, b+9872, b+5728, 46656, 6222840)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = oM
	Fn9881(m, b+12048, b+5712, b+5696)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = oO
	goto b1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = 37
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = base.F64_convert_i32_u(bi)
	bj = d + bi
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+112)))
	y7 = *(*float64)(unsafe.Add(a, uint32(bj)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = y7
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = N
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = oY
	Fn9870(m, b+9104, b+5072, b+5056, b+5040)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
	if 1 < uint64(dB+-1) {
		goto b2
	}
	hK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	hL = float64(0)
	if base.F64_gt(hK, hL)|base.F64_lt(hK, hL) == 1 {
		goto ax
	}
	goto m
bB:
	if dz == 0 {
		goto k
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = oV
	jK = Fn10003(m, b+5616)
	a = m.M
	if jK != 0 {
		goto bC
	}
	goto k
ax:
	jN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch jN + -11 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = pa
	Fn10157(m, b+12048, b+4976, 293344, 3903288)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = pc
ay:
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = dC
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = pe
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = dC
	bk = Fn10151(m, b+4960, b+4944)
	a = m.M
	if bk != 2 {
		bl = bk
		goto b5
	}
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = dE
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = pg
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = dE
	jR = Fn9093(m, b+4928, b+4912)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	bl = jR
b5:
	if bl == 0 {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691422189356843008
	goto b
b2:
	if dB == 0 {
		goto m
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = o0
	jM = Fn10003(m, b+5024)
	a = m.M
	if jM == 0 {
		goto m
	}
	goto ax
b3:
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = o6
	Fn8796(m, b+12048, b+5008)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = o8
	goto ay
b4:
	o1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = o2
	Fn8760(m, b+12048, b+4992)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = o4
	goto ay
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = k
	if 1 < uint64(J) {
		goto b7
	}
	hM = float64(0)
	if base.F64_gt(k, hM)|base.F64_lt(k, hM) != 1 {
		goto p
	}
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 37
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_u(bm)
	bn = d + bm
	pr = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+128)))
	za = *(*float64)(unsafe.Add(a, uint32(bn)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = za
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = pr
	jW = *(*int32)(unsafe.Add(a, _consts[742]))
	if jW != 0 {
		hN = float64(87744)
		goto b8
	}
	jX = Fn9340(m)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	hN = base.F64_convert_i32_u(jX)
b8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = hN
	dM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = dM
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = dM
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	pu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = r
	Fn9128(m, b+9824, b+4816, b+4800, b+4784, b+4768)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	zb = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = zb
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = dN
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = O
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = py
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = dN
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = pz
	Fn9876(m, b+9792, b+4752, b+4736, b+4720, b+4704)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	if ak < 6 {
		goto q
	}
	zc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	if base.B2i32(ak == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zc) == 0) != 0 {
		goto q
	}
	if ak|128 == 195 {
		goto q
	}
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = dO
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = pB
	dP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = dO
	Fn9293(m, b+9776, b+4688, b+4672)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
b9:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = dQ
	dR = 4691422464234749952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = dQ
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = pF
	Fn9233(m, b+9760, b+4656, b+4640)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	if al < 6 {
		goto r
	}
	zd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zd) == 0) != 0 {
		goto r
	}
	if al|128 == 195 {
		goto r
	}
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = dS
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = pH
	dT = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = dS
	Fn9293(m, b+9744, b+4624, b+4608)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
ca:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dU
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = pL
	dV = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = dU
	Fn9233(m, l0, b+4592, b+4576)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto b
p:
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = dG
	y8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = y8
	if dG == 0 {
		goto bU
	}
	dH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = dH
	dI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = dI
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = dI
	Fn9166(m, b+12048, b+4880, 446728, b+4864, 3903360, 1)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = pm
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = dJ
	y9 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = y9
	if dJ == 0 {
		goto bT
	}
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = dK
	dL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = dL
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = dL
	Fn9166(m, b+12048, b+4848, 446744, b+4832, 3903432, 1)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = pq
	goto az
b7:
	if l == 0 {
		goto p
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = pi
	jT = Fn10003(m, b+4896)
	a = m.M
	if jT != 0 {
		goto az
	}
	goto p
q:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = pD
	goto b9
r:
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = pJ
	goto ca
al:
	ka = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch ka + -11 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = p0
	Fn10157(m, b+12048, b+4464, 293344, 3903504)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = p2
aA:
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dY
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = p4
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = dY
	bq = Fn10151(m, b+4448, b+4432)
	a = m.M
	if bq != 2 {
		br = bq
		goto cd
	}
	d0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d0
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = p6
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = d0
	ke = Fn9093(m, b+4416, b+4400)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	br = ke
cd:
	if br == 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691422739112656896
	goto b
bM:
	if dX == 0 {
		goto am
	}
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = pQ
	j9 = Fn10003(m, b+4512)
	a = m.M
	if j9 == 0 {
		goto am
	}
	goto al
cb:
	pV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = pW
	Fn8796(m, b+12048, b+4496)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = pY
	goto aA
cc:
	pR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = pS
	Fn8760(m, b+12048, b+4480)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = pU
	goto aA
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 37
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_u(bs)
	bt = d + bs
	p7 = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+128)))
	zf = *(*float64)(unsafe.Add(a, uint32(bt)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = zf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = p7
	kg = *(*int32)(unsafe.Add(a, _consts[742]))
	if kg != 0 {
		hQ = float64(87744)
		goto cf
	}
	kh = Fn9340(m)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	hQ = base.F64_convert_i32_u(kh)
cf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hQ
	d2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d2
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = d2
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = s
	Fn9128(m, b+9824, b+4384, b+4368, b+4352, b+4336)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	zg = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = zg
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = d3
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = Q
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = qe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = d3
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = qf
	Fn9876(m, b+9792, b+4320, b+4304, b+4288, b+4272)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	if am < 6 {
		goto s
	}
	zh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zh) == 0) != 0 {
		goto s
	}
	if am|128 == 195 {
		goto s
	}
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d4
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = qh
	d5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = d4
	Fn9293(m, b+9776, b+4256, b+4240)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
cg:
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d6
	d7 = 4691423013990563840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = d6
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = ql
	Fn9233(m, b+9760, b+4224, b+4208)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	if an < 6 {
		goto t
	}
	zi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	if base.B2i32(an == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zi) == 0) != 0 {
		goto t
	}
	if an|128 == 195 {
		goto t
	}
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d8
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = qn
	d9 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = d8
	Fn9293(m, b+9744, b+4192, b+4176)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
ch:
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ea
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = qr
	eb = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = ea
	Fn9233(m, l0, b+4160, b+4144)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto b
s:
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = qj
	goto cg
t:
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = qp
	goto ch
an:
	kr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kr != 72 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 1
	zk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ks = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(zk))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_u(ks)
cj:
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ee
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = qC
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ee
	bw = Fn10151(m, b+4048, b+4032)
	a = m.M
	if bw != 2 {
		bx = bw
		goto ck
	}
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = eg
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = qE
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eg
	ku = Fn9093(m, b+4016, b+4000)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	bx = ku
ck:
	if bx == 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691423288868470784
	goto b
bN:
	if ed == 0 {
		goto ao
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = qw
	kq = Fn10003(m, b+4080)
	a = m.M
	if kq == 0 {
		goto ao
	}
	goto an
ci:
	qx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qy
	Fn9872(m, b+12048, b+4064)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = qA
	goto cj
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 37
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_u(by)
	bz = d + by
	qF = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+128)))
	zl = *(*float64)(unsafe.Add(a, uint32(bz)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = zl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = qF
	kw = *(*int32)(unsafe.Add(a, _consts[742]))
	if kw != 0 {
		hT = float64(87744)
		goto cm
	}
	kx = Fn9340(m)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	hT = base.F64_convert_i32_u(kx)
cm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hT
	ei = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ei
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ei
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = t
	Fn9128(m, b+9824, b+3984, b+3968, b+3952, b+3936)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	zm = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = zm
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = ej
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = S
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ej
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = qN
	Fn9876(m, b+9792, b+3920, b+3904, b+3888, b+3872)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	if ao < 6 {
		goto u
	}
	zn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zn) == 0) != 0 {
		goto u
	}
	if ao|128 == 195 {
		goto u
	}
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ek
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = qP
	el = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ek
	Fn9293(m, b+9776, b+3856, b+3840)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
cn:
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = em
	en = 4691423701185331200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = em
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qT
	Fn9233(m, b+9760, b+3824, b+3808)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	if ap < 6 {
		goto v
	}
	zo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	if base.B2i32(ap == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zo) == 0) != 0 {
		goto v
	}
	if ap|128 == 195 {
		goto v
	}
	eo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eo
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = qV
	ep = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = eo
	Fn9293(m, b+9744, b+3792, b+3776)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
co:
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = eq
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qZ
	er = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = eq
	Fn9233(m, l0, b+3760, b+3744)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto b
u:
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = qR
	goto cn
v:
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = qX
	goto co
ap:
	bC = 0
	bD = Fn10106(m, bC, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bD))) = bC
	hW = base.F64_convert_i32_u(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = hW
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 72
	kH = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(kH)
	Fn10056(m, f)
	a = m.M
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = eu
	zq = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = zq
	if eu == 0 {
		goto cp
	}
	ev = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ev
	ew = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ew
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ew
	Fn9166(m, b+12048, b+3664, 446648, b+3648, 3903576, 1)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = q8
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	if 1 < uint64(ex+-1) {
		goto cq
	}
	hX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	hY = float64(0)
	if base.F64_gt(hX, hY)|base.F64_lt(hX, hY) == 1 {
		goto aB
	}
w:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = q
	eE = q + -1
	if 1 < uint64(eE) {
		goto cr
	}
	hZ = float64(0)
	if base.F64_gt(B, hZ)|base.F64_lt(B, hZ) != 1 {
		goto x
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 37
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = base.F64_convert_i32_u(bE)
	bF = d + bE
	rl = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+192)))
	zt = *(*float64)(unsafe.Add(a, uint32(bF)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = zt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = rn
	kO = *(*int32)(unsafe.Add(a, _consts[107]))
	kP = Fn10113(m, kO+3169, f)
	a = m.M
	eF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = eF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = base.F64_convert_i32_u(kP)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = U
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eF
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = rs
	Fn9876(m, b+12048, b+3536, b+3520, b+3504, b+3488)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	aM = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = base.I64_extend_i32_u(aq) & 255
	if 1 < uint32((aq+-1)&255) {
		goto cs
	}
	h0 = float64(0)
	if base.F64_gt(aM, h0)|base.F64_lt(aM, h0) == 1 {
		goto aD
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = B
	if 1 < uint64(eE) {
		goto ct
	}
	h1 = float64(0)
	if base.F64_gt(B, h1)|base.F64_lt(B, h1) == 1 {
		goto aF
	}
aG:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	h = base.I32_wrap_i64(fb)
	if h < 6 {
		goto y
	}
	zw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zw) == 0) != 0 {
		goto y
	}
	if h|128 == 195 {
		goto y
	}
	fc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fc
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fd
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fd
	Fn9293(m, b+12048, b+3024, b+3008)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = sa
cu:
	fe = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = fe
	ff = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ff
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = se
	Fn9233(m, b+12048, b+2992, b+2976)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = sg
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	h5 = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = base.I64_extend_i32_u(au)
	if au == 81 {
		goto cv
	}
	if au != 72 {
		goto cw
	}
	lc = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h5))+12))
	if lc == 0 {
		goto cx
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fg
	Fn10157(m, b+9760, b+2704, 97264, 3904368)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = si
	if h < 6 {
		goto z
	}
	zx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zx) == 0) != 0 {
		goto z
	}
	if h|128 == 195 {
		goto z
	}
	fi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = fi
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = sk
	fj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fi
	Fn9293(m, b+9728, b+2688, b+2672)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
cy:
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = fk
	fl = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fk
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = so
	Fn9233(m, b+9712, b+2656, b+2640)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = su
	Fn9870(m, b+9792, b+2624, b+2608, b+2592)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
cz:
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = sG
aH:
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	if tp != 1 {
		goto aI
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	if tq != 1 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = 1
	zC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	zD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = base.F64_add(zC, zD)
	bG = 1
cA:
	if bG == 0 {
		goto aJ
	}
	if fb != 1 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = 1
	zE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	zF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = base.F64_add(zE, zF)
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = k
	if 1 < uint64(J) {
		goto cC
	}
	h8 = float64(0)
	if base.F64_gt(k, h8)|base.F64_lt(k, h8) == 1 {
		goto aK
	}
aL:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = base.I64_extend_i32_u(bH) & 255
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	if tE != 1 {
		goto A
	}
	if bH&255 != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = 1
	zG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = base.F64_add(zG, h9)
B:
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = tO
cD:
	fK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = fK
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tQ
	fL = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fK
	Fn9233(m, l0, b+2208, b+2192)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	goto b
bO:
	if et == 0 {
		goto aq
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = q4
	kG = Fn10003(m, b+3680)
	a = m.M
	if kG == 0 {
		goto aq
	}
	goto ap
cE:
	Fn10017(m, 42, 96824)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn10017(m, 42, 96824)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn10017(m, 42, 96824)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = ey
	zr = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = zr
	if ey == 0 {
		goto cF
	}
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ez
	eA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = eA
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eA
	Fn9166(m, b+12048, b+3616, 446728, b+3600, 3903648, 1)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = re
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = eB
	zs = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = zs
	if eB == 0 {
		goto cE
	}
	eC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = eC
	eD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = eD
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = eD
	Fn9166(m, b+12048, b+3584, 446744, b+3568, 3903720, 1)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = ri
	goto w
cq:
	if ex == 0 {
		goto w
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ra
	kJ = Fn10003(m, b+3632)
	a = m.M
	if kJ == 0 {
		goto w
	}
	goto aB
x:
	Fn8135(m, b+12048, f)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto aC
cr:
	if q == 0 {
		goto x
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = rk
	kM = Fn10003(m, b+3552)
	a = m.M
	if kM != 0 {
		goto aC
	}
	goto x
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691423976063238144
	goto b
cs:
	if aq&255 == 0 {
		goto aE
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ru
	kR = Fn10003(m, b+3472)
	a = m.M
	if kR == 0 {
		goto aE
	}
	goto aD
aF:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	h2 = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = base.I64_extend_i32_u(ar)
	if ar == 81 {
		goto cG
	}
	if ar != 72 {
		goto cH
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h2))+12))
	if kW == 0 {
		goto cI
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eG
	Fn10157(m, b+9792, b+3312, 97264, 3904224)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	eI = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = eI
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eK
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ry
	Fn9870(m, b+9824, b+3296, b+3280, b+3264)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
cJ:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = rC
aM:
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	if as < 6 {
		goto C
	}
	zu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	if base.B2i32(as == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zu) == 0) != 0 {
		goto C
	}
	if as|128 == 195 {
		goto C
	}
	e3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e3
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = e4
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e4
	Fn9293(m, b+12048, b+3152, b+3136)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = rU
cK:
	e5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e5
	e6 = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e5
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rY
	Fn9233(m, b+9808, b+3120, b+3104)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	if at < 6 {
		goto D
	}
	zv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	if base.B2i32(at == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zv) == 0) != 0 {
		goto D
	}
	if at|128 == 195 {
		goto D
	}
	e7 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = e7
	e8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e8
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e8
	Fn9293(m, b+12048, b+3088, b+3072)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = r2
cL:
	e9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = e9
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = r6
	fa = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e9
	Fn9233(m, l0, b+3056, b+3040)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto b
ct:
	if q == 0 {
		goto aG
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = rw
	kV = Fn10003(m, b+3456)
	a = m.M
	if kV == 0 {
		goto aG
	}
	goto aF
aN:
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = rQ
	goto aM
E:
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = e1
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = rO
	e2 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = e1
	Fn9179(m, b+9824, b+3344, b+3328)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto aN
cH:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eV
	Fn10157(m, b+9760, b+3216, 97264, 6222984)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = eY
	eZ = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = eZ
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eX
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = rK
	Fn9870(m, b+12048, b+3200, b+3184, b+3168)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = rM
	goto aM
cG:
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = rE
	Fn8778(m, b+8368, b+3440)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if 1 < uint64(eO+-1) {
		goto cM
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	h4 = float64(0)
	if base.F64_gt(h3, h4)|base.F64_lt(h3, h4) == 1 {
		goto aO
	}
	goto E
cI:
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = eM
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = rA
	eN = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eM
	Fn9192(m, b+9824, b+3248, b+3232)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	goto cJ
aO:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eP
	Fn10157(m, b+9792, b+3408, 97264, 3904296)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	eR = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eR
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = eT
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = rI
	Fn9870(m, b+9824, b+3392, b+3376, b+3360)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto aN
cM:
	if eO == 0 {
		goto E
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = rG
	k0 = Fn10003(m, b+3424)
	a = m.M
	if k0 == 0 {
		goto E
	}
	goto aO
C:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = rW
	goto cK
D:
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = r4
	goto cL
y:
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = sc
	goto cu
aP:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = to
	goto aH
F:
	if h < 6 {
		goto G
	}
	zB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zB) == 0) != 0 {
		goto G
	}
	if h|128 == 195 {
		goto G
	}
	fD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = fD
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = te
	fE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fD
	Fn9293(m, b+9776, b+2800, b+2784)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
cN:
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = fF
	fG = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = fF
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ti
	Fn9233(m, b+9760, b+2768, b+2752)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = tm
	Fn9179(m, b+9792, b+2736, b+2720)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto aP
cw:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fx
	Fn10157(m, b+9728, b+2480, 97264, 6223056)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = s0
	if h < 6 {
		goto H
	}
	zA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zA) == 0) != 0 {
		goto H
	}
	if h|128 == 195 {
		goto H
	}
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = fz
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = s2
	fA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fz
	Fn9293(m, b+9664, b+2464, b+2448)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
cO:
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = fB
	fC = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fB
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = s6
	Fn9233(m, b+9648, b+2432, b+2416)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = tc
	Fn9870(m, b+9808, b+2400, b+2384, b+2368)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto aH
cv:
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = sI
	Fn8778(m, b+8144, b+2960)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if 1 < uint64(fq+-1) {
		goto cP
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	h7 = float64(0)
	if base.F64_gt(h6, h7)|base.F64_lt(h6, h7) == 1 {
		goto aQ
	}
	goto F
cx:
	if h < 6 {
		goto I
	}
	zy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zy) == 0) != 0 {
		goto I
	}
	if h|128 == 195 {
		goto I
	}
	fm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = fm
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = sw
	fn = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fm
	Fn9293(m, b+9776, b+2576, b+2560)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
cQ:
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = fo
	fp = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fo
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = sA
	Fn9233(m, b+9760, b+2544, b+2528)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = sE
	Fn9192(m, b+9792, b+2512, b+2496)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto cz
z:
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = sm
	goto cy
I:
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = sy
	goto cQ
aQ:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fr
	Fn10157(m, b+9760, b+2928, 97264, 3904440)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = sM
	if h < 6 {
		goto J
	}
	zz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zz) == 0) != 0 {
		goto J
	}
	if h|128 == 195 {
		goto J
	}
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ft
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sO
	fu = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ft
	Fn9293(m, b+9728, b+2912, b+2896)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
cR:
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = fv
	fw = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fv
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = sS
	Fn9233(m, b+9712, b+2880, b+2864)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = sY
	Fn9870(m, b+9792, b+2848, b+2832, b+2816)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	goto aP
cP:
	if fq == 0 {
		goto F
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = sK
	lk = Fn10003(m, b+2944)
	a = m.M
	if lk == 0 {
		goto F
	}
	goto aQ
J:
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = sQ
	goto cR
H:
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = s4
	goto cO
G:
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = tg
	goto cN
aI:
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = tu
	Fn9558(m, b+12048, b+2352, b+2336)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = fH
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = tv
	bG = base.B2i32(fH == 1)
	goto cA
aJ:
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = tz
	Fn9558(m, b+12048, b+2320, b+2304)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = tB
	goto cB
A:
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = tI
	Fn9558(m, b+9744, b+2272, b+2256)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	if av < 6 {
		goto B
	}
	zH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	if base.B2i32(av == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zH) == 0) != 0 {
		goto B
	}
	if av|128 == 195 {
		goto B
	}
	fI = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = fI
	fJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = fJ
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fJ
	Fn9293(m, b+12048, b+2240, b+2224)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = tM
	goto cD
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = 0
	goto A
cC:
	if l == 0 {
		goto aL
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = tD
	ly = Fn10003(m, b+2288)
	a = m.M
	if ly == 0 {
		goto aL
	}
	goto aK
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = 37
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = base.F64_convert_i32_u(bP)
	bQ = d + bP
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+224)))
	zP = *(*float64)(unsafe.Add(a, uint32(bQ)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = zP
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Y
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = uV
	Fn9870(m, b+7616, b+1408, b+1392, b+1376)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	if 1 < uint64(gh+-1) {
		goto cS
	}
	ij = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[602])))
	ik = float64(0)
	if base.F64_gt(ij, ik)|base.F64_lt(ij, ik) == 1 {
		goto aR
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = 37
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = base.F64_convert_i32_u(bR)
	bS = d + bR
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(bS)+240)))
	zR = *(*float64)(unsafe.Add(a, uint32(bS)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = zR
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = vc
	Fn9870(m, b+7488, b+1168, b+1152, b+1136)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	if 1 < uint64(gn+-1) {
		goto cT
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	in = float64(0)
	if base.F64_gt(im, in)|base.F64_lt(im, in) != 1 {
		goto L
	}
cU:
	bV = 0
	bW = Fn10106(m, bV, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bW))) = bV
	ir = base.F64_convert_i32_u(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = ir
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = 72
	mi = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(mi)
	Fn10056(m, f)
	a = m.M
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = gr
	zS = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = zS
	if gr == 0 {
		goto cV
	}
	gs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = gs
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = vt
	gt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gs
	Fn9166(m, b+9744, b+1104, 446648, b+1088, 3904512, 1)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	Fn8135(m, b+12048, f)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = 37
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = base.F64_convert_i32_u(bX)
	bY = d + bX
	vu = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+32)))
	zT = *(*float64)(unsafe.Add(a, uint32(bY)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = zT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = vw
	ml = *(*int32)(unsafe.Add(a, _consts[107]))
	mm = Fn10113(m, ml+3170, f)
	a = m.M
	gu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = gu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = base.F64_convert_i32_u(mm)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aa
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gu
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = vB
	Fn9876(m, b+12048, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	aN = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = base.I64_extend_i32_u(aB) & 255
	if 1 < uint32((aB+-1)&255) {
		goto cW
	}
	is = float64(0)
	if base.F64_gt(aN, is)|base.F64_lt(aN, is) == 1 {
		goto aT
	}
aU:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	i = base.I32_wrap_i64(gv)
	if i < 6 {
		goto M
	}
	zU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zU) == 0) != 0 {
		goto M
	}
	if i|128 == 195 {
		goto M
	}
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = gw
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = vF
	gx = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gw
	Fn9293(m, b+9760, b+992, b+976)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
cX:
	gy = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = gy
	gz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gz
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = vJ
	Fn9233(m, b+12048, b+960, b+944)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = vL
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	it = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = base.I64_extend_i32_u(aC)
	if aC == 81 {
		goto cY
	}
	if aC != 72 {
		goto cZ
	}
	ms = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(it))+12))
	if ms == 0 {
		goto c0
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gA
	Fn10157(m, b+9632, b+672, 97264, 3904656)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = vN
	if i < 6 {
		goto N
	}
	zV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zV) == 0) != 0 {
		goto N
	}
	if i|128 == 195 {
		goto N
	}
	gC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = gC
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = vP
	gD = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gC
	Fn9293(m, b+9600, b+656, b+640)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
c1:
	gE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gE
	gF = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gE
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = vT
	Fn9233(m, b+9584, b+624, b+608)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = vZ
	Fn9870(m, b+9664, b+592, b+576, b+560)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
c2:
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = wb
aV:
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	if wU != 1 {
		goto aW
	}
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655])))
	if wV != 1 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = 1
	z0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	z1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = base.F64_add(z0, z1)
	bZ = 1
c3:
	if bZ == 0 {
		goto aX
	}
	if gv != 1 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = 1
	z2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	z3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = base.F64_add(z2, z3)
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = k
	if 1 < uint64(J) {
		goto c5
	}
	iw = float64(0)
	if base.F64_gt(k, iw)|base.F64_lt(k, iw) == 1 {
		goto aY
	}
aZ:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ix = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = base.I64_extend_i32_u(b0) & 255
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	if w9 != 1 {
		goto O
	}
	if b0&255 != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = 1
	z4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[664])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = base.F64_add(z4, ix)
P:
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = xj
c6:
	g4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = g4
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = xl
	g5 = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	Fn9233(m, l0, b+176, b+160)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = 37
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = base.F64_convert_i32_u(bK)
	bL = d + bK
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+224)))
	zJ = *(*float64)(unsafe.Add(a, uint32(bL)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = zJ
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = W
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = tY
	Fn9870(m, b+7968, b+2112, b+2096, b+2080)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	if 1 < uint64(fP+-1) {
		goto c7
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	id = float64(0)
	if base.F64_gt(ic, id)|base.F64_lt(ic, id) == 1 {
		goto o
	}
	goto K
bP:
	if fN == 0 {
		goto n
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = tV
	lD = Fn10003(m, b+2128)
	a = m.M
	if lD != 0 {
		goto o
	}
	goto n
c7:
	if fP == 0 {
		goto K
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = t0
	lF = Fn10003(m, b+2064)
	a = m.M
	if lF == 0 {
		goto K
	}
	goto o
ar:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = u
	t3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = t4
	Fn9068(m, b+9824, b+2032, b+2016, b+2000)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = v
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = t6
	Fn8818(m, l0, b+1984, b+1968, b+1952)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto b
bQ:
	if j == 0 {
		goto as
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = t2
	lG = Fn10003(m, b+2048)
	a = m.M
	if lG == 0 {
		goto as
	}
	goto ar
bR:
	if bd == 0 {
		goto c8
	}
	fS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fS
	fT = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = fT
	uc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fS
	Fn9904(m, b+9680, b+1856, b+1840)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = D
	if 1 < uint64(D+-1) {
		goto c9
	}
	ig = float64(0)
	if base.F64_gt(ae, ig)|base.F64_lt(ae, ig) != 1 {
		goto Q
	}
a0:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
	if aw < 6 {
		goto R
	}
	zK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	if base.B2i32(aw == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zK) == 0) != 0 {
		goto R
	}
	if aw|128 == 195 {
		goto R
	}
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = fU
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ul
	fV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fU
	Fn9293(m, b+9824, b+1792, b+1776)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
da:
	fW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = fW
	fX = 4691424113502191616
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fW
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = up
	Fn9233(m, b+9696, b+1760, b+1744)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto f
c8:
	if a7 == 0 {
		goto db
	}
	fY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = fY
	fZ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = fZ
	uq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fY
	Fn9904(m, b+9824, b+1728, b+1712)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	if ax < 6 {
		goto S
	}
	zL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	if base.B2i32(ax == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zL) == 0) != 0 {
		goto S
	}
	if ax|128 == 195 {
		goto S
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = f0
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ut
	f1 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f0
	Fn9293(m, b+9808, b+1696, b+1680)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
dc:
	f2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = f2
	f3 = 4691424250941145088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f2
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ux
	Fn9233(m, b+9696, b+1664, b+1648)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto f
Q:
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = uh
	Fn9902(m, b+12048, b+1808)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = uj
	goto a0
c9:
	if D == 0 {
		goto Q
	}
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = uf
	lM = Fn10003(m, b+1824)
	a = m.M
	if lM != 0 {
		goto a0
	}
	goto Q
R:
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = un
	goto da
db:
	if a9 == 0 {
		goto f
	}
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = f4
	f5 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = f5
	uy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f4
	Fn9904(m, b+9824, b+1632, b+1616)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	if ay < 6 {
		goto T
	}
	zM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	if base.B2i32(ay == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zM) == 0) != 0 {
		goto T
	}
	if ay|128 == 195 {
		goto T
	}
	f6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = f6
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = uB
	f7 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f6
	Fn9293(m, b+9808, b+1600, b+1584)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
dd:
	f8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = f8
	f9 = 4691424388380098560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f8
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = uF
	Fn9233(m, b+9696, b+1568, b+1552)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto f
S:
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = uv
	goto dc
T:
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = uD
	goto dd
at:
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	if az < 6 {
		goto U
	}
	zO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	if base.B2i32(az == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zO) == 0) != 0 {
		goto U
	}
	if az|128 == 195 {
		goto U
	}
	gc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = gc
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = uM
	gd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gc
	Fn9293(m, b+9792, b+1472, b+1456)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
de:
	ge = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = ge
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = uQ
	gf = 4683354385349083136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ge
	Fn9233(m, l0, b+1440, b+1424)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto b
bS:
	if gb == 0 {
		goto au
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = uK
	lX = Fn10003(m, b+1488)
	a = m.M
	if lX == 0 {
		goto au
	}
	goto at
U:
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = uO
	goto de
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
	if p == 0 {
		goto df
	}
	il = float64(0)
	if base.F64_gt(g, il)|base.F64_lt(g, il) == 1 {
		goto a1
	}
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA < 6 {
		goto V
	}
	zQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(aA == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zQ) == 0) != 0 {
		goto V
	}
	if aA|128 == 195 {
		goto V
	}
	gi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = gi
	gj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = gj
	u4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gi
	Fn9293(m, b+9792, b+1232, b+1216)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
dg:
	gk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = gk
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = u9
	gl = 4683354385349083136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gk
	Fn9233(m, l0, b+1200, b+1184)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto b
cS:
	if gh == 0 {
		goto aS
	}
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = uX
	l5 = Fn10003(m, b+1360)
	a = m.M
	if l5 == 0 {
		goto aS
	}
	goto aR
a1:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = x
	u0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u1
	Fn9068(m, b+9792, b+1328, b+1312, b+1296)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = y
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = u3
	Fn8818(m, l0, b+1280, b+1264, b+1248)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto b
df:
	if j == 0 {
		goto a2
	}
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = uZ
	l6 = Fn10003(m, b+1344)
	a = m.M
	if l6 == 0 {
		goto a2
	}
	goto a1
V:
	u6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = u7
	goto dg
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
	if p == 0 {
		goto dh
	}
	io = float64(0)
	if base.F64_gt(g, io)|base.F64_lt(g, io) == 1 {
		goto a3
	}
a4:
	mg = int32(*(*uint8)(unsafe.Add(a, _consts[435])))
	G = Fn10049(m, mg, 72)
	a = m.M
	H = d + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + bT
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	vn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vo
	Fn10109(m, G, bU, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = base.F64_convert_i32_u(G)
	gq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	vp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	vq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b))) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vp
	Fn9185(m, l0, b+48, b+32, b+bT, b)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	goto b
cT:
	if gn == 0 {
		goto L
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ve
	mc = Fn10003(m, b+1120)
	a = m.M
	if mc != 0 {
		goto cU
	}
	goto L
a3:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = z
	vh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn8818(m, b+9760, b+128, b+112, b+96)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	if 1 < uint64(gp+-1) {
		goto di
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	iq = float64(0)
	if base.F64_gt(ip, iq)|base.F64_lt(ip, iq) != 1 {
		goto W
	}
a5:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vm
	goto b
dh:
	if j == 0 {
		goto a4
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vg
	md = Fn10003(m, b+144)
	a = m.M
	if md == 0 {
		goto a4
	}
	goto a3
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = 4648066659167240192
	goto a5
di:
	if gp == 0 {
		goto W
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vk
	mf = Fn10003(m, b+80)
	a = m.M
	if mf != 0 {
		goto a5
	}
	goto W
cV:
	Fn10017(m, 42, 96824)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691424525819052032
	goto b
cW:
	if aB&255 == 0 {
		goto aU
	}
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = vD
	mo = Fn10003(m, b+1008)
	a = m.M
	if mo == 0 {
		goto aU
	}
	goto aT
M:
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = vH
	goto cX
a6:
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = wT
	goto aV
X:
	if i < 6 {
		goto Y
	}
	zZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zZ) == 0) != 0 {
		goto Y
	}
	if i|128 == 195 {
		goto Y
	}
	gX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gX
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = wJ
	gY = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gX
	Fn9293(m, b+9648, b+768, b+752)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
dj:
	gZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = gZ
	g0 = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gZ
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = wN
	Fn9233(m, b+9632, b+736, b+720)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = wR
	Fn9179(m, b+9664, b+704, b+688)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto a6
cZ:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gR
	Fn10157(m, b+9600, b+448, 97264, 6223200)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = wv
	if i < 6 {
		goto Z
	}
	zY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zY) == 0) != 0 {
		goto Z
	}
	if i|128 == 195 {
		goto Z
	}
	gT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = gT
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wx
	gU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gT
	Fn9293(m, b+9568, b+432, b+416)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
dk:
	gV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = gV
	gW = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gV
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = wB
	Fn9233(m, b+9552, b+400, b+384)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wH
	Fn9870(m, b+9712, b+368, b+352, b+336)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto aV
cY:
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = wd
	Fn8778(m, b+7248, b+928)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if 1 < uint64(gK+-1) {
		goto dl
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	iv = float64(0)
	if base.F64_gt(iu, iv)|base.F64_lt(iu, iv) == 1 {
		goto a7
	}
	goto X
c0:
	if i < 6 {
		goto aa
	}
	zW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zW) == 0) != 0 {
		goto aa
	}
	if i|128 == 195 {
		goto aa
	}
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = gG
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v1
	gH = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gG
	Fn9293(m, b+9648, b+544, b+528)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
dm:
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = gI
	gJ = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gI
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v5
	Fn9233(m, b+9632, b+512, b+496)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v9
	Fn9192(m, b+9664, b+480, b+464)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto c2
N:
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = vR
	goto c1
aa:
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = v3
	goto dm
a7:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gL
	Fn10157(m, b+9632, b+896, 97264, 3904728)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = wh
	if i < 6 {
		goto ab
	}
	zX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(zX) == 0) != 0 {
		goto ab
	}
	if i|128 == 195 {
		goto ab
	}
	gN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = gN
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = wj
	gO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gN
	Fn9293(m, b+9600, b+880, b+864)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
dn:
	gP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gP
	gQ = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gP
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = wn
	Fn9233(m, b+9584, b+848, b+832)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = wt
	Fn9870(m, b+9664, b+816, b+800, b+784)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto a6
dl:
	if gK == 0 {
		goto X
	}
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = wf
	mA = Fn10003(m, b+912)
	a = m.M
	if mA == 0 {
		goto X
	}
	goto a7
ab:
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = wl
	goto dn
Z:
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = wz
	goto dk
Y:
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = wL
	goto dj
aW:
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = wZ
	Fn9558(m, b+12048, b+320, b+304)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = g1
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = w0
	bZ = base.B2i32(g1 == 1)
	goto c3
aX:
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w4
	Fn9558(m, b+12048, b+288, b+272)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = w6
	goto c4
O:
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = xd
	Fn9558(m, b+9616, b+240, b+224)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[667])))
	if aD < 6 {
		goto P
	}
	z5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[668])))
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(z5) == 0) != 0 {
		goto P
	}
	if aD|128 == 195 {
		goto P
	}
	g2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = g2
	g3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = g3
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = xf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g3
	Fn9293(m, b+12048, b+208, b+192)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = xh
	goto c6
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = 0
	goto O
c5:
	if l == 0 {
		goto aZ
	}
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w8
	mO = Fn10003(m, b+256)
	a = m.M
	if mO == 0 {
		goto aZ
	}
	goto aY
l:
	b1 = 272
	b2 = 264
	goto bF
bD:
	if aE == 0 {
		goto l
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = xp
	mT = Fn10003(m, b+5584)
	a = m.M
	if mT != 0 {
		goto bE
	}
	goto l
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = iD
	ht = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = ht
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = x0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = ht
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = x1
	Fn9898(m, b+9808, b+5216, b+5200, b+5184)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	Ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[644])))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = Ae
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(hu)
	if uint32(base.I32_wrap_i64(hu)) < 3 {
		goto e
	}
	Fn10056(m, f)
	a = m.M
	goto e
a9:
	iD = float64(447208)
	goto a8
ah:
	Fn10017(m, 42, 97192)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	xO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = xO
	Ad = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = Ad
	hl = 4691425625330679808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = hl
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = ac
	hm = 4691426037647540224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = ac
	Fn9329(m, b+12048, b+5344, b+5328)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = ho
	hp = 4691426175086493696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = hp
	hq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = hq
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = hn
	Fn9898(m, b+12048, b+5312, b+5296, b+5280)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = xS
	hr = 4691426449964400640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = hr
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = ad
	hs = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = ad
	Fn9329(m, b+12048, b+5264, b+5248)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = g
	if p == 0 {
		goto do
	}
	iC = float64(0)
	if base.F64_gt(g, iC)|base.F64_lt(g, iC) != 1 {
		goto ac
	}
	goto a9
bJ:
	if aG == 0 {
		goto e
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = xN
	m2 = Fn10003(m, b+5360)
	a = m.M
	if m2 == 0 {
		goto e
	}
	goto aj
ac:
	iD = float64(447224)
	goto a8
do:
	if j == 0 {
		goto ac
	}
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = xW
	m6 = Fn10003(m, b+5232)
	a = m.M
	if m6 != 0 {
		goto a9
	}
	goto ac
ak:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	iG = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = base.I64_extend_i32_u(b7) & 255
	nb = base.B2i32(C != 1)
	if C != 1 {
		goto dp
	}
	if b7&255 == 1 {
		goto dq
	}
dp:
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = x9
	Fn9558(m, b+12048, b+5136, b+5120)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = hw
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = ya
	if C != 1 {
		goto ba
	}
	if hw != 1 {
		goto ba
	}
	Ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	iI = Ag
dr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = 1
	iJ = base.F64_add(iI, aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = iJ
	nd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(nd)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = iJ
	goto d
bK:
	if aH == 0 {
		goto d
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = x5
	na = Fn10003(m, b+5152)
	a = m.M
	if na == 0 {
		goto d
	}
	goto ak
ba:
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = ye
	Fn9558(m, b+12048, b+5104, b+5088)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = aI
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = yf
	Ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = Ah
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
	goto d
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = 1
	iH = base.F64_add(iG, aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = iH
	iI = iH
	goto dr
}
