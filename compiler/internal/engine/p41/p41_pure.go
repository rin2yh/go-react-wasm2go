package p41

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p40"
	"unsafe"
)

func Fn6691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var jM, a, jN, jO, i, bk, d, W, jP, X, aw, jQ, bl, bm, bn, jR int32
	var jS, e, jT, bo, bp, j, jU, jV, jW, f, jX, jY, jZ, j0, j1, bq int32
	var o, br, ax, j2, j3, j4, j5, j6, j7, j8, j9, N, l, ka, kb, kc int32
	var bs, kd, ke, kf, kg, kh, ki, bt, kj, kk, kl, km, kn, ko, bu, kp int32
	var kq, kr, ks, p, g, kt, ku, kv, bv, kw, kx, bw, Y, ky, Z, ay int32
	var kz, bx, by, bz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, bA int32
	var kL, kM, kN, kO, kP, bB, kQ, kR, kS, bC, bD, kT, kU, kV, bE, kW int32
	var kX, kY, bF, bG, kZ, k0, k1, bH, k2, k3, k4, k5, bI, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, aa, lh, li, lj, lk, ll, lm, ln int32
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, lV, lW, bJ, lX, lY, lZ, l5, l6, l7, l8, l9, ma, mb, mc, bK int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, bL, ab, mm, ac, az, mn, bM int32
	var bN, bO, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, bP, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, O, ad, bQ, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, bR, aA, k, bS, mT, mU, mV, aB, mW, mX, mY int32
	var bT, mZ, m0, m1, m2, bU, ae, m3, af, aC, m4, bV, bW, bX, m5, m6 int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, bY, ng, nh, ni, nj, nk, ag int32
	var P, q, nl, bZ, b0, aD, nm, nn, no, np, nq, nr, ns, nt, b1, aE int32
	var nu, nv, nw, nx, ny, nz, b2, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var b3, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, b4, nS, nT, nU, nV, nW int32
	var nX, nY, b5, n, nZ, b6, n0, n1, n2, n3, n4, b7, n5, n6, n7, n8 int32
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, b8, ah, ol, ai int32
	var aF, om, b9, ca, cb, on, oo, op, oq, or, os, ot, ou, ov, ow, ox int32
	var oy, oz, cc, cd, oA, oB, aG, aH, Q, ce, oC, oD, oE, oF, oG, oH int32
	var oI, oJ, oK, oL, oM, oN, oO, oP, cf, aI, cg, ch, ci, cj, ck, cl int32
	var oQ, oR, cm, I, oS, oT, oU, oV, oW, oX, oY, oZ, cn, co, o0, o1 int32
	var o2, o3, cp, cq, o4, o5, o6, o7, o8, o9, cr, r, cs, aJ, pa, pb int32
	var pc, pd, pe, pf, pg, ct, cu, ph, pi, pj, aK, cv, s, pk, pl, cw int32
	var pm, pn, cx, t, cy, po, pp, pq, pr, ps, pt, aj, ak, cz, pu, pv int32
	var pw, px, cA, py, pz, pA, pB, pC, pD, cB, u, cC, aL, pE, pF, pG int32
	var pH, pI, pJ, pK, pL, pM, pN, cD, cE, pO, pP, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, pY, pZ, al, am, cF, p0, p1, p2, p3, cG, p4, p5, p6 int32
	var p7, p8, p9, qa, qb, qc, qd, qe, qf, cH, v, cI, aM, qg, qh, qi int32
	var qj, qk, ql, qm, qn, qo, cJ, w, cK, aN, qp, qq, qr, qs, qt, qu int32
	var qv, an, ao, cL, qw, qx, qy, cM, qz, qA, qB, cN, cO, qC, qD, qE int32
	var c, qF, qG, qH, qI, qJ, qK, aO, aP, qL, qM, qN, qO, qP, qQ, aQ int64
	var qR, qS, qT, qU, qV, qW, qX, qY, x, qZ, q0, q1, q2, q3, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, re, cP, cQ, rf, cR, rg, rh, ri int64
	var cS, cT, cU, rj, rk, cV, aR, rl, cW, cX, rm, rn, ro, rp, rq, cY int64
	var rr, rs, cZ, aS, rt, c0, c1, c2, c3, c4, ru, rv, rw, c5, rx, ry int64
	var c6, rz, rA, c7, c8, c9, da, db, rB, dc, rC, rD, dd, aT, rE, de int64
	var df, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT int64
	var rU, rV, dg, dh, rW, rX, aU, rY, rZ, r0, r1, r2, r3, r4, r5, di int64
	var dj, dk, r6, r7, r8, r9, sa, dl, dm, sb, sc, aV, dn, do, dp, sd int64
	var se, dq, dr, sf, sg, ds, dt, sh, si, du, dv, sj, sk, dw, dx, sl int64
	var sm, dy, dz, sn, so, dA, dB, sp, sq, dC, dD, sr, ss, dE, dF, st int64
	var su, dG, sv, sw, dH, dI, dJ, dK, dL, dM, dN, dO, sx, sy, dP, dQ int64
	var J, dR, dS, dT, dU, sz, aW, sA, sB, sC, sD, sE, sF, dV, dW, dX int64
	var dY, ap, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, dZ, sS int64
	var sT, sU, sV, sW, d0, d1, d2, d3, sX, sY, aq, sZ, s0, s1, s2, s3 int64
	var s4, s5, ar, d4, s6, s7, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl int64
	var tm, tn, to, tp, aX, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA int64
	var tB, tC, tD, tE, tF, tG, tH, eh, tI, ei, ej, ek, el, em, tJ, tK int64
	var tL, tM, tN, tO, tP, tQ, tR, en, eo, ep, tS, tT, tU, tV, tW, eq int64
	var er, tX, tY, aY, es, et, eu, tZ, t0, ev, aZ, t1, ew, ex, ey, ez int64
	var eA, t2, t3, t4, t5, t6, t7, t8, t9, ua, eB, eC, eD, ub, uc, ud int64
	var ue, uf, eE, eF, ug, uh, a0, eG, eH, ui, uj, eI, eJ, uk, ul, um int64
	var un, eK, uo, up, uq, ur, eL, eM, eN, us, eO, eP, ut, uu, uv, uw int64
	var eQ, eR, ux, uy, uz, uA, eS, uB, uC, eT, uD, eU, eV, eW, eX, eY int64
	var uE, uF, uG, uH, uI, uJ, uK, uL, uM, eZ, e0, e1, uN, uO, uP, uQ int64
	var uR, e2, e3, uS, uT, a1, e4, e5, e6, uU, e7, e8, e9, fa, fb, fc int64
	var fd, uV, fe, ff, fg, fh, fi, fj, fk, fl, uW, uX, fm, fn, fo, fp int64
	var uY, uZ, u0, u1, u2, u3, fq, u4, fr, fs, u5, u6, u7, u8, u9, va int64
	var vb, vc, vd, ve, ft, fu, a2, fv, fw, fx, vf, vg, fy, fz, y, vh int64
	var vi, z, fA, fB, vj, vk, vl, vm, vn, fC, vo, fD, fE, fF, fG, vp int64
	var vq, vr, vs, fH, fI, vt, vu, fJ, vv, vw, vx, vy, vz, vA, fK, vB int64
	var fL, fM, vC, vD, fN, vE, vF, vG, vH, fO, fP, fQ, vI, vJ, vK, vL int64
	var vM, fR, fS, fT, fU, fV, fW, fX, vN, fY, vO, vP, vQ, fZ, a3, a4 int64
	var f0, vR, vS, f1, f2, a5, f3, as, A, a6, f4, f5, vT, vU, vV, vW int64
	var f6, f7, vX, vY, vZ, v0, v1, v2, f8, f9, v3, v4, v5, v6, ga, gb int64
	var v7, gc, v8, v9, wa, wb, wc, a7, gd, ge, B, gf, gg, wd, we, wf int64
	var wg, gh, gi, wh, wi, wj, wk, gj, gk, wl, gl, wm, wn, wo, wp, wq int64
	var wr, ws, gm, wt, wu, gn, wv, gp, gq, gr, gs, gt, gu, ww, wx, wy int64
	var wz, wA, wB, gv, wC, wD, wE, wF, wG, gw, gx, gy, gz, gA, gB, gC int64
	var K, gD, wH, wI, a8, wJ, gE, gF, gG, gH, gI, wK, wL, wM, wN, wO int64
	var wP, wQ, wR, wS, gJ, gK, gL, wT, wU, wV, wW, wX, gM, gN, wY, wZ int64
	var a9, gO, gP, w0, w1, gQ, w2, w3, w4, w5, gR, gS, gT, L, gU, w6 int64
	var w7, w8, w9, xa, xb, gV, xc, xd, xe, gW, xf, xg, gX, gY, gZ, xh int64
	var xi, xj, xk, xl, g0, g1, g2, g3, g4, xm, xn, g5, g6, g7, xo, xp int64
	var xq, xr, xs, g8, g9, ha, hb, xt, xu, hc, hd, xv, xw, xx, xy, he int64
	var hf, hg, hh, hi, hj, xz, xA, xB, xC, xD, xE, xF, xG, hk, hl, hm int64
	var hn, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV int64
	var xW, xX, xY, xZ, x0, ho, hp, x1, hq, hr, C, hs, ht, x2, hu, x3 int64
	var x4, x5, hv, hw, hx, hy, hz, hA, x6, x7, hB, x8, x9, ya, yb, yc int64
	var yd, ye, yf, yg, hC, yh, yi, yj, yk, yl, hD, hE, ym, yn, ba, hF int64
	var yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, hG, D, hH, hI, yy, hJ int64
	var yz, yA, yB, bb, bc, yC, yD, hK, yE, yF, yG, yH, yI, yJ, yK, yL int64
	var hL, hM, hN, hO, yM, yN, hP, hQ, yO, yP, yQ, yR, yS, yT, yU, yV int64
	var at, hR, yW, yX, yY, yZ, y0, y1, y2, y3, y4, hS, hT, y5, y6, y7 int64
	var y8, y9, za, zb, zc, au, hU, zd, ze, zf, zg, zh, zi, zj, zk, zl int64
	var hV, hW, zm, zn, bd, zo, E, zp, zq, zr, zs, zt, zu, zv, zw, zx int64
	var zy, zz, zA, zB, zC, zD, zE, zF, zG, hX, hY, zH, hZ, zI, zJ, zK int64
	var zL, zM, h0, zN, zO, zP, h1, h2, zQ, zR, h3, h4, zS, zT, h5, h6 int64
	var zU, zV, zW, zX, zY, zZ, z0, h7, h8, z1, z2, z3, z4, z5, z6, z7 int64
	var z8, z9, Aa, Ab, h9, ia, ib, ic, id, ie, Ac, Ad, Ae, Af, Ag, Ah int64
	var Ai, Aj, ig, Ak, Al, Am, An, Ao, ih, Ap, Aq, ii, Ar, ij, ik, il int64
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, im, AC, AD, AE, AF, AG int64
	var AH, in, AI, AJ, io, AK, ip, AL, AM, iq, ir, AN, AO, AP, AQ, AR int64
	var AS, be, AT, F, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, A5 int64
	var A6, A7, A8, A9, Ba, Bb, is, it, Bc, iu, Bd, Be, Bf, Bg, Bh, iv int64
	var iw, ix, iy, Bi, Bj, bf, Bk, Bl, Bm, iz, iA, iB, Bn, iC, Bo, Bp int64
	var Bq, Br, Bs, iD, iE, Bt, Bu, Bv, Bw, iF, iG, iH, iI, Bx, By, Bz int64
	var BA, iJ, BB, iK, iL, bg, bh, BC, BD, BE, BF, BG, BH, BI, BJ, iM int64
	var BK, BL, BM, BN, BO, BP, BQ, iN, iO, BR, BS, BT, BU, BV, BW, BX int64
	var BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, iP int64
	var iQ, iR, iS, iT, Cd, Ce, iU, Cf, iV, Cg, Ch, iW, iX, Ci, Cj, Ck int64
	var Cl, Cm, Cn, bi, Co, G, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy int64
	var Cz, CA, CB, CC, CD, CE, CF, CG, iY, CH, CI, iZ, CJ, i0, CK, CL int64
	var i1, i2, CM, CN, CO, CP, CQ, CR, bj, CS, H, CT, CU, CV, CW, CX int64
	var CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, i3, i4, Db int64
	var i5, Dc, Dd, De, Df, Dg, Dh, Di, i6, Dj, Dk, Dl, Dm, Dn, i7, i8 int64
	var Do, i9, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, ja int64
	var DC, jb, jc, DD, DE, jd, je, jf, jg, jh, ji, jj, DF, jk, DG, DH int64
	var DI, jl, DJ, DK, DL, jm int64
	var DM, DN, R, h, DO, DP, DQ, DR, DS, jn, jo, DT, jp, DU, DV, DW float64
	var av, DX, jq, DY, DZ, D0, jr, D1, js, jt, ju, D2, D3, D4, jv, jw float64
	var D5, D6, D7, D8, D9, jx, jy, Ea, Eb, Ec, Ed, Ee, Ef, jz, jA, jB float64
	var Eg, Eh, jC, jD, jE, jF, jG, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq float64
	var Er, Es, Et, Eu, jH, jI, S, Ev, Ew, Ex, jJ, Ey, Ez, EA, EB, EC float64
	var T, ED, EE, jK, EF, EG, EH, EI, EJ, EK, U, EL, EM, V, EN, EO float64
	var EP, jL float64
	_, _, _, _, _ = jX, oQ, oR, p5, p6
	jM = m.G0
	a = jM - 11184
	m.G0 = a
	if 33030144 <= uint32(a+9072) {
		goto Q
	}
	jN = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(jN-(a+9072)) < 131073 {
		goto Q
	}
	Fn8678(m, a+9072)
	b = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
Q:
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
	i = Fn10114(m, l1, 2)
	b = m.M
	qF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = qG
	bk = 0
	d = *(*int32)(unsafe.Add(b, _consts[81]))
	DM = *(*float64)(unsafe.Add(b, uint32(l2)))
	qH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if qH == 7 {
		goto aK
	}
	W = bk
aL:
	if W == 0 {
		X = bk
		goto aM
	}
	jP = int32(*(*uint16)(unsafe.Add(b, uint32(d+W)+6)))
	X = jP
aM:
	if X == 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(b, uint32(d+X<<2&28)+uint32(_consts[82])))
	if int32(uint32(aw)>>16) != X {
		goto R
	}
	jQ = *(*int32)(unsafe.Add(b, uint32(d+W)+12))
	bl = d + jQ
	bm = aw & 65535
	bn = bm << 3
	qI = int64(*(*uint8)(unsafe.Add(b, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = qI
	DN = *(*float64)(unsafe.Add(b, uint32(bl+bn+aw&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = DN
aN:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = aO
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = qM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = aO
	qN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = qQ
	Fn9876(m, a+11168, a+6552, a+6536, a+6520, a+6504)
	b = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	e = d + i
	jT = 7
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(jT)
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	Fn10056(m, i)
	b = m.M
	bo = 0
	bp = Fn10106(m, bo, 2)
	b = m.M
	j = d + bp
	*(*int32)(unsafe.Add(b, uint32(j))) = bo
	R = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = R
	jU = 72
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(jU)
	Fn10056(m, i)
	b = m.M
	jV = *(*int32)(unsafe.Add(b, _consts[93]))
	jW = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	h = float64(0)
aO:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = h
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	f = base.I32_wrap_i64(aQ)
	jX = base.B2i32(f != 72)
	if f != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	DO = *(*float64)(unsafe.Add(b, uint32(l3)))
	jY = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(DO))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(jY)
aQ:
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	if qT != 1 {
		goto S
	}
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if qU != 1 {
		goto S
	}
	DP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	DQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if base.F64_lt(DP, DQ) != 0 {
		goto T
	}
aR:
	oy = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if oy != 7 {
		goto aS
	}
	Ep = *(*float64)(unsafe.Add(b, uint32(e)+8))
	if base.I32_trunc_sat_f64_u(Ep) == 0 {
		goto aT
	}
aS:
	Fn6692(m, a+11168, i)
	b = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
aT:
	cc = *(*int32)(unsafe.Add(b, uint32(j)))
	if cc == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = base.F64_convert_i32_u(cc)
	ho = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ho
	hp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 4695847173902827520
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = 4695847311341780992
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = x1
	cd = a + 11168
	Fn10143(m, cd, 3, a+7240)
	b = m.M
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hr
	oA = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = hq
	Fn6688(m, cd, oA, a+6440)
	b = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = R
	aG = *(*int32)(unsafe.Add(b, uint32(j)))
	if aG < 1 {
		cg = aG
		goto aU
	}
	aH = d
	Q = 0
	ce = aG
aV:
	if uint32(ce) <= uint32(Q) {
		goto h
	}
	oC = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if uint32(oC) <= uint32(Q) {
		goto h
	}
	oD = *(*int32)(unsafe.Add(b, uint32(j)+4))
	C = *(*int64)(unsafe.Add(b, uint32(aH+oD)))
	if C == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(C) {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = C
i:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ht
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = x2
	if base.I32_wrap_i64(ht) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = R
	hu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = hu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = hu
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = x3
	Fn9424(m, a+11168, a+6424, Q)
	b = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = x4
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = x5
aX:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = hv
	Fn10157(m, a+11168, a+6408, 142488, 6023976)
	b = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = hx
	Fn10157(m, a+11168, a+6392, 268120, 6024048)
	b = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hA
	oH = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = hz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = hA
	Fn6685(m, a+8960, oH, a+6376)
	b = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = x6
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = x7
	Fn10157(m, a+11168, a+6360, 248384, 6024120)
	b = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hB
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = x8
	if hB&4294967167 != 67 {
		goto aY
	}
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = ya
aZ:
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = yd
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ye
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = yg
	Fn10157(m, a+11168, a+6328, 596760, 6024192)
	b = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hC
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = yh
	if hC&4294967167 != 67 {
		goto a0
	}
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = yi
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = yj
a1:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hE
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = ym
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = yn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = hD
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = 4695847448780734464
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4695847586219687936
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = 0
	Fn10143(m, a+11168, 5, a+7144)
	b = m.M
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hF
	yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = yo
	yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if yp != 1 {
		goto U
	}
	if hF != 1 {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 1
	Eq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	Er = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_add(Eq, Er)
a2:
	oO = *(*int32)(unsafe.Add(b, uint32(e)))
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = yw
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = yx
	Fn6688(m, a+11168, oO, a+6264)
	b = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	cf = Q + 1
	aI = *(*int32)(unsafe.Add(b, uint32(j)))
	if cf < aI {
		aH = aH + 8
		Q = cf
		ce = aI
		goto aV
	}
	cg = aI
aU:
	if cg == 0 {
		goto g
	}
	ch = 0
	ci = Fn10106(m, ch, 2)
	b = m.M
	cj = d + ci
	*(*int32)(unsafe.Add(b, uint32(cj))) = ch
	hG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = hG
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = R
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = base.F64_convert_i32_u(ci)
	ck = *(*int32)(unsafe.Add(b, uint32(j)))
	if ck < 1 {
		goto V
	}
	cl = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	oQ = base.B2i32(f != 72)
	oR = base.B2i32(f&-129 != 67)
	cm = ck
	I = 0
a3:
	if uint32(cm) <= uint32(I) {
		goto j
	}
	oS = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if uint32(oS) <= uint32(I) {
		goto j
	}
	oT = *(*int32)(unsafe.Add(b, uint32(j)+4))
	D = *(*int64)(unsafe.Add(b, uint32(d+oT+I<<3)))
	if D == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(D) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = D
k:
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hI
	yy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = yy
	if base.I32_wrap_i64(hI) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = R
	hJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = hJ
	yz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = yz
	Fn9424(m, a+11168, a+6248, I)
	b = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	yA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = yA
	yB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = yB
a5:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = bb
	yC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = yC
	yD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = yD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = bb
	Fn10157(m, a+11168, a+6232, 248384, 6024264)
	b = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hK
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = yE
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	if yF != 1 {
		goto W
	}
	if hK != 1 {
		goto W
	}
	Es = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	Et = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.F64_lt(Es, Et) != 0 {
		goto X
	}
Y:
	zm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = zm
	zn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = zn
	Fn10157(m, a+11168, a+5832, 248384, 6024624)
	b = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bd
	zo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = zo
	if f != 72 {
		goto a6
	}
	if bd != 1 {
		goto l
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	r = base.I32_trunc_sat_f64_u(S)
a7:
	if 2147483646 < uint32(r) {
		goto aa
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto aa
	}
	Ev = *(*float64)(unsafe.Add(b, uint32(l3)))
	cs = base.I32_trunc_sat_f64_u(Ev)
	aJ = d + cs
	pa = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if uint32(pa) <= uint32(r) {
		goto m
	}
	pb = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	if uint32(pb) <= uint32(r) {
		goto m
	}
	pc = *(*int32)(unsafe.Add(b, uint32(aJ)+4))
	E = *(*int64)(unsafe.Add(b, uint32(d+pc+r<<3)))
	if E == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(E) {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = E
n:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hY
	zH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = zH
	if base.I32_wrap_i64(hY) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = base.F64_convert_i32_u(cs)
	hZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = hZ
	zI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = zI
	Fn9424(m, a+11168, a+5720, r)
	b = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	zJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = zJ
	zK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = zK
a9:
	zL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = zL
	zM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = zM
o:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 37
	ct = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = base.F64_convert_i32_u(ct)
	cu = d + ct
	h0 = int64(*(*uint8)(unsafe.Add(b, uint32(cu)+1120)))
	zN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	Ew = *(*float64)(unsafe.Add(b, uint32(cu)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = Ew
	zO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = zO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = zN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = h0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = h0
	zP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = zP
	Fn10157(m, a+11168, a+5704, 487464, 6024696)
	b = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = h2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = h2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = h1
	zQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = zQ
	zR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = zR
	Fn10157(m, a+11168, a+5688, 139696, 6024768)
	b = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = h4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = h4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = h3
	pj = Fn10129(m, a+5672, 268120, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = base.F64_convert_i32_s(pj)
	aK = Fn10106(m, 0, 2)
	b = m.M
	cv = 3
	Fn9120(m, a+11168, cv)
	b = m.M
	zS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = zS
	zT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = zT
	Ex = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	s = d + base.I32_trunc_sat_f64_u(Ex)
	pk = 195
	*(*uint8)(unsafe.Add(b, uint32(s)+16)) = uint8(pk)
	pl = 1799
	*(*uint16)(unsafe.Add(b, uint32(s)+17)) = uint16(pl)
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = 4688354277037441024
	h5 = 0
	*(*int64)(unsafe.Add(b, uint32(s)+32)) = h5
	*(*int64)(unsafe.Add(b, uint32(s)+40)) = h5
	*(*uint16)(unsafe.Add(b, uint32(s))) = uint16(cv)
	cw = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[147])))
	if cw != 0 {
		goto ba
	}
	pm = Fn10115(m, 884880)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = base.F64_convert_i32_u(pm)
	h6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = h6
	zU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = zU
	zV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = zV
	zW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = zW
	Fn9394(m, a+11168, a+5656, 2598360, a+5640)
	b = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
bb:
	zX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = zX
	zY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = zY
	Fn10112(m, aK, 0, a+5624)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aK))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 72
	jJ = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jJ
	cx = 4
	Fn9120(m, a+11168, cx)
	b = m.M
	zZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = zZ
	z0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = z0
	Ey = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	t = d + base.I32_trunc_sat_f64_u(Ey)
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = 122161091
	h7 = 0
	*(*int64)(unsafe.Add(b, uint32(t)+32)) = h7
	*(*int64)(unsafe.Add(b, uint32(t)+24)) = 4695847654939164672
	*(*float64)(unsafe.Add(b, uint32(t)+40)) = jJ
	*(*int64)(unsafe.Add(b, uint32(t)+48)) = h7
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(cx)
	cy = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[156])))
	if cy != 0 {
		goto bc
	}
	po = Fn10115(m, 884920)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = base.F64_convert_i32_u(po)
	h8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = h8
	z1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = z1
	z2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = z2
	z3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = z3
	Fn9394(m, a+11168, a+5608, 2598432, a+5592)
	b = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
bd:
	z4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = z4
	z5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = z5
	z6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = z6
	z7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = z7
	z8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = z8
	z9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = z9
	Aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = Aa
	Ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = Ab
	Fn9876(m, a+11168, a+5576, a+5560, a+5544, a+5528)
	b = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	pr = *(*int32)(unsafe.Add(b, uint32(cj)+12))
	if pr == 0 {
		goto be
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ia
	ib = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = ib
	ic = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = ib
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = ic
	Fn9303(m, a+11168, a+5512, a+5496, -378767545)
	b = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = id
	Ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = Ac
	Ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = Ad
	Ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = Ae
	Af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = Af
	Fn9870(m, a+11168, a+5480, a+5464, a+5448)
	b = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	Ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = Ag
	Ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Ah
bf:
	ih = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))))
	if ih == 1 {
		ij = ih
		goto bg
	}
	Ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = Ap
	Aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = Aq
	Fn9067(m, a+11168, a+5384)
	b = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ii
	Ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = Ar
	ij = ii & 4294967295
bg:
	if base.I32_wrap_i64(ij) != 4 {
		goto bh
	}
	ik = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = ik
	il = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = il
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = il
	Fn9085(m, a+6904, a+5368)
	b = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	As = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = As
	At = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = At
	Au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = Au
	Av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = Av
	Fn9070(m, a+11168, 0, a+5352, a+5336)
	b = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	Aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = Aw
	Ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = Ax
bi:
	cA = I + 1
p:
	Ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = Ay
	Az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Az
	AA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = AA
	AB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = AB
	Fn10157(m, a+11168, a+5320, 596760, 6024840)
	b = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = im
	AC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = AC
	AD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	if AD != 1 {
		goto ab
	}
	if im != 1 {
		goto ab
	}
	EA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	EB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.F64_lt(EA, EB) == 0 {
		goto ac
	}
bj:
	in = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))))
	if in == 1 {
		ip = in
		goto bk
	}
	AI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = AI
	AJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = AJ
	Fn9067(m, a+11168, a+4616)
	b = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = io
	AK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = AK
	ip = io & 4294967295
bk:
	AL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = AL
	AM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = AM
	if base.I32_wrap_i64(ip) != 4 {
		goto bl
	}
	iq = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = iq
	ir = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = ir
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = iq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = ir
	Fn9085(m, a+6872, a+4600)
	b = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	AN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = AN
	AO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = AO
	AP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = AP
	AQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = AQ
	Fn9070(m, a+11168, 0, a+4584, a+4568)
	b = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	AR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = AR
	AS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = AS
bm:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = be
	AT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = AT
	if f != 72 {
		goto bn
	}
	if be != 1 {
		goto q
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	u = base.I32_trunc_sat_f64_u(T)
bo:
	if 2147483646 < uint32(u) {
		goto ae
	}
	if base.F64_ne(T, base.F64_convert_i32_u(u)) != 0 {
		goto ae
	}
	ED = *(*float64)(unsafe.Add(b, uint32(l3)))
	cC = base.I32_trunc_sat_f64_u(ED)
	aL = d + cC
	pE = *(*int32)(unsafe.Add(b, uint32(aL)))
	if uint32(pE) <= uint32(u) {
		goto r
	}
	pF = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	if uint32(pF) <= uint32(u) {
		goto r
	}
	pG = *(*int32)(unsafe.Add(b, uint32(aL)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+pG+u<<3)))
	if F == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(F) {
		goto bp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = F
s:
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = it
	Bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Bc
	if base.I32_wrap_i64(it) != 0 {
		goto bq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = base.F64_convert_i32_u(cC)
	iu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = iu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = iu
	Bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = Bd
	Fn9424(m, a+11168, a+4456, u)
	b = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	Be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Be
	Bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Bf
bq:
	Bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Bg
	Bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Bh
t:
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = iw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = iw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = iv
	Fn10157(m, a+11168, a+4440, 139696, 6024912)
	b = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = ix
	pM = Fn10129(m, a+4424, 268120, 5)
	b = m.M
	if pM == 0 {
		goto br
	}
	Bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = Bi
	Bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = Bj
	Fn10157(m, a+11168, a+4408, 622176, 6024984)
	b = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bf
	Bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Bk
	if bf == 0 {
		goto af
	}
	if bf != 7 {
		goto bs
	}
	EE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if base.I32_trunc_sat_f64_u(EE) == 0 {
		goto af
	}
bs:
	cD = 0
	cE = Fn10106(m, cD, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+cE))) = cD
	Bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = Bl
	Bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = Bm
	Fn10157(m, a+11168, a+4392, 622176, 6025056)
	b = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	jK = base.F64_convert_i32_u(cE)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = jK
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = iA
	iB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = iz
	Bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = Bn
	Fn9212(m, a+11168, a+4376, a+4360)
	b = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = jK
	iC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = iC
	Bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = Bo
	Bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = Bp
	Bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = Bq
	Fn9899(m, a+11168, a+4344, a+4328)
	b = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	Br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = Br
	Bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = Bs
	Fn10157(m, a+11168, a+4312, 268120, 6025128)
	b = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = iD
	Fn10157(m, a+11168, a+4296, 663576, 6025200)
	b = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	Bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Bt
	Bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Bu
	Bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = Bv
	Bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = Bw
	Fn10157(m, a+11168, a+4280, 268120, 6025272)
	b = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = iG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = iG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = iF
	Fn10157(m, a+11168, a+4264, 111736, 6025344)
	b = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = iI
	Bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = Bx
	By = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = By
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = iH
	Fn9887(m, a+11168, a+4248, a+4232)
	b = m.M
	pV = m.ExcPending
	if pV == 0 {
		goto p
	}
a:
	return
aK:
	W = base.I32_trunc_sat_f64_u(DM)
	goto aL
R:
	qJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = qJ
	qK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = qK
	Fn9162(m, a+11168, a+6568, 692520, 6010440)
	b = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto aN
aP:
	qR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = qS
	Fn9872(m, a+9040, a+6488)
	b = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto aQ
T:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = h
	if f != 72 {
		goto bt
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	o = base.I32_trunc_sat_f64_u(h)
bu:
	if 2147483646 < uint32(o) {
		goto ah
	}
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto ah
	}
	DR = *(*float64)(unsafe.Add(b, uint32(l3)))
	br = base.I32_trunc_sat_f64_u(DR)
	ax = d + br
	j2 = *(*int32)(unsafe.Add(b, uint32(ax)))
	if uint32(j2) <= uint32(o) {
		goto u
	}
	j3 = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if uint32(j3) <= uint32(o) {
		goto u
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+j4+o<<3)))
	if x == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(x) {
		goto bv
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = x
v:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cQ
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = rf
	if base.I32_wrap_i64(cQ) != 0 {
		goto bw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = base.F64_convert_i32_u(br)
	cR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cR
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = rg
	Fn9424(m, a+8976, a+3928, o)
	b = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
bw:
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = ri
w:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cS
	Fn10157(m, a+9024, a+3912, 139696, 6010512)
	b = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if N|128 != 195 {
		goto d
	}
	DS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	l = d + base.I32_trunc_sat_f64_u(DS)
	ka = *(*int32)(unsafe.Add(b, uint32(l)))
	switch ka + -5 {
	case 0:
		goto bx
	default:
	case 3:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	}
d:
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = wA
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = wB
	Fn10157(m, a+11168, a+104, 139696, 6023904)
	b = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gv
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = wC
	if gv&4294967167 != 67 {
		goto bB
	}
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = wD
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = wE
bC:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = gx
	gy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = 4693644508515008512
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = 4681425292198150144
	b3 = a + 11168
	Fn10143(m, b3, 3, a+7288)
	b = m.M
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = gA
	gB = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gB
	gC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = gC
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = K
	gD = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	Fn9118(m, b3, a+72, a+56, a+40, a+24)
	b = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = wH
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = wI
	Fn10015(m, a+8)
	b = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = qX
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = qY
	j0 = Fn10149(m, a+6472, a+6456)
	b = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 != -1 {
		goto aR
	}
	goto T
u:
	cP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = cP
	goto v
bt:
	if f&-129 != 67 {
		goto bD
	}
	q3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = q6
	Fn9060(m, a+11168, a+3992, a+3976)
	b = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = q8
	goto w
ag:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bE
	}
	bq = 0
bF:
	o = bq
	goto bu
bE:
	bq = -1
	goto bF
ah:
	qZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = q2
	Fn9878(m, a+8992, a+3960, a+3944)
	b = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto w
bv:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto v
bD:
	q9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = rc
	Fn9878(m, a+11168, a+4024, a+4008)
	b = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = rd
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = re
	goto w
b:
	h = base.F64_add(h, float64(1))
	goto aO
e:
	n7 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if n7 != 7 {
		goto bG
	}
	Ek = *(*float64)(unsafe.Add(b, uint32(e)+8))
	if base.I32_trunc_sat_f64_u(Ek) == 0 {
		goto b
	}
bG:
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = xm
	xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = xn
	Fn10157(m, a+11168, a+968, 664648, 6011952)
	b = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g5
	Fn10157(m, a+8928, a+952, 594632, 6012024)
	b = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if oa != 7 {
		goto bH
	}
	El = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(El) == 0 {
		goto b
	}
bH:
	g7 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	Em = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g7
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = xo
	Fn10157(m, a+11168, a+936, 884168, 6012096)
	b = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = xp
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = xq
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = xr
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = xs
	Fn10157(m, a+11168, a+920, 664648, 6012168)
	b = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = g8
	Fn10157(m, a+11168, a+904, 594632, 6012240)
	b = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ha
	Fn10157(m, a+8880, a+888, 183536, 6012312)
	b = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = xt
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = xu
	Fn10157(m, a+11168, a+872, 593888, 6012384)
	b = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = hd
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = xv
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = xw
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hc
	Fn9887(m, a+11168, a+856, a+840)
	b = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = xx
	xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = xy
	Fn10157(m, a+11168, a+824, 664648, 6012456)
	b = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = he
	Fn10157(m, a+11168, a+808, 3152, 6012528)
	b = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hg
	Fn10157(m, a+11168, a+792, 139696, 6012600)
	b = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hi
	ok = Fn10129(m, a+776, 594400, 9)
	b = m.M
	if ok == 0 {
		goto b
	}
	b8 = 0
	En = *(*float64)(unsafe.Add(b, uint32(l2)))
	xz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if xz == 7 {
		goto bI
	}
	ah = b8
bJ:
	if ah == 0 {
		ai = b8
		goto bK
	}
	ol = int32(*(*uint16)(unsafe.Add(b, uint32(d+ah)+6)))
	ai = ol
bK:
	if ai == 0 {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d+6012672+ai<<2&28)))
	if int32(uint32(aF)>>16) != ai {
		goto ai
	}
	om = *(*int32)(unsafe.Add(b, uint32(d+ah)+12))
	b9 = d + om
	ca = aF & 65535
	cb = ca << 3
	xA = int64(*(*uint8)(unsafe.Add(b, uint32(b9+ca+cb&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = xA
	Eo = *(*float64)(unsafe.Add(b, uint32(b9+cb+aF&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = Eo
bL:
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = xD
	xE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = xE
	xF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = xF
	xG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = xG
	Fn10157(m, a+11168, a+744, 664648, 6012744)
	b = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hk
	Fn10157(m, a+11168, a+728, 594632, 6012816)
	b = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = hn
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hn
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hm
	Fn10157(m, a+8848, a+712, 183536, 6012888)
	b = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	xH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = xH
	xI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = xI
	Fn10157(m, a+8832, a+696, 593888, 6012960)
	b = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = xJ
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = xK
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = xL
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = xM
	Fn10157(m, a+8800, a+680, 664648, 6013032)
	b = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = xN
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = xO
	Fn10157(m, a+8784, a+664, 3152, 6013104)
	b = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = xP
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = xQ
	Fn10157(m, a+8768, a+648, 594416, 6013176)
	b = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = xR
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = xS
	Fn10157(m, a+8752, a+632, 183536, 6013248)
	b = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = xT
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = xU
	Fn10157(m, a+8736, a+616, 593888, 6013320)
	b = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = xV
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = xW
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = xX
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = xY
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = xZ
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x0
	Fn9901(m, a+11168, a+600, a+584, a+568)
	b = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	goto b
f:
	jC = *(*float64)(unsafe.Add(b, uint32(e)+8))
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if a8 != 7 {
		goto bM
	}
	if base.I32_trunc_sat_f64_u(jC) == 0 {
		goto bN
	}
bM:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a8
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = wJ
	Fn10157(m, a+11168, a+2568, 142488, 6023400)
	b = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gE
	Fn10157(m, a+11168, a+2552, 268120, 6023472)
	b = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gG
	Fn10157(m, a+11168, a+2536, 111736, 6023544)
	b = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = gI
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = wK
	if gI&4294967167 != 67 {
		goto bO
	}
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = wL
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = wM
bP:
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = wP
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = wQ
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = wR
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = wS
	Fn10157(m, a+11168, a+2504, 268120, 6023616)
	b = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = gJ
	Fn10157(m, a+11168, a+2488, 111736, 6023688)
	b = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = gL
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = wT
	if gL&4294967167 != 67 {
		goto bQ
	}
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = wV
bR:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = gN
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = wY
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = wZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = gM
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = 4695840095796723712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = 4695846211830153216
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = 0
	b4 = a + 11168
	Fn10143(m, b4, 5, a+7448)
	b = m.M
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = gP
	nS = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gO
	Fn6688(m, b4, nS, a+2456)
	b = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	Fn6692(m, a+11168, i)
	b = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
bN:
	nV = *(*int32)(unsafe.Add(b, uint32(e)))
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = w0
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = w1
	Fn6696(m, a+11168, nV, a+2440)
	b = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if 1 < uint64(gQ+-1) {
		goto bS
	}
	jD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	jE = float64(0)
	if base.F64_gt(jD, jE)|base.F64_lt(jD, jE) == 1 {
		goto aj
	}
ak:
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = xf
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = xg
	Fn10157(m, a+11168, a+2328, 268120, 6023760)
	b = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gX
	Fn10157(m, a+11168, a+2312, 111736, 6023832)
	b = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gZ
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = xh
	if gZ&4294967167 != 67 {
		goto bT
	}
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = xj
bU:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = g0
	g2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = 4695847036463874048
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = 4695845662074339328
	b7 = a + 11168
	Fn10143(m, b7, 3, a+7336)
	b = m.M
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = g4
	n5 = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = g3
	Fn6688(m, b7, n5, a+2280)
	b = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto b
al:
	Fn10017(m, 42, 97192)
	b = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = eJ
	mh = *(*int32)(unsafe.Add(b, uint32(e)))
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = uk
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ul
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = um
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = un
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = eI
	Fn6693(m, a+11168, mh, a+3832, a+3816, a+3800)
	b = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if 1 < uint64(eK+-1) {
		goto bV
	}
	jt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	ju = float64(0)
	if base.F64_gt(jt, ju)|base.F64_lt(jt, ju) == 1 {
		goto an
	}
	goto f
ao:
	ui = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = uj
	Fn9162(m, a+11168, a+3848, 624552, 6019872)
	b = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto am
c:
	js = *(*float64)(unsafe.Add(b, uint32(e)+8))
	aZ = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if aZ != 7 {
		goto bW
	}
	if base.I32_trunc_sat_f64_u(js) == 0 {
		goto b
	}
bW:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = js
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aZ
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t1
	Fn10157(m, a+11168, a+552, 142488, 6015624)
	b = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ew
	Fn10157(m, a+11168, a+536, 268120, 6015696)
	b = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ey
	Fn10157(m, a+11168, a+520, 111736, 6015768)
	b = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = eA
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = t2
	if eA&4294967167 != 67 {
		goto bX
	}
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = t3
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = t4
bY:
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = t7
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ua
	Fn10157(m, a+11168, a+488, 664648, 6015840)
	b = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eB
	Fn10157(m, a+11168, a+472, 111736, 6015912)
	b = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = eD
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = ub
	if eD&4294967167 != 67 {
		goto bZ
	}
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = uc
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = ud
b0:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = eF
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = uh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = eE
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = 4695840095796723712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = 4695842569697886208
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = 4672774884466622464
	bK = a + 11168
	Fn10143(m, bK, 5, a+7800)
	b = m.M
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eH
	md = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eG
	Fn6688(m, bK, md, a+440)
	b = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	Fn6692(m, a+11168, i)
	b = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto b
b1:
	eu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = eu
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = tZ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = t0
	ev = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eu
	l5 = Fn10130(m, a+1064, a+1048)
	b = m.M
	if l5 != 0 {
		goto e
	}
	goto c
b2:
	dF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = dF
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = st
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = su
	dG = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dF
	k8 = Fn10130(m, a+2056, a+2040)
	b = m.M
	if k8 == 0 {
		goto c
	}
	k9 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if k9 != 7 {
		goto b3
	}
	DW = *(*float64)(unsafe.Add(b, uint32(e)+8))
	if base.I32_trunc_sat_f64_u(DW) == 0 {
		goto b
	}
b3:
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = sw
	Fn10157(m, a+11168, a+2024, 664648, 6013392)
	b = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dH
	Fn10157(m, a+11168, a+2008, 3152, 6013464)
	b = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dJ
	Fn10157(m, a+11168, a+1992, 594632, 6013536)
	b = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dL
	Fn10157(m, a+11168, a+1976, 139696, 6013608)
	b = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dN
	le = Fn10129(m, a+1960, 594888, 5)
	b = m.M
	if le == 0 {
		goto b4
	}
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = sy
	Fn10157(m, a+11168, a+1944, 664648, 6013680)
	b = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dQ
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = J
	lg = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dQ
	aa = a + 1928
	dR = *(*int64)(unsafe.Add(b, uint32(aa)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto ap
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto ap
	case 3:
		goto b5
	}
	dT = *(*int64)(unsafe.Add(b, uint32(aa)))
	if 18444492273895866367 < uint64(dT) {
		goto b6
	}
	dU = dT
b7:
	aW = dU
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = aW
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = sA
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = sB
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = sD
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = sE
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = sF
	Fn9927(m, a+11168, 2, jV+7349, a+1912, lg, a+1896, a+1880, 1, a+7976)
	b = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dV
	Fn9115(m, a+11168, a+1864)
	b = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dX
	Fn10116(m, a+1848)
	b = m.M
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ap
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = sH
	lj = Fn9956(m, a+1832, a+1816, 0)
	b = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 0 {
		goto b8
	}
b9:
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = sJ
	Fn9957(m, a+8816, a+1800)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = sL
	lm = Fn9958(m, a+1784)
	b = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		goto ca
	}
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = sN
	Fn9477(m, a+11168, a+1768)
	b = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = sP
ca:
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = sR
	dZ = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	DY = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = DY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dZ
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = sS
	Fn10157(m, a+11168, a+1752, 884168, 6013752)
	b = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = sT
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = sV
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = sW
	Fn10157(m, a+11168, a+1736, 183536, 6013824)
	b = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d0
	Fn10157(m, a+11168, a+1720, 593888, 6013896)
	b = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = d3
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = sX
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = sY
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d2
	Fn9887(m, a+11168, a+1704, a+1688)
	b = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aq
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = s0
	lt = Fn9956(m, a+1672, a+1656, 0)
	b = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if lt == 0 {
		goto b9
	}
b8:
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if s1 != 0 {
		goto cb
	}
	DZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	if base.I32_trunc_sat_f64_u(DZ) == 0 {
		goto cc
	}
cb:
	Fn10117(m)
	b = m.M
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = s3
	Fn9116(m, a+11168, a+1640)
	b = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
cc:
	s4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = s5
	Fn10155(m, a+11168, a+1624, 624552, 6013968, 1)
	b = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = ar
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = d4
	if ar == 0 {
		goto al
	}
	if ar != 7 {
		goto cd
	}
	D0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(D0) == 0 {
		goto al
	}
cd:
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = s6
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = s7
	Fn10157(m, a+11168, a+1608, 664648, 6014040)
	b = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d5
	Fn10157(m, a+11168, a+1592, 3152, 6014112)
	b = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d7
	Fn10157(m, a+11168, a+1576, 594632, 6014184)
	b = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d9
	Fn10157(m, a+11168, a+1560, 594416, 6014256)
	b = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eb
	Fn10157(m, a+11168, a+1544, 183536, 6014328)
	b = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ed
	Fn10157(m, a+11168, a+1528, 593888, 6014400)
	b = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ef
	s8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = s8
	s9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = s9
	Fn10155(m, a+11168, a+1512, 624552, 6014472, 1)
	b = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ta
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = td
	Fn10157(m, a+8720, a+1496, 664648, 6014544)
	b = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = te
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = tf
	Fn10157(m, a+8704, a+1480, 3152, 6014616)
	b = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = tg
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = th
	Fn10157(m, a+8688, a+1464, 3152, 6014688)
	b = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = tj
	Fn10157(m, a+8672, a+1448, 183536, 6014760)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = tk
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = tl
	Fn10157(m, a+8656, a+1432, 593888, 6014832)
	b = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = tm
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = to
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = tp
	Fn9900(m, a+11168, a+1416, a+1400)
	b = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if aX == 0 {
		goto ar
	}
	jr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if aX != 7 {
		goto ce
	}
	if base.I32_trunc_sat_f64_u(jr) == 0 {
		goto ar
	}
ce:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = aX
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = jr
cf:
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = tC
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = tD
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = tE
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = tG
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = tH
	Fn9901(m, a+11168, a+1304, a+1288, a+1272)
	b = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto b
cg:
	if p != 195 {
		goto ch
	}
	k4 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	bI = k4
ci:
	switch bI&65535 + -84 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
		goto c
	}
cl:
	if p != 195 {
		goto cm
	}
	k0 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	bH = k0
cn:
	switch bH&65535 + -76 {
	case 0:
		goto co
	default:
		goto c
	case 4:
		goto cp
	}
cq:
	if p != 195 {
		goto cr
	}
	kX = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	bF = kX
cs:
	bG = bF & 65535
	if bG == 83 {
		goto b2
	}
	if bG != 76 {
		goto c
	}
	dv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = dv
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = sj
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = sk
	dw = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dv
	kZ = Fn10130(m, a+1128, a+1112)
	b = m.M
	if kZ != 0 {
		goto e
	}
	goto c
ct:
	if p != 195 {
		goto cu
	}
	kU = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	bE = kU
cv:
	if bE != 74 {
		goto c
	}
	dt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = dt
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = si
	du = 4681907428046929920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dt
	kW = Fn10130(m, a+1096, a+1080)
	b = m.M
	if kW != 0 {
		goto e
	}
	goto c
cw:
	if p != 195 {
		goto cx
	}
	kR = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	bC = kR
cy:
	bD = bC & 65535
	if bD == 80 {
		goto b1
	}
	if bD != 67 {
		goto c
	}
	dr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = dr
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = sg
	ds = 4693393338827538432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dr
	kT = Fn10130(m, a+1032, a+1016)
	b = m.M
	if kT != 0 {
		goto e
	}
	goto c
cz:
	if p != 195 {
		goto cA
	}
	kO = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	bB = kO
cB:
	if bB != 66 {
		goto c
	}
	dp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = dp
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = se
	dq = 4681477519000469504
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dp
	kQ = Fn10130(m, a+1000, a+984)
	b = m.M
	if kQ != 0 {
		goto e
	}
	goto c
as:
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r4
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = r5
	Fn10157(m, a+11168, a+328, 268120, 6011592)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = di
	Fn10157(m, a+11168, a+312, 111736, 6011664)
	b = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = dk
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = r6
	if dk&4294967167 != 67 {
		goto cC
	}
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = r8
cD:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dm
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = sc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dl
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = 4695840095796723712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = 4695841951222595584
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = 0
	bA = a + 11168
	Fn10143(m, bA, 5, a+8192)
	b = m.M
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = do
	kL = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dn
	Fn6688(m, bA, kL, a+280)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	Fn6692(m, a+11168, i)
	b = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto b
cE:
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = r1
	Fn9072(m, a+11168, a+344)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto as
at:
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = rM
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = rO
	Fn10157(m, a+8912, a+168, 622144, 6010944)
	b = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = rQ
	Fn10157(m, a+8896, a+152, 111736, 6011016)
	b = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if rR&4294967167 != 67 {
		goto cF
	}
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rS
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rT
cG:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dh
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = rX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = dg
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = 4695840095796723712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = 4695840301955153920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = aU
	Fn10143(m, a+8864, 5, a+8272)
	b = m.M
	kE = *(*int32)(unsafe.Add(b, uint32(e)))
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = rZ
	Fn6688(m, a+11168, kE, a+120)
	b = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	Fn6692(m, a+11168, i)
	b = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
cH:
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = rK
	Fn9072(m, a+11168, a+184)
	b = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto at
bx:
	if N != 195 {
		goto cI
	}
	ku = int32(*(*uint8)(unsafe.Add(b, uint32(l)+4)))
	bv = ku
cJ:
	if bv != 115 {
		goto d
	}
	dc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = dc
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = rD
	dd = 4688349878990929920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dc
	kw = Fn10130(m, a+3896, a+3880)
	b = m.M
	if kw == 0 {
		goto d
	}
	jp = *(*float64)(unsafe.Add(b, uint32(e)+8))
	aT = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if aT != 7 {
		goto cK
	}
	if base.I32_trunc_sat_f64_u(jp) == 0 {
		goto f
	}
cK:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = aT
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = rE
	Fn10157(m, a+11168, a+3864, 142488, 6019800)
	b = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = de
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = rG
	bw = 0
	DU = *(*float64)(unsafe.Add(b, uint32(l2)))
	rH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if rH == 7 {
		goto cL
	}
	Y = bw
cM:
	if Y == 0 {
		Z = bw
		goto cN
	}
	ky = int32(*(*uint16)(unsafe.Add(b, uint32(d+Y)+6)))
	Z = ky
cN:
	if Z == 0 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(b, uint32(d+6019872+Z<<2&28)))
	if int32(uint32(ay)>>16) != Z {
		goto ao
	}
	kz = *(*int32)(unsafe.Add(b, uint32(d+Y)+12))
	bx = d + kz
	by = ay & 65535
	bz = by << 3
	rI = int64(*(*uint8)(unsafe.Add(b, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rI
	DV = *(*float64)(unsafe.Add(b, uint32(bx+bz+ay&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = DV
	goto am
bz:
	if N != 195 {
		goto cO
	}
	kn = int32(*(*uint8)(unsafe.Add(b, uint32(l)+4)))
	bu = kn
cP:
	if bu != 105 {
		goto d
	}
	c5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = c5
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ry
	c6 = 4693956494939389952
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c5
	kp = Fn10130(m, a+2264, a+2248)
	b = m.M
	if kp == 0 {
		goto d
	}
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = rA
	Fn10157(m, a+11168, a+2232, 664648, 6011736)
	b = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c7
	Fn10157(m, a+11168, a+2216, 3152, 6011808)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c9
	Fn10157(m, a+11168, a+2200, 139696, 6011880)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = db
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = rB
	p = base.I32_wrap_i64(db)
	if p|128 != 195 {
		goto c
	}
	DT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	g = d + base.I32_trunc_sat_f64_u(DT)
	kt = *(*int32)(unsafe.Add(b, uint32(g)))
	switch kt + -7 {
	case 0:
		goto ct
	default:
		goto c
	case 2:
		goto cl
	case 3:
		goto cq
	case 5:
		goto cw
	case 8:
		goto cg
	case 9:
		goto cz
	}
bA:
	if N != 195 {
		goto cQ
	}
	kh = int32(*(*uint8)(unsafe.Add(b, uint32(l)+4)))
	bt = kh
cR:
	if bt != 112 {
		goto d
	}
	cY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = cY
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = rr
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = rs
	cZ = 4693593930980130816
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cY
	kj = Fn10130(m, a+424, a+408)
	b = m.M
	if kj == 0 {
		goto d
	}
	jo = *(*float64)(unsafe.Add(b, uint32(e)+8))
	aS = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if aS != 7 {
		goto cS
	}
	if base.I32_trunc_sat_f64_u(jo) == 0 {
		goto b
	}
cS:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aS
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = rt
	Fn10157(m, a+11168, a+392, 142488, 6011376)
	b = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c0
	Fn10157(m, a+11168, a+376, 268120, 6011448)
	b = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c2
	Fn10157(m, a+11168, a+360, 111736, 6011520)
	b = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c4
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ru
	if c4&4294967167 != 67 {
		goto cE
	}
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rw
	goto as
by:
	if N != 195 {
		goto cT
	}
	kb = int32(*(*uint8)(unsafe.Add(b, uint32(l)+4)))
	bs = kb
cU:
	if bs != 116 {
		goto d
	}
	cU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = cU
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = rk
	cV = 4693591388359491584
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cU
	kd = Fn10130(m, a+264, a+248)
	b = m.M
	if kd == 0 {
		goto d
	}
	jn = *(*float64)(unsafe.Add(b, uint32(e)+8))
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if aR != 7 {
		goto cV
	}
	if base.I32_trunc_sat_f64_u(jn) == 0 {
		goto b
	}
cV:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aR
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = rl
	Fn10157(m, a+11168, a+232, 142488, 6010728)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cW
	Fn10157(m, a+8960, a+216, 268120, 6010800)
	b = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = rn
	Fn10157(m, a+8944, a+200, 111736, 6010872)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if ro&4294967167 != 67 {
		goto cH
	}
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rq
	goto at
cT:
	kc = int32(*(*uint16)(unsafe.Add(b, uint32(l)+4)))
	bs = kc
	goto cU
cQ:
	ki = int32(*(*uint16)(unsafe.Add(b, uint32(l)+4)))
	bt = ki
	goto cR
cO:
	ko = int32(*(*uint16)(unsafe.Add(b, uint32(l)+4)))
	bu = ko
	goto cP
cI:
	kv = int32(*(*uint16)(unsafe.Add(b, uint32(l)+4)))
	bv = kv
	goto cJ
cL:
	Y = base.I32_trunc_sat_f64_u(DU)
	goto cM
cF:
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = rU
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = rV
	Fn9072(m, a+11168, a+136)
	b = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto cG
cC:
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = sa
	Fn9072(m, a+11168, a+296)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto cD
cA:
	kP = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	bB = kP
	goto cB
cx:
	kS = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	bC = kS
	goto cy
cu:
	kV = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	bE = kV
	goto cv
cr:
	kY = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	bF = kY
	goto cs
cm:
	k1 = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	bH = k1
	goto cn
cp:
	dz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = dz
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = so
	dA = 4693366194634227712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dz
	k3 = Fn10130(m, a+2120, a+2104)
	b = m.M
	if k3 != 0 {
		goto e
	}
	goto c
co:
	dx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = dx
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = sm
	dy = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dx
	k2 = Fn10130(m, a+2088, a+2072)
	b = m.M
	if k2 != 0 {
		goto e
	}
	goto c
ch:
	k5 = int32(*(*uint16)(unsafe.Add(b, uint32(g)+4)))
	bI = k5
	goto ci
ck:
	dD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = dD
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = sr
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ss
	dE = 4681728207651602432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = dD
	k7 = Fn10130(m, a+2184, a+2168)
	b = m.M
	if k7 == 0 {
		goto c
	}
	goto e
cj:
	dB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = dB
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = sp
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = sq
	dC = 4681729856919044096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dB
	k6 = Fn10130(m, a+2152, a+2136)
	b = m.M
	if k6 != 0 {
		goto e
	}
	goto c
b4:
	eh = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	D1 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = D1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = eh
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = tI
	Fn10157(m, a+11168, a+1256, 142488, 6015264)
	b = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ei
	Fn10157(m, a+11168, a+1240, 268120, 6015336)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ek
	Fn10157(m, a+11168, a+1224, 111736, 6015408)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = em
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = tJ
	if em&4294967167 != 67 {
		goto cW
	}
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = tK
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = tL
cX:
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = tR
	Fn10157(m, a+11168, a+1192, 664648, 6015480)
	b = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = en
	Fn10157(m, a+11168, a+1176, 111736, 6015552)
	b = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ep
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = tS
	if ep&4294967167 != 67 {
		goto cY
	}
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = tT
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = tU
cZ:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = er
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = tX
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = tY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = eq
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = 4695840095796723712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = 4695842294819979264
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = 4672774884466622464
	bJ = a + 11168
	Fn10143(m, bJ, 5, a+7880)
	b = m.M
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = et
	lX = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = es
	Fn6688(m, bJ, lX, a+1144)
	b = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	Fn6692(m, a+11168, i)
	b = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto b
au:
	aW = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jq)) | -2251799813685248
	goto aq
ap:
	DX = *(*float64)(unsafe.Add(b, uint32(aa)))
	jq = DX
	goto au
b5:
	av = *(*float64)(unsafe.Add(b, uint32(aa)))
	if base.F64_ge(av, float64(0)) == 0 {
		goto c0
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		jq = av
		goto au
	}
c0:
	sz = Fn9997(m, av)
	b = m.M
	aW = sz
	goto aq
b6:
	dU = 9221120237041090560
	goto b7
ar:
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = tq
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = tr
	Fn10157(m, a+8624, a+1384, 664648, 6014904)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ts
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = tt
	Fn10157(m, a+8608, a+1368, 3152, 6014976)
	b = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = tu
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = tv
	Fn10157(m, a+8592, a+1352, 3152, 6015048)
	b = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = tx
	Fn10157(m, a+8576, a+1336, 183536, 6015120)
	b = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = tz
	Fn10157(m, a+8560, a+1320, 593888, 6015192)
	b = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = tA
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = tB
	goto cf
cW:
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = tN
	Fn9072(m, a+11168, a+1208)
	b = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto cX
cY:
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = tV
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = tW
	Fn9072(m, a+11168, a+1160)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto cZ
bX:
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t6
	Fn9072(m, a+11168, a+504)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto bY
bZ:
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = uf
	Fn9072(m, a+11168, a+456)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto b0
an:
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = uq
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ur
	Fn10157(m, a+11168, a+3768, 268120, 6020160)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = eL
	eN = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	D2 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = D2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = eN
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = us
	Fn10157(m, a+11168, a+3752, 884168, 6020232)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = eO
	bL = 0
	D3 = *(*float64)(unsafe.Add(b, uint32(l2)))
	ut = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if ut == 7 {
		goto c1
	}
	ab = bL
c2:
	if ab == 0 {
		ac = bL
		goto c3
	}
	mm = int32(*(*uint16)(unsafe.Add(b, uint32(d+ab)+6)))
	ac = mm
c3:
	if ac == 0 {
		goto av
	}
	az = *(*int32)(unsafe.Add(b, uint32(d+6020304+ac<<2&28)))
	if int32(uint32(az)>>16) != ac {
		goto av
	}
	mn = *(*int32)(unsafe.Add(b, uint32(d+ab)+12))
	bM = d + mn
	bN = az & 65535
	bO = bN << 3
	uu = int64(*(*uint8)(unsafe.Add(b, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = uu
	D4 = *(*float64)(unsafe.Add(b, uint32(bM+bO+az&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = D4
c4:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = eR
	mp = *(*int32)(unsafe.Add(b, uint32(e)))
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ux
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = uy
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = uz
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = uA
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = eQ
	Fn6694(m, a+11168, mp, a+3720, a+3704, a+3688)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if 1 < uint64(eS+-1) {
		goto c5
	}
	jv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	jw = float64(0)
	if base.F64_gt(jv, jw)|base.F64_lt(jv, jw) != 1 {
		goto f
	}
c6:
	eT = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	D5 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = D5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = eT
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = uD
	Fn10157(m, a+11168, a+3656, 142488, 6020376)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = eU
	Fn10157(m, a+11168, a+3640, 268120, 6020448)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = eW
	Fn10157(m, a+11168, a+3624, 111736, 6020520)
	b = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = eY
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = uE
	if eY&4294967167 != 67 {
		goto c7
	}
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = uG
c8:
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = uL
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = uM
	Fn10157(m, a+11168, a+3592, 268120, 6020592)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = eZ
	Fn10157(m, a+11168, a+3576, 111736, 6020664)
	b = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = e1
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = uN
	if e1&4294967167 != 67 {
		goto c9
	}
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = uO
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = uP
da:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = e3
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = uS
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = uT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = e2
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = 4695845112318525440
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = 4695845318476955648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = 0
	bP = a + 11168
	Fn10143(m, bP, 5, a+7720)
	b = m.M
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = e5
	mz = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = e4
	Fn6688(m, bP, mz, a+3544)
	b = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	e6 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	D6 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = D6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = e6
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = uU
	Fn10157(m, a+11168, a+3528, 142488, 6020736)
	b = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = e7
	Fn10157(m, a+11168, a+3512, 268120, 6020808)
	b = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = e9
	Fn10157(m, a+11168, a+3496, 244576, 6020880)
	b = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = fb
	fd = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	D7 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = D7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = fd
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = uV
	Fn10157(m, a+11168, a+3480, 142488, 6020952)
	b = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = fe
	Fn10157(m, a+11168, a+3464, 268120, 6021024)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = fg
	Fn10157(m, a+11168, a+3448, 244576, 6021096)
	b = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = fi
	Fn10157(m, a+11168, a+3432, 128040, 6021168)
	b = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = fk
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = uW
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = uX
	Fn10157(m, a+11168, a+3416, 268120, 6021240)
	b = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = fm
	Fn10157(m, a+11168, a+3400, 244576, 6021312)
	b = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = fo
	Fn10157(m, a+11168, a+3384, 128040, 6021384)
	b = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = uY
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = uZ
	O = Fn10049(m, jW, 72)
	b = m.M
	ad = d + O
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ad)+4)) = O + 16
	bQ = 0
	*(*int32)(unsafe.Add(b, uint32(ad))) = bQ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = u0
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = u1
	Fn10109(m, O, bQ, a+3368)
	b = m.M
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = u2
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = u3
	Fn10109(m, O, 1, a+3352)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ad))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = base.F64_convert_i32_u(O)
	fq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = fq
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = u4
	Fn8761(m, a+11168, a+3336)
	b = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = fs
	mM = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = fs
	Fn3492(m, a+11168, mM, a+3320)
	b = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = u5
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = u6
	mO = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if mO == 0 {
		goto db
	}
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = u7
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = u8
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = va
	Fn9166(m, a+11168, a+3304, 128040, a+3288, 6021456, 1)
	b = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = vb
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = vc
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ve
	Fn10157(m, a+11168, a+3272, 268120, 6021528)
	b = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ft
	Fn10157(m, a+11168, a+3256, 143416, 6021600)
	b = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = a2
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fv
	fw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = fv
	fx = a2 & 4294967295
	if fx == 72 {
		goto dc
	}
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = vf
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = vg
	Fn9115(m, a+11168, a+3240)
	b = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fy
	Fn10116(m, a+3224)
	b = m.M
dc:
	D8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	bR = base.I32_trunc_sat_f64_u(D8)
	aA = d + bR
	k = 0
dd:
	if fx != 72 {
		goto de
	}
	bS = *(*int32)(unsafe.Add(b, uint32(aA)))
	if bS <= k {
		goto x
	}
	if uint32(bS) <= uint32(k) {
		goto y
	}
	mT = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(mT) <= uint32(k) {
		goto y
	}
	mU = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+mU+k<<3)))
	if y == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(y) {
		goto df
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = y
z:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = fX
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = vN
	if base.I32_wrap_i64(fX) != 0 {
		goto dg
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = base.F64_convert_i32_u(bR)
	fY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = fY
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = vO
	Fn9424(m, a+11168, a+2920, k)
	b = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = vP
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = vQ
dg:
	ag = k + 1
	P = a + 8896
A:
	fZ = *(*int64)(unsafe.Add(b, uint32(P)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = fZ
	a3 = *(*int64)(unsafe.Add(b, uint32(P)+8))
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = a3
	jB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	q = base.I32_wrap_i64(a3)
	if uint32(q+-80) < 12 {
		a6 = a4
		goto aw
	}
	f0 = 0
	if q == 72 {
		as = f0
		goto ax
	}
	if q == 195 {
		as = f0
		goto ax
	}
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = vR
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = vS
	Fn9115(m, a+11168, a+2904)
	b = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = f1
	Fn10116(m, a+2888)
	b = m.M
	Eg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	bZ = base.I32_trunc_sat_f64_u(Eg)
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	f3 = a5 & 4294967295
	if f3 != 0 {
		goto ay
	}
	if bZ != 0 {
		goto ay
	}
	as = a5
ax:
	if q != 72 {
		a6 = as
		goto aw
	}
	b0 = base.I32_trunc_sat_f64_u(jB)
	aD = d + b0
	nm = *(*int32)(unsafe.Add(b, uint32(aD)))
	if nm == 0 {
		goto B
	}
	nn = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	if nn == 0 {
		goto B
	}
	no = *(*int32)(unsafe.Add(b, uint32(aD)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+no)))
	if A == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(A) {
		goto dh
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = A
C:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = gb
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = v7
	if base.I32_wrap_i64(gb) != 0 {
		goto di
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = base.F64_convert_i32_u(b0)
	gc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = gc
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = v8
	Fn9424(m, a+11168, a+2872, 0)
	b = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = wa
di:
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = wb
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = wc
	a7 = as
az:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = gd
	if q != 72 {
		goto dj
	}
	b1 = base.I32_trunc_sat_f64_u(jB)
	aE = d + b1
	nu = *(*int32)(unsafe.Add(b, uint32(aE)))
	if uint32(nu) < 2 {
		goto D
	}
	nv = *(*int32)(unsafe.Add(b, uint32(aE)+8))
	if uint32(nv) <= 1 {
		goto D
	}
	nw = *(*int32)(unsafe.Add(b, uint32(aE)+4))
	B = *(*int64)(unsafe.Add(b, uint32(d+nw)+8))
	if B == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(B) {
		goto dk
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = B
E:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = gk
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = wl
	if base.I32_wrap_i64(gk) != 0 {
		goto dl
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = base.F64_convert_i32_u(b1)
	gl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gl
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = wm
	Fn9424(m, a+11168, a+2696, 1)
	b = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = wn
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = wo
dl:
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = wp
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = wq
aA:
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ws
	b2 = 0
	gm = a7
dm:
	if gm != 0 {
		goto dn
	}
	if b2 == 0 {
		goto do
	}
dn:
	Fn10117(m)
	b = m.M
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = wu
	Fn9116(m, a+11168, a+2680)
	b = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
do:
	gn = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	Eh = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = Eh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gn
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = wv
	Fn10157(m, a+11168, a+2664, 142488, 6021672)
	b = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gp
	Fn10157(m, a+11168, a+2648, 268120, 6021744)
	b = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gr
	Fn10157(m, a+11168, a+2632, 143416, 6021816)
	b = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gt
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ww
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = wx
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = wy
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = wz
	Fn9901(m, a+11168, a+2616, a+2600, a+2584)
	b = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	k = ag
	goto dd
bV:
	if eK == 0 {
		goto f
	}
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = up
	mj = Fn10003(m, a+3784)
	b = m.M
	if mj == 0 {
		goto f
	}
	goto an
c1:
	ab = base.I32_trunc_sat_f64_u(D3)
	goto c2
av:
	uv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = uw
	Fn9162(m, a+11168, a+3736, 693408, 6020304)
	b = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto c4
c5:
	if eS == 0 {
		goto f
	}
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = uB
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = uC
	mr = Fn10003(m, a+3672)
	b = m.M
	if mr == 0 {
		goto f
	}
	goto c6
c7:
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = uI
	Fn9072(m, a+11168, a+3608)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto c8
c9:
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = uR
	Fn9072(m, a+11168, a+3560)
	b = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto da
db:
	Fn10017(m, 42, 96824)
	b = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = fW
	goto z
x:
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if vl != 0 {
		goto dp
	}
	Ea = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if base.I32_trunc_sat_f64_u(Ea) == 0 {
		goto dq
	}
dp:
	Fn10117(m)
	b = m.M
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = vm
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = vn
	Fn9116(m, a+11168, a+3176)
	b = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
dq:
	fC = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	Eb = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Eb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = fC
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fC
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = vo
	Fn10157(m, a+11168, a+3160, 142488, 6022320)
	b = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = fD
	Fn10157(m, a+11168, a+3144, 268120, 6022392)
	b = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fF
	bU = 0
	Ec = *(*float64)(unsafe.Add(b, uint32(l2)))
	vp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if vp == 7 {
		goto dr
	}
	ae = bU
ds:
	if ae == 0 {
		af = bU
		goto dt
	}
	m3 = int32(*(*uint16)(unsafe.Add(b, uint32(d+ae)+6)))
	af = m3
dt:
	if af == 0 {
		goto aB
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d+6022464+af<<2&28)))
	if int32(uint32(aC)>>16) != af {
		goto aB
	}
	m4 = *(*int32)(unsafe.Add(b, uint32(d+ae)+12))
	bV = d + m4
	bW = aC & 65535
	bX = bW << 3
	vq = int64(*(*uint8)(unsafe.Add(b, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = vq
	Ed = *(*float64)(unsafe.Add(b, uint32(bV+bX+aC&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = Ed
du:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = fI
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = vt
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = vu
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fH
	Fn6695(m, a+11168, a+3112, a+3096)
	b = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	fJ = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = fJ
	Ee = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_add(h, float64(1))
	if fJ == 0 {
		goto dv
	}
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = vw
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = vx
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = vy
	Fn9166(m, a+11168, a+3080, 596760, a+3064, 6022536, 1)
	b = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = vz
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = vA
	fK = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	Ef = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Ef
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = fK
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = vB
	Fn10157(m, a+11168, a+3048, 884168, 6022608)
	b = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = fL
	Fn9908(m, a+11168, a+3032)
	b = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = *(*int32)(unsafe.Add(b, uint32(e)))
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = vD
	Fn6696(m, a+11168, na, a+3016)
	b = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if 1 < uint64(fN+-1) {
		goto dw
	}
	jz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	jA = float64(0)
	if base.F64_gt(jz, jA)|base.F64_lt(jz, jA) != 1 {
		goto F
	}
	goto b
de:
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = vh
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = vi
	Fn9207(m, a+8448, a+3208)
	b = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	D9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	aB = d + base.I32_trunc_sat_f64_u(D9)
	mW = *(*int32)(unsafe.Add(b, uint32(aB)))
	if uint32(mW) < 3 {
		goto G
	}
	mX = *(*int32)(unsafe.Add(b, uint32(aB)+8))
	if uint32(mX) <= 2 {
		goto G
	}
	mY = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+mY)+16))
	if z == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(z) {
		goto dx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = z
H:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	if 1 < uint64(fB+-1) {
		goto dy
	}
	jx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[379])))
	jy = float64(0)
	if base.F64_gt(jx, jy)|base.F64_lt(jx, jy) != 1 {
		ag = k
		P = a + 8448
		goto A
	}
	goto x
df:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto z
G:
	fA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = fA
	goto H
dx:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto H
dy:
	bT = a + 8448
	if fB == 0 {
		ag = k
		P = bT
		goto A
	}
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = vk
	mZ = Fn10003(m, a+3192)
	b = m.M
	if mZ == 0 {
		ag = k
		P = bT
		goto A
	}
	goto x
dr:
	ae = base.I32_trunc_sat_f64_u(Ec)
	goto ds
aB:
	vr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = vs
	Fn9162(m, a+11168, a+3128, 693408, 6022464)
	b = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto du
dv:
	Fn10017(m, 42, 96824)
	b = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = vG
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = vH
	Fn10157(m, a+11168, a+2984, 268120, 6023256)
	b = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = fO
	Fn10157(m, a+11168, a+2968, 111736, 6023328)
	b = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = fQ
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = vI
	if fQ&4294967167 != 67 {
		goto dz
	}
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = vJ
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = vK
dA:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = fR
	fT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = 4695845455915909120
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = 4695845662074339328
	bY = a + 11168
	Fn10143(m, bY, 3, a+7528)
	b = m.M
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fV
	ng = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fU
	Fn6688(m, bY, ng, a+2936)
	b = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	Fn6692(m, a+11168, i)
	b = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	goto b
dw:
	if fN == 0 {
		goto F
	}
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = vE
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = vF
	nc = Fn10003(m, a+3000)
	b = m.M
	if nc != 0 {
		goto b
	}
	goto F
dz:
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = vM
	Fn9072(m, a+11168, a+2952)
	b = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto dA
B:
	ga = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = ga
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = ga
	goto C
ay:
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = v1
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = v2
	Fn9207(m, a+11168, a+2856)
	b = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = f8
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = v4
	Fn9207(m, a+11168, a+2840)
	b = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = v6
	b2 = base.B2i32(f3 == 0) | base.B2i32(bZ != 0)
	gm = a5
	goto dm
aw:
	if q&-129 != 67 {
		goto dB
	}
	f4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = f5
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = vT
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = vU
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = f5
	Fn9060(m, a+11168, a+2792, a+2776)
	b = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = vV
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = vW
	a7 = a6
	goto az
dh:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto C
dB:
	f6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = f6
	f7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = f7
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = vY
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = f6
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = f7
	Fn9878(m, a+11168, a+2824, a+2808)
	b = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = v0
	a7 = a6
	goto az
D:
	gj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = gj
	goto E
dj:
	if q&-129 != 67 {
		goto dC
	}
	gf = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = gf
	gg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = gg
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = wd
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = we
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gg
	Fn9060(m, a+11168, a+2728, a+2712)
	b = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = wf
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = wg
	goto aA
dk:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto E
dC:
	gh = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = gh
	gi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = gi
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = wh
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = wi
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gi
	Fn9878(m, a+11168, a+2760, a+2744)
	b = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = wj
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = wk
	goto aA
bB:
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = wF
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = wG
	Fn9072(m, a+11168, a+88)
	b = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto bC
bO:
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = wN
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = wO
	Fn9072(m, a+11168, a+2520)
	b = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto bP
bQ:
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = wW
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = wX
	Fn9072(m, a+11168, a+2472)
	b = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto bR
aj:
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = w4
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = w5
	gR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gR
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gR
	jF = base.F64_add(h, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = jF
	gS = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = gS
	gT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = gT
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = L
	gU = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = L
	Fn8869(m, a+11168, a+2408, a+2392, a+2376)
	b = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = w6
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = w7
	b5 = 4
	Fn9120(m, a+11168, b5)
	b = m.M
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = w8
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = w9
	jG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	n = d + base.I32_trunc_sat_f64_u(jG)
	Ei = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(b, uint32(n)+24)) = Ei
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(n)+32)) = h
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(xa)
	*(*float64)(unsafe.Add(b, uint32(n)+40)) = jF
	nZ = 257
	*(*uint16)(unsafe.Add(b, uint32(n)+17)) = uint16(nZ)
	Ej = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(b, uint32(n)+48)) = Ej
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*uint8)(unsafe.Add(b, uint32(n)+19)) = uint8(xb)
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[400])))
	if b6 != 0 {
		goto dD
	}
	n0 = Fn10115(m, 884688)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = base.F64_convert_i32_u(n0)
	gV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gV
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = xc
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = xd
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = xe
	Fn9394(m, a+11168, a+2360, 2598288, a+2344)
	b = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
dE:
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = jG
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(gW)
	if uint32(base.I32_wrap_i64(gW)) < 3 {
		goto b
	}
	Fn10056(m, i)
	b = m.M
	goto b
bS:
	if gQ == 0 {
		goto ak
	}
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = w2
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = w3
	nX = Fn10003(m, a+2424)
	b = m.M
	if nX == 0 {
		goto ak
	}
	goto aj
dD:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(b6)
	goto dE
bT:
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = xk
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = xl
	Fn9072(m, a+11168, a+2296)
	b = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto bU
bI:
	ah = base.I32_trunc_sat_f64_u(En)
	goto bJ
ai:
	xB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = xB
	xC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = xC
	Fn9162(m, a+11168, a+760, 624552, 6012672)
	b = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto bL
aC:
	Fn10017(m, 42, 97192)
	b = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jm = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = jm
	*(*int64)(unsafe.Add(b, uint32(l0))) = jm
	m.G0 = a + 11184
	return
h:
	hs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hs
	goto i
aW:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto i
aY:
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = yc
	Fn9072(m, a+11168, a+6344)
	b = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto aZ
a0:
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = yk
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = yl
	Fn9072(m, a+11168, a+6312)
	b = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto a1
U:
	yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = yq
	yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = yr
	ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = ys
	yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = yt
	Fn9558(m, a+11168, a+6296, a+6280)
	b = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = yu
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = yv
	goto a2
V:
	p4 = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	p5 = base.B2i32(f != 72)
	p6 = base.B2i32(f&-129 != 67)
aD:
	BZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = BZ
	B0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = B0
	if f != 72 {
		goto dF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	EG = *(*float64)(unsafe.Add(b, uint32(l3)))
	p7 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(EG))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(p7)
dG:
	B5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	if B5 != 1 {
		goto aE
	}
	B6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if B6 != 1 {
		goto aE
	}
	EH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	EI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if base.F64_lt(EH, EI) != 0 {
		goto aF
	}
dH:
	ja = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ja
	DC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = DC
	cM = base.I32_wrap_i64(ja)
	if cM == 72 {
		goto dI
	}
	if cM == 0 {
		goto dJ
	}
	jb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = jb
	jc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = jc
	DD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	DE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = DE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = DD
	Fn9166(m, a+11168, a+5176, 352, a+5160, 6025632, 1)
	b = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = je
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = je
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = jd
dK:
	if aQ == 0 {
		goto aC
	}
	if aQ != 7 {
		goto dL
	}
	EP = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(EP) == 0 {
		goto aC
	}
dL:
	cN = 0
	cO = Fn10106(m, cN, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+cO))) = cN
	jL = base.F64_convert_i32_u(cO)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = jL
	jk = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = jk
	DG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = DG
	DH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = DH
	DI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = DI
	Fn9212(m, a+11168, a+5144, a+5128)
	b = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = jL
	jl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = jl
	DJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = DJ
	DK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = DK
	DL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = DL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = jl
	Fn9899(m, a+11168, a+5112, a+5096)
	b = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	goto g
j:
	hH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hH
	goto k
a4:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto k
X:
	yK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = yK
	yL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = yL
	Eu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	oY = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(Eu))+12))
	if oY == 0 {
		goto dM
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = hL
	Fn10157(m, a+11168, a+6184, 111680, 6024336)
	b = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = hN
	cn = 0
	co = Fn10106(m, cn, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+co))) = cn
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = yM
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = yN
	Fn10157(m, a+11168, a+6168, 248384, 6024408)
	b = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = 72
	jH = base.F64_convert_i32_u(co)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = jH
	yO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = yO
	yP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = yP
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = yQ
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = yR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = hP
	Fn9874(m, a+7096, a+6152, a+6136, a+6120)
	b = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = yS
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = yT
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = yU
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = yV
	Fn9212(m, a+11168, a+6104, a+6088)
	b = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = jH
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = at
	hR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = hR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = hR
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = yW
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = yX
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = yY
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = yZ
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = y0
	Fn9894(m, a+11168, a+6072, a+6056, a+6040, a+6024)
	b = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = y1
	y2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = y2
dN:
	zk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = zk
	zl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = zl
	Fn10157(m, a+11168, a+5848, 248384, 6024552)
	b = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = hV
	goto Y
W:
	yG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = yG
	yH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = yH
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = yI
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = yJ
	oW = Fn10149(m, a+6216, a+6200)
	b = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	if oW != -1 {
		goto Y
	}
	goto X
dM:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 4680794722279620608
	cp = 0
	cq = Fn10106(m, cp, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+cq))) = cp
	y3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = y3
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = y4
	Fn10157(m, a+11168, a+6008, 248384, 6024480)
	b = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = 72
	jI = base.F64_convert_i32_u(cq)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = jI
	y5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = y5
	y6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = y6
	y7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = y7
	y8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = y8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = hS
	Fn9874(m, a+7032, a+5992, a+5976, a+5960)
	b = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	y9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = y9
	za = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = za
	zb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = zb
	zc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = zc
	Fn9212(m, a+11168, a+5944, a+5928)
	b = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = jI
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = au
	hU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = hU
	zd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = zd
	ze = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = ze
	zf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = zf
	zg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = zg
	zh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = zh
	Fn9894(m, a+11168, a+5912, a+5896, a+5880, a+5864)
	b = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	zi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = zi
	zj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = zj
	goto dN
m:
	hX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = hX
	goto n
l:
	zB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = zB
	zC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = zC
	zD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = zD
	zE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = zE
	Fn9878(m, a+11168, a+5784, a+5768)
	b = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = zF
	zG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = zG
	goto o
a6:
	if f&-129 != 67 {
		goto l
	}
	if bd != 1 {
		goto l
	}
	zv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = zv
	zw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498]))) = zw
	zx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499]))) = zx
	zy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[500]))) = zy
	Fn9060(m, a+11168, a+5816, a+5800)
	b = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	zz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = zz
	zA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = zA
	goto o
Z:
	if base.F64_gt(S, float64(0)) != 0 {
		goto dO
	}
	cr = 0
dP:
	r = cr
	goto a7
dO:
	cr = -1
	goto dP
aa:
	zp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = zp
	zq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = zq
	zr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503]))) = zr
	zs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = zs
	Fn9878(m, a+11168, a+5752, a+5736)
	b = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	zt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = zt
	zu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = zu
	goto o
a8:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto n
ba:
	*(*uint16)(unsafe.Add(b, uint32(s)+6)) = uint16(cw)
	goto bb
bc:
	*(*uint16)(unsafe.Add(b, uint32(t)+6)) = uint16(cy)
	goto bd
be:
	aj = Fn10049(m, cl, 72)
	b = m.M
	ak = d + aj
	*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ak)+4)) = aj + 16
	cz = 0
	*(*int32)(unsafe.Add(b, uint32(ak))) = cz
	Ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505]))) = Ai
	Aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506]))) = Aj
	Fn10109(m, aj, cz, a+5432)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ak))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[507]))) = base.F64_convert_i32_u(aj)
	ig = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[508]))) = ig
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509]))) = ig
	Ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = Ak
	Al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = Al
	Am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512]))) = Am
	Fn9301(m, a+11168, a+5416, a+5400)
	b = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	An = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = An
	Ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Ao
	goto bf
bh:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	Ez = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_add(Ez, float64(1))
	goto bi
ac:
	cG = *(*int32)(unsafe.Add(b, uint32(j)))
	if cA < cG {
		cm = cG
		I = cA
		goto a3
	}
	goto V
dQ:
	Fn10017(m, 42, 97192)
	b = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	AE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513]))) = AE
	AF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = AF
	AG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = AG
	AH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = AH
	pz = Fn10149(m, a+5304, a+5288)
	b = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if pz != -1 {
		goto ac
	}
	goto bj
bl:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	EC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_add(EC, float64(1))
	goto bm
r:
	is = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = is
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = is
	goto s
q:
	A6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = A6
	A7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = A7
	A8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = A8
	A9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = A9
	Fn9878(m, a+11168, a+4520, a+4504)
	b = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	Ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Ba
	Bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Bb
	goto t
bn:
	if f&-129 != 67 {
		goto q
	}
	if be != 1 {
		goto q
	}
	A0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = A0
	A1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = A1
	A2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = A2
	A3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = A3
	Fn9060(m, a+11168, a+4552, a+4536)
	b = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	A4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = A4
	A5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = A5
	goto t
ad:
	if base.F64_gt(T, float64(0)) != 0 {
		goto dR
	}
	cB = 0
dS:
	u = cB
	goto bo
dR:
	cB = -1
	goto dS
ae:
	AU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = AU
	AV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = AV
	AW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = AW
	AX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528]))) = AX
	Fn9878(m, a+11168, a+4488, a+4472)
	b = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	AY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = AY
	AZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = AZ
	goto t
bp:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto s
af:
	goto dQ
br:
	Bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = Bz
	BA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = BA
	Fn10157(m, a+11168, a+4216, 622176, 6025416)
	b = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iJ
	BB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = BB
	if base.I32_wrap_i64(iJ) != 72 {
		goto dT
	}
	EF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	pX = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(EF))+12))
	if pX == 0 {
		goto dU
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = iL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = iL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = iK
	Fn10157(m, a+11168, a+4136, 111680, 6025488)
	b = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534]))) = bg
	BC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[535]))) = BC
	BD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = BD
	BE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = BE
	BF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = BF
	Fn9870(m, a+11168, a+4120, a+4104, a+4088)
	b = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	BG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = BG
	BH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = BH
dV:
	BP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = BP
	BQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = BQ
	goto p
dT:
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = iO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538]))) = iO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539]))) = iN
	Fn10157(m, a+8432, a+4200, 111680, 6321480)
	b = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	BR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = BR
	BS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541]))) = BS
	BT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = BT
	BU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = BU
	BV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544]))) = BV
	BW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545]))) = BW
	Fn9870(m, a+11168, a+4184, a+4168, a+4152)
	b = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	BX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = BX
	BY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = BY
	goto p
dU:
	al = Fn10049(m, cl, 72)
	b = m.M
	am = d + al
	*(*int64)(unsafe.Add(b, uint32(am)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(am)+4)) = al + 16
	cF = 0
	*(*int32)(unsafe.Add(b, uint32(am))) = cF
	BI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = BI
	BJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = BJ
	Fn10109(m, al, cF, a+4072)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(am))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[546]))) = base.F64_convert_i32_u(al)
	iM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[547]))) = iM
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = iM
	BK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = BK
	BL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = BL
	BM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = BM
	Fn9301(m, a+11168, a+4056, a+4040)
	b = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	BN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = BN
	BO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = BO
	goto dV
dF:
	B1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548]))) = B1
	B2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549]))) = B2
	Fn9872(m, a+11168, a+5272)
	b = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	B3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = B3
	B4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = B4
	goto dG
aF:
	Cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = Cb
	Cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = Cc
	EJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	qb = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(EJ))+12))
	if qb == 0 {
		goto dW
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = iQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = iP
	Fn10157(m, a+11168, a+5080, 111680, 6025560)
	b = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = iS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iR
	iT = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))))
	if iT == 1 {
		iV = iT
		goto dX
	}
	Cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = Cd
	Ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = Ce
	Fn9067(m, a+11168, a+5064)
	b = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = iU
	Cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = Cf
	iV = iU & 4294967295
dX:
	Cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Cg
	Ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Ch
	if base.I32_wrap_i64(iV) != 4 {
		goto dY
	}
	iW = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[554]))) = iW
	iX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555]))) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556]))) = iW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[557]))) = iX
	Fn9085(m, a+6776, a+5048)
	b = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	Ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = Ci
	Cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = Cj
	Ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = Ck
	Cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563]))) = Cl
	Fn9070(m, a+11168, 0, a+5032, a+5016)
	b = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	Cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = Cm
	Cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = Cn
dZ:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bi
	Co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Co
	if f != 72 {
		goto d0
	}
	if bi != 1 {
		goto I
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto aG
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto aG
	}
	v = base.I32_trunc_sat_f64_u(U)
d1:
	if 2147483646 < uint32(v) {
		goto aH
	}
	if base.F64_ne(U, base.F64_convert_i32_u(v)) != 0 {
		goto aH
	}
	EL = *(*float64)(unsafe.Add(b, uint32(l3)))
	cI = base.I32_trunc_sat_f64_u(EL)
	aM = d + cI
	qg = *(*int32)(unsafe.Add(b, uint32(aM)))
	if uint32(qg) <= uint32(v) {
		goto J
	}
	qh = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	if uint32(qh) <= uint32(v) {
		goto J
	}
	qi = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+qi+v<<3)))
	if G == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(G) {
		goto d2
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = G
K:
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = i8
	Do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = Do
	if base.I32_wrap_i64(i8) != 0 {
		goto d3
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[564]))) = base.F64_convert_i32_u(cI)
	i9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[565]))) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = i9
	Dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = Dp
	Fn9424(m, a+11168, a+4904, v)
	b = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	Dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = Dq
	Dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = Dr
d3:
	Ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Ds
	Dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Dt
L:
	Du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = Du
	Dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = Dv
	Dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570]))) = Dw
	Dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[571]))) = Dx
	Dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[572]))) = Dy
	Dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[573]))) = Dz
	Fn9870(m, a+11168, a+4888, a+4872, a+4856)
	b = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	DA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = DA
	DB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = DB
	goto aD
aE:
	B7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[574]))) = B7
	B8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[575]))) = B8
	B9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[576]))) = B9
	Ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = Ca
	p9 = Fn10149(m, a+5256, a+5240)
	b = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if p9 != -1 {
		goto dH
	}
	goto aF
J:
	i7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = i7
	goto K
dW:
	iY = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))))
	if iY == 1 {
		i0 = iY
		goto d4
	}
	CH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578]))) = CH
	CI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579]))) = CI
	Fn9067(m, a+11168, a+4840)
	b = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = iZ
	CJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = CJ
	i0 = iZ & 4294967295
d4:
	CK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = CK
	CL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = CL
	if base.I32_wrap_i64(i0) != 4 {
		goto d5
	}
	i1 = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[580]))) = i1
	i2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[581]))) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582]))) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = i2
	Fn9085(m, a+6728, a+4824)
	b = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	CM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = CM
	CN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = CN
	CO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = CO
	CP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589]))) = CP
	Fn9070(m, a+11168, 0, a+4808, a+4792)
	b = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	CQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = CQ
	CR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = CR
d6:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bj
	CS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = CS
	if f != 72 {
		goto d7
	}
	if bj != 1 {
		goto M
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto aI
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto aI
	}
	w = base.I32_trunc_sat_f64_u(V)
d8:
	if 2147483646 < uint32(w) {
		goto aJ
	}
	if base.F64_ne(V, base.F64_convert_i32_u(w)) != 0 {
		goto aJ
	}
	EN = *(*float64)(unsafe.Add(b, uint32(l3)))
	cK = base.I32_trunc_sat_f64_u(EN)
	aN = d + cK
	qp = *(*int32)(unsafe.Add(b, uint32(aN)))
	if uint32(qp) <= uint32(w) {
		goto N
	}
	qq = *(*int32)(unsafe.Add(b, uint32(aN)+8))
	if uint32(qq) <= uint32(w) {
		goto N
	}
	qr = *(*int32)(unsafe.Add(b, uint32(aN)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+qr+w<<3)))
	if H == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(H) {
		goto d9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = H
O:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = i4
	Db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Db
	if base.I32_wrap_i64(i4) != 0 {
		goto ea
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[590]))) = base.F64_convert_i32_u(cK)
	i5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[591]))) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[592]))) = i5
	Dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593]))) = Dc
	Fn9424(m, a+11168, a+4680, w)
	b = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	Dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Dd
	De = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = De
ea:
	Df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Df
	Dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Dg
P:
	an = Fn10049(m, p4, 72)
	b = m.M
	ao = d + an
	*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ao)+4)) = an + 16
	cL = 0
	*(*int32)(unsafe.Add(b, uint32(ao))) = cL
	Dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594]))) = Dh
	Di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[595]))) = Di
	Fn10109(m, an, cL, a+4664)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ao))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[596]))) = base.F64_convert_i32_u(an)
	i6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[597]))) = i6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[598]))) = i6
	Dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[599]))) = Dj
	Dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[600]))) = Dk
	Dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[596])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[601]))) = Dl
	Fn9301(m, a+11168, a+4648, a+4632)
	b = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	Dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = Dm
	Dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Dn
	goto aD
dY:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	EK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_add(EK, float64(1))
	goto dZ
I:
	CB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[602]))) = CB
	CC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[603]))) = CC
	CD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604]))) = CD
	CE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605]))) = CE
	Fn9878(m, a+11168, a+4968, a+4952)
	b = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	CF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = CF
	CG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = CG
	goto L
d0:
	if f&-129 != 67 {
		goto I
	}
	if bi != 1 {
		goto I
	}
	Cv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606]))) = Cv
	Cw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607]))) = Cw
	Cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608]))) = Cx
	Cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609]))) = Cy
	Fn9060(m, a+11168, a+5000, a+4984)
	b = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	Cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Cz
	CA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = CA
	goto L
aG:
	if base.F64_gt(U, float64(0)) != 0 {
		goto eb
	}
	cH = 0
ec:
	v = cH
	goto d1
eb:
	cH = -1
	goto ec
aH:
	Cp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[610]))) = Cp
	Cq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[611]))) = Cq
	Cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[612]))) = Cr
	Cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613]))) = Cs
	Fn9878(m, a+11168, a+4936, a+4920)
	b = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	Ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = Ct
	Cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = Cu
	goto L
d2:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto K
d5:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	EM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_add(EM, float64(1))
	goto d6
N:
	i3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = i3
	goto O
M:
	C5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[614]))) = C5
	C6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[615]))) = C6
	C7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[616]))) = C7
	C8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[617]))) = C8
	Fn9878(m, a+11168, a+4744, a+4728)
	b = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	C9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = C9
	Da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Da
	goto P
d7:
	if f&-129 != 67 {
		goto M
	}
	if bj != 1 {
		goto M
	}
	CZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[618]))) = CZ
	C0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[619]))) = C0
	C1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[620]))) = C1
	C2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[621]))) = C2
	Fn9060(m, a+11168, a+4776, a+4760)
	b = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	C3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = C3
	C4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = C4
	goto P
aI:
	if base.F64_gt(V, float64(0)) != 0 {
		goto ed
	}
	cJ = 0
ee:
	w = cJ
	goto d8
ed:
	cJ = -1
	goto ee
aJ:
	CT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[622]))) = CT
	CU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[623]))) = CU
	CV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[624]))) = CV
	CW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[625]))) = CW
	Fn9878(m, a+11168, a+4712, a+4696)
	b = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	CX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = CX
	CY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = CY
	goto P
d9:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto O
dJ:
	Fn10017(m, 42, 96824)
	b = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	EO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[626]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(EO))
	jf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[627]))) = jf
	jg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[628]))) = jg
	jh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[629]))) = jh
	ji = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[630]))) = ji
	jj = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[631]))) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[632]))) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[633]))) = jg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[634]))) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[635]))) = ji
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[636]))) = jj
	DF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[637]))) = DF
	Fn9083(m, a+11168, a+5224, a+5208, a+5192)
	b = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = 0
	goto dK
}
func Fn8685(m *base.Module) {
	return
}
func Fn9691(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var gt, a, gu, gv, gw, bg, gx, gy, gz, gA, c, gB, gC, gD, gE, gF int32
	var bh, bi, g, bj, aA, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bk int32
	var bl, h, bm, aB, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var bn, bo, i, bp, aC, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, bq, br, he, hf, hg, hh, hi, bs, bt, j, bu, bv, aD, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, bw, bx, k, by, bz, aE, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, bA, bB, l, bC, bD, aF, hE int32
	var hF, hG, hH, hI, hJ, hK, at, hL, bE, hM, hN, hO, au, bF, bG, bH int32
	var bI, bJ, hP, hQ, hR, hS, hT, bK, bL, n, bM, aG, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, bN, bO, o, bP, aH int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var bQ, bR, p, bS, bT, aI, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, bU, bV, bW, iB, iC, iD, iE, iF, bX, bY, q, bZ, b0, aJ, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, b1, b2 int32
	var r, b3, b4, aK, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, av int32
	var b5, b6, b7, i6, b8, f, i7, i8, b9, i9, ja, jb, jc, ca, cb, cc int32
	var jd, je, jf, jg, jh, cd, ce, s, cf, cg, aL, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, ch, ci, t, cj, ck, aM, js, jt, ju, jv, jw int32
	var jx, jy, jz, cl, jA, jB, jC, jD, jE, cm, cn, u, co, cp, aN, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, cq, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var cr, cs, v, ct, cu, aO, jV, jW, jX, jY, jZ, j0, j1, cv, cw, cx int32
	var j2, j3, j4, j5, j6, cy, cz, w, cA, aP, j7, j8, j9, ka, kb, kc int32
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, cB, cC, x, cD, aQ, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, cE, cF, aR, aw, kz int32
	var kA, kB, kC, Y, cG, kD, ax, kE, kF, kG, kH, kI, kJ, cH, cI, cJ int32
	var cK, cL, cM, cN, kK, kL, kM, kN, kO, kP, kQ, kR, cO, cP, y, cQ int32
	var aS, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, cR, cS int32
	var z, cT, aT, k5, k6, k7, k8, k9, la, lb, cU, lc, ld, le, lf, lg int32
	var cV, cW, lh, li, lj, lk, ll, cX, cY, A, cZ, aU, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, c0, c1, B, c2, aV int32
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, c3, c4, aW, ay int32
	var lN, lO, lP, lQ, Z, c5, lR, az, lS, lT, lU, lV, lW, lX, c6, c7 int32
	var c8, lY, c9, da, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt int32
	var d, mu, mv, mw, mx, db, dc, dd, my, mz, mA, mB, mC, mD, de, df int64
	var mE, mF, mG, mH, C, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int64
	var mT, mU, mV, mW, mX, dg, dh, mY, di, mZ, m0, m1, m2, m3, m4, m5 int64
	var aX, m6, D, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, dj, dk, nn, dl, no, np, nq, nr, ns, nt, nu, dm, nv int64
	var nw, nx, ny, nz, E, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR, dn, do, nS, dp, nT, nU, nV, nW, nX int64
	var nY, nZ, dq, n0, n1, dr, n2, n3, ds, dt, n4, n5, n6, n7, n8, du int64
	var n9, oa, ob, aY, oc, od, oe, of, og, dv, F, dw, dx, oh, dy, oi int64
	var oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, oF, aZ, oG, oH, dz, G, dA, dB, oI, dC int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, dD, o9, pa, dE, pb, dF int64
	var pc, pd, dG, dH, pe, pf, pg, ph, pi, pj, pk, pl, pm, dI, H, dJ int64
	var dK, pn, dL, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA int64
	var pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, aa, pO, pP int64
	var pQ, a0, pR, dM, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int64
	var p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj int64
	var qk, I, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int64
	var qz, qA, qB, qC, qD, dN, dO, qE, dP, qF, qG, qH, qI, qJ, qK, qL int64
	var qM, qN, dQ, qO, qP, qQ, qR, qS, dR, qT, qU, dS, qV, dT, qW, qX int64
	var dU, dV, qY, qZ, q0, q1, q2, q3, q4, q5, q6, J, q7, q8, q9, ra int64
	var rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, dW int64
	var dX, rq, dY, rr, rs, rt, ru, rv, dZ, rw, d0, rx, ry, rz, rA, rB int64
	var rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int64
	var rS, rT, d1, K, d2, d3, rU, d4, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int64
	var sj, sk, d5, sl, sm, sn, so, sp, sq, d6, sr, ss, st, su, sv, sw int64
	var sx, sy, sz, sA, sB, sC, sD, sE, sF, d7, L, d8, d9, sG, ea, sH int64
	var sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX int64
	var sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, eb, s9, ta, tb, tc int64
	var td, te, tf, ec, tg, th, ed, ti, ee, tj, tk, ef, eg, tl, tm, tn int64
	var to, tp, tq, tr, ts, tt, eh, N, ei, ej, tu, ek, tv, tw, tx, ty int64
	var tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int64
	var tP, tQ, tR, tS, el, tT, em, tU, tV, tW, tX, tY, tZ, t0, t1, t2 int64
	var t3, en, eo, ep, t4, t5, t6, t7, t8, t9, ua, ub, uc, eq, ud, ue int64
	var uf, ug, uh, ui, uj, uk, ul, er, es, um, un, uo, up, uq, ur, us int64
	var ut, uu, uv, uw, ux, uy, et, O, eu, ev, uz, ew, uA, uB, uC, uD int64
	var uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT int64
	var uU, uV, uW, uX, uY, uZ, a1, u0, u1, ex, P, ey, ez, u2, eA, u3 int64
	var u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj int64
	var vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, eB int64
	var vz, vA, vB, eC, Q, eD, eE, vC, eF, vD, vE, vF, vG, vH, vI, vJ int64
	var vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ int64
	var v0, v1, v2, v3, v4, v5, v6, v7, v8, eG, v9, wa, eH, wb, wc, eI int64
	var wd, eJ, we, wf, eK, eL, wg, wh, wi, wj, wk, wl, wm, wn, wo, eM int64
	var R, eN, eO, wp, eP, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, wA int64
	var wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ int64
	var wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, S, w3, w4, w5 int64
	var w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl int64
	var eQ, eR, xm, eS, xn, xo, xp, xq, xr, xs, xt, xu, xv, eT, xw, xx int64
	var xy, xz, xA, xB, xC, eU, xD, xE, eV, xF, eW, xG, xH, eX, eY, xI int64
	var xJ, xK, xL, xM, xN, xO, xP, xQ, T, xR, a2, eZ, xS, xT, a3, xU int64
	var xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya int64
	var yb, yc, e0, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, e1, e2, yn int64
	var yo, yp, yq, e3, e4, yr, ys, e5, yt, yu, yv, yw, yx, yy, yz, yA int64
	var e6, yB, yC, e7, yD, yE, yF, yG, yH, e8, yI, yJ, yK, yL, yM, yN int64
	var yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, U, y2 int64
	var y3, y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi int64
	var zj, zk, e9, fa, zl, fb, zm, zn, zo, zp, zq, zr, zs, a4, zt, fc int64
	var zu, zv, fd, zw, fe, zx, zy, ff, fg, zz, zA, zB, zC, zD, zE, zF int64
	var zG, zH, V, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU int64
	var zV, zW, zX, zY, zZ, z0, fh, fi, z1, fj, z2, z3, z4, z5, z6, fk int64
	var z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, fl, Ag, Ah, Ai, Aj, Ak, Al int64
	var Am, An, Ao, Ap, Aq, Ar, As, At, Au, W, Av, Aw, Ax, Ay, Az, AA int64
	var AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, fm, fn, AO int64
	var fo, AP, AQ, AR, AS, AT, AU, AV, AW, AX, fp, AY, AZ, A0, A1, A2 int64
	var A3, A4, fq, A5, A6, fr, A7, fs, A8, A9, ft, fu, Ba, Bb, Bc, Bd int64
	var Be, Bf, Bg, Bh, Bi, X, Bj, a5, fv, Bk, Bl, a6, Bm, Bn, Bo, Bp int64
	var Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, fw, BD, BE int64
	var BF, BG, BH, BI, BJ, BK, BL, BM, fx, fy, BN, BO, BP, BQ, fz, fA int64
	var BR, BS, fB, BT, BU, BV, BW, BX, BY, BZ, B0, fC, B1, B2, fD, fE int64
	var B3, B4, B5, B6, B7, fF, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, fG, Cg int64
	var Ch, Ci, a7, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, fH, fI int64
	var Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, fJ int64
	var fK, CJ, CK, CL, CM, CN, CO, CP, CQ, fL, fM, fN, fO, CR, CS, CT int64
	var CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, C6 int64
	var fP, fQ, fR, e, C7, fS, fT, C8, C9, fU, fV, fW, Da, Db, Dc, Dd float64
	var fX, fY, fZ, f0, De, f1, Df, Dg, a8, ab, Dh, Di, f2, f3, f4, ac float64
	var Dj, Dk, ad, Dl, a9, Dm, Dn, ba, bb, Do, Dp, Dq, ae, Dr, Ds, Dt float64
	var Du, af, Dv, Dw, Dx, Dy, Dz, ag, DA, f5, f6, f7, f8, DB, DC, DD float64
	var ah, DE, DF, DG, DH, ai, DI, DJ, f9, DK, DL, DM, DN, bc, DO, DP float64
	var DQ, aj, DR, DS, ga, gb, gc, ak, DT, DU, gd, ge, al, DV, DW, gf float64
	var gg, DX, am, DY, DZ, D0, D1, an, D2, D3, D4, D5, ao, D6, D7, gh float64
	var D8, bd, D9, Ea, gi, gj, gk, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej float64
	var Ek, El, Em, En, Eo, Ep, ap, Eq, Er, gl, gm, gn, Es, aq, Et, Eu float64
	var gp, gq, Ev, Ew, Ex, ar, Ey, Ez, EA, EB, as, EC, ED, gr, EE, be float64
	var EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES, gs, ET float64
	var EU, bf, EV, EW, EX, EY, EZ, E0 float64
	gt = m.G0
	a = gt - 8496
	m.G0 = a
	if 33030144 <= uint32(a+6384) {
		goto aL
	}
	gu = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(gu-(a+6384)) < 131073 {
		goto aL
	}
	Fn8678(m, a+6384)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
aL:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = d
	mu = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[575]))) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = mv
	Fn9768(m, a+6368, a+5248)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	fP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	bg = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	if bg == 72 {
		goto b1
	}
	if bg != 7 {
		goto b2
	}
	if base.I32_trunc_sat_f64_u(fP) == 0 {
		goto aM
	}
b2:
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[632]))) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[576]))) = mx
	Fn9872(m, a+8480, a+5232)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if db == 1 {
		fR = fQ
		goto aN
	}
	if base.I32_wrap_i64(db) != 1 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(fQ) != 0 {
		goto u
	}
aM:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
b:
	m.G0 = a + 8496
	return
a:
	return
u:
	dc = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = dc
	dd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = dd
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[634]))) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[637]))) = mz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[636]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[633]))) = dd
	Fn9644(m, a+8480, a+5216, a+5200)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = mB
	c = *(*int32)(unsafe.Add(b, _consts[81]))
	e = float64(0)
b3:
	gB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if gB != 72 {
		goto b4
	}
	C7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	gC = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(C7))))
	fT = base.F64_convert_i32_u(gC)
b5:
	if base.F64_lt(e, fT) != 0 {
		goto aO
	}
b6:
	dr = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = dr
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = n3
	ds = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = dr
	Fn9648(m, a+6240, a+5136, a+5120)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	if 1 < uint64(dt+-1) {
		goto b7
	}
	fZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	f0 = float64(0)
	if base.F64_gt(fZ, f0)|base.F64_lt(fZ, f0) != 1 {
		goto v
	}
b8:
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[551]))) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = n7
	Fn10157(m, a+8480, a+5088, 1110544, 6332928)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = n8
	De = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = De
	bq = 0
	br = Fn10106(m, bq, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+br))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 0
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = base.F64_convert_i32_u(br)
w:
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	f1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	he = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if he != 72 {
		goto b9
	}
	Df = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	hf = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Df))))
	a8 = base.F64_convert_i32_u(hf)
	aY = 1
ca:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = f1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = aY
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = du
	if du != 1 {
		goto aP
	}
	if aY != 1 {
		goto aP
	}
	if base.F64_lt(f1, a8) != 0 {
		goto aQ
	}
e:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = 0
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	gs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	l7 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if l7 != 72 {
		goto cb
	}
	ET = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	l8 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(ET))))
	bf = base.F64_convert_i32_u(l8)
	a7 = 1
cc:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = a7
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = fG
	if fG != 1 {
		goto aR
	}
	if a7 != 1 {
		goto aR
	}
	if base.F64_lt(gs, bf) != 0 {
		goto aS
	}
aT:
	mq = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	if mq == 0 {
		goto cd
	}
	CX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528]))) = CX
	CY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = CY
	CZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = CZ
	C0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = C0
	Fn9166(m, a+8480, a+4480, 1110856, a+4464, 6333072, 1)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	C1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = C1
	C2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = C2
	C3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = C3
	C4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = C4
	Fn9166(m, a+8480, a+4448, 1110864, a+4432, 6333144, 1)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	C5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C5
	C6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = C6
	goto b
aN:
	if base.F64_eq(fR, float64(0)) != 0 {
		goto aM
	}
	goto u
b1:
	gy = *(*int32)(unsafe.Add(b, _consts[81]))
	gz = *(*int32)(unsafe.Add(b, uint32(gy+base.I32_trunc_sat_f64_u(fP))))
	fR = base.F64_convert_i32_u(gz)
	goto aN
aO:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = e
	bh = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bh != 72 {
		goto ce
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aU
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto aU
	}
	g = base.I32_trunc_sat_f64_u(e)
cf:
	if 2147483646 < uint32(g) {
		goto aV
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto aV
	}
	C8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bj = base.I32_trunc_sat_f64_u(C8)
	aA = c + bj
	gG = *(*int32)(unsafe.Add(b, uint32(aA)))
	if uint32(gG) <= uint32(g) {
		goto x
	}
	gH = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(gH) <= uint32(g) {
		goto x
	}
	gI = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	C = *(*int64)(unsafe.Add(b, uint32(c+gI+g<<3)))
	if C == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(C) {
		goto cg
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = C
y:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = dh
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = mY
	if base.I32_wrap_i64(dh) != 0 {
		goto ch
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = base.F64_convert_i32_u(bj)
	di = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = di
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = mZ
	Fn9424(m, a+8480, a+320, g)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = m1
ch:
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = m3
z:
	gN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if gN != 72 {
		goto ci
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = 1
	C9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	gO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(C9))))
	fU = base.F64_convert_i32_u(gO)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = fU
	fW = fU
cj:
	if base.F64_ne(fW, float64(0)) != 0 {
		goto A
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
ck:
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = mH
	gE = Fn10149(m, a+5168, a+5152)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != -1 {
		goto b6
	}
	goto aO
b4:
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[635]))) = mD
	Fn9872(m, a+8480, a+5184)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	fS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = de
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = fS
	df = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = df
	if de != df {
		goto ck
	}
	fT = fS
	goto b5
x:
	dg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dg
	goto y
ce:
	if bh&-129 != 67 {
		goto cl
	}
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = mP
	Fn9060(m, a+8480, a+384, a+368)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = mR
	goto z
aU:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cm
	}
	bi = 0
cn:
	g = bi
	goto cf
cm:
	bi = -1
	goto cn
aV:
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = mL
	Fn9878(m, a+6320, a+352, a+336)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto z
cg:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto y
cl:
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = mV
	Fn9878(m, a+8480, a+416, a+400)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = mX
	goto z
aW:
	e = base.F64_add(e, float64(1))
	goto b3
A:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = e
	bk = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bk != 72 {
		goto co
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aX
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto aX
	}
	h = base.I32_trunc_sat_f64_u(e)
cp:
	if 2147483646 < uint32(h) {
		goto aY
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto aY
	}
	Da = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bm = base.I32_trunc_sat_f64_u(Da)
	aB = c + bm
	gQ = *(*int32)(unsafe.Add(b, uint32(aB)))
	if uint32(gQ) <= uint32(h) {
		goto B
	}
	gR = *(*int32)(unsafe.Add(b, uint32(aB)+8))
	if uint32(gR) <= uint32(h) {
		goto B
	}
	gS = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	D = *(*int64)(unsafe.Add(b, uint32(c+gS+h<<3)))
	if D == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(D) {
		goto cq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = D
C:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = dk
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = nn
	if base.I32_wrap_i64(dk) != 0 {
		goto cr
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = base.F64_convert_i32_u(bm)
	dl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dl
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = no
	Fn9424(m, a+6256, a+192, h)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
cr:
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = nq
D:
	gX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	if gX != 72 {
		goto cs
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = 1
	Db = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	gY = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Db))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = base.F64_convert_i32_u(gY)
ct:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 4620693217682128896
	dm = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dm
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if nv != dm {
		goto cu
	}
	Dc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if base.F64_gt(Dc, float64(8)) == 0 {
		goto aZ
	}
	goto d
cv:
	if base.I32_wrap_i64(aX) != 1 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(fV) == 0 {
		goto d
	}
	goto A
ci:
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = m5
	Fn9872(m, a+8480, a+304)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = aX
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = m6
	fV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	if aX != 1 {
		goto cv
	}
	fW = fV
	goto cj
B:
	dj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dj
	goto C
co:
	if bk&-129 != 67 {
		goto cw
	}
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ne
	Fn9060(m, a+8480, a+256, a+240)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = ng
	goto D
aX:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cx
	}
	bl = 0
cy:
	h = bl
	goto cp
cx:
	bl = -1
	goto cy
aY:
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = na
	Fn9878(m, a+6272, a+224, a+208)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto D
cq:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto C
cw:
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ni
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = nk
	Fn9878(m, a+8480, a+288, a+272)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = nm
	goto D
cs:
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ns
	Fn9872(m, a+8480, a+176)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = nu
	goto ct
aZ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = e
	bn = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bn != 72 {
		goto cz
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto a0
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto a0
	}
	i = base.I32_trunc_sat_f64_u(e)
cA:
	if 2147483646 < uint32(i) {
		goto a1
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto a1
	}
	Dd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bp = base.I32_trunc_sat_f64_u(Dd)
	aC = c + bp
	g2 = *(*int32)(unsafe.Add(b, uint32(aC)))
	if uint32(g2) <= uint32(i) {
		goto E
	}
	g3 = *(*int32)(unsafe.Add(b, uint32(aC)+8))
	if uint32(g3) <= uint32(i) {
		goto E
	}
	g4 = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	E = *(*int64)(unsafe.Add(b, uint32(c+g4+i<<3)))
	if E == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(E) {
		goto cB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = E
F:
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = do
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = nS
	if base.I32_wrap_i64(do) != 0 {
		goto cC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = base.F64_convert_i32_u(bp)
	dp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dp
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = nT
	Fn9424(m, a+8480, a+32, i)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = nV
cC:
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = nX
G:
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = nZ
	Fn9682(m, a+8480, a+16)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if 1 < uint64(dq+-1) {
		goto cD
	}
	fX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	fY = float64(0)
	if base.F64_gt(fX, fY)|base.F64_lt(fX, fY) != 1 {
		goto d
	}
	goto aW
cu:
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = nz
	g0 = Fn10149(m, a+160, a+144)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 == 1 {
		goto d
	}
	goto aZ
E:
	dn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dn
	goto F
cz:
	if bn&-129 != 67 {
		goto cE
	}
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = nJ
	Fn9060(m, a+8480, a+96, a+80)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = nL
	goto G
a0:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cF
	}
	bo = 0
cG:
	i = bo
	goto cA
cF:
	bo = -1
	goto cG
a1:
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = nD
	Fn9878(m, a+8480, a+64, a+48)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = nF
	goto G
cB:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto F
cE:
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = nP
	Fn9878(m, a+8480, a+128, a+112)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = nR
	goto G
cD:
	if dq == 0 {
		goto d
	}
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a))) = n1
	ha = Fn10003(m, a)
	b = m.M
	if ha != 0 {
		goto aW
	}
	goto d
v:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
b7:
	if dt == 0 {
		goto v
	}
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = n5
	hc = Fn10003(m, a+5104)
	b = m.M
	if hc != 0 {
		goto b8
	}
	goto v
b9:
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = oa
	Fn9872(m, a+8480, a+5072)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	Dg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	a8 = Dg
	aY = ob
	goto ca
aQ:
	bs = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bs != 72 {
		goto cH
	}
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if og != 1 {
		goto H
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto a2
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto a2
	}
	j = base.I32_trunc_sat_f64_u(ab)
cI:
	if 2147483646 < uint32(j) {
		goto a3
	}
	if base.F64_ne(ab, base.F64_convert_i32_u(j)) != 0 {
		goto a3
	}
	Dh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bu = base.I32_trunc_sat_f64_u(Dh)
	bv = *(*int32)(unsafe.Add(b, _consts[81]))
	aD = bv + bu
	hj = *(*int32)(unsafe.Add(b, uint32(aD)))
	if uint32(hj) <= uint32(j) {
		goto cJ
	}
	hk = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	if uint32(j) < uint32(hk) {
		goto cK
	}
cJ:
	dv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dv
g:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dx
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = oh
	if base.I32_wrap_i64(dx) != 0 {
		goto cL
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = base.F64_convert_i32_u(bu)
	dy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[610]))) = dy
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[613]))) = oi
	Fn9424(m, a+8480, a+4928, j)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = ok
cL:
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = om
I:
	hq = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if hq != 72 {
		goto cM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	Di = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	hr = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Di))))
	f2 = base.F64_convert_i32_u(hr)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = f2
	f4 = f2
cN:
	if base.F64_ne(f4, float64(1)) != 0 {
		goto e
	}
cO:
	bw = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bw != 72 {
		goto cP
	}
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if oH != 1 {
		goto J
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ac, float64(-1)) == 0 {
		goto a4
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) == 0 {
		goto a4
	}
	k = base.I32_trunc_sat_f64_u(ac)
cQ:
	if 2147483646 < uint32(k) {
		goto a5
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(k)) != 0 {
		goto a5
	}
	Dj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	by = base.I32_trunc_sat_f64_u(Dj)
	bz = *(*int32)(unsafe.Add(b, _consts[81]))
	aE = bz + by
	ht = *(*int32)(unsafe.Add(b, uint32(aE)))
	if uint32(ht) <= uint32(k) {
		goto cR
	}
	hu = *(*int32)(unsafe.Add(b, uint32(aE)+8))
	if uint32(k) < uint32(hu) {
		goto cS
	}
cR:
	dz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dz
h:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dB
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = oI
	if base.I32_wrap_i64(dB) != 0 {
		goto cT
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = base.F64_convert_i32_u(by)
	dC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = dC
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[589]))) = oJ
	Fn9424(m, a+8480, a+4800, k)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = oK
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = oL
cT:
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = oN
K:
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[619]))) = o8
	hA = Fn10129(m, a+4784, 1110616, 1)
	b = m.M
	if hA != 0 {
		goto e
	}
	dD = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if dD == 1 {
		dF = dD
		goto cU
	}
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = pa
	Fn9067(m, a+8480, a+4416)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = dE
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = pb
	dF = dE & 4294967295
cU:
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = pd
	if base.I32_wrap_i64(dF) != 4 {
		goto cV
	}
	dG = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = dG
	dH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dH
	Fn9085(m, a+5920, a+4400)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = ph
	Fn9070(m, a+8480, 0, a+4384, a+4368)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = pj
cW:
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = pl
	bA = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bA != 72 {
		goto cX
	}
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if pm != 1 {
		goto L
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	if base.F64_gt(ad, float64(-1)) == 0 {
		goto a6
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) == 0 {
		goto a6
	}
	l = base.I32_trunc_sat_f64_u(ad)
cY:
	if 2147483646 < uint32(l) {
		goto a7
	}
	if base.F64_ne(ad, base.F64_convert_i32_u(l)) != 0 {
		goto a7
	}
	Dl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bC = base.I32_trunc_sat_f64_u(Dl)
	bD = *(*int32)(unsafe.Add(b, _consts[81]))
	aF = bD + bC
	hE = *(*int32)(unsafe.Add(b, uint32(aF)))
	if uint32(hE) <= uint32(l) {
		goto cZ
	}
	hF = *(*int32)(unsafe.Add(b, uint32(aF)+8))
	if uint32(l) < uint32(hF) {
		goto c0
	}
cZ:
	dI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dI
i:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = dK
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = pn
	if base.I32_wrap_i64(dK) != 0 {
		goto c1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = base.F64_convert_i32_u(bC)
	dL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = dL
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = po
	Fn9424(m, a+8480, a+4256, l)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = pq
c1:
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = ps
M:
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = pN
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	if aa&-129 != 67 {
		goto c2
	}
	at = -32
c3:
	hL = *(*int32)(unsafe.Add(b, uint32(at)+uint32(_consts[638])))
	if hL != base.I32_trunc_sat_f64_u(a9) {
		goto c4
	}
	*(*int32)(unsafe.Add(b, uint32(at)+uint32(_consts[639]))) = 0
c4:
	bE = at + 4
	if bE != 0 {
		at = bE
		goto c3
	}
c2:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = aa
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = pO
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = pQ
	Fn9879(m, a+8480, a+4240, a+4224)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = a0
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = pR
	if a0 == 1 {
		goto c5
	}
	if base.I32_wrap_i64(a0) != 1 {
		goto a8
	}
c6:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	if aa&4294967167 != 67 {
		goto c7
	}
	if dM&4294967167 != 67 {
		goto N
	}
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[545]))) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = pV
	Fn10122(m, a+8480, a+4176, a+4160)
	b = m.M
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = pX
a9:
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544]))) = p7
	hO = Fn10129(m, a+4144, 1110624, 1)
	b = m.M
	if hO == 0 {
		goto c8
	}
	au = 0
	bF = 2
	bG = Fn10106(m, au, bF)
	b = m.M
	bH = c + bG
	*(*int32)(unsafe.Add(b, uint32(bH))) = au
	bI = Fn10106(m, au, bF)
	b = m.M
	bJ = c + bI
	*(*int32)(unsafe.Add(b, uint32(bJ))) = au
	ba = base.F64_convert_i32_u(bG)
	bb = base.F64_convert_i32_u(bI)
c9:
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = p9
	hP = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if hP != 72 {
		goto da
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	Do = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	hQ = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Do))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = base.F64_convert_i32_u(hQ)
db:
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if qe != 1 {
		goto ba
	}
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if qf != 1 {
		goto ba
	}
	Dp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	Dq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_lt(Dp, Dq) != 0 {
		goto bb
	}
j:
	yP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = yP
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = yQ
	kN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if kN != 72 {
		goto dc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	En = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	kO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(En))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = base.F64_convert_i32_u(kO)
dd:
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if yV != 1 {
		goto bc
	}
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if yW != 1 {
		goto bc
	}
	Eo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	Ep = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_lt(Eo, Ep) != 0 {
		goto bd
	}
k:
	lW = *(*int32)(unsafe.Add(b, uint32(bH)))
	if lW != 0 {
		goto be
	}
	lX = *(*int32)(unsafe.Add(b, uint32(bJ)))
	if lX != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
aP:
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[557]))) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556]))) = of
	hh = Fn10149(m, a+5056, a+5040)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh != -1 {
		goto e
	}
	goto aQ
H:
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[609]))) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[606]))) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[603]))) = oA
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[608]))) = oB
	Fn9878(m, a+8480, a+4992, a+4976)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = oD
	goto I
cH:
	if bs&-129 != 67 {
		goto H
	}
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if or != 1 {
		goto H
	}
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563]))) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559]))) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[607]))) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = ov
	Fn9060(m, a+8480, a+5024, a+5008)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = ox
	goto I
a2:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto de
	}
	bt = 0
df:
	j = bt
	goto cI
de:
	bt = -1
	goto df
a3:
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[602]))) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[605]))) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[611]))) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[604]))) = oq
	Fn9878(m, a+6336, a+4960, a+4944)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto I
cK:
	hl = *(*int32)(unsafe.Add(b, uint32(aD)+4))
	F = *(*int64)(unsafe.Add(b, uint32(bv+hl+j<<3)))
	if F == 0 {
		dw = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dw
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dw
		goto g
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = F
		goto g
	}
	if F&4398046511104 != 0 {
		Fn9998(m, a+8480, F)
		b = m.M
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto g
dg:
	if base.I32_wrap_i64(aZ) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(f3) != 1 {
		goto e
	}
	goto cO
cM:
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[612]))) = oF
	Fn9872(m, a+8480, a+4912)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = aZ
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = oG
	f3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if aZ != 1 {
		goto dg
	}
	f4 = f3
	goto cN
J:
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[573]))) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[570]))) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579]))) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[572]))) = o4
	Fn9878(m, a+8480, a+4864, a+4848)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = o6
	goto K
cP:
	if bw&-129 != 67 {
		goto J
	}
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if oU != 1 {
		goto J
	}
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[569]))) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[571]))) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = oY
	Fn9060(m, a+8480, a+4896, a+4880)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = o0
	goto K
a4:
	if base.F64_gt(ac, float64(0)) != 0 {
		goto dh
	}
	bx = 0
di:
	k = bx
	goto cQ
dh:
	bx = -1
	goto di
a5:
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578]))) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582]))) = oR
	Fn9878(m, a+8480, a+4832, a+4816)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = oT
	goto K
cS:
	hv = *(*int32)(unsafe.Add(b, uint32(aE)+4))
	G = *(*int64)(unsafe.Add(b, uint32(bz+hv+k<<3)))
	if G == 0 {
		dA = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dA
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dA
		goto h
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = G
		goto h
	}
	if G&4398046511104 != 0 {
		Fn9998(m, a+8480, G)
		b = m.M
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto h
cV:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	Dk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(Dk, float64(1))
	goto cW
L:
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = pJ
	Fn9878(m, a+8480, a+4320, a+4304)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = pL
	goto M
cX:
	if bA&-129 != 67 {
		goto L
	}
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if pz != 1 {
		goto L
	}
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = pD
	Fn9060(m, a+8480, a+4352, a+4336)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = pF
	goto M
a6:
	if base.F64_gt(ad, float64(0)) != 0 {
		goto dj
	}
	bB = 0
dk:
	l = bB
	goto cY
dj:
	bB = -1
	goto dk
a7:
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = pw
	Fn9878(m, a+8480, a+4288, a+4272)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = py
	goto M
c0:
	hG = *(*int32)(unsafe.Add(b, uint32(aF)+4))
	H = *(*int64)(unsafe.Add(b, uint32(bD+hG+l<<3)))
	if H == 0 {
		dJ = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dJ
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dJ
		goto i
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = H
		goto i
	}
	if H&4398046511104 != 0 {
		Fn9998(m, a+8480, H)
		b = m.M
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto i
a8:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
c5:
	Dm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_eq(Dm, float64(-1)) != 0 {
		goto c6
	}
	goto a8
N:
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539]))) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541]))) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[538]))) = p1
	Fn9559(m, a+8480, a+4208, a+4192)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = p3
	goto a9
c7:
	if aa != 1 {
		goto N
	}
	if dM != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 1
	Dn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_add(a9, Dn)
	goto a9
c8:
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = rG
	ik = Fn10129(m, a+2592, 1110736, 1)
	b = m.M
	if ik == 0 {
		goto dl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = 0
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = rI
	il = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if il != 72 {
		goto dm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	Dx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	im = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Dx))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = base.F64_convert_i32_u(im)
dn:
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if rN != 1 {
		goto bf
	}
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if rO != 1 {
		goto bf
	}
	Dy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	Dz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_lt(Dy, Dz) != 0 {
		goto bg
	}
f:
	ca = 0
	cb = Fn10106(m, ca, 2)
	b = m.M
	cc = c + cb
	*(*int32)(unsafe.Add(b, uint32(cc))) = ca
	bc = base.F64_convert_i32_u(cb)
do:
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = um
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = un
	jd = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if jd != 72 {
		goto dp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	DO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	je = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(DO))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = base.F64_convert_i32_u(je)
dq:
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if us != 1 {
		goto bh
	}
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if ut != 1 {
		goto bh
	}
	DP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	DQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_lt(DP, DQ) != 0 {
		goto bi
	}
c:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	if 1 < uint64(e6+-1) {
		goto dr
	}
	gi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	gj = float64(0)
	if base.F64_gt(gi, gj)|base.F64_lt(gi, gj) != 1 {
		goto O
	}
bj:
	cH = 0
	cI = Fn10106(m, cH, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cI))) = cH
	e7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = e7
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = bc
	gk = base.F64_convert_i32_u(cI)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = gk
	yD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = yD
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = yE
	cJ = 5
	Fn9120(m, a+8480, cJ)
	b = m.M
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = yF
	yG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = yG
	Eb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Eb))+24)) = 4697521386514546688
	Ec = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	cK = 195
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ec))+16)) = uint8(cK)
	Ed = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*float64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ed))+32)) = gk
	Ee = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	cL = 72
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ee))+17)) = uint8(cL)
	Ef = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*float64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ef))+40)) = bc
	Eg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Eg))+18)) = uint8(cL)
	Eh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	Ei = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*float64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Eh))+48)) = Ei
	Ej = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	yH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ej))+19)) = uint8(yH)
	Ek = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ek))+56)) = 0
	El = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(El))+20)) = uint8(cK)
	Em = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	cM = c + base.I32_trunc_sat_f64_u(Em)
	*(*uint16)(unsafe.Add(b, uint32(cM))) = uint16(cJ)
	cN = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[640])))
	if cN != 0 {
		goto ds
	}
	kK = Fn10115(m, 1110744)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = base.F64_convert_i32_u(kK)
	e8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506]))) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e8
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = yI
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = yJ
	yK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = yK
	Fn9394(m, a+8480, a+1024, 6329544, a+1008)
	b = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
dt:
	yL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = yL
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = yM
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = yN
	yO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = yO
	Fn9643(m, a+8480, a+992, a+976)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto w
da:
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534]))) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = qb
	Fn9872(m, a+8480, a+4128)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = qd
	goto db
bb:
	bK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bK != 72 {
		goto du
	}
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if qk != 1 {
		goto P
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ae, float64(-1)) == 0 {
		goto bk
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) == 0 {
		goto bk
	}
	n = base.I32_trunc_sat_f64_u(ae)
dv:
	if 2147483646 < uint32(n) {
		goto bl
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(n)) != 0 {
		goto bl
	}
	Dr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bM = base.I32_trunc_sat_f64_u(Dr)
	aG = c + bM
	hU = *(*int32)(unsafe.Add(b, uint32(aG)))
	if uint32(hU) <= uint32(n) {
		goto Q
	}
	hV = *(*int32)(unsafe.Add(b, uint32(aG)+8))
	if uint32(hV) <= uint32(n) {
		goto Q
	}
	hW = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	I = *(*int64)(unsafe.Add(b, uint32(c+hW+n<<3)))
	if I == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(I) {
		goto dw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = I
R:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = dO
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = qE
	if base.I32_wrap_i64(dO) != 0 {
		goto dx
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = base.F64_convert_i32_u(bM)
	dP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dP
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = qF
	Fn9424(m, a+8480, a+3984, n)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = qH
dx:
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = qJ
S:
	h1 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if h1 != 72 {
		goto dy
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	Ds = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	h2 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ds))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(h2)
dz:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 4613937818241073152
	dQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dQ
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if qO != dQ {
		goto dA
	}
	Dt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if base.F64_ge(Dt, float64(3)) == 0 {
		goto j
	}
dB:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = ba
	dR = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if dR == 1 {
		dT = dR
		goto dC
	}
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = qU
	Fn9067(m, a+8480, a+3920)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = dS
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = qV
	dT = dS & 4294967295
dC:
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = qX
	if base.I32_wrap_i64(dT) != 4 {
		goto dD
	}
	dU = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = dU
	dV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = dV
	Fn9085(m, a+5856, a+3904)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = q1
	Fn9070(m, a+8480, 0, a+3888, a+3872)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = q2
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = q3
dE:
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = q5
	bN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bN != 72 {
		goto dF
	}
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if q6 != 1 {
		goto T
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if base.F64_gt(af, float64(-1)) == 0 {
		goto bm
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto bm
	}
	o = base.I32_trunc_sat_f64_u(af)
dG:
	if 2147483646 < uint32(o) {
		goto bn
	}
	if base.F64_ne(af, base.F64_convert_i32_u(o)) != 0 {
		goto bn
	}
	Dv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bP = base.I32_trunc_sat_f64_u(Dv)
	aH = c + bP
	h9 = *(*int32)(unsafe.Add(b, uint32(aH)))
	if uint32(h9) <= uint32(o) {
		goto U
	}
	ia = *(*int32)(unsafe.Add(b, uint32(aH)+8))
	if uint32(ia) <= uint32(o) {
		goto U
	}
	ib = *(*int32)(unsafe.Add(b, uint32(aH)+4))
	J = *(*int64)(unsafe.Add(b, uint32(c+ib+o<<3)))
	if J == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(J) {
		goto dH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = J
V:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = dX
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = rq
	if base.I32_wrap_i64(dX) != 0 {
		goto dI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[498]))) = base.F64_convert_i32_u(bP)
	dY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = dY
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = rr
	Fn9424(m, a+8480, a+3760, o)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = rt
dI:
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = rv
W:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dZ
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = rw
	d0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = d0
	if base.I32_wrap_i64(dZ) != 72 {
		goto dJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	Dw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	ih = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Dw))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(ih)
dK:
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = rD
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = rE
	Fn9873(m, a+8464, a+3728, a+3712, a+3696)
	b = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto c9
ba:
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533]))) = qg
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[535]))) = qj
	hS = Fn10149(m, a+4112, a+4096)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS != -1 {
		goto j
	}
	goto bb
Q:
	dN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dN
	goto R
P:
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = qy
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = qA
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = qB
	Fn9878(m, a+8480, a+4048, a+4032)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = qD
	goto S
du:
	if bK&-129 != 67 {
		goto P
	}
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if qr != 1 {
		goto P
	}
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = qu
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = qv
	Fn9060(m, a+8480, a+4080, a+4064)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = qw
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = qx
	goto S
bk:
	if base.F64_gt(ae, float64(0)) != 0 {
		goto dL
	}
	bL = 0
dM:
	n = bL
	goto dv
dL:
	bL = -1
	goto dM
bl:
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = qm
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = qo
	Fn9878(m, a+8480, a+4016, a+4000)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = qq
	goto S
dw:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto R
dy:
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = qK
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = qL
	Fn9872(m, a+8480, a+3968)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = qN
	goto dz
dA:
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = qQ
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = qS
	h4 = Fn10149(m, a+3952, a+3936)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if 1 < uint32(h4) {
		goto j
	}
	goto dB
dD:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	Du = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(Du, float64(1))
	goto dE
U:
	dW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dW
	goto V
T:
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = rn
	Fn9878(m, a+8480, a+3824, a+3808)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = ro
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = rp
	goto W
dF:
	if bN&-129 != 67 {
		goto T
	}
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if rd != 1 {
		goto T
	}
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = re
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = rg
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = rh
	Fn9060(m, a+8480, a+3856, a+3840)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = ri
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = rj
	goto W
bm:
	if base.F64_gt(af, float64(0)) != 0 {
		goto dN
	}
	bO = 0
dO:
	o = bO
	goto dG
dN:
	bO = -1
	goto dO
bn:
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = q8
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ra
	Fn9878(m, a+8480, a+3792, a+3776)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = rc
	goto W
dH:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto V
dJ:
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ry
	Fn9872(m, a+8480, a+3744)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto dK
bo:
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = uk
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ul
	Fn10157(m, a+8480, a+2336, 1110544, 6333000)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = es
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = es
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = er
	goto f
dl:
	bU = 0
	bV = Fn10106(m, bU, 2)
	b = m.M
	bW = c + bV
	*(*int32)(unsafe.Add(b, uint32(bW))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = base.F64_convert_i32_u(bV)
dP:
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = st
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = su
	iB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if iB != 72 {
		goto dQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	DB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	iC = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(DB))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = base.F64_convert_i32_u(iC)
dR:
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if sz != 1 {
		goto bp
	}
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if sA != 1 {
		goto bp
	}
	DC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	DD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_lt(DC, DD) != 0 {
		goto bq
	}
X:
	i5 = *(*int32)(unsafe.Add(b, uint32(bW)))
	if i5 != 0 {
		goto dS
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
dm:
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = rK
	Fn9872(m, a+8480, a+2576)
	b = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = rM
	goto dn
bg:
	bQ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bQ != 72 {
		goto dT
	}
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if rT != 1 {
		goto Y
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ag, float64(-1)) == 0 {
		goto br
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) == 0 {
		goto br
	}
	p = base.I32_trunc_sat_f64_u(ag)
dU:
	if 2147483646 < uint32(p) {
		goto bs
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(p)) != 0 {
		goto bs
	}
	DA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bS = base.I32_trunc_sat_f64_u(DA)
	bT = *(*int32)(unsafe.Add(b, _consts[81]))
	aI = bT + bS
	iq = *(*int32)(unsafe.Add(b, uint32(aI)))
	if uint32(iq) <= uint32(p) {
		goto dV
	}
	ir = *(*int32)(unsafe.Add(b, uint32(aI)+8))
	if uint32(p) < uint32(ir) {
		goto dW
	}
dV:
	d1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = d1
l:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = d3
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = rU
	if base.I32_wrap_i64(d3) != 0 {
		goto dX
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = base.F64_convert_i32_u(bS)
	d4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d4
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = rV
	Fn9424(m, a+8480, a+2432, p)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = rX
dX:
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = rZ
Z:
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = sj
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = sk
	Fn9688(m, a+8480, a+2416)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if 1 < uint64(d5+-1) {
		goto dY
	}
	f5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	f6 = float64(0)
	if base.F64_gt(f5, f6)|base.F64_lt(f5, f6) != 1 {
		goto f
	}
dZ:
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = so
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = sp
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = sq
	Fn9648(m, a+6112, a+2384, a+2368)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	if 1 < uint64(d6+-1) {
		goto d0
	}
	f7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	f8 = float64(0)
	if base.F64_gt(f7, f8)|base.F64_lt(f7, f8) != 1 {
		goto aa
	}
	goto bo
bf:
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = rQ
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = rS
	io = Fn10149(m, a+2560, a+2544)
	b = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io != -1 {
		goto f
	}
	goto bg
Y:
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = se
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = sg
	Fn9878(m, a+8480, a+2496, a+2480)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = si
	goto Z
dT:
	if bQ&-129 != 67 {
		goto Y
	}
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if r6 != 1 {
		goto Y
	}
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = r8
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = sa
	Fn9060(m, a+8480, a+2528, a+2512)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = sc
	goto Z
br:
	if base.F64_gt(ag, float64(0)) != 0 {
		goto d1
	}
	bR = 0
d2:
	p = bR
	goto dU
d1:
	bR = -1
	goto d2
bs:
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = r1
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = r3
	Fn9878(m, a+8480, a+2464, a+2448)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = r4
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = r5
	goto Z
dW:
	is = *(*int32)(unsafe.Add(b, uint32(aI)+4))
	K = *(*int64)(unsafe.Add(b, uint32(bT+is+p<<3)))
	if K == 0 {
		d2 = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = d2
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = d2
		goto l
	}
	if !(18444492273895866367 < uint64(K)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = K
		goto l
	}
	if K&4398046511104 != 0 {
		Fn9998(m, a+8480, K)
		b = m.M
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto l
dY:
	if d5 == 0 {
		goto f
	}
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = sm
	iy = Fn10003(m, a+2400)
	b = m.M
	if iy == 0 {
		goto f
	}
	goto dZ
aa:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
d0:
	if d6 == 0 {
		goto aa
	}
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = sr
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ss
	iA = Fn10003(m, a+2352)
	b = m.M
	if iA != 0 {
		goto bo
	}
	goto aa
dQ:
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = sw
	Fn9872(m, a+8480, a+960)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = sy
	goto dR
bq:
	bX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if bX != 72 {
		goto d3
	}
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if sF != 1 {
		goto ab
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ah, float64(-1)) == 0 {
		goto bt
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) == 0 {
		goto bt
	}
	q = base.I32_trunc_sat_f64_u(ah)
d4:
	if 2147483646 < uint32(q) {
		goto bu
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(q)) != 0 {
		goto bu
	}
	DE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	bZ = base.I32_trunc_sat_f64_u(DE)
	b0 = *(*int32)(unsafe.Add(b, _consts[81]))
	aJ = b0 + bZ
	iG = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if uint32(iG) <= uint32(q) {
		goto d5
	}
	iH = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	if uint32(q) < uint32(iH) {
		goto d6
	}
d5:
	d7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = d7
m:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = d9
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = sG
	if base.I32_wrap_i64(d9) != 0 {
		goto d7
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[509]))) = base.F64_convert_i32_u(bZ)
	ea = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ea
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = sH
	Fn9424(m, a+8480, a+816, q)
	b = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = sI
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = sJ
d7:
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = sL
ac:
	iN = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if iN != 72 {
		goto d8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	DF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	iO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(DF))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(iO)
d9:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 4611686018427387904
	eb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eb
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if s9 != eb {
		goto ea
	}
	DG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if base.F64_ge(DG, float64(2)) == 0 {
		goto X
	}
eb:
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = te
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = tf
	ec = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if ec == 1 {
		ee = ec
		goto ec
	}
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = tg
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = th
	Fn9067(m, a+8480, a+752)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = ed
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = ti
	ee = ed & 4294967295
ec:
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = tk
	if base.I32_wrap_i64(ee) != 4 {
		goto ed
	}
	ef = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = ef
	eg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eg
	Fn9085(m, a+5392, a+736)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = tm
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = to
	Fn9070(m, a+8480, 0, a+720, a+704)
	b = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = tq
ee:
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = ts
	b1 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if b1 != 72 {
		goto ef
	}
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if tt != 1 {
		goto ad
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if base.F64_gt(ai, float64(-1)) == 0 {
		goto bv
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) == 0 {
		goto bv
	}
	r = base.I32_trunc_sat_f64_u(ai)
eg:
	if 2147483646 < uint32(r) {
		goto bw
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(r)) != 0 {
		goto bw
	}
	DI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	b3 = base.I32_trunc_sat_f64_u(DI)
	b4 = *(*int32)(unsafe.Add(b, _consts[81]))
	aK = b4 + b3
	iV = *(*int32)(unsafe.Add(b, uint32(aK)))
	if uint32(iV) <= uint32(r) {
		goto eh
	}
	iW = *(*int32)(unsafe.Add(b, uint32(aK)+8))
	if uint32(r) < uint32(iW) {
		goto ei
	}
eh:
	eh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eh
n:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = ej
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = tu
	if base.I32_wrap_i64(ej) != 0 {
		goto ej
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = base.F64_convert_i32_u(b3)
	ek = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ek
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = tv
	Fn9424(m, a+8480, a+592, r)
	b = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = tx
ej:
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = tz
ae:
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = el
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = tT
	em = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = em
	if base.I32_wrap_i64(el) != 72 {
		goto ek
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	DJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	i2 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(DJ))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(i2)
el:
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = tX
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = tY
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = tZ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = t0
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = t1
	Fn9873(m, a+8464, a+560, a+544, a+528)
	b = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto dP
bp:
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = sB
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = sC
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = sD
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = sE
	iE = Fn10149(m, a+944, a+928)
	b = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE != -1 {
		goto X
	}
	goto bq
ab:
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = s2
	Fn9878(m, a+8480, a+880, a+864)
	b = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = s3
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = s4
	goto ac
d3:
	if bX&-129 != 67 {
		goto ab
	}
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if sS != 1 {
		goto ab
	}
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = sT
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = sV
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = sW
	Fn9060(m, a+8480, a+912, a+896)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = sX
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = sY
	goto ac
bt:
	if base.F64_gt(ah, float64(0)) != 0 {
		goto em
	}
	bY = 0
en:
	q = bY
	goto d4
em:
	bY = -1
	goto en
bu:
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = sP
	Fn9878(m, a+8480, a+848, a+832)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = sR
	goto ac
d6:
	iI = *(*int32)(unsafe.Add(b, uint32(aJ)+4))
	L = *(*int64)(unsafe.Add(b, uint32(b0+iI+q<<3)))
	if L == 0 {
		d8 = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = d8
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = d8
		goto m
	}
	if !(18444492273895866367 < uint64(L)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = L
		goto m
	}
	if L&4398046511104 != 0 {
		Fn9998(m, a+8480, L)
		b = m.M
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto m
d8:
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = s5
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = s6
	Fn9872(m, a+8480, a+800)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = s8
	goto d9
ea:
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ta
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = td
	iQ = Fn10149(m, a+784, a+768)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if 1 < uint32(iQ) {
		goto X
	}
	goto eb
ed:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	DH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(DH, float64(1))
	goto ee
ad:
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = tN
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = tQ
	Fn9878(m, a+8480, a+656, a+640)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = tS
	goto ae
ef:
	if b1&-129 != 67 {
		goto ad
	}
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if tG != 1 {
		goto ad
	}
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = tH
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = tK
	Fn9060(m, a+8480, a+688, a+672)
	b = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = tL
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = tM
	goto ae
bv:
	if base.F64_gt(ai, float64(0)) != 0 {
		goto eo
	}
	b2 = 0
ep:
	r = b2
	goto eg
eo:
	b2 = -1
	goto ep
bw:
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = tA
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = tC
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = tD
	Fn9878(m, a+8480, a+624, a+608)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = tE
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = tF
	goto ae
ei:
	iX = *(*int32)(unsafe.Add(b, uint32(aK)+4))
	N = *(*int64)(unsafe.Add(b, uint32(b4+iX+r<<3)))
	if N == 0 {
		ei = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ei
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = ei
		goto n
	}
	if !(18444492273895866367 < uint64(N)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = N
		goto n
	}
	if N&4398046511104 != 0 {
		Fn9998(m, a+8480, N)
		b = m.M
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto n
ek:
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = tU
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = tV
	Fn9872(m, a+8480, a+576)
	b = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto el
dS:
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = t2
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = t3
	av = 0
	b5 = 2
	b6 = Fn10106(m, av, b5)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+b6))) = av
	en = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = en
	f9 = base.F64_convert_i32_u(b6)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = f9
	b7 = Fn10106(m, av, b5)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+b7))) = av
	eo = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = en
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = base.F64_convert_i32_u(b7)
	ep = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ep
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = t4
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t5
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eo
	Fn9799(m, a+8480, a+512, a+496)
	b = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = t6
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = t7
	b8 = 5
	Fn9120(m, a+8480, b8)
	b = m.M
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = t9
	DK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	f = c + base.I32_trunc_sat_f64_u(DK)
	DL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = DL
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = f9
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(ua)
	i7 = 72
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(i7)
	DM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = DM
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(f)+48)) = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(ub)
	i8 = 7
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(i8)
	DN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*float64)(unsafe.Add(b, uint32(f)+56)) = DN
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*uint8)(unsafe.Add(b, uint32(f)+20)) = uint8(uc)
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(b8)
	b9 = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[641])))
	if b9 != 0 {
		goto eq
	}
	i9 = Fn10115(m, 1110800)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = base.F64_convert_i32_u(i9)
	eq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eq
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ud
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = uf
	Fn9394(m, a+8480, a+480, 6329616, a+464)
	b = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
er:
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = uh
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = uj
	Fn9643(m, a+8480, a+448, a+432)
	b = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto w
eq:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(b9)
	goto er
dp:
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = up
	Fn9872(m, a+8480, a+2320)
	b = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = uq
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = ur
	goto dq
bi:
	cd = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cd != 72 {
		goto es
	}
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if uy != 1 {
		goto af
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(aj, float64(-1)) == 0 {
		goto bx
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) == 0 {
		goto bx
	}
	s = base.I32_trunc_sat_f64_u(aj)
et:
	if 2147483646 < uint32(s) {
		goto by
	}
	if base.F64_ne(aj, base.F64_convert_i32_u(s)) != 0 {
		goto by
	}
	DR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cf = base.I32_trunc_sat_f64_u(DR)
	cg = *(*int32)(unsafe.Add(b, _consts[81]))
	aL = cg + cf
	ji = *(*int32)(unsafe.Add(b, uint32(aL)))
	if uint32(ji) <= uint32(s) {
		goto eu
	}
	jj = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	if uint32(s) < uint32(jj) {
		goto ev
	}
eu:
	et = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = et
o:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = ev
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = uz
	if base.I32_wrap_i64(ev) != 0 {
		goto ew
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = base.F64_convert_i32_u(cf)
	ew = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ew
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = uA
	Fn9424(m, a+8480, a+2176, s)
	b = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = uB
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = uC
ew:
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = uD
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = uE
ag:
	jp = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if jp != 72 {
		goto ex
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	DS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	jq = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(DS))))
	ga = base.F64_convert_i32_u(jq)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = ga
	gc = ga
ey:
	if base.F64_ne(gc, float64(2)) != 0 {
		goto c
	}
ez:
	ch = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if ch != 72 {
		goto eA
	}
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if u1 != 1 {
		goto ah
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ak, float64(-1)) == 0 {
		goto bz
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) == 0 {
		goto bz
	}
	t = base.I32_trunc_sat_f64_u(ak)
eB:
	if 2147483646 < uint32(t) {
		goto bA
	}
	if base.F64_ne(ak, base.F64_convert_i32_u(t)) != 0 {
		goto bA
	}
	DT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cj = base.I32_trunc_sat_f64_u(DT)
	ck = *(*int32)(unsafe.Add(b, _consts[81]))
	aM = ck + cj
	js = *(*int32)(unsafe.Add(b, uint32(aM)))
	if uint32(js) <= uint32(t) {
		goto eC
	}
	jt = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	if uint32(t) < uint32(jt) {
		goto eD
	}
eC:
	ex = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = ex
p:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = ez
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = u2
	if base.I32_wrap_i64(ez) != 0 {
		goto eE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = base.F64_convert_i32_u(cj)
	eA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = eA
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = u3
	Fn9424(m, a+8480, a+2048, t)
	b = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = u4
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = u5
eE:
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = u6
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = u7
ai:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = 0
	jz = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if jz != 195 {
		goto bB
	}
	DU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	cl = c + base.I32_trunc_sat_f64_u(DU)
	jA = *(*int32)(unsafe.Add(b, uint32(cl)))
	if jA < 1 {
		goto bB
	}
	jB = int32(*(*uint8)(unsafe.Add(b, uint32(cl)+4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = base.F64_convert_i32_u(jB)
eF:
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = vx
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = vy
	Fn9680(m, a+8480, a+2000)
	b = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if 1 < uint64(eB+-1) {
		goto eG
	}
	gd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	ge = float64(0)
	if base.F64_gt(gd, ge)|base.F64_lt(gd, ge) != 1 {
		goto c
	}
eH:
	cm = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cm != 72 {
		goto eI
	}
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if vB != 1 {
		goto aj
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(al, float64(-1)) == 0 {
		goto bC
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto bC
	}
	u = base.I32_trunc_sat_f64_u(al)
eJ:
	if 2147483646 < uint32(u) {
		goto bD
	}
	if base.F64_ne(al, base.F64_convert_i32_u(u)) != 0 {
		goto bD
	}
	DV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	co = base.I32_trunc_sat_f64_u(DV)
	cp = *(*int32)(unsafe.Add(b, _consts[81]))
	aN = cp + co
	jF = *(*int32)(unsafe.Add(b, uint32(aN)))
	if uint32(jF) <= uint32(u) {
		goto eK
	}
	jG = *(*int32)(unsafe.Add(b, uint32(aN)+8))
	if uint32(u) < uint32(jG) {
		goto eL
	}
eK:
	eC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eC
q:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = eE
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = vC
	if base.I32_wrap_i64(eE) != 0 {
		goto eM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = base.F64_convert_i32_u(co)
	eF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = eF
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = vD
	Fn9424(m, a+8480, a+1872, u)
	b = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = vE
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = vF
eM:
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vG
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = vH
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = 4607182418800017408
	jM = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if jM != 195 {
		goto bE
	}
	DW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	cq = c + base.I32_trunc_sat_f64_u(DW)
	jN = *(*int32)(unsafe.Add(b, uint32(cq)))
	if jN < 2 {
		goto bE
	}
	jO = int32(*(*uint8)(unsafe.Add(b, uint32(cq)+5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = base.F64_convert_i32_u(jO)
eN:
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = v8
	Fn9681(m, a+8480, a+1824)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if 1 < uint64(eG+-1) {
		goto eO
	}
	gf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) != 1 {
		goto c
	}
eP:
	eH = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if eH == 1 {
		eJ = eH
		goto eQ
	}
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = wb
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = wc
	Fn9067(m, a+8480, a+1792)
	b = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = eI
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = wd
	eJ = eI & 4294967295
eQ:
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = we
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = wf
	if base.I32_wrap_i64(eJ) != 4 {
		goto eR
	}
	eK = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = eK
	eL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = eL
	Fn9085(m, a+5568, a+1776)
	b = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = wg
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = wh
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = wi
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = wj
	Fn9070(m, a+8480, 0, a+1760, a+1744)
	b = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = wk
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = wl
eS:
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = wm
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = wn
	cr = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cr != 72 {
		goto eT
	}
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if wo != 1 {
		goto al
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	if base.F64_gt(am, float64(-1)) == 0 {
		goto bF
	}
	if base.F64_lt(am, float64(4.294967296e+09)) == 0 {
		goto bF
	}
	v = base.I32_trunc_sat_f64_u(am)
eU:
	if 2147483646 < uint32(v) {
		goto bG
	}
	if base.F64_ne(am, base.F64_convert_i32_u(v)) != 0 {
		goto bG
	}
	DY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	ct = base.I32_trunc_sat_f64_u(DY)
	cu = *(*int32)(unsafe.Add(b, _consts[81]))
	aO = cu + ct
	jV = *(*int32)(unsafe.Add(b, uint32(aO)))
	if uint32(jV) <= uint32(v) {
		goto eV
	}
	jW = *(*int32)(unsafe.Add(b, uint32(aO)+8))
	if uint32(v) < uint32(jW) {
		goto eW
	}
eV:
	eM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eM
r:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = eO
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = wp
	if base.I32_wrap_i64(eO) != 0 {
		goto eX
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = base.F64_convert_i32_u(ct)
	eP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eP
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = wq
	Fn9424(m, a+8480, a+1632, v)
	b = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = ws
eX:
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = wu
am:
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = wO
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = wP
	cv = 0
	cw = Fn10106(m, cv, 2)
	b = m.M
	cx = c + cw
	*(*int32)(unsafe.Add(b, uint32(cx))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = base.F64_convert_i32_u(cw)
eY:
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = wQ
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = wR
	j2 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if j2 != 72 {
		goto eZ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	DZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	j3 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(DZ))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(j3)
e0:
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if wW != 1 {
		goto bH
	}
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if wX != 1 {
		goto bH
	}
	D0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	D1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if base.F64_lt(D0, D1) != 0 {
		goto bI
	}
an:
	kx = *(*int32)(unsafe.Add(b, uint32(cx)))
	if kx != 0 {
		goto e1
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
bh:
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = uu
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = uw
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ux
	jg = Fn10149(m, a+2304, a+2288)
	b = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg != -1 {
		goto c
	}
	goto bi
af:
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = uS
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = uU
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = uV
	Fn9878(m, a+8480, a+2240, a+2224)
	b = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = uW
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = uX
	goto ag
es:
	if cd&-129 != 67 {
		goto af
	}
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if uL != 1 {
		goto af
	}
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = uM
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = uO
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = uP
	Fn9060(m, a+8480, a+2272, a+2256)
	b = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = uR
	goto ag
bx:
	if base.F64_gt(aj, float64(0)) != 0 {
		goto e2
	}
	ce = 0
e3:
	s = ce
	goto et
e2:
	ce = -1
	goto e3
by:
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = uG
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = uI
	Fn9878(m, a+8480, a+2208, a+2192)
	b = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = uK
	goto ag
ev:
	jk = *(*int32)(unsafe.Add(b, uint32(aL)+4))
	O = *(*int64)(unsafe.Add(b, uint32(cg+jk+s<<3)))
	if O == 0 {
		eu = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eu
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eu
		goto o
	}
	if !(18444492273895866367 < uint64(O)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = O
		goto o
	}
	if O&4398046511104 != 0 {
		Fn9998(m, a+8480, O)
		b = m.M
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto o
e4:
	if base.I32_wrap_i64(a1) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(gb) != 2 {
		goto c
	}
	goto ez
ex:
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = uY
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = uZ
	Fn9872(m, a+8480, a+2160)
	b = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = a1
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = u0
	gb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if a1 != 1 {
		goto e4
	}
	gc = gb
	goto ey
ah:
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = vl
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = vm
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = vn
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = vo
	Fn9878(m, a+8480, a+2112, a+2096)
	b = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vp
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = vq
	goto ai
eA:
	if ch&-129 != 67 {
		goto ah
	}
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if ve != 1 {
		goto ah
	}
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = vf
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = vg
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = vh
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = vi
	Fn9060(m, a+8480, a+2144, a+2128)
	b = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = vk
	goto ai
bz:
	if base.F64_gt(ak, float64(0)) != 0 {
		goto e5
	}
	ci = 0
e6:
	t = ci
	goto eB
e5:
	ci = -1
	goto e6
bA:
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = u8
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = va
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = vb
	Fn9878(m, a+8480, a+2080, a+2064)
	b = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vc
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = vd
	goto ai
eD:
	ju = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	P = *(*int64)(unsafe.Add(b, uint32(ck+ju+t<<3)))
	if P == 0 {
		ey = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ey
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = ey
		goto p
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = P
		goto p
	}
	if P&4398046511104 != 0 {
		Fn9998(m, a+8480, P)
		b = m.M
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto p
bB:
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = vr
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = vs
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = vt
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = vu
	Fn9869(m, a+8480, a+2032, a+2016)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = vv
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = vw
	goto eF
eG:
	if eB == 0 {
		goto c
	}
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = vz
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = vA
	jE = Fn10003(m, a+1984)
	b = m.M
	if jE == 0 {
		goto c
	}
	goto eH
aj:
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = vV
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = vW
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = vY
	Fn9878(m, a+8480, a+1936, a+1920)
	b = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = v0
	goto ak
eI:
	if cm&-129 != 67 {
		goto aj
	}
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if vO != 1 {
		goto aj
	}
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = vP
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = vQ
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = vR
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = vS
	Fn9060(m, a+8480, a+1968, a+1952)
	b = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vT
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = vU
	goto ak
bC:
	if base.F64_gt(al, float64(0)) != 0 {
		goto e7
	}
	cn = 0
e8:
	u = cn
	goto eJ
e7:
	cn = -1
	goto e8
bD:
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = vI
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = vJ
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = vK
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = vL
	Fn9878(m, a+8480, a+1904, a+1888)
	b = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = vM
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = vN
	goto ak
eL:
	jH = *(*int32)(unsafe.Add(b, uint32(aN)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(cp+jH+u<<3)))
	if Q == 0 {
		eD = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eD
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eD
		goto q
	}
	if !(18444492273895866367 < uint64(Q)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = Q
		goto q
	}
	if Q&4398046511104 != 0 {
		Fn9998(m, a+8480, Q)
		b = m.M
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto q
bE:
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = v1
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = v2
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = v4
	Fn9869(m, a+8480, a+1856, a+1840)
	b = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = v6
	goto eN
eO:
	if eG == 0 {
		goto c
	}
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = wa
	jR = Fn10003(m, a+1808)
	b = m.M
	if jR == 0 {
		goto c
	}
	goto eP
eR:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	DX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(DX, float64(1))
	goto eS
al:
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = wI
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = wJ
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = wK
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = wL
	Fn9878(m, a+8480, a+1696, a+1680)
	b = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = wM
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = wN
	goto am
eT:
	if cr&-129 != 67 {
		goto al
	}
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if wB != 1 {
		goto al
	}
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = wC
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = wD
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = wE
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = wF
	Fn9060(m, a+8480, a+1728, a+1712)
	b = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = wG
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = wH
	goto am
bF:
	if base.F64_gt(am, float64(0)) != 0 {
		goto e9
	}
	cs = 0
fa:
	v = cs
	goto eU
e9:
	cs = -1
	goto fa
bG:
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = wv
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ww
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = wx
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = wy
	Fn9878(m, a+8480, a+1664, a+1648)
	b = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = wz
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = wA
	goto am
eW:
	jX = *(*int32)(unsafe.Add(b, uint32(aO)+4))
	R = *(*int64)(unsafe.Add(b, uint32(cu+jX+v<<3)))
	if R == 0 {
		eN = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eN
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eN
		goto r
	}
	if !(18444492273895866367 < uint64(R)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = R
		goto r
	}
	if R&4398046511104 != 0 {
		Fn9998(m, a+8480, R)
		b = m.M
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto r
eZ:
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = wS
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = wT
	Fn9872(m, a+8480, a+1616)
	b = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = wV
	goto e0
bI:
	cy = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cy != 72 {
		goto fb
	}
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if w2 != 1 {
		goto ao
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(an, float64(-1)) == 0 {
		goto bJ
	}
	if base.F64_lt(an, float64(4.294967296e+09)) == 0 {
		goto bJ
	}
	w = base.I32_trunc_sat_f64_u(an)
fc:
	if 2147483646 < uint32(w) {
		goto bK
	}
	if base.F64_ne(an, base.F64_convert_i32_u(w)) != 0 {
		goto bK
	}
	D2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cA = base.I32_trunc_sat_f64_u(D2)
	aP = c + cA
	j7 = *(*int32)(unsafe.Add(b, uint32(aP)))
	if uint32(j7) <= uint32(w) {
		goto ap
	}
	j8 = *(*int32)(unsafe.Add(b, uint32(aP)+8))
	if uint32(j8) <= uint32(w) {
		goto ap
	}
	j9 = *(*int32)(unsafe.Add(b, uint32(aP)+4))
	S = *(*int64)(unsafe.Add(b, uint32(c+j9+w<<3)))
	if S == 0 {
		goto ap
	}
	if 18444492273895866367 < uint64(S) {
		goto fd
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = S
aq:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = eR
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = xm
	if base.I32_wrap_i64(eR) != 0 {
		goto fe
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = base.F64_convert_i32_u(cA)
	eS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eS
	xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = xn
	Fn9424(m, a+8480, a+1472, w)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = xo
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = xp
fe:
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = xq
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = xr
ar:
	ke = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	if ke != 72 {
		goto ff
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = 1
	D3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	kf = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(D3))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = base.F64_convert_i32_u(kf)
fg:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 4613937818241073152
	eT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eT
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if xw != eT {
		goto fh
	}
	D4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if base.F64_ge(D4, float64(3)) == 0 {
		goto an
	}
fi:
	xB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = xB
	xC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = xC
	eU = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if eU == 1 {
		eW = eU
		goto fj
	}
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = xD
	xE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = xE
	Fn9067(m, a+8480, a+1408)
	b = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = eV
	xF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = xF
	eW = eV & 4294967295
fj:
	xG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = xG
	xH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = xH
	if base.I32_wrap_i64(eW) != 4 {
		goto fk
	}
	eX = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = eX
	eY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eY
	Fn9085(m, a+5504, a+1392)
	b = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	xI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = xI
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = xJ
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = xK
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = xL
	Fn9070(m, a+8480, 0, a+1376, a+1360)
	b = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = xM
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = xN
fl:
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = xO
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = xP
	cB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cB != 72 {
		goto fm
	}
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if xQ != 1 {
		goto as
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if base.F64_gt(ao, float64(-1)) == 0 {
		goto bL
	}
	if base.F64_lt(ao, float64(4.294967296e+09)) == 0 {
		goto bL
	}
	x = base.I32_trunc_sat_f64_u(ao)
fn:
	if 2147483646 < uint32(x) {
		goto bM
	}
	if base.F64_ne(ao, base.F64_convert_i32_u(x)) != 0 {
		goto bM
	}
	D6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cD = base.I32_trunc_sat_f64_u(D6)
	aQ = c + cD
	km = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if uint32(km) <= uint32(x) {
		goto s
	}
	kn = *(*int32)(unsafe.Add(b, uint32(aQ)+8))
	if uint32(kn) <= uint32(x) {
		goto s
	}
	ko = *(*int32)(unsafe.Add(b, uint32(aQ)+4))
	T = *(*int64)(unsafe.Add(b, uint32(c+ko+x<<3)))
	if T == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(T) {
		goto fo
	}
	bd = base.F64_reinterpret_i64(T)
	a3 = 1
bN:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = a3
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = bd
at:
	D9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	kt = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	e0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = e0
	if kt != 72 {
		goto fp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	ku = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(D9))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(ku)
fq:
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = yg
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = yh
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = yi
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = yj
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = yk
	Fn9873(m, a+8464, a+1216, a+1200, a+1184)
	b = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto eY
bH:
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = wY
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = wZ
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = w0
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = w1
	j5 = Fn10149(m, a+1600, a+1584)
	b = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 != -1 {
		goto an
	}
	goto bI
ap:
	eQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = eQ
	goto aq
ao:
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = xg
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = xh
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = xj
	Fn9878(m, a+8480, a+1536, a+1520)
	b = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = xk
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = xl
	goto ar
fb:
	if cy&-129 != 67 {
		goto ao
	}
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if w9 != 1 {
		goto ao
	}
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = xa
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = xb
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = xc
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = xd
	Fn9060(m, a+8480, a+1568, a+1552)
	b = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = xe
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = xf
	goto ar
bJ:
	if base.F64_gt(an, float64(0)) != 0 {
		goto fr
	}
	cz = 0
fs:
	w = cz
	goto fc
fr:
	cz = -1
	goto fs
bK:
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = w3
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = w4
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = w5
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = w6
	Fn9878(m, a+8480, a+1504, a+1488)
	b = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = w7
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = w8
	goto ar
fd:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto aq
ff:
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = xs
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = xt
	Fn9872(m, a+8480, a+1456)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = xu
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = xv
	goto fg
fh:
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = xx
	xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = xy
	xz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = xz
	xA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = xA
	kh = Fn10149(m, a+1440, a+1424)
	b = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if 1 < uint32(kh) {
		goto an
	}
	goto fi
fk:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	D5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(D5, float64(1))
	goto fl
as:
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = x7
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = x8
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ya
	Fn9878(m, a+8480, a+1312, a+1296)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = yc
	goto at
fm:
	if cB&-129 != 67 {
		goto as
	}
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if x0 != 1 {
		goto as
	}
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = x1
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = x2
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = x3
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = x4
	Fn9060(m, a+8480, a+1344, a+1328)
	b = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = x5
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = x6
	goto at
bL:
	if base.F64_gt(ao, float64(0)) != 0 {
		goto ft
	}
	cC = 0
fu:
	x = cC
	goto fn
ft:
	cC = -1
	goto fu
bM:
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = xU
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = xV
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = xW
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = xX
	Fn9878(m, a+8480, a+1280, a+1264)
	b = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = xY
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = xZ
	goto at
s:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = base.F64_convert_i32_u(cD)
	eZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eZ
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = xS
	Fn9424(m, a+8480, a+1248, x)
	b = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	D8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	bd = D8
	a3 = xT
	goto bN
fo:
	if T&4398046511104 == 0 {
		goto fv
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	D7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	gh = D7
	a2 = xR
fw:
	if base.I32_wrap_i64(a2) != 0 {
		bd = gh
		a3 = a2
		goto bN
	}
	goto s
fv:
	gh = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	a2 = int64(uint64(T)>>43) & 255
	goto fw
fp:
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = yd
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ye
	Fn9872(m, a+8480, a+1232)
	b = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto fq
e1:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = bc
	ky = 2
	cE = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	cF = int32(*(*uint16)(unsafe.Add(b, uint32(cE<<1)+uint32(_consts[642]))))
	aR = cE * 12
	aw = *(*int32)(unsafe.Add(b, uint32(aR)+uint32(_consts[643])))
	kz = *(*int32)(unsafe.Add(b, uint32(aR)+uint32(_consts[644])))
	if uint32(kz) <= uint32(aw) {
		goto fx
	}
	*(*int32)(unsafe.Add(b, uint32(aR)+uint32(_consts[643]))) = aw + cF
	kA = *(*int32)(unsafe.Add(b, _consts[645]))
	kB = 72
	*(*uint8)(unsafe.Add(b, uint32(kA+int32(uint32(aw)>>4)))) = uint8(kB)
	Y = aw
fy:
	cG = 0
	kD = *(*int32)(unsafe.Add(b, _consts[81]))
	ax = kD + Y
	*(*int32)(unsafe.Add(b, uint32(ax)+12)) = cG
	*(*int32)(unsafe.Add(b, uint32(ax)+8)) = ky
	*(*int32)(unsafe.Add(b, uint32(ax)+4)) = Y + 16
	*(*int32)(unsafe.Add(b, uint32(ax))) = cG
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = yl
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ym
	Fn10109(m, Y, 0, a+1168)
	b = m.M
	e1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = e1
	e2 = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505]))) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = e1
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = yn
	yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = yo
	Fn9799(m, a+5456, a+1152, a+1136)
	b = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = yp
	yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = yq
	Fn10112(m, Y, 1, a+1120)
	b = m.M
	e3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = e3
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(Y)
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = e4
	yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = yr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = e3
	ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ys
	e5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = e5
	if base.I32_wrap_i64(e4) != 72 {
		goto fz
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	Ea = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	kF = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ea))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(kF)
fA:
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = yv
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = yw
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = yx
	yy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = yy
	yz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = yz
	yA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = yA
	Fn9873(m, a+8464, a+1088, a+1072, a+1056)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto do
fx:
	kC = Fn10019(m, cF, 72)
	b = m.M
	Y = kC
	goto fy
fz:
	yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = yt
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = yu
	Fn9872(m, a+8480, a+1104)
	b = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto fA
O:
	kJ = *(*int32)(unsafe.Add(b, uint32(cc)))
	if kJ != 0 {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
dr:
	if e6 == 0 {
		goto O
	}
	yB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = yB
	yC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = yC
	kI = Fn10003(m, a+1040)
	b = m.M
	if kI != 0 {
		goto bj
	}
	goto O
ds:
	*(*uint16)(unsafe.Add(b, uint32(cM)+6)) = uint16(cN)
	goto dt
dc:
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = yR
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = yS
	Fn9872(m, a+8480, a+3680)
	b = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = yT
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = yU
	goto dd
bd:
	cO = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cO != 72 {
		goto fB
	}
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if y1 != 1 {
		goto au
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ap, float64(-1)) == 0 {
		goto bO
	}
	if base.F64_lt(ap, float64(4.294967296e+09)) == 0 {
		goto bO
	}
	y = base.I32_trunc_sat_f64_u(ap)
fC:
	if 2147483646 < uint32(y) {
		goto bP
	}
	if base.F64_ne(ap, base.F64_convert_i32_u(y)) != 0 {
		goto bP
	}
	Eq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cQ = base.I32_trunc_sat_f64_u(Eq)
	aS = c + cQ
	kS = *(*int32)(unsafe.Add(b, uint32(aS)))
	if uint32(kS) <= uint32(y) {
		goto av
	}
	kT = *(*int32)(unsafe.Add(b, uint32(aS)+8))
	if uint32(kT) <= uint32(y) {
		goto av
	}
	kU = *(*int32)(unsafe.Add(b, uint32(aS)+4))
	U = *(*int64)(unsafe.Add(b, uint32(c+kU+y<<3)))
	if U == 0 {
		goto av
	}
	if 18444492273895866367 < uint64(U) {
		goto fD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = U
aw:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = fa
	zl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = zl
	if base.I32_wrap_i64(fa) != 0 {
		goto fE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[500]))) = base.F64_convert_i32_u(cQ)
	fb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = fb
	zm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = zm
	Fn9424(m, a+8480, a+3536, y)
	b = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	zn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = zn
	zo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = zo
fE:
	zp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = zp
	zq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = zq
ax:
	kZ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if kZ != 72 {
		goto fF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	Er = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	k0 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Er))))
	gl = base.F64_convert_i32_u(k0)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = gl
	gn = gl
fG:
	if base.F64_ne(gn, float64(2)) != 0 {
		goto k
	}
fH:
	fc = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if fc == 1 {
		fe = fc
		goto fI
	}
	zu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = zu
	zv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = zv
	Fn9067(m, a+8480, a+3408)
	b = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = fd
	zw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = zw
	fe = fd & 4294967295
fI:
	zx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = zx
	zy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = zy
	if base.I32_wrap_i64(fe) != 4 {
		goto fJ
	}
	ff = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = fg
	Fn9085(m, a+5792, a+3392)
	b = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	zz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = zz
	zA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = zA
	zB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = zB
	zC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = zC
	Fn9070(m, a+8480, 0, a+3376, a+3360)
	b = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	zD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = zD
	zE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = zE
fK:
	zF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = zF
	zG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = zG
	cR = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cR != 72 {
		goto fL
	}
	zH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if zH != 1 {
		goto ay
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	if base.F64_gt(aq, float64(-1)) == 0 {
		goto bQ
	}
	if base.F64_lt(aq, float64(4.294967296e+09)) == 0 {
		goto bQ
	}
	z = base.I32_trunc_sat_f64_u(aq)
fM:
	if 2147483646 < uint32(z) {
		goto bR
	}
	if base.F64_ne(aq, base.F64_convert_i32_u(z)) != 0 {
		goto bR
	}
	Et = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cT = base.I32_trunc_sat_f64_u(Et)
	aT = c + cT
	k5 = *(*int32)(unsafe.Add(b, uint32(aT)))
	if uint32(k5) <= uint32(z) {
		goto az
	}
	k6 = *(*int32)(unsafe.Add(b, uint32(aT)+8))
	if uint32(k6) <= uint32(z) {
		goto az
	}
	k7 = *(*int32)(unsafe.Add(b, uint32(aT)+4))
	V = *(*int64)(unsafe.Add(b, uint32(c+k7+z<<3)))
	if V == 0 {
		goto az
	}
	if 18444492273895866367 < uint64(V) {
		goto fN
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = V
aA:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = fi
	z1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = z1
	if base.I32_wrap_i64(fi) != 0 {
		goto fO
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = base.F64_convert_i32_u(cT)
	fj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = fj
	z2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = z2
	Fn9424(m, a+8480, a+3248, z)
	b = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	z3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = z3
	z4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = z4
fO:
	z5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = z5
	z6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = z6
aB:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = fk
	z7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = z7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = 4607182418800017408
	if base.I32_wrap_i64(fk) != 195 {
		goto bS
	}
	Eu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	cU = c + base.I32_trunc_sat_f64_u(Eu)
	lc = *(*int32)(unsafe.Add(b, uint32(cU)))
	if lc < 2 {
		goto bS
	}
	ld = int32(*(*uint8)(unsafe.Add(b, uint32(cU)+5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(ld)
fP:
	Ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = Ae
	Af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = Af
	Fn9680(m, a+8480, a+3200)
	b = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if 1 < uint64(fl+-1) {
		goto fQ
	}
	gp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	gq = float64(0)
	if base.F64_gt(gp, gq)|base.F64_lt(gp, gq) != 1 {
		goto aC
	}
fR:
	cV = 0
	cW = Fn10106(m, cV, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+cW))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = base.F64_convert_i32_u(cW)
fS:
	Ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = Ai
	Aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = Aj
	lh = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if lh != 72 {
		goto fT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = 1
	Ev = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	li = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ev))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(li)
fU:
	Ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if Ao != 1 {
		goto bT
	}
	Ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	if Ap != 1 {
		goto bT
	}
	Ew = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	Ex = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if base.F64_lt(Ew, Ex) != 0 {
		goto bU
	}
aD:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = bb
	lM = 2
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	c4 = int32(*(*uint16)(unsafe.Add(b, uint32(c3<<1)+uint32(_consts[642]))))
	aW = c3 * 12
	ay = *(*int32)(unsafe.Add(b, uint32(aW)+uint32(_consts[643])))
	lN = *(*int32)(unsafe.Add(b, uint32(aW)+uint32(_consts[644])))
	if uint32(lN) <= uint32(ay) {
		goto fV
	}
	*(*int32)(unsafe.Add(b, uint32(aW)+uint32(_consts[643]))) = ay + c4
	lO = *(*int32)(unsafe.Add(b, _consts[645]))
	lP = 72
	*(*uint8)(unsafe.Add(b, uint32(lO+int32(uint32(ay)>>4)))) = uint8(lP)
	Z = ay
fW:
	c5 = 0
	lR = *(*int32)(unsafe.Add(b, _consts[81]))
	az = lR + Z
	*(*int32)(unsafe.Add(b, uint32(az)+12)) = c5
	*(*int32)(unsafe.Add(b, uint32(az)+8)) = lM
	*(*int32)(unsafe.Add(b, uint32(az)+4)) = Z + 16
	*(*int32)(unsafe.Add(b, uint32(az))) = c5
	BL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = BL
	BM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = BM
	Fn10109(m, Z, 0, a+2720)
	b = m.M
	fx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = fx
	fy = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = fx
	BN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = BN
	BO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = BO
	Fn9799(m, a+5680, a+2704, a+2688)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	BP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = BP
	BQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = BQ
	Fn10112(m, Z, 1, a+2672)
	b = m.M
	fz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = fz
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = base.F64_convert_i32_u(Z)
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = fA
	BR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = BR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = fz
	BS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = BS
	fB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = fB
	if base.I32_wrap_i64(fA) != 72 {
		goto fX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	EG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	lT = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EG))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(lT)
fY:
	BV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = BV
	BW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = BW
	BX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = BX
	BY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = BY
	BZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = BZ
	B0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = B0
	Fn9873(m, a+8464, a+2640, a+2624, a+2608)
	b = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto j
bc:
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = yX
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = yY
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = yZ
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = y0
	kQ = Fn10149(m, a+3664, a+3648)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ != -1 {
		goto k
	}
	goto bd
av:
	e9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = e9
	goto aw
au:
	zf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = zf
	zg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = zg
	zh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = zh
	zi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = zi
	Fn9878(m, a+8480, a+3600, a+3584)
	b = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	zj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = zj
	zk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = zk
	goto ax
fB:
	if cO&-129 != 67 {
		goto au
	}
	y8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if y8 != 1 {
		goto au
	}
	y9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = y9
	za = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = za
	zb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = zb
	zc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = zc
	Fn9060(m, a+8480, a+3632, a+3616)
	b = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	zd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = zd
	ze = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = ze
	goto ax
bO:
	if base.F64_gt(ap, float64(0)) != 0 {
		goto fZ
	}
	cP = 0
f0:
	y = cP
	goto fC
fZ:
	cP = -1
	goto f0
bP:
	y2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = y2
	y3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = y3
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = y4
	y5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = y5
	Fn9878(m, a+8480, a+3568, a+3552)
	b = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	y6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = y6
	y7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = y7
	goto ax
fD:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto aw
f1:
	if base.I32_wrap_i64(a4) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(gm) != 2 {
		goto k
	}
	goto fH
fF:
	zr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = zr
	zs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = zs
	Fn9872(m, a+8480, a+3520)
	b = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = a4
	zt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = zt
	gm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	if a4 != 1 {
		goto f1
	}
	gn = gm
	goto fG
fJ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	Es = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(Es, float64(1))
	goto fK
az:
	fh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = fh
	goto aA
ay:
	zV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = zV
	zW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = zW
	zX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = zX
	zY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = zY
	Fn9878(m, a+8480, a+3312, a+3296)
	b = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	zZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = zZ
	z0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = z0
	goto aB
fL:
	if cR&-129 != 67 {
		goto ay
	}
	zO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	if zO != 1 {
		goto ay
	}
	zP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = zP
	zQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = zQ
	zR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = zR
	zS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = zS
	Fn9060(m, a+8480, a+3344, a+3328)
	b = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	zT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = zT
	zU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = zU
	goto aB
bQ:
	if base.F64_gt(aq, float64(0)) != 0 {
		goto f2
	}
	cS = 0
f3:
	z = cS
	goto fM
f2:
	cS = -1
	goto f3
bR:
	zI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = zI
	zJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = zJ
	zK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = zK
	zL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = zL
	Fn9878(m, a+8480, a+3280, a+3264)
	b = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	zM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = zM
	zN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = zN
	goto aB
fN:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto aA
bS:
	z8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = z8
	z9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = z9
	Aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = Aa
	Ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = Ab
	Fn9869(m, a+8480, a+3232, a+3216)
	b = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	Ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = Ac
	Ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = Ad
	goto fP
aC:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
fQ:
	if fl == 0 {
		goto aC
	}
	Ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = Ag
	Ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = Ah
	lg = Fn10003(m, a+3184)
	b = m.M
	if lg != 0 {
		goto fR
	}
	goto aC
fT:
	Ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = Ak
	Al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = Al
	Fn9872(m, a+8480, a+3168)
	b = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	Am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = Am
	An = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = An
	goto fU
bU:
	cX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if cX != 72 {
		goto f4
	}
	Au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if Au != 1 {
		goto aE
	}
	ar = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	if base.F64_gt(ar, float64(-1)) == 0 {
		goto bV
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) == 0 {
		goto bV
	}
	A = base.I32_trunc_sat_f64_u(ar)
f5:
	if 2147483646 < uint32(A) {
		goto bW
	}
	if base.F64_ne(ar, base.F64_convert_i32_u(A)) != 0 {
		goto bW
	}
	Ey = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	cZ = base.I32_trunc_sat_f64_u(Ey)
	aU = c + cZ
	lm = *(*int32)(unsafe.Add(b, uint32(aU)))
	if uint32(lm) <= uint32(A) {
		goto aF
	}
	ln = *(*int32)(unsafe.Add(b, uint32(aU)+8))
	if uint32(ln) <= uint32(A) {
		goto aF
	}
	lo = *(*int32)(unsafe.Add(b, uint32(aU)+4))
	W = *(*int64)(unsafe.Add(b, uint32(c+lo+A<<3)))
	if W == 0 {
		goto aF
	}
	if 18444492273895866367 < uint64(W) {
		goto f6
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = W
aG:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = fn
	AO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = AO
	if base.I32_wrap_i64(fn) != 0 {
		goto f7
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = base.F64_convert_i32_u(cZ)
	fo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = fo
	AP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = AP
	Fn9424(m, a+8480, a+3024, A)
	b = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	AQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = AQ
	AR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = AR
f7:
	AS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = AS
	AT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = AT
aH:
	lt = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	if lt != 72 {
		goto f8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = 1
	Ez = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	lu = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(Ez))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = base.F64_convert_i32_u(lu)
f9:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 4613937818241073152
	fp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = fp
	AY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if AY != fp {
		goto ga
	}
	EA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if base.F64_ge(EA, float64(3)) == 0 {
		goto aD
	}
gb:
	A3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = A3
	A4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = A4
	fq = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
	if fq == 1 {
		fs = fq
		goto gc
	}
	A5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = A5
	A6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = A6
	Fn9067(m, a+8480, a+2960)
	b = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = fr
	A7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = A7
	fs = fr & 4294967295
gc:
	A8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = A8
	A9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = A9
	if base.I32_wrap_i64(fs) != 4 {
		goto gd
	}
	ft = 4697520836758732800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = ft
	fu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = fu
	Fn9085(m, a+5728, a+2944)
	b = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	Ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = Ba
	Bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = Bb
	Bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = Bc
	Bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = Bd
	Fn9070(m, a+8480, 0, a+2928, a+2912)
	b = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	Be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = Be
	Bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = Bf
ge:
	Bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = Bg
	Bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = Bh
	c0 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if c0 != 72 {
		goto gf
	}
	Bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if Bi != 1 {
		goto aI
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	if base.F64_gt(as, float64(-1)) == 0 {
		goto bX
	}
	if base.F64_lt(as, float64(4.294967296e+09)) == 0 {
		goto bX
	}
	B = base.I32_trunc_sat_f64_u(as)
gg:
	if 2147483646 < uint32(B) {
		goto bY
	}
	if base.F64_ne(as, base.F64_convert_i32_u(B)) != 0 {
		goto bY
	}
	EC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	c2 = base.I32_trunc_sat_f64_u(EC)
	aV = c + c2
	lB = *(*int32)(unsafe.Add(b, uint32(aV)))
	if uint32(lB) <= uint32(B) {
		goto t
	}
	lC = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	if uint32(lC) <= uint32(B) {
		goto t
	}
	lD = *(*int32)(unsafe.Add(b, uint32(aV)+4))
	X = *(*int64)(unsafe.Add(b, uint32(c+lD+B<<3)))
	if X == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(X) {
		goto gh
	}
	be = base.F64_reinterpret_i64(X)
	a6 = 1
bZ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = a6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = be
aJ:
	EF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	lI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	fw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = fw
	if lI != 72 {
		goto gi
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	lJ = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EF))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(lJ)
gj:
	BF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = BF
	BG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = BG
	BH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = BH
	BI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = BI
	BJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = BJ
	BK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = BK
	Fn9873(m, a+8464, a+2768, a+2752, a+2736)
	b = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto fS
bT:
	Aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = Aq
	Ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = Ar
	As = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = As
	At = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = At
	lk = Fn10149(m, a+3152, a+3136)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if lk != -1 {
		goto aD
	}
	goto bU
aF:
	fm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = fm
	goto aG
aE:
	AI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = AI
	AJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = AJ
	AK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = AK
	AL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = AL
	Fn9878(m, a+8480, a+3088, a+3072)
	b = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	AM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = AM
	AN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = AN
	goto aH
f4:
	if cX&-129 != 67 {
		goto aE
	}
	AB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if AB != 1 {
		goto aE
	}
	AC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = AC
	AD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = AD
	AE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = AE
	AF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = AF
	Fn9060(m, a+8480, a+3120, a+3104)
	b = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	AG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = AG
	AH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = AH
	goto aH
bV:
	if base.F64_gt(ar, float64(0)) != 0 {
		goto gk
	}
	cY = 0
gl:
	A = cY
	goto f5
gk:
	cY = -1
	goto gl
bW:
	Av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = Av
	Aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = Aw
	Ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = Ax
	Ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = Ay
	Fn9878(m, a+8480, a+3056, a+3040)
	b = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	Az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = Az
	AA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = AA
	goto aH
f6:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto aG
f8:
	AU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = AU
	AV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = AV
	Fn9872(m, a+8480, a+3008)
	b = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	AW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = AW
	AX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = AX
	goto f9
ga:
	AZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = AZ
	A0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = A0
	A1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = A1
	A2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = A2
	lw = Fn10149(m, a+2992, a+2976)
	b = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if 1 < uint32(lw) {
		goto aD
	}
	goto gb
gd:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	EB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = base.F64_add(EB, float64(1))
	goto ge
aI:
	Bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = Bx
	By = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = By
	Bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = Bz
	BA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = BA
	Fn9878(m, a+8480, a+2864, a+2848)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	BB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = BB
	BC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = BC
	goto aJ
gf:
	if c0&-129 != 67 {
		goto aI
	}
	Bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	if Bq != 1 {
		goto aI
	}
	Br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = Br
	Bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Bs
	Bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = Bt
	Bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = Bu
	Fn9060(m, a+8480, a+2896, a+2880)
	b = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	Bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = Bv
	Bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = Bw
	goto aJ
bX:
	if base.F64_gt(as, float64(0)) != 0 {
		goto gm
	}
	c1 = 0
gn:
	B = c1
	goto gg
gm:
	c1 = -1
	goto gn
bY:
	Bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = Bm
	Bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = Bn
	Bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = Bo
	Bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = Bp
	Fn9878(m, a+6128, a+2832, a+2816)
	b = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto aJ
t:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = base.F64_convert_i32_u(c2)
	fv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = fv
	Bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = Bk
	Fn9424(m, a+8480, a+2800, B)
	b = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	Bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	EE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	be = EE
	a6 = Bl
	goto bZ
gh:
	if X&4398046511104 == 0 {
		goto gp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
	Bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	ED = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	gr = ED
	a5 = Bj
gq:
	if base.I32_wrap_i64(a5) != 0 {
		be = gr
		a6 = a5
		goto bZ
	}
	goto t
gp:
	gr = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	a5 = int64(uint64(X)>>43) & 255
	goto gq
gi:
	BD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = BD
	BE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = BE
	Fn9872(m, a+8480, a+2784)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto gj
fV:
	lQ = Fn10019(m, c4, 72)
	b = m.M
	Z = lQ
	goto fW
fX:
	BT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = BT
	BU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = BU
	Fn9872(m, a+8480, a+2656)
	b = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto fY
be:
	fC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = fC
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = fC
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = bb
	c6 = 5
	Fn9120(m, a+8480, c6)
	b = m.M
	B1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = B1
	B2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = B2
	EH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EH))+24)) = 4697520905478209536
	EI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	c7 = 195
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EI))+16)) = uint8(c7)
	EJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*float64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EJ))+32)) = ba
	EK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	c8 = 72
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EK))+17)) = uint8(c8)
	EL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*float64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EL))+40)) = bb
	EM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EM))+18)) = uint8(c8)
	EN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	fD = 0
	*(*int64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EN))+48)) = fD
	EO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	lY = 7
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EO))+19)) = uint8(lY)
	EP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EP))+56)) = fD
	EQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*uint8)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EQ))+20)) = uint8(c7)
	ER = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	c9 = c + base.I32_trunc_sat_f64_u(ER)
	*(*uint16)(unsafe.Add(b, uint32(c9))) = uint16(c6)
	da = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[646])))
	if da != 0 {
		goto gr
	}
	lZ = Fn10115(m, 1110680)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = base.F64_convert_i32_u(lZ)
	fE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = fE
	B3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = B3
	B4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = B4
	B5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = B5
	Fn9394(m, a+8480, a+3504, 6329472, a+3488)
	b = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
gs:
	B6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = B6
	B7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = B7
	ES = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	l3 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	fF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = fF
	if l3 != 72 {
		goto gt
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 1
	l4 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(ES))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(l4)
gu:
	Ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = Ca
	Cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = Cb
	Cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = Cc
	Cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = Cd
	Ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = Ce
	Cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = Cf
	Fn9873(m, a+8464, a+3456, a+3440, a+3424)
	b = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	goto w
gr:
	*(*uint16)(unsafe.Add(b, uint32(c9)+6)) = uint16(da)
	goto gs
gt:
	B8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = B8
	B9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = B9
	Fn9872(m, a+8480, a+3472)
	b = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	goto gu
cb:
	Cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[621]))) = Cg
	Ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[618]))) = Ch
	Fn9872(m, a+8480, a+4768)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	Ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	EU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	bf = EU
	a7 = Ci
	goto cc
aS:
	Cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[616]))) = Cn
	Co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[623]))) = Co
	Cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[625]))) = Cp
	Cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[622]))) = Cq
	Fn9878(m, a+5312, a+4720, a+4704)
	b = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	Cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[624]))) = Cr
	Cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[592]))) = Cs
	md = Fn10129(m, a+4688, 1110616, 1)
	b = m.M
	if md == 0 {
		goto aK
	}
	Ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if Ct != 1 {
		goto gv
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 1
	EV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_add(EV, float64(1))
gw:
	mf = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if mf != 72 {
		goto gx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	EW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	mg = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(EW))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = base.F64_convert_i32_u(mg)
gy:
	CC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	if CC != 1 {
		goto b0
	}
	CD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if CD != 1 {
		goto b0
	}
	EX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	EY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	if base.F64_ge(EX, EY) != 0 {
		goto aK
	}
gz:
	CI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if CI != 1 {
		goto gA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 1
	EZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_add(EZ, float64(1))
gB:
	CN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = CN
	CO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = CO
	CP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = CP
	CQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = CQ
	Fn9877(m, a+8480, a+4560, a+4544)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = fM
	fN = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[574]))) = fN
	fO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[548]))) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = fL
	Fn9799(m, a+6048, a+4528, a+4512)
	b = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	if mn != 72 {
		goto gC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 1
	E0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	mo = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(E0))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_convert_i32_u(mo)
gD:
	CV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = CV
	CW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = CW
	goto aT
aR:
	Cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[620]))) = Cj
	Ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[615]))) = Ck
	Cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[617]))) = Cl
	Cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[614]))) = Cm
	ma = Fn10149(m, a+4752, a+4736)
	b = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma != -1 {
		goto aT
	}
	goto aS
aK:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
gv:
	fH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = fH
	fI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = fI
	Cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[594]))) = Cu
	Cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[593]))) = Cv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[600]))) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[595]))) = fI
	Fn9558(m, a+8480, a+4672, a+4656)
	b = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	Cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = Cw
	Cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = Cx
	goto gw
gx:
	Cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[598]))) = Cy
	Cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[599]))) = Cz
	Fn9872(m, a+8480, a+4640)
	b = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	CA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = CA
	CB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = CB
	goto gy
b0:
	CE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[601]))) = CE
	CF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = CF
	CG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = CG
	CH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = CH
	mi = Fn10149(m, a+4624, a+4608)
	b = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if 1 < uint32(mi) {
		goto gz
	}
	goto aK
gA:
	fJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549]))) = fJ
	fK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = fK
	CJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = CJ
	CK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = CK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = fK
	Fn9558(m, a+8480, a+4592, a+4576)
	b = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	CL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = CL
	CM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = CM
	goto gB
gC:
	CR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = CR
	CS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = CS
	Fn9872(m, a+8480, a+4496)
	b = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	CT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = CT
	CU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = CU
	goto gD
cd:
	Fn10017(m, 42, 1103048)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10062(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f int32
	var g, c, h, i int64
	if l0 < 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[647]))
	b = d + int32(uint32(l0)>>5)&67108832
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	c = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if g&c == 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[648]))
	if f == e {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if h&c == 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i | c
a:
	return
}
