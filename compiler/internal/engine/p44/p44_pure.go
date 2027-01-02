package p44

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p43"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var nU, a, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, bZ, d4, d, d5 int32
	var d6, n5, n6, n7, n8, b0, bw, n9, oa, ob, d7, d8, d9, oc, od, oe int32
	var of, b1, og, oh, b2, b3, ea, oi, b4, oj, eb, ec, ed, ee, ef, eg int32
	var eh, ok, ol, om, bx, by, ei, on, oo, op, f, oq, or, os, ot, o int32
	var ou, ov, bp, ej, x, ek, b5, ow, ox, oy, oz, oA, oB, oC, oD, oE int32
	var el, em, en, eo, y, ep, b6, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var eq, er, es, et, eu, ev, ew, ex, z, ey, b7, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, oW, ez, eA, eB, eC, eD, eE, eF, A, eG, b8, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, o5, eH, eI, eJ, eK, eL, o6, eM, k, bq int32
	var eN, eO, B, eP, b9, o7, o8, o9, pa, pb, bz, pc, eQ, C, eR, ca int32
	var pd, pe, pf, pg, ph, pi, eS, D, eT, cb, pj, pk, pl, pm, pn, po int32
	var pp, pq, eU, eV, eW, pr, eX, eY, eZ, e0, E, e1, cc, ps, pt, pu int32
	var pv, pw, px, py, e2, e3, e4, pz, pA, e5, e6, e7, e8, e9, fa, pB int32
	var fb, fc, F, fd, cd, pC, pD, pE, pF, pG, pH, h, pI, fe, ce, pJ int32
	var pK, pL, pM, pN, pO, ff, cf, pP, pQ, pR, pS, pT, pU, pV, pW, fg int32
	var fh, fi, pX, fj, fk, fl, fm, cg, pY, pZ, p0, p1, p2, p3, p4, fn int32
	var fo, fp, p5, p6, fq, fr, fs, ft, fu, p7, p8, p9, ch, fv, fw, fx int32
	var bA, qa, fy, q, e, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB int32
	var qC, qD, qE, qF, qG, n, bB, qH, qI, qJ, qK, fz, fA, fB, qL, fC int32
	var fD, fE, qM, qN, qO, fF, fG, fH, qP, fI, fJ, fK, fL, qQ, qR, qS int32
	var fM, fN, fO, qT, fP, fQ, fR, qU, qV, qW, qX, fS, fT, qY, qZ, fU int32
	var fV, fW, q0, fX, fY, fZ, q1, q2, f0, f1, f2, q3, f3, f4, f5, f6 int32
	var q4, ci, f7, cj, q5, q6, q7, q8, q9, ra, rb, rc, f8, ck, rd, re int32
	var rf, rg, rh, ri, rj, rk, cl, f9, ga, gb, gc, cm, rl, rm, rn, ro int32
	var gd, ge, gf, rp, gg, gh, gi, rq, rr, rs, gj, gk, gl, rt, gm, gn int32
	var gp, ru, rv, rw, gq, gr, gs, rx, gt, gu, gv, ry, rz, gw, gx, gy int32
	var rA, gz, gA, gB, rB, rC, gC, gD, gE, rD, gF, gG, gH, rE, rF, gI int32
	var gJ, gK, rG, gL, gM, gN, rH, rI, gO, gP, gQ, rJ, gR, gS, gT, gU int32
	var rK, rL, rM, cn, gV, gW, gX, gY, gZ, rN, rO, rP, co, g0, g1, g2 int32
	var rQ, g3, g4, cp, bC, rR, rS, rT, rU, j, g5, rV, bD, g6, cq, g7 int32
	var cr, i, bE, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int32
	var r9, cs, g8, g9, sa, ha, hb, hc, hd, he, hf, bF, hg, sb, br, hh int32
	var ct, sc, sd, se, sf, sg, sh, si, sj, hi, hj, hk, hl, sk, sl, hm int32
	var hn, ho, hp, sm, sn, hq, hr, hs, ht, so, sp, hu, hv, sq, sr, ss int32
	var st, hw, hx, hy, hz, su, sv, hA, hB, hC, hD, sw, sx, hE, hF, hG int32
	var hH, sy, sz, hI, hJ, G, bG, hK, sA, hL, hM, sB, sC, sD, cu, bH int32
	var hN, sE, sF, sG int32
	var c, sH, sI, sJ, sK, hO, hP, sL, sM, hQ, sN, sO, hR, cv, hS, hT int64
	var hU, hV, hW, hX, sP, sQ, sR, sS, hY, sT, sU, sV, sW, sX, sY, sZ int64
	var hZ, h0, h1, h2, h3, h4, s0, s1, s2, s3, s4, s5, cw, s6, s7, s8 int64
	var h5, h6, s9, ta, tb, tc, bI, td, h7, te, tf, tg, h8, h9, cx, cy int64
	var th, ti, tj, tk, tl, tm, tn, to, ia, tp, tq, tr, ts, tt, tu, tv int64
	var ib, ic, cz, cA, tw, tx, ty, tz, tA, tB, id, tC, tD, tE, tF, tG int64
	var tH, tI, tJ, tK, tL, tM, tN, bJ, H, tO, tP, tQ, tR, tS, tT, tU int64
	var tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, ie, ig, t6, ih, t7 int64
	var t8, t9, ii, ij, ik, ua, ub, uc, ud, ue, uf, ug, uh, bK, I, ui int64
	var uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, il int64
	var im, uy, in, uz, uA, uB, io, ip, iq, uC, uD, uE, uF, uG, uH, bL int64
	var J, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW int64
	var uX, ir, is, uY, it, uZ, u0, u1, iu, iv, iw, u2, u3, u4, u5, u6 int64
	var u7, bM, K, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk int64
	var vl, vm, vn, ix, iy, vo, iz, vp, vq, vr, iA, vs, vt, vu, vv, vw int64
	var vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, iB, L, vK int64
	var vL, vM, vN, vO, vP, iC, iD, vQ, iE, vR, vS, vT, vU, vV, vW, N int64
	var vX, vY, vZ, v0, iF, iG, v1, iH, v2, v3, v4, bN, iI, iJ, v5, v6 int64
	var v7, v8, v9, wa, wb, O, wc, wd, we, wf, wg, wh, iK, iL, wi, iM int64
	var wj, wk, wl, bO, iN, iO, wm, wn, wo, wp, cB, wq, iP, wr, ws, wt int64
	var wu, wv, ww, wx, wy, wz, wA, P, wB, wC, wD, wE, wF, wG, iQ, iR int64
	var wH, iS, wI, wJ, wK, wL, wM, iT, iU, iV, wN, wO, wP, wQ, wR, wS int64
	var iW, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, Q, w5, w6 int64
	var w7, w8, iX, iY, w9, iZ, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj int64
	var xk, xl, xm, xn, R, xo, xp, xq, xr, xs, xt, i0, i1, xu, i2, xv int64
	var xw, xx, bP, i3, i4, xy, xz, xA, xB, xC, xD, xE, S, xF, xG, xH int64
	var xI, i5, i6, xJ, i7, xK, xL, xM, bQ, i8, i9, xN, xO, xP, xQ, cC int64
	var xR, ja, xS, xT, xU, xV, xW, xX, xY, xZ, x0, bR, T, x1, x2, x3 int64
	var x4, jb, jc, x5, jd, x6, x7, x8, je, jf, jg, x9, ya, yb, yc, yd int64
	var ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, jh, ji, yr int64
	var ys, jj, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, U, jk, jl, yD int64
	var jm, yE, yF, yG, jn, jo, V, jp, jq, yH, jr, yI, js, jt, W, ju int64
	var jv, yJ, jw, yK, yL, yM, jx, jy, X, jz, jA, yN, jB, yO, yP, yQ int64
	var jC, jD, Y, jE, jF, yR, jG, yS, yT, yU, jH, jI, Z, jJ, jK, yV int64
	var jL, yW, yX, yY, jM, jN, aa, jO, jP, yZ, jQ, y0, jR, jS, ab, jT int64
	var jU, y1, jV, y2, y3, y4, jW, jX, y5, y6, jY, bS, jZ, j0, y7, y8 int64
	var y9, za, zb, j1, bT, j2, j3, zc, zd, ze, cD, zf, j4, zg, zh, zi int64
	var zj, zk, zl, zm, zn, zo, zp, zq, zr, j5, bU, j6, j7, zs, zt, zu int64
	var j8, j9, zv, zw, zx, zy, ka, zz, zA, zB, zC, zD, zE, zF, zG, zH int64
	var zI, zJ, zK, kb, kc, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV int64
	var zW, zX, zY, zZ, kd, cE, ke, z0, z1, z2, z3, kf, z4, z5, z6, z7 int64
	var z8, kg, cF, kh, z9, Aa, Ab, Ac, ki, Ad, Ae, Af, Ag, Ah, Ai, Aj int64
	var Ak, Al, Am, An, Ao, ac, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay int64
	var Az, AA, AB, AC, AD, AE, AF, AG, kj, kk, AH, kl, AI, AJ, AK, AL int64
	var AM, AN, AO, AP, AQ, AR, AS, AT, AU, ad, AV, AW, AX, AY, km, kn int64
	var AZ, ko, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, cG, Bb, kp int64
	var kq, Bc, Bd, Be, Bf, Bg, Bh, kr, bV, ks, kt, Bi, Bj, Bk, Bl, Bm int64
	var ku, bW, kv, kw, Bn, Bo, Bp, cH, Bq, kx, Br, Bs, Bt, Bu, Bv, Bw int64
	var Bx, By, Bz, BA, BB, BC, ky, bX, kz, kA, BD, BE, BF, kB, kC, BG int64
	var BH, BI, BJ, BK, BL, BM, BN, BO, BP, BQ, BR, cI, bY, kD, bs, BS int64
	var BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, cJ, kE, B4, B5, B6 int64
	var B7, kF, B8, B9, Ca, Cb, Cc, kG, cK, kH, Cd, Ce, Cf, Cg, Ch, Ci int64
	var Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, kI, Ct, Cu, Cv, Cw, Cx int64
	var kJ, cL, kK, Cy, Cz, CA, CB, kL, CC, CD, CE, CF, CG, CH, CI, CJ int64
	var CK, CL, cM, CM, kM, kN, CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW int64
	var CX, CY, kO, CZ, C0, C1, C2, C3, cN, C4, kP, kQ, C5, C6, C7, C8 int64
	var C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do int64
	var Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, kR, ae, DB, DC int64
	var DD, DE, DF, DG, kS, kT, DH, kU, DI, DJ, DK, DL, DM, DN, DO, af int64
	var DP, DQ, DR, DS, DT, DU, kV, kW, DV, kX, DW, DX, DY, DZ, D0, D1 int64
	var D2, D3, D4, D5, D6, cO, D7, kY, kZ, D8, D9, Ea, Eb, Ec, Ed, Ee int64
	var Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er, ag, k0, k1 int64
	var Es, k2, Et, Eu, Ev, g, Ew, Ex, Ey, k3, k4, Ez, EA, EB, EC, k5 int64
	var k6, ED, EE, EF, EG, EH, EI, k7, k8, EJ, EK, EL, EM, EN, EO, k9 int64
	var la, EP, EQ, ER, ES, ET, EU, lb, lc, EV, EW, EX, EY, EZ, E0, E1 int64
	var E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, ld, le, Ff int64
	var Fg, Fh, Fi, Fj, Fk, lf, lg, Fl, Fm, Fn, Fo, Fp, Fq, lh, li, Fr int64
	var Fs, Ft, Fu, Fv, Fw, lj, lk, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF int64
	var FG, FH, FI, FJ, FK, ll, FL, FM, FN, FO, FP, lm, ln, cP, cQ, lo int64
	var lp, FQ, FR, FS, FT, lq, FU, FV, FW, FX, FY, FZ, F0, lr, ls, lt int64
	var lu, lv, lw, F1, F2 int64
	var F3, F4, F5, lx, r, F6, F7, t, cR, F8, F9, aA, ly, cS, lz, aB float64
	var lA, cT, lB, lC, cU, lD, p, u, Ga, Gb, Gc, cV, cW, bt, l, Gd float64
	var aC, lE, cX, lF, aD, Ge, aE, lG, cY, lH, aF, lI, cZ, lJ, aG, lK float64
	var c0, lL, aH, Gf, Gg, aI, lM, c1, lN, lO, ah, lP, c2, lQ, aJ, Gh float64
	var Gi, aK, lR, c3, lS, lT, ai, lU, c4, lV, Gj, c5, c6, Gk, Gl, s float64
	var Gm, Gn, Go, aL, lW, c7, lX, aM, lY, c8, lZ, Gp, aN, l3, c9, l4 float64
	var aO, l5, da, l6, aP, l7, db, l8, Gq, Gr, dc, Gs, Gt, Gu, Gv, aQ float64
	var dd, Gw, Gx, Gy, Gz, aR, l9, de, ma, aS, mb, df, mc, dg, GA, aT float64
	var md, dh, me, GB, aj, mf, di, mg, aU, mh, dj, mi, GC, GD, aV, mj float64
	var dk, mk, GE, bu, GF, dl, GG, GH, aW, ml, dm, mm, aX, mn, dn, mo float64
	var GI, aY, mp, do, mq, aZ, mr, dp, ms, GJ, GK, a0, mt, dq, mu, a1 float64
	var mv, dr, mw, GL, GM, a2, mx, ds, my, a3, mz, dt, mA, a4, mB, du float64
	var mC, a5, mD, dv, mE, a6, mF, dw, mG, GN, GO, mH, bv, GP, GQ, GR float64
	var GS, GT, GU, a7, mI, dx, mJ, mK, ak, GV, GW, a8, mL, dy, mM, a9 float64
	var mN, dz, mO, GX, ba, mP, dA, mQ, bb, mR, dB, mS, bc, mT, dC, mU float64
	var bd, mV, dD, mW, be, mX, dE, mY, bf, mZ, dF, m0, bg, m1, dG, m2 float64
	var bh, m3, dH, m4, bi, m5, dI, m6, bj, m7, dJ, m8, bk, m9, dK, na float64
	var bl, nb, dL, nc, GY, GZ, G1, bm, nd, dM, ne, nf, al, ng, G2, bn float64
	var nh, dN, ni, nj, G3, dO, v, G4, G5, bo, nk, dP, nl, G6, G7, w float64
	var G8, G9, am, nm, dQ, nn, no, an, np, dR, nq, Ha, Hb, ao, nr, dS float64
	var ns, nt, ap, nu, dT, nv, Hc, Hd, aq, nw, dU, nx, ny, ar, nz, dV float64
	var nA, He, as, nB, dW, nC, Hf, Hg, at, nD, dX, nE, nF, au, nG, dY float64
	var nH, Hh, Hi, av, nI, dZ, nJ, nK, aw, nL, d0, nM, Hj, Hk, ax, nN float64
	var d1, nO, nP, ay, nQ, d2, nR, Hl, az, nS, d3, nT float64
	_, _, _, _, _, _, _, _ = ou, ov, pc, pI, ru, rW, sh, sr
	nU = m.G0
	a = nU - 9504
	m.G0 = a
	if 33030144 <= uint32(a+7456) {
		goto af
	}
	nV = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(nV-(a+7456)) < 131073 {
		goto af
	}
	Fn8678(m, a+7456)
	b = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
af:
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
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = c
	nX = Fn10115(m, 539728)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(nX)
	sH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = sI
	Fn9880(m, a+7424, a+5344)
	b = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if nZ != 72 {
		goto a1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	n0 = *(*int32)(unsafe.Add(b, _consts[113]))
	F3 = *(*float64)(unsafe.Add(b, uint32(l2)))
	n1 = *(*int32)(unsafe.Add(b, uint32(n0+base.I32_trunc_sat_f64_u(F3))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = base.F64_convert_i32_u(n1)
	bZ = a + 7408
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	F5 = *(*float64)(unsafe.Add(b, uint32(bZ)))
	lx = base.F64_mul(F5, float64(8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = lx
	r = lx
a2:
	d4 = 0
	d = *(*int32)(unsafe.Add(b, _consts[113]))
	d5 = Fn10106(m, d4, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+d5))) = d4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_convert_i32_u(d5)
	hR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hR
	cv = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))))
	if cv != hR {
		goto a3
	}
	F6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	d6 = base.I32_trunc_sat_f64_u(F6)
	n5 = *(*int32)(unsafe.Add(b, uint32(d+d6)+12))
	if n5 == 0 {
		goto a4
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = hT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = hS
	Fn10157(m, a+7344, a+5200, 111680, 4476912)
	b = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hV
	hW = 4638707616191610880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = hW
	hX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = hU
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = sP
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = sQ
	Fn9870(m, a+6544, a+5184, a+5168, a+5152)
	b = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = sS
a5:
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = sY
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = sZ
	d7 = d6
a6:
	d8 = d + d7
	d9 = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
ah:
	oc = base.B2i32(cv != 72)
	if cv != 72 {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	od = *(*int32)(unsafe.Add(b, uint32(d8)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = base.F64_convert_i32_u(od)
	b1 = a + 7408
ai:
	t = *(*float64)(unsafe.Add(b, uint32(b1)))
	if base.F64_gt(t, float64(0)) == 0 {
		goto b
	}
	if base.F64_le(t, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_ne(t, base.F64_trunc(t)) != 0 {
		goto b
	}
	og = base.I32_rem_s(base.I32_trunc_sat_f64_s(t), int32(64))
	cR = base.F64_convert_i32_s(og)
a8:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = cR
	if base.F64_eq(cR, float64(56)) != 0 {
		goto aj
	}
	if oc == 0 {
		goto a9
	}
ba:
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ls
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ls
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = lr
	Fn10157(m, a+7280, a+144, 111680, 6253512)
	b = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	lt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = lt
	lu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = lu
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = lt
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = lw
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = lw
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = lv
	F1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F1
	F2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F2
	Fn9870(m, a+7360, a+128, a+112, a+96)
	b = m.M
	sG = m.ExcPending
	if sG == 0 {
		goto ah
	}
a:
	return
a1:
	sJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = sJ
	sK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = sK
	Fn9872(m, a+7408, a+5328)
	b = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if base.I32_wrap_i64(hO) != 4 {
		goto bb
	}
	hP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = hP
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = sL
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = sM
	hQ = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = hP
	Fn9070(m, a+7392, 2, a+5296, a+5280)
	b = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	F4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	r = F4
	goto a2
bb:
	if hO == 1 {
		bZ = a + 7408
		goto ag
	}
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = sO
	Fn9067(m, a+6544, a+5312)
	b = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	bZ = a + 6544
	goto ag
a3:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = h0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = h0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = hZ
	Fn10157(m, a+7312, a+5264, 111680, 6253440)
	b = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = h2
	h3 = 4638707616191610880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = h3
	h4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = h4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = h4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = h2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = h1
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = s1
	Fn9870(m, a+6544, a+5248, a+5232, a+5216)
	b = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = s3
	F7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	d7 = base.I32_trunc_sat_f64_u(F7)
	goto a6
a4:
	n8 = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	b0 = Fn10049(m, n8, 72)
	b = m.M
	bw = d + b0
	*(*int64)(unsafe.Add(b, uint32(bw)+16)) = 4638707616191610880
	*(*int64)(unsafe.Add(b, uint32(bw)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(bw)+4)) = b0 + 16
	*(*int32)(unsafe.Add(b, uint32(bw))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = base.F64_convert_i32_u(b0)
	hY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = hY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = hY
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = sT
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = sV
	Fn9301(m, a+6544, a+5136, a+5120)
	b = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = sW
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = sX
	goto a5
a9:
	sB = *(*int32)(unsafe.Add(b, uint32(d8)+12))
	if sB == 0 {
		goto bc
	}
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ln
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ln
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = lm
	Fn10157(m, a+6544, a+80, 111680, 4476984)
	b = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cP
	lo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = lo
	lp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = lp
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = lp
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = lo
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cP
	FQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = FQ
	FR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = FR
	Fn9870(m, a+6544, a+64, a+48, a+32)
	b = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	FS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = FS
	FT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = FT
bd:
	FZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = FZ
	F0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = F0
	goto ah
aj:
	b2 = 8
	b3 = 56
be:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = bI
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = td
	if bI == 0 {
		goto bf
	}
	F9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	ea = base.I32_trunc_sat_f64_u(F9)
	if bI != 7 {
		goto ak
	}
	if ea != 0 {
		goto ak
	}
bf:
	Fn10017(m, 42, 97192)
	b = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	h5 = 4634204016564240384
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = h5
	h6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = h6
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = ta
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = h6
	Fn9070(m, a+6544, 4, a+5072, a+5056)
	b = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = tb
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = tc
	F8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.F64_ne(F8, float64(56)) != 0 {
		goto ba
	}
	goto aj
a7:
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = s5
	Fn9872(m, a+6544, a+5104)
	b = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = cw
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = s6
	if base.I32_wrap_i64(cw) == 4 {
		goto bg
	}
	if cw == 1 {
		b1 = a + 7408
		goto ai
	}
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = s7
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = s8
	Fn9067(m, a+6544, a+5088)
	b = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	b1 = a + 6544
	goto ai
b:
	cR = base.F64_copysign(base.F64_add(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(0.015625))), float64(-64))), t)
	goto a8
bh:
	f = d + l1
	p = base.F64_convert_i32_u(l1)
	u = float64(0)
bi:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = u
	id = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))))
	if id != 72 {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	Ga = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	oq = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(Ga))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = base.F64_convert_i32_u(oq)
bk:
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if tG != 1 {
		goto al
	}
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if tH != 1 {
		goto al
	}
	Gb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	Gc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.F64_lt(Gb, Gc) != 0 {
		goto am
	}
bl:
	hc = 0
	hd = Fn10106(m, hc, 2)
	b = m.M
	he = d + hd
	*(*int32)(unsafe.Add(b, uint32(he))) = hc
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(hd)
	Eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = Eq
	Er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = Er
	G7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	hf = base.I32_trunc_sat_f64_u(G7)
	bF = d + hf
	hg = *(*int32)(unsafe.Add(b, uint32(bF)))
	if hg < 1 {
		goto bm
	}
	sb = int32(*(*uint8)(unsafe.Add(b, _consts[167])))
	br = 0
	hh = hg
	ct = d
bn:
	if uint32(hh) <= uint32(br) {
		goto c
	}
	sc = *(*int32)(unsafe.Add(b, uint32(bF)+8))
	if uint32(sc) <= uint32(br) {
		goto c
	}
	sd = *(*int32)(unsafe.Add(b, uint32(bF)+4))
	ag = *(*int64)(unsafe.Add(b, uint32(ct+sd)))
	if ag == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(ag) {
		goto bo
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ag
d:
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = k1
	Es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Es
	if base.I32_wrap_i64(k1) != 0 {
		goto bp
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = base.F64_convert_i32_u(hf)
	k2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = k2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = k2
	Et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = Et
	Fn9424(m, a+6544, a+4800, br)
	b = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	Eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Eu
	Ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = Ev
bp:
	g = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = g
	Ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = Ew
	w = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	sf = *(*int32)(unsafe.Add(b, uint32(he)+12))
	if sf == 0 {
		goto bq
	}
	Ex = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Ex
	Ey = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Ey
	k3 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = k3
	k4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = k4
	Ez = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = Ez
	EA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = EA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = k3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = k4
	Fn9303(m, a+6544, a+4784, a+4768, -378767545)
	b = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	EB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = EB
	EC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = EC
	sh = base.B2i32(g&4294967295 != 4)
	if g&4294967295 != 4 {
		goto br
	}
	k5 = 4627448617123184640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = k5
	k6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = k6
	ED = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = ED
	EE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = EE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = k5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = k6
	Fn9070(m, a+6544, 11, a+4736, a+4720)
	b = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	EF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = EF
	EG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = EG
	G8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	an = G8
bs:
	if base.F64_lt(base.F64_abs(an), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	hl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
bu:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_convert_i32_u(hl & 255)
	if g&4294967295 != 4 {
		goto bv
	}
	k7 = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = k7
	k8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = k8
	EJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = EJ
	EK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = EK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = k7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = k8
	Fn9070(m, a+6544, 11, a+4688, a+4672)
	b = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	EL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = EL
	EM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = EM
	Ha = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	ap = Ha
bw:
	if base.F64_lt(base.F64_abs(ap), float64(9.223372036854776e+18)) == 0 {
		goto bx
	}
	hp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
by:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(hp & 255)
	if g&4294967295 != 4 {
		goto bz
	}
	k9 = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = k9
	la = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = la
	EP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = EP
	EQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = EQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = k9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = la
	Fn9070(m, a+6544, 11, a+4640, a+4624)
	b = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	ER = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = ER
	ES = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ES
	Hc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	ar = Hc
bA:
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) == 0 {
		goto bB
	}
	ht = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
bC:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = base.F64_convert_i32_u(ht & 255)
	if g&4294967295 != 4 {
		goto bD
	}
	lb = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = lb
	lc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = lc
	EV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = EV
	EW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = EW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = lb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = lc
	Fn9070(m, a+6544, 6, a+4592, a+4576)
	b = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	EX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = EX
	EY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = EY
bE:
	E1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = E1
	E2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = E2
	E3 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	E4 = *(*int64)(unsafe.Add(b, uint32(l0)))
	E5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = E5
	E6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = E6
	E7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = E7
	E8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = E8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = E4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = E3
	E9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = E9
	Fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = Fa
	Fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = Fb
	Fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = Fc
	Fn9924(m, a+6544, a+4560, a+4544, a+4528, a+4512, a+4496, a+4480)
	b = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	Fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Fd
	Fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Fe
bF:
	hL = br + 1
	hM = *(*int32)(unsafe.Add(b, uint32(bF)))
	if hL < hM {
		br = hL
		hh = hM
		ct = ct + 8
		goto bn
	}
bm:
	m.G0 = a + 9504
	return
ak:
	b4 = b2 + -1
	if uint32(b4) < 4 {
		goto bG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_mul(r, float64(2.3283064365386963e-10))
	h7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = h7
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = te
	Fn9075(m, a+6544, a+5040)
	b = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = tf
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = tg
	aA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if base.F64_lt(base.F64_abs(aA), float64(9.223372036854776e+18)) == 0 {
		goto bH
	}
	ec = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
bI:
	aB = base.F64_mul(base.F64_convert_i32_s(b2+-5), float64(8))
	if base.F64_lt(base.F64_abs(aB), float64(9.223372036854776e+18)) == 0 {
		goto bJ
	}
	ee = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
bK:
	eh = int32(uint32(ec) >> (uint(ee) % 32))
bL:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = base.F64_convert_i32_u(eh & 255)
	if base.I32_wrap_i64(bI) != 72 {
		goto bM
	}
	ok = *(*int32)(unsafe.Add(b, uint32(d+ea)+12))
	if ok == 0 {
		goto bN
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = h8
	Fn10157(m, a+6544, a+4960, 111680, 4477056)
	b = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = cx
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = th
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = tk
	Fn9870(m, a+6544, a+4944, a+4928, a+4912)
	b = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = tm
bO:
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = tu
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = tv
bP:
	if 1 <= b4 {
		b2 = b4
		b3 = b3 + -8
		goto be
	}
	goto bh
bG:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = r
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		eg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
		goto bQ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ef = 0
		goto bR
	}
	lC = float64(4.294967296e+09)
	cU = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), lC)), r)
	if base.F64_lt(cU, float64(0)) != 0 {
		goto bS
	}
	lD = cU
bT:
	ef = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lD))
bR:
	eg = ef
bQ:
	eh = int32(uint32(eg) >> (uint(b3) % 32))
	goto bL
bH:
	if 9218868437227405311 < base.I64_reinterpret_f64(aA)&9223372036854775807 {
		eb = 0
		goto bU
	}
	ly = float64(4.294967296e+09)
	cS = base.F64_copysign(base.F64_sub(aA, base.F64_mul(base.F64_trunc(base.F64_mul(aA, float64(2.3283064365386963e-10))), ly)), aA)
	if base.F64_lt(cS, float64(0)) != 0 {
		goto bV
	}
	lz = cS
bW:
	eb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lz))
bU:
	ec = eb
	goto bI
bV:
	lz = base.F64_add(cS, ly)
	goto bW
bJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(aB)&9223372036854775807 {
		ed = 0
		goto bX
	}
	lA = float64(4.294967296e+09)
	cT = base.F64_copysign(base.F64_sub(aB, base.F64_mul(base.F64_trunc(base.F64_mul(aB, float64(2.3283064365386963e-10))), lA)), aB)
	if base.F64_lt(cT, float64(0)) != 0 {
		goto bY
	}
	lB = cT
bZ:
	ed = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lB))
bX:
	ee = ed
	goto bK
bY:
	lB = base.F64_add(cT, lA)
	goto bZ
bS:
	lD = base.F64_add(cU, lC)
	goto bT
bM:
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = ib
	Fn10157(m, a+6544, a+5024, 111680, 6253584)
	b = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = cz
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = tx
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = tz
	Fn9870(m, a+6544, a+5008, a+4992, a+4976)
	b = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = tA
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = tB
	goto bP
bN:
	bx = Fn10049(m, d9, 72)
	b = m.M
	by = d + bx
	*(*int64)(unsafe.Add(b, uint32(by)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(by)+4)) = bx + 16
	ei = 0
	*(*int32)(unsafe.Add(b, uint32(by))) = ei
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = to
	Fn10109(m, bx, ei, a+4896)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(by))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = base.F64_convert_i32_u(bx)
	ia = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = ia
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = tq
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = tr
	Fn9301(m, a+6544, a+4880, a+4864)
	b = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ts
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = tt
	goto bO
bj:
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = tC
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = tD
	Fn9872(m, a+6544, a+4848)
	b = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = tE
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = tF
	goto bk
am:
	o = base.I32_wrap_i64(id)
	ou = base.B2i32(o != 72)
	ov = base.B2i32(o&-129 != 67)
	bp = 0
	cV = float64(0)
b0:
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = tN
	bJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bJ
	cW = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cW
	bt = base.F64_mul(cW, float64(4))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bt
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = u
	l = base.F64_add(u, bt)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = l
	if o != 72 {
		goto b1
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto an
	}
	x = base.I32_trunc_sat_f64_u(l)
b2:
	if 2147483646 < uint32(x) {
		goto ao
	}
	if base.F64_ne(l, base.F64_convert_i32_u(x)) != 0 {
		goto ao
	}
	Gd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	ek = base.I32_trunc_sat_f64_u(Gd)
	b5 = d + ek
	ow = *(*int32)(unsafe.Add(b, uint32(b5)))
	if uint32(ow) <= uint32(x) {
		goto e
	}
	ox = *(*int32)(unsafe.Add(b, uint32(b5)+8))
	if uint32(ox) <= uint32(x) {
		goto e
	}
	oy = *(*int32)(unsafe.Add(b, uint32(b5)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+oy+x<<3)))
	if H == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(H) {
		goto b3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = H
f:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ig
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = t6
	if base.I32_wrap_i64(ig) != 0 {
		goto b4
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = base.F64_convert_i32_u(ek)
	ih = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = ih
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = ih
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = t7
	Fn9424(m, a+7264, a+4080, x)
	b = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
b4:
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = t9
g:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	if base.I32_wrap_i64(ii) != 4 {
		goto b5
	}
	ij = 4627448617123184640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = ij
	ik = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = ik
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = ua
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = ub
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ik
	Fn9070(m, a+6544, 9, a+4048, a+4032)
	b = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = uc
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ud
b6:
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = uh
	bK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bK
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = bK
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bK
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = l
	aD = base.F64_add(l, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = aD
	if o != 72 {
		goto b7
	}
	if base.F64_gt(aD, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	y = base.I32_trunc_sat_f64_u(aD)
b8:
	if 2147483646 < uint32(y) {
		goto aq
	}
	if base.F64_ne(aD, base.F64_convert_i32_u(y)) != 0 {
		goto aq
	}
	Ge = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	ep = base.I32_trunc_sat_f64_u(Ge)
	b6 = d + ep
	oF = *(*int32)(unsafe.Add(b, uint32(b6)))
	if uint32(oF) <= uint32(y) {
		goto h
	}
	oG = *(*int32)(unsafe.Add(b, uint32(b6)+8))
	if uint32(oG) <= uint32(y) {
		goto h
	}
	oH = *(*int32)(unsafe.Add(b, uint32(b6)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+oH+y<<3)))
	if I == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(I) {
		goto b9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = I
i:
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = im
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = uy
	if base.I32_wrap_i64(im) != 0 {
		goto ca
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = base.F64_convert_i32_u(ep)
	in = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = in
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = in
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = uz
	Fn9424(m, a+7152, a+3920, y)
	b = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
ca:
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = uA
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = uB
j:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if base.I32_wrap_i64(io) != 4 {
		goto cb
	}
	ip = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = ip
	iq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = iq
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = uC
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = uD
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = ip
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = iq
	Fn9070(m, a+6544, 9, a+3888, a+3872)
	b = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = uE
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = uF
cc:
	aF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	if base.F64_lt(base.F64_abs(aF), float64(9.223372036854776e+18)) == 0 {
		goto cd
	}
	eu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
ce:
	aG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	if base.F64_lt(base.F64_abs(aG), float64(9.223372036854776e+18)) == 0 {
		goto cf
	}
	ew = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
cg:
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bL
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bL
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bL
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = l
	aH = base.F64_add(l, float64(2))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = aH
	if o != 72 {
		goto ch
	}
	if base.F64_gt(aH, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	z = base.I32_trunc_sat_f64_u(aH)
ci:
	if 2147483646 < uint32(z) {
		goto as
	}
	if base.F64_ne(aH, base.F64_convert_i32_u(z)) != 0 {
		goto as
	}
	Gf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	ey = base.I32_trunc_sat_f64_u(Gf)
	b7 = d + ey
	oO = *(*int32)(unsafe.Add(b, uint32(b7)))
	if uint32(oO) <= uint32(z) {
		goto k
	}
	oP = *(*int32)(unsafe.Add(b, uint32(b7)+8))
	if uint32(oP) <= uint32(z) {
		goto k
	}
	oQ = *(*int32)(unsafe.Add(b, uint32(b7)+4))
	J = *(*int64)(unsafe.Add(b, uint32(d+oQ+z<<3)))
	if J == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(J) {
		goto cj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = J
l:
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = is
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = uY
	if base.I32_wrap_i64(is) != 0 {
		goto ck
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = base.F64_convert_i32_u(ey)
	it = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = it
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = it
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = uZ
	Fn9424(m, a+7056, a+3760, z)
	b = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
ck:
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = u0
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = u1
m:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if base.I32_wrap_i64(iu) != 4 {
		goto cl
	}
	iv = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = iv
	iw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = iw
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = u2
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = u3
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = iw
	Fn9070(m, a+6544, 9, a+3728, a+3712)
	b = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = u4
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = u5
	Gg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	ah = Gg
cm:
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto cn
	}
	eD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
co:
	bM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bM
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = bM
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = bM
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = l
	aJ = base.F64_add(l, float64(3))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = aJ
	eE = ew | eu | eD
	if o != 72 {
		goto cp
	}
	if base.F64_gt(aJ, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) == 0 {
		goto at
	}
	A = base.I32_trunc_sat_f64_u(aJ)
cq:
	if 2147483646 < uint32(A) {
		goto au
	}
	if base.F64_ne(aJ, base.F64_convert_i32_u(A)) != 0 {
		goto au
	}
	Gh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	eG = base.I32_trunc_sat_f64_u(Gh)
	b8 = d + eG
	oX = *(*int32)(unsafe.Add(b, uint32(b8)))
	if uint32(oX) <= uint32(A) {
		goto n
	}
	oY = *(*int32)(unsafe.Add(b, uint32(b8)+8))
	if uint32(oY) <= uint32(A) {
		goto n
	}
	oZ = *(*int32)(unsafe.Add(b, uint32(b8)+4))
	K = *(*int64)(unsafe.Add(b, uint32(d+oZ+A<<3)))
	if K == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(K) {
		goto cr
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = K
o:
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = iy
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = vo
	if base.I32_wrap_i64(iy) != 0 {
		goto cs
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = base.F64_convert_i32_u(eG)
	iz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = iz
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = iz
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = vp
	Fn9424(m, a+6960, a+3600, A)
	b = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
cs:
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = vq
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = vr
p:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = base.F64_convert_i32_u(eE)
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	if base.I32_wrap_i64(iA) != 4 {
		goto ct
	}
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = vs
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = vt
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = vu
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = vv
	Fn9070(m, a+6944, 7, a+3568, a+3552)
	b = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	Gi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	ai = Gi
cu:
	if base.F64_lt(base.F64_abs(ai), float64(9.223372036854776e+18)) == 0 {
		goto cv
	}
	eL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
cw:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = base.F64_convert_i32_s(eL)
	if bp == 2147483647 {
		goto av
	}
	if base.F64_ne(cW, cV) != 0 {
		goto av
	}
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = vy
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = vz
	Gj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	Fn10112(m, base.I32_trunc_sat_f64_u(Gj), bp, a+3488)
	b = m.M
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = vA
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = vB
cx:
	eM = bp + 1
	if eM != 16 {
		bp = eM
		cV = base.F64_add(cV, float64(1))
		goto b0
	}
	k = 16
	bq = d + 112
	c5 = float64(16)
cy:
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = vI
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = vJ
	iB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iB
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iB
	eN = k + -16
	c6 = base.F64_convert_i32_s(eN)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c6
	if 15 < uint32(k) {
		B = eN
		goto cz
	}
	if base.F64_gt(c6, float64(0)) != 0 {
		goto cA
	}
	eO = 0
cB:
	B = eO
cz:
	if 2147483646 < uint32(B) {
		goto aw
	}
	if base.F64_ne(c6, base.F64_convert_i32_u(B)) != 0 {
		goto aw
	}
	Gk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	eP = base.I32_trunc_sat_f64_u(Gk)
	b9 = d + eP
	o7 = *(*int32)(unsafe.Add(b, uint32(b9)))
	if uint32(o7) <= uint32(B) {
		goto q
	}
	o8 = *(*int32)(unsafe.Add(b, uint32(b9)+8))
	if uint32(o8) <= uint32(B) {
		goto q
	}
	o9 = *(*int32)(unsafe.Add(b, uint32(b9)+4))
	L = *(*int64)(unsafe.Add(b, uint32(d+o9+B<<3)))
	if L == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(L) {
		goto cC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = L
r:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = iD
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = vQ
	if base.I32_wrap_i64(iD) != 0 {
		goto cD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = base.F64_convert_i32_u(eP)
	iE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iE
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = vR
	Fn9424(m, a+7296, a+3440, B)
	b = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
cD:
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = vS
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = vT
cE:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 37
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = vU
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = vV
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = p
	vW = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	Gl = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = Gl
	bz = k + -15
	s = base.F64_convert_i32_s(bz)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = vW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	pc = base.B2i32(14 < uint32(k))
	if 14 < uint32(k) {
		C = bz
		goto cF
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto cG
	}
	eQ = 0
cH:
	C = eQ
cF:
	if 2147483646 < uint32(C) {
		goto ax
	}
	if base.F64_ne(s, base.F64_convert_i32_u(C)) != 0 {
		goto ax
	}
	Gm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	eR = base.I32_trunc_sat_f64_u(Gm)
	ca = d + eR
	pd = *(*int32)(unsafe.Add(b, uint32(ca)))
	if uint32(pd) <= uint32(C) {
		goto s
	}
	pe = *(*int32)(unsafe.Add(b, uint32(ca)+8))
	if uint32(pe) <= uint32(C) {
		goto s
	}
	pf = *(*int32)(unsafe.Add(b, uint32(ca)+4))
	N = *(*int64)(unsafe.Add(b, uint32(d+pf+C<<3)))
	if N == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(N) {
		goto cI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = N
t:
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = iG
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = v1
	if base.I32_wrap_i64(iG) != 0 {
		goto cJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = base.F64_convert_i32_u(eR)
	iH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = iH
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = v2
	Fn9424(m, a+7216, a+3392, C)
	b = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
cJ:
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = v4
cK:
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = bN
	iI = 4619567317775286272
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = iI
	iJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = iJ
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = v6
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bN
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = v8
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = iJ
	Fn9876(m, a+6544, a+3376, a+3360, a+3344, a+3328)
	b = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = wa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = p
	wb = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = wb
	Gn = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Gn
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = s
	if 14 < uint32(k) {
		D = bz
		goto cL
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto cM
	}
	eS = 0
cN:
	D = eS
cL:
	if 2147483646 < uint32(D) {
		goto ay
	}
	if base.F64_ne(s, base.F64_convert_i32_u(D)) != 0 {
		goto ay
	}
	Go = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	eT = base.I32_trunc_sat_f64_u(Go)
	cb = d + eT
	pj = *(*int32)(unsafe.Add(b, uint32(cb)))
	if uint32(pj) <= uint32(D) {
		goto u
	}
	pk = *(*int32)(unsafe.Add(b, uint32(cb)+8))
	if uint32(pk) <= uint32(D) {
		goto u
	}
	pl = *(*int32)(unsafe.Add(b, uint32(cb)+4))
	O = *(*int64)(unsafe.Add(b, uint32(d+pl+D<<3)))
	if O == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(O) {
		goto cO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = O
v:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = iL
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = wi
	if base.I32_wrap_i64(iL) != 0 {
		goto cP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = base.F64_convert_i32_u(eT)
	iM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = iM
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = iM
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = wj
	Fn9424(m, a+7136, a+3280, D)
	b = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
cP:
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = wk
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = wl
cQ:
	bO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = bO
	iN = 4625759767262920704
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = iN
	iO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = iO
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = wm
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = wn
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bO
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = wo
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = wp
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iO
	Fn9876(m, a+6544, a+3264, a+3248, a+3232, a+3216)
	b = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cB
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = wq
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if base.I32_wrap_i64(iP) == 4 {
		goto cR
	}
	if cB&4294967295 != 4 {
		goto cS
	}
cR:
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ws
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = wu
	Fn9070(m, a+7120, 8, a+3168, a+3152)
	b = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
cT:
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = wz
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = wA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = s
	if 14 < uint32(k) {
		E = bz
		goto cU
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto cV
	}
	e0 = 0
cW:
	E = e0
cU:
	if 2147483646 < uint32(E) {
		goto az
	}
	if base.F64_ne(s, base.F64_convert_i32_u(E)) != 0 {
		goto az
	}
	Gp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	e1 = base.I32_trunc_sat_f64_u(Gp)
	cc = d + e1
	ps = *(*int32)(unsafe.Add(b, uint32(cc)))
	if uint32(ps) <= uint32(E) {
		goto w
	}
	pt = *(*int32)(unsafe.Add(b, uint32(cc)+8))
	if uint32(pt) <= uint32(E) {
		goto w
	}
	pu = *(*int32)(unsafe.Add(b, uint32(cc)+4))
	P = *(*int64)(unsafe.Add(b, uint32(d+pu+E<<3)))
	if P == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(P) {
		goto cX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = P
x:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = iR
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = wH
	if base.I32_wrap_i64(iR) != 0 {
		goto cY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = base.F64_convert_i32_u(e1)
	iS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = iS
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = iS
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = wI
	Fn9424(m, a+6544, a+3104, E)
	b = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = wJ
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = wK
cY:
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = wL
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = wM
cZ:
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if base.I32_wrap_i64(iT) != 4 {
		goto c0
	}
	iU = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = iU
	iV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = iV
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = wN
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = wO
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iU
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iV
	Fn9070(m, a+6544, 11, a+3072, a+3056)
	b = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = wP
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = wQ
c1:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if base.I32_wrap_i64(iW) != 4 {
		goto c2
	}
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = wT
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = wV
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = wW
	Fn9070(m, a+7040, 8, a+3024, a+3008)
	b = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	fa = base.B2i32(wX == 1)
c3:
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if w0 != 1 {
		goto aA
	}
	if fa == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = 1
	Gq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	Gr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = base.F64_add(Gq, Gr)
c4:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = 1
	fb = k + -7
	dc = base.F64_convert_i32_s(fb)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = dc
	if 6 < uint32(k) {
		F = fb
		goto c5
	}
	if base.F64_gt(dc, float64(0)) != 0 {
		goto c6
	}
	fc = 0
c7:
	F = fc
c5:
	if 2147483646 < uint32(F) {
		goto aB
	}
	if base.F64_ne(dc, base.F64_convert_i32_u(F)) != 0 {
		goto aB
	}
	Gs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	fd = base.I32_trunc_sat_f64_u(Gs)
	cd = d + fd
	pC = *(*int32)(unsafe.Add(b, uint32(cd)))
	if uint32(pC) <= uint32(F) {
		goto y
	}
	pD = *(*int32)(unsafe.Add(b, uint32(cd)+8))
	if uint32(pD) <= uint32(F) {
		goto y
	}
	pE = *(*int32)(unsafe.Add(b, uint32(cd)+4))
	Q = *(*int64)(unsafe.Add(b, uint32(d+pE+F<<3)))
	if Q == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(Q) {
		goto c8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = Q
z:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = iY
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = w9
	if base.I32_wrap_i64(iY) != 0 {
		goto c9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = base.F64_convert_i32_u(fd)
	iZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = iZ
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = xa
	Fn9424(m, a+6544, a+2928, F)
	b = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = xb
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = xc
c9:
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = xd
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = xe
da:
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	if xf != 1 {
		goto aC
	}
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	if xg != 1 {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = 1
	Gt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	Gu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = base.F64_add(Gt, Gu)
db:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = p
	xn = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = xn
	Gv = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = Gv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = 1
	h = k + -2
	aQ = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = aQ
	dd = base.F64_convert_i32_u(h)
	pI = base.B2i32(2147483646 < uint32(h))
	if 2147483646 < uint32(h) {
		goto aD
	}
	if base.F64_ne(aQ, dd) != 0 {
		goto aD
	}
	Gw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	fe = base.I32_trunc_sat_f64_u(Gw)
	ce = d + fe
	pJ = *(*int32)(unsafe.Add(b, uint32(ce)))
	if uint32(pJ) <= uint32(h) {
		goto A
	}
	pK = *(*int32)(unsafe.Add(b, uint32(ce)+8))
	if uint32(pK) <= uint32(h) {
		goto A
	}
	pL = *(*int32)(unsafe.Add(b, uint32(ce)+4))
	R = *(*int64)(unsafe.Add(b, uint32(bq+pL)))
	if R == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(R) {
		goto dc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = R
B:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = i1
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = xu
	if base.I32_wrap_i64(i1) != 0 {
		goto dd
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = base.F64_convert_i32_u(fe)
	i2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = i2
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = xv
	Fn9424(m, a+6896, a+2848, h)
	b = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
dd:
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = xw
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = xx
de:
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = bP
	i3 = 4625478292286210048
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = i3
	i4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = i4
	xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = xy
	xz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = xz
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bP
	xA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = xA
	xB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = xB
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = i4
	Fn9876(m, a+6544, a+2832, a+2816, a+2800, a+2784)
	b = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	xC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = xC
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = xD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = aQ
	xE = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = xE
	Gx = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = Gx
	if 2147483646 < uint32(h) {
		goto aE
	}
	if base.F64_ne(aQ, dd) != 0 {
		goto aE
	}
	Gy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	ff = base.I32_trunc_sat_f64_u(Gy)
	cf = d + ff
	pP = *(*int32)(unsafe.Add(b, uint32(cf)))
	if uint32(pP) <= uint32(h) {
		goto C
	}
	pQ = *(*int32)(unsafe.Add(b, uint32(cf)+8))
	if uint32(pQ) <= uint32(h) {
		goto C
	}
	pR = *(*int32)(unsafe.Add(b, uint32(cf)+4))
	S = *(*int64)(unsafe.Add(b, uint32(bq+pR)))
	if S == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(S) {
		goto df
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = S
D:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = i6
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = xJ
	if base.I32_wrap_i64(i6) != 0 {
		goto dg
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = base.F64_convert_i32_u(ff)
	i7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = i7
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = xK
	Fn9424(m, a+6832, a+2736, h)
	b = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
dg:
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = xL
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = xM
dh:
	bQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = bQ
	i8 = 4626041242239631360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = i8
	i9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = i9
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = xN
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = xO
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bQ
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = xP
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = xQ
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = i8
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = i9
	Fn9876(m, a+6544, a+2720, a+2704, a+2688, a+2672)
	b = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = cC
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = xR
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	if base.I32_wrap_i64(ja) == 4 {
		goto di
	}
	if cC&4294967295 != 4 {
		goto dj
	}
di:
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = xS
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = xT
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = xU
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = xV
	Fn9070(m, a+6544, 8, a+2624, a+2608)
	b = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	Gz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	bR = xW
	dg = Gz
dk:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = bR
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = aQ
	if 2147483646 < uint32(h) {
		goto aF
	}
	if base.F64_ne(aQ, dd) != 0 {
		goto aF
	}
	GA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	fm = base.I32_trunc_sat_f64_u(GA)
	cg = d + fm
	pY = *(*int32)(unsafe.Add(b, uint32(cg)))
	if uint32(pY) <= uint32(h) {
		goto E
	}
	pZ = *(*int32)(unsafe.Add(b, uint32(cg)+8))
	if uint32(pZ) <= uint32(h) {
		goto E
	}
	p0 = *(*int32)(unsafe.Add(b, uint32(cg)+4))
	T = *(*int64)(unsafe.Add(b, uint32(bq+p0)))
	if T == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(T) {
		goto dl
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = T
F:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = jc
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = x5
	if base.I32_wrap_i64(jc) != 0 {
		goto dm
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = base.F64_convert_i32_u(fm)
	jd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = jd
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = jd
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = x6
	Fn9424(m, a+6768, a+2560, h)
	b = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
dm:
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = x7
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = x8
dn:
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if base.I32_wrap_i64(je) != 4 {
		goto do
	}
	jf = 4621819117588971520
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = jf
	jg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = jg
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ya
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = jg
	Fn9070(m, a+6544, 11, a+2528, a+2512)
	b = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = yc
dp:
	if base.I32_wrap_i64(bR) != 4 {
		goto dq
	}
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = yg
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = yh
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = yi
	Fn9070(m, a+6752, 8, a+2480, a+2464)
	b = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	fu = base.B2i32(yj == 1)
dr:
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	if ym != 1 {
		goto aG
	}
	if fu == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = 1
	GC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	GD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = base.F64_add(GC, GD)
	ch = a + 6736
aH:
	aV = *(*float64)(unsafe.Add(b, uint32(ch)))
	if base.F64_lt(base.F64_abs(aV), float64(9.223372036854776e+18)) == 0 {
		goto ds
	}
	fw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
dt:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = base.F64_convert_i32_s(fw)
du:
	GE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	bu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if base.F64_gt(bu, float64(-1)) == 0 {
		goto aI
	}
	if base.F64_lt(bu, float64(4.294967296e+09)) == 0 {
		goto aI
	}
	bA = base.I32_trunc_sat_f64_u(bu)
dv:
	if 2147483646 < uint32(bA) {
		goto aJ
	}
	if base.F64_ne(bu, base.F64_convert_i32_u(bA)) != 0 {
		goto aJ
	}
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = yv
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = yw
	Fn10112(m, base.I32_trunc_sat_f64_u(GE), bA, a+2320)
	b = m.M
dw:
	fy = k + 1
	if fy != 64 {
		k = fy
		bq = bq + 8
		c5 = base.F64_add(c5, float64(1))
		goto cy
	}
	GF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	q = base.I32_trunc_sat_f64_u(GF)
	e = d + q
	qb = *(*int32)(unsafe.Add(b, uint32(e)))
	if qb == 0 {
		goto G
	}
	qc = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if qc == 0 {
		goto G
	}
	qd = *(*int32)(unsafe.Add(b, uint32(e)+4))
	U = *(*int64)(unsafe.Add(b, uint32(d+qd)))
	if U == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(U) {
		goto dx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = U
H:
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jl
	yD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = yD
	if base.I32_wrap_i64(jl) != 0 {
		goto dy
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = base.F64_convert_i32_u(q)
	jm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = jm
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = yE
	Fn9424(m, a+6544, a+2304, 0)
	b = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = yF
	yG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = yG
dy:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = jn
	qf = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qf) < 2 {
		goto I
	}
	qg = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qg) <= 1 {
		goto I
	}
	qh = *(*int32)(unsafe.Add(b, uint32(e)+4))
	V = *(*int64)(unsafe.Add(b, uint32(d+qh)+8))
	if V == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(V) {
		goto dz
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = V
J:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jq
	yH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = yH
	if base.I32_wrap_i64(jq) != 0 {
		goto dA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = base.F64_convert_i32_u(q)
	jr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = jr
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = jr
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = yI
	Fn9424(m, a+7328, a+2288, 1)
	b = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
dA:
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = jt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = js
	qj = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qj) < 3 {
		goto K
	}
	qk = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qk) <= 2 {
		goto K
	}
	ql = *(*int32)(unsafe.Add(b, uint32(e)+4))
	W = *(*int64)(unsafe.Add(b, uint32(d+ql)+16))
	if W == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(W) {
		goto dB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = W
L:
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = jv
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = yJ
	if base.I32_wrap_i64(jv) != 0 {
		goto dC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = base.F64_convert_i32_u(q)
	jw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = jw
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = jw
	yK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = yK
	Fn9424(m, a+6544, a+2272, 2)
	b = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	yL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = yL
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = yM
dC:
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = jy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = jy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = jx
	qn = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qn) < 4 {
		goto M
	}
	qo = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qo) <= 3 {
		goto M
	}
	qp = *(*int32)(unsafe.Add(b, uint32(e)+4))
	X = *(*int64)(unsafe.Add(b, uint32(d+qp)+24))
	if X == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(X) {
		goto dD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = X
N:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = jA
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = yN
	if base.I32_wrap_i64(jA) != 0 {
		goto dE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = base.F64_convert_i32_u(q)
	jB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = jB
	yO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = yO
	Fn9424(m, a+6544, a+2256, 3)
	b = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	yP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = yP
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = yQ
dE:
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = jC
	qr = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qr) < 5 {
		goto O
	}
	qs = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qs) <= 4 {
		goto O
	}
	qt = *(*int32)(unsafe.Add(b, uint32(e)+4))
	Y = *(*int64)(unsafe.Add(b, uint32(d+qt)+32))
	if Y == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(Y) {
		goto dF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = Y
P:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jF
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = yR
	if base.I32_wrap_i64(jF) != 0 {
		goto dG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = base.F64_convert_i32_u(q)
	jG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = jG
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = jG
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = yS
	Fn9424(m, a+6544, a+2240, 4)
	b = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = yT
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = yU
dG:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = jH
	qv = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qv) < 6 {
		goto Q
	}
	qw = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qw) <= 5 {
		goto Q
	}
	qx = *(*int32)(unsafe.Add(b, uint32(e)+4))
	Z = *(*int64)(unsafe.Add(b, uint32(d+qx)+40))
	if Z == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(Z) {
		goto dH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = Z
R:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jK
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = yV
	if base.I32_wrap_i64(jK) != 0 {
		goto dI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = base.F64_convert_i32_u(q)
	jL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = jL
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = yW
	Fn9424(m, a+6544, a+2224, 5)
	b = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = yX
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = yY
dI:
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = jM
	qz = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qz) < 7 {
		goto S
	}
	qA = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qA) <= 6 {
		goto S
	}
	qB = *(*int32)(unsafe.Add(b, uint32(e)+4))
	aa = *(*int64)(unsafe.Add(b, uint32(d+qB)+48))
	if aa == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(aa) {
		goto dJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = aa
T:
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = jP
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = yZ
	if base.I32_wrap_i64(jP) != 0 {
		goto dK
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = base.F64_convert_i32_u(q)
	jQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = jQ
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = jQ
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = y0
	Fn9424(m, a+7248, a+2208, 6)
	b = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
dK:
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = jS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = jS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = jR
	qD = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(qD) < 8 {
		goto U
	}
	qE = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(qE) <= 7 {
		goto U
	}
	qF = *(*int32)(unsafe.Add(b, uint32(e)+4))
	ab = *(*int64)(unsafe.Add(b, uint32(d+qF)+56))
	if ab == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(ab) {
		goto dL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ab
V:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = jU
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = y1
	if base.I32_wrap_i64(jU) != 0 {
		goto dM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = base.F64_convert_i32_u(q)
	jV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = jV
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = jV
	y2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = y2
	Fn9424(m, a+6544, a+2192, 7)
	b = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	y3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = y3
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = y4
dM:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = jX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = jX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = jW
	n = 0
	dl = float64(0)
	bB = d
dN:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 37
	y5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = y5
	y6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = y6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = p
	jY = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	GG = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = GG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jY
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = bS
	jZ = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = jZ
	j0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = j0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = jY
	y7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = y7
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bS
	y8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = y8
	y9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = y9
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = j0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = jZ
	Fn9876(m, a+6544, a+2176, a+2160, a+2144, a+2128)
	b = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	za = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = za
	zb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = zb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = p
	j1 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	GH = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = GH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = j1
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = bT
	j2 = 4622382067542392832
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = j2
	j3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = j3
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = j1
	zc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = zc
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bT
	zd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = zd
	ze = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ze
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = j3
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = j2
	Fn9876(m, a+6544, a+2112, a+2096, a+2080, a+2064)
	b = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cD
	zf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = zf
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if base.I32_wrap_i64(j4) == 4 {
		goto dO
	}
	if cD&4294967295 != 4 {
		goto dP
	}
dO:
	zg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = zg
	zh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = zh
	zi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = zi
	zj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = zj
	Fn9070(m, a+6544, 8, a+2016, a+2000)
	b = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	zk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = zk
	zl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = zl
dQ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 37
	zq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = zq
	zr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = zr
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = p
	j5 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	GI = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = GI
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = bU
	j6 = 4627730092099895296
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = j6
	j7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = j5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = j5
	zs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = zs
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bU
	zt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = zt
	zu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = zu
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = j6
	Fn9876(m, a+7184, a+1984, a+1968, a+1952, a+1936)
	b = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if base.I32_wrap_i64(j8) == 4 {
		goto dR
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if j9&4294967295 != 4 {
		goto dS
	}
dR:
	zv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = zv
	zw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = zw
	zx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = zx
	zy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = zy
	Fn9070(m, a+6544, 8, a+1888, a+1872)
	b = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ka
	zz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = zz
	fL = base.B2i32(ka == 1)
dT:
	zE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if zE != 1 {
		goto aK
	}
	if fL == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	GJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	GK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(GJ, GK)
dU:
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	if base.I32_wrap_i64(kb) == 4 {
		goto dV
	}
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	if kc&4294967295 != 4 {
		goto dW
	}
dV:
	zL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = zL
	zM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = zM
	zN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = zN
	zO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = zO
	Fn9070(m, a+6544, 6, a+1792, a+1776)
	b = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	zP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = zP
	zQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = zQ
dX:
	zV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = zV
	zW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = zW
	zX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = zX
	zY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = zY
	Fn9067(m, a+7104, a+1760)
	b = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	qV = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if qV != 4 {
		goto dY
	}
	GL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	Fn9010(m, a+6544, 1, float64(0), GL)
	b = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	GM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	Fn9010(m, a+7088, 1, GM, float64(1))
	b = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	zZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	cE = zZ
dZ:
	if base.I32_wrap_i64(cE) == 4 {
		goto d0
	}
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	if ke&4294967295 != 4 {
		goto d1
	}
d0:
	z0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = z0
	z1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = z1
	z2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = z2
	z3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = z3
	Fn9070(m, a+6544, 6, a+1712, a+1696)
	b = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kf
	z4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = z4
	cF = kf
d2:
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	if base.I32_wrap_i64(kh) == 4 {
		goto d3
	}
	if cF&4294967295 != 4 {
		goto d4
	}
d3:
	z9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = z9
	Aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = Aa
	Ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = Ab
	Ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = Ac
	Fn9070(m, a+6544, 8, a+1648, a+1632)
	b = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = ki
	Ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = Ad
	f6 = base.B2i32(ki == 1)
d5:
	Ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if Ai != 1 {
		goto aL
	}
	if f6 == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	GN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	GO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(GN, GO)
d6:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = p
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = 37
	mH = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = mH
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 1
	bv = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.I64_extend_i32_u(ci)
	if ci != 72 {
		goto d7
	}
	if n == 2147483647 {
		goto aM
	}
	if base.F64_ne(bv, bv) != 0 {
		goto aM
	}
	f7 = base.I32_trunc_sat_f64_u(mH)
	cj = d + f7
	q5 = *(*int32)(unsafe.Add(b, uint32(cj)))
	if uint32(q5) <= uint32(n) {
		goto W
	}
	q6 = *(*int32)(unsafe.Add(b, uint32(cj)+8))
	if uint32(q6) <= uint32(n) {
		goto W
	}
	q7 = *(*int32)(unsafe.Add(b, uint32(cj)+4))
	ac = *(*int64)(unsafe.Add(b, uint32(bB+q7)))
	if ac == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(ac) {
		goto d8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ac
X:
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = kk
	AH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = AH
	if base.I32_wrap_i64(kk) != 0 {
		goto d9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = base.F64_convert_i32_u(f7)
	kl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = kl
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = kl
	AI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = AI
	Fn9424(m, a+6544, a+1488, n)
	b = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	AJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = AJ
	AK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = AK
d9:
	AL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = AL
	AM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = AM
Y:
	AN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if AN != 1 {
		goto aN
	}
	AO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	if AO != 1 {
		goto aN
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = 1
	GP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	GQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = base.F64_add(GP, GQ)
ea:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = bv
	if n == 2147483647 {
		goto aO
	}
	if base.F64_ne(bv, dl) != 0 {
		goto aO
	}
	GR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	f8 = base.I32_trunc_sat_f64_u(GR)
	ck = d + f8
	rd = *(*int32)(unsafe.Add(b, uint32(ck)))
	if uint32(rd) <= uint32(n) {
		goto Z
	}
	re = *(*int32)(unsafe.Add(b, uint32(ck)+8))
	if uint32(re) <= uint32(n) {
		goto Z
	}
	rf = *(*int32)(unsafe.Add(b, uint32(ck)+4))
	ad = *(*int64)(unsafe.Add(b, uint32(bB+rf)))
	if ad == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(ad) {
		goto eb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ad
aa:
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = kn
	AZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = AZ
	if base.I32_wrap_i64(kn) != 0 {
		goto ec
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = base.F64_convert_i32_u(f8)
	ko = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = ko
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ko
	A0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = A0
	Fn9424(m, a+6544, a+1408, n)
	b = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	A1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = A1
	A2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = A2
ec:
	A3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = A3
	A4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = A4
ed:
	A5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	if A5 != 1 {
		goto aP
	}
	A6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	if A6 != 1 {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	GS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	GT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_add(GS, GT)
	cl = a + 6912
aQ:
	a7 = *(*float64)(unsafe.Add(b, uint32(cl)))
	if base.F64_lt(base.F64_abs(a7), float64(9.223372036854776e+18)) == 0 {
		goto ee
	}
	ga = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
ef:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = 1
	mK = base.F64_convert_i32_s(ga)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = mK
	ak = mK
eg:
	if base.F64_gt(ak, float64(-2.147483649e+09)) == 0 {
		goto aR
	}
	if base.F64_lt(ak, float64(2.147483648e+09)) == 0 {
		goto aR
	}
	cm = base.I32_trunc_sat_f64_s(ak)
eh:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = p
	kr = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	GV = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = GV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = kr
	bV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = bV
	ks = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = ks
	kt = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = kt
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = kr
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bV
	Bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = Bi
	Bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = Bj
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ks
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = kt
	Bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = Bk
	Fn9876(m, a+6544, a+1312, a+1296, a+1280, a+1264)
	b = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	Bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Bl
	Bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = p
	ku = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	GW = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = GW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ku
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = bW
	kv = 4623507967449235456
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = kv
	kw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = kw
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ku
	Bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Bn
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bW
	Bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = Bo
	Bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = Bp
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = kw
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = kv
	Fn9876(m, a+6544, a+1248, a+1232, a+1216, a+1200)
	b = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cH
	Bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = Bq
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if base.I32_wrap_i64(kx) == 4 {
		goto ei
	}
	if cH&4294967295 != 4 {
		goto ej
	}
ei:
	Br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = Br
	Bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Bs
	Bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Bt
	Bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = Bu
	Fn9070(m, a+6544, 8, a+1152, a+1136)
	b = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	Bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = Bv
	Bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = Bw
ek:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 37
	BB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = BB
	BC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = BC
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = p
	ky = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	GX = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = GX
	bX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = bX
	kz = 4626885667169763328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = kz
	kA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = kA
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ky
	BD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = BD
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bX
	BE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = BE
	BF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = BF
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = kA
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = kz
	Fn9876(m, a+7200, a+1120, a+1104, a+1088, a+1072)
	b = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if base.I32_wrap_i64(kB) == 4 {
		goto el
	}
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if kC&4294967295 != 4 {
		goto em
	}
el:
	BG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = BG
	BH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = BH
	BI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = BI
	BJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = BJ
	Fn9070(m, a+6544, 8, a+1024, a+1008)
	b = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	BK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = BK
	BL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = BL
en:
	BQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = BQ
	BR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = BR
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	bY = 4294967295
	kD = cI & bY
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	ru = base.B2i32(bs&bY == 4)
	if bs&bY == 4 {
		goto eo
	}
	if kD != 4 {
		goto ep
	}
eo:
	BS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = BS
	BT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = BT
	BU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = BU
	BV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = BV
	Fn9070(m, a+6544, 6, a+960, a+944)
	b = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	BW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = BW
	BX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = BX
eq:
	B2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = B2
	B3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = B3
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	kE = cJ & 4294967295
	if bs&bY == 4 {
		goto er
	}
	if kE != 4 {
		goto es
	}
er:
	B4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B4
	B5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = B5
	B6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = B6
	B7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = B7
	Fn9070(m, a+6544, 6, a+896, a+880)
	b = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = kF
	B8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = B8
	cK = kF
et:
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if base.I32_wrap_i64(kH) == 4 {
		goto eu
	}
	if cK&4294967295 != 4 {
		goto ev
	}
eu:
	Cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Cd
	Ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Ce
	Cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Cf
	Cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Cg
	Fn9070(m, a+6544, 8, a+832, a+816)
	b = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	Ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = Ch
	Ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = Ci
ew:
	Cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = Cn
	Co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = Co
	if kD == 4 {
		goto ex
	}
	if kE != 4 {
		goto ey
	}
ex:
	Cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Cp
	Cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Cq
	Cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Cr
	Cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Cs
	Fn9070(m, a+6544, 6, a+768, a+752)
	b = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kI
	Ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = Ct
	cL = kI
ez:
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	if base.I32_wrap_i64(kK) == 4 {
		goto eA
	}
	if cL&4294967295 != 4 {
		goto eB
	}
eA:
	Cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Cy
	Cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Cz
	CA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = CA
	CB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = CB
	Fn9070(m, a+6544, 8, a+704, a+688)
	b = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = kL
	CC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = CC
	gU = base.B2i32(kL == 1)
eC:
	CH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if CH != 1 {
		goto aS
	}
	if gU == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	GY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	GZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(GY, GZ)
	cn = a + 7040
aT:
	bm = *(*float64)(unsafe.Add(b, uint32(cn)))
	if base.F64_lt(base.F64_abs(bm), float64(9.223372036854776e+18)) == 0 {
		goto eD
	}
	gW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bm))
eE:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = 1
	nf = base.F64_convert_i32_s(gW)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = nf
	al = nf
eF:
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto aU
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto aU
	}
	gZ = base.I32_trunc_sat_f64_s(al)
eG:
	CT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = CT
	CU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = CU
	CV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	CW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = CW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = CV
	CX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	CY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = CY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = CX
	ng = base.F64_convert_i32_s(cm)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = ng
	kO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = kO
	CZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	if CZ != kO {
		goto eH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	G2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(G2, ng)
	co = a + 7344
aV:
	bn = *(*float64)(unsafe.Add(b, uint32(co)))
	if base.F64_lt(base.F64_abs(bn), float64(9.223372036854776e+18)) == 0 {
		goto eI
	}
	g1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
eJ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = base.F64_convert_i32_s(g1)
eK:
	Db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = Db
	Dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = Dc
	Dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	De = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = De
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = Dd
	Df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	Dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = Dg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = Df
	Dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = Dh
	Di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = Di
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = base.F64_convert_i32_s(gZ + cm)
	g2 = n + 1
	if g2 != 64 {
		n = g2
		dl = base.F64_add(dl, float64(1))
		bB = bB + 8
		goto dN
	}
	rQ = 8
	g3 = int32(*(*uint8)(unsafe.Add(b, _consts[336])))
	g4 = int32(*(*uint16)(unsafe.Add(b, uint32(g3<<1)+uint32(_consts[337]))))
	cp = g3 * 12
	bC = *(*int32)(unsafe.Add(b, uint32(cp)+uint32(_consts[338])))
	rR = *(*int32)(unsafe.Add(b, uint32(cp)+uint32(_consts[339])))
	if uint32(rR) <= uint32(bC) {
		goto eL
	}
	*(*int32)(unsafe.Add(b, uint32(cp)+uint32(_consts[338]))) = bC + g4
	rS = *(*int32)(unsafe.Add(b, _consts[340]))
	rT = 72
	*(*uint8)(unsafe.Add(b, uint32(rS+int32(uint32(bC)>>4)))) = uint8(rT)
	j = bC
eM:
	g5 = 0
	rV = *(*int32)(unsafe.Add(b, _consts[113]))
	bD = rV + j
	*(*int32)(unsafe.Add(b, uint32(bD)+12)) = g5
	*(*int32)(unsafe.Add(b, uint32(bD)+8)) = rQ
	*(*int32)(unsafe.Add(b, uint32(bD)+4)) = j + 16
	*(*int32)(unsafe.Add(b, uint32(bD))) = g5
	Dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = Dj
	Dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = Dk
	g6 = 0
	Fn10109(m, j, g6, a+512)
	b = m.M
	Dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Dl
	Dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Dm
	Fn10109(m, j, 1, a+496)
	b = m.M
	Dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = Dn
	Do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Do
	Fn10109(m, j, 2, a+480)
	b = m.M
	Dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = Dp
	Dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Dq
	Fn10109(m, j, 3, a+464)
	b = m.M
	Dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Dr
	Ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Ds
	Fn10109(m, j, 4, a+448)
	b = m.M
	Dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Dt
	Du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Du
	Fn10109(m, j, 5, a+432)
	b = m.M
	Dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = Dv
	Dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Dw
	Fn10109(m, j, 6, a+416)
	b = m.M
	Dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Dx
	Dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Dy
	Fn10109(m, j, 7, a+400)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = 72
	nj = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = nj
	cq = d + j
	G3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	g7 = base.I32_trunc_sat_f64_u(G3)
	cr = d + g7
	i = g6
	dO = float64(0)
	bE = d
eN:
	Dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Dz
	DA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = DA
	kR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = kR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = kR
	v = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = v
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = v
	rW = base.B2i32(i == 2147483647)
	if i == 2147483647 {
		goto aW
	}
	if base.F64_ne(v, v) != 0 {
		goto aW
	}
	rX = *(*int32)(unsafe.Add(b, uint32(cr)))
	if uint32(rX) <= uint32(i) {
		goto ab
	}
	rY = *(*int32)(unsafe.Add(b, uint32(cr)+8))
	if uint32(rY) <= uint32(i) {
		goto ab
	}
	rZ = *(*int32)(unsafe.Add(b, uint32(cr)+4))
	ae = *(*int64)(unsafe.Add(b, uint32(bE+rZ)))
	if ae == 0 {
		goto ab
	}
	if 18444492273895866367 < uint64(ae) {
		goto eO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ae
ac:
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = kT
	DH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = DH
	if base.I32_wrap_i64(kT) != 0 {
		goto eP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = base.F64_convert_i32_u(g7)
	kU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = kU
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = kU
	DI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = DI
	Fn9424(m, a+6544, a+352, i)
	b = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	DJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = DJ
	DK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = DK
eP:
	DL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = DL
	DM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = DM
eQ:
	DN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = DN
	DO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = DO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = v
	if i == 2147483647 {
		goto aX
	}
	if base.F64_ne(v, v) != 0 {
		goto aX
	}
	r2 = *(*int32)(unsafe.Add(b, uint32(cq)))
	if uint32(r2) <= uint32(i) {
		goto ad
	}
	r3 = *(*int32)(unsafe.Add(b, uint32(cq)+8))
	if uint32(r3) <= uint32(i) {
		goto ad
	}
	r4 = *(*int32)(unsafe.Add(b, uint32(cq)+4))
	af = *(*int64)(unsafe.Add(b, uint32(bE+r4)))
	if af == 0 {
		goto ad
	}
	if 18444492273895866367 < uint64(af) {
		goto eR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = af
ae:
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = kW
	DV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = DV
	if base.I32_wrap_i64(kW) != 0 {
		goto eS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = nj
	kX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = kX
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = kX
	DW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = DW
	Fn9424(m, a+6544, a+304, i)
	b = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	DX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = DX
	DY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = DY
eS:
	DZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = DZ
	D0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = D0
eT:
	D1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if D1 != 1 {
		goto aY
	}
	D2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if D2 != 1 {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	G4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	G5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(G4, G5)
	cs = a + 7248
aZ:
	bo = *(*float64)(unsafe.Add(b, uint32(cs)))
	if base.F64_lt(base.F64_abs(bo), float64(9.223372036854776e+18)) == 0 {
		goto eU
	}
	g9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bo))
eV:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_s(g9)
eW:
	if i == 2147483647 {
		goto a0
	}
	if base.F64_ne(v, dO) != 0 {
		goto a0
	}
	Ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Ee
	Ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Ef
	G6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	Fn10112(m, base.I32_trunc_sat_f64_u(G6), i, a+160)
	b = m.M
	Eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = Eg
	Eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = Eh
eX:
	ha = 8
	hb = i + 1
	if hb != ha {
		i = hb
		dO = base.F64_add(dO, float64(1))
		bE = bE + ha
		goto eN
	}
	u = base.F64_add(u, float64(64))
	goto bi
al:
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = tK
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = tL
	os = Fn10149(m, a+4832, a+4816)
	b = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os != -1 {
		goto bl
	}
	goto am
e:
	ie = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ie
	goto f
b1:
	if o&-129 != 67 {
		goto eY
	}
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = tU
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = tV
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = tX
	Fn9060(m, a+6544, a+4144, a+4128)
	b = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = tY
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = tZ
	goto g
an:
	if base.F64_gt(l, float64(0)) != 0 {
		goto eZ
	}
	ej = 0
e0:
	x = ej
	goto b2
eZ:
	ej = -1
	goto e0
ao:
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = tP
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = tR
	Fn9878(m, a+6544, a+4112, a+4096)
	b = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = tS
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = tT
	goto g
b3:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto f
eY:
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = t0
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = t1
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = t2
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = t3
	Fn9878(m, a+6544, a+4176, a+4160)
	b = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = t4
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = t5
	goto g
b5:
	if ii == 1 {
		el = a + 7280
		goto e1
	}
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = uf
	Fn9067(m, a+6544, a+4064)
	b = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	el = a + 6544
e1:
	aC = *(*float64)(unsafe.Add(b, uint32(el)))
	if base.F64_lt(base.F64_abs(aC), float64(9.223372036854776e+18)) == 0 {
		goto e2
	}
	en = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
e3:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_s(en << 24)
	goto b6
e2:
	if 9218868437227405311 < base.I64_reinterpret_f64(aC)&9223372036854775807 {
		em = 0
		goto e4
	}
	lE = float64(4.294967296e+09)
	cX = base.F64_copysign(base.F64_sub(aC, base.F64_mul(base.F64_trunc(base.F64_mul(aC, float64(2.3283064365386963e-10))), lE)), aC)
	if base.F64_lt(cX, float64(0)) != 0 {
		goto e5
	}
	lF = cX
e6:
	em = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lF))
e4:
	en = em
	goto e3
e5:
	lF = base.F64_add(cX, lE)
	goto e6
h:
	il = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = il
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = il
	goto i
b7:
	if o&-129 != 67 {
		goto e7
	}
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = um
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = un
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = up
	Fn9060(m, a+6544, a+3984, a+3968)
	b = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = uq
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ur
	goto j
ap:
	if base.F64_gt(aD, float64(0)) != 0 {
		goto e8
	}
	eo = 0
e9:
	y = eo
	goto b8
e8:
	eo = -1
	goto e9
aq:
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = uj
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = uk
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = ul
	Fn9878(m, a+7168, a+3952, a+3936)
	b = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto j
b9:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto i
e7:
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = us
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = uu
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = uv
	Fn9878(m, a+6544, a+4016, a+4000)
	b = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = uw
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ux
	goto j
cb:
	if io == 1 {
		eq = a + 7168
		goto fa
	}
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = uG
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = uH
	Fn9067(m, a+6544, a+3904)
	b = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	eq = a + 6544
fa:
	aE = *(*float64)(unsafe.Add(b, uint32(eq)))
	if base.F64_lt(base.F64_abs(aE), float64(9.223372036854776e+18)) == 0 {
		goto fb
	}
	es = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
fc:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_s(es << 16)
	goto cc
fb:
	if 9218868437227405311 < base.I64_reinterpret_f64(aE)&9223372036854775807 {
		er = 0
		goto fd
	}
	lG = float64(4.294967296e+09)
	cY = base.F64_copysign(base.F64_sub(aE, base.F64_mul(base.F64_trunc(base.F64_mul(aE, float64(2.3283064365386963e-10))), lG)), aE)
	if base.F64_lt(cY, float64(0)) != 0 {
		goto fe
	}
	lH = cY
ff:
	er = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lH))
fd:
	es = er
	goto fc
fe:
	lH = base.F64_add(cY, lG)
	goto ff
cd:
	if 9218868437227405311 < base.I64_reinterpret_f64(aF)&9223372036854775807 {
		et = 0
		goto fg
	}
	lI = float64(4.294967296e+09)
	cZ = base.F64_copysign(base.F64_sub(aF, base.F64_mul(base.F64_trunc(base.F64_mul(aF, float64(2.3283064365386963e-10))), lI)), aF)
	if base.F64_lt(cZ, float64(0)) != 0 {
		goto fh
	}
	lJ = cZ
fi:
	et = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lJ))
fg:
	eu = et
	goto ce
fh:
	lJ = base.F64_add(cZ, lI)
	goto fi
cf:
	if 9218868437227405311 < base.I64_reinterpret_f64(aG)&9223372036854775807 {
		ev = 0
		goto fj
	}
	lK = float64(4.294967296e+09)
	c0 = base.F64_copysign(base.F64_sub(aG, base.F64_mul(base.F64_trunc(base.F64_mul(aG, float64(2.3283064365386963e-10))), lK)), aG)
	if base.F64_lt(c0, float64(0)) != 0 {
		goto fk
	}
	lL = c0
fl:
	ev = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lL))
fj:
	ew = ev
	goto cg
fk:
	lL = base.F64_add(c0, lK)
	goto fl
k:
	ir = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = ir
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ir
	goto l
ch:
	if o&-129 != 67 {
		goto fm
	}
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = uM
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = uO
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = uP
	Fn9060(m, a+6544, a+3824, a+3808)
	b = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = uR
	goto m
ar:
	if base.F64_gt(aH, float64(0)) != 0 {
		goto fn
	}
	ex = 0
fo:
	z = ex
	goto ci
fn:
	ex = -1
	goto fo
as:
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = uI
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = uJ
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = uL
	Fn9878(m, a+7072, a+3792, a+3776)
	b = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto m
cj:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto l
fm:
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = uS
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = uU
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = uV
	Fn9878(m, a+6544, a+3856, a+3840)
	b = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = uW
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = uX
	goto m
cl:
	if iu == 1 {
		ez = a + 7072
		goto fp
	}
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = u6
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = u7
	Fn9067(m, a+6544, a+3744)
	b = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	ez = a + 6544
fp:
	aI = *(*float64)(unsafe.Add(b, uint32(ez)))
	if base.F64_lt(base.F64_abs(aI), float64(9.223372036854776e+18)) == 0 {
		goto fq
	}
	eB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
fr:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 1
	lO = base.F64_convert_i32_s(eB << 8)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = lO
	ah = lO
	goto cm
fq:
	if 9218868437227405311 < base.I64_reinterpret_f64(aI)&9223372036854775807 {
		eA = 0
		goto fs
	}
	lM = float64(4.294967296e+09)
	c1 = base.F64_copysign(base.F64_sub(aI, base.F64_mul(base.F64_trunc(base.F64_mul(aI, float64(2.3283064365386963e-10))), lM)), aI)
	if base.F64_lt(c1, float64(0)) != 0 {
		goto ft
	}
	lN = c1
fu:
	eA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lN))
fs:
	eB = eA
	goto fr
ft:
	lN = base.F64_add(c1, lM)
	goto fu
cn:
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		eC = 0
		goto fv
	}
	lP = float64(4.294967296e+09)
	c2 = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), lP)), ah)
	if base.F64_lt(c2, float64(0)) != 0 {
		goto fw
	}
	lQ = c2
fx:
	eC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lQ))
fv:
	eD = eC
	goto co
fw:
	lQ = base.F64_add(c2, lP)
	goto fx
n:
	ix = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ix
	goto o
cp:
	if o&-129 != 67 {
		goto fy
	}
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = vc
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = vd
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = ve
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = vf
	Fn9060(m, a+6544, a+3664, a+3648)
	b = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = vg
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = vh
	goto p
at:
	if base.F64_gt(aJ, float64(0)) != 0 {
		goto fz
	}
	eF = 0
fA:
	A = eF
	goto cq
fz:
	eF = -1
	goto fA
au:
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = u8
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = u9
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = va
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = vb
	Fn9878(m, a+6976, a+3632, a+3616)
	b = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto p
cr:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto o
fy:
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = vi
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = vj
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = vl
	Fn9878(m, a+6544, a+3696, a+3680)
	b = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = vm
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = vn
	goto p
ct:
	if iA == 1 {
		eH = a + 6976
		goto fB
	}
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = vw
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = vx
	Fn9067(m, a+6544, a+3584)
	b = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	eH = a + 6544
fB:
	aK = *(*float64)(unsafe.Add(b, uint32(eH)))
	if base.F64_lt(base.F64_abs(aK), float64(9.223372036854776e+18)) == 0 {
		goto fC
	}
	eJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
fD:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = 1
	lT = base.F64_convert_i32_s(eJ | eE)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = lT
	ai = lT
	goto cu
fC:
	if 9218868437227405311 < base.I64_reinterpret_f64(aK)&9223372036854775807 {
		eI = 0
		goto fE
	}
	lR = float64(4.294967296e+09)
	c3 = base.F64_copysign(base.F64_sub(aK, base.F64_mul(base.F64_trunc(base.F64_mul(aK, float64(2.3283064365386963e-10))), lR)), aK)
	if base.F64_lt(c3, float64(0)) != 0 {
		goto fF
	}
	lS = c3
fG:
	eI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lS))
fE:
	eJ = eI
	goto fD
fF:
	lS = base.F64_add(c3, lR)
	goto fG
cv:
	if 9218868437227405311 < base.I64_reinterpret_f64(ai)&9223372036854775807 {
		eK = 0
		goto fH
	}
	lU = float64(4.294967296e+09)
	c4 = base.F64_copysign(base.F64_sub(ai, base.F64_mul(base.F64_trunc(base.F64_mul(ai, float64(2.3283064365386963e-10))), lU)), ai)
	if base.F64_lt(c4, float64(0)) != 0 {
		goto fI
	}
	lV = c4
fJ:
	eK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lV))
fH:
	eL = eK
	goto cw
fI:
	lV = base.F64_add(c4, lU)
	goto fJ
av:
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = vD
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = vE
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = vF
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = vG
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = vH
	Fn9292(m, a+6912, a+3536, a+3520, a+3504)
	b = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	goto cx
cA:
	eO = -1
	goto cB
q:
	iC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = iC
	goto r
aw:
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = vK
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = vM
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = vN
	Fn9290(m, a+6544, a+3472, a+3456)
	b = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = vO
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = vP
	goto cE
cC:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto r
cG:
	eQ = -1
	goto cH
s:
	iF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = iF
	goto t
ax:
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = vY
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = v0
	Fn9290(m, a+7232, a+3424, a+3408)
	b = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto cK
cI:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto t
cM:
	eS = -1
	goto cN
u:
	iK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = iK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = iK
	goto v
ay:
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = wc
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = wd
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = we
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = wf
	Fn9290(m, a+6544, a+3312, a+3296)
	b = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = wg
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = wh
	goto cQ
cO:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto v
cS:
	if iP == 1 {
		eU = a + 7216
		goto fK
	}
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = wv
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ww
	Fn9067(m, a+6544, a+3200)
	b = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	eU = a + 6544
fK:
	aL = *(*float64)(unsafe.Add(b, uint32(eU)))
	if base.F64_lt(base.F64_abs(aL), float64(9.223372036854776e+18)) == 0 {
		goto fL
	}
	eW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
fM:
	if cB == 1 {
		eX = a + 7136
		goto fN
	}
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = wx
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = wy
	Fn9067(m, a+6176, a+3184)
	b = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	eX = a + 6176
fN:
	aM = *(*float64)(unsafe.Add(b, uint32(eX)))
	if base.F64_lt(base.F64_abs(aM), float64(9.223372036854776e+18)) == 0 {
		goto fO
	}
	eZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
fP:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_s(eZ ^ eW)
	goto cT
fL:
	if 9218868437227405311 < base.I64_reinterpret_f64(aL)&9223372036854775807 {
		eV = 0
		goto fQ
	}
	lW = float64(4.294967296e+09)
	c7 = base.F64_copysign(base.F64_sub(aL, base.F64_mul(base.F64_trunc(base.F64_mul(aL, float64(2.3283064365386963e-10))), lW)), aL)
	if base.F64_lt(c7, float64(0)) != 0 {
		goto fR
	}
	lX = c7
fS:
	eV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lX))
fQ:
	eW = eV
	goto fM
fR:
	lX = base.F64_add(c7, lW)
	goto fS
fO:
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		eY = 0
		goto fT
	}
	lY = float64(4.294967296e+09)
	c8 = base.F64_copysign(base.F64_sub(aM, base.F64_mul(base.F64_trunc(base.F64_mul(aM, float64(2.3283064365386963e-10))), lY)), aM)
	if base.F64_lt(c8, float64(0)) != 0 {
		goto fU
	}
	lZ = c8
fV:
	eY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lZ))
fT:
	eZ = eY
	goto fP
fU:
	lZ = base.F64_add(c8, lY)
	goto fV
cV:
	e0 = -1
	goto cW
w:
	iQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = iQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = iQ
	goto x
az:
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = wB
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = wC
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = wD
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = wE
	Fn9290(m, a+6544, a+3136, a+3120)
	b = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = wF
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = wG
	goto cZ
cX:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto x
c0:
	if iT == 1 {
		e2 = a + 7072
		goto fW
	}
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = wR
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = wS
	Fn9067(m, a+6544, a+3088)
	b = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	e2 = a + 6544
fW:
	aN = *(*float64)(unsafe.Add(b, uint32(e2)))
	if base.F64_lt(base.F64_abs(aN), float64(9.223372036854776e+18)) == 0 {
		goto fX
	}
	e4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
fY:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = base.F64_convert_i32_u(int32(uint32(e4) >> 3))
	goto c1
fX:
	if 9218868437227405311 < base.I64_reinterpret_f64(aN)&9223372036854775807 {
		e3 = 0
		goto fZ
	}
	l3 = float64(4.294967296e+09)
	c9 = base.F64_copysign(base.F64_sub(aN, base.F64_mul(base.F64_trunc(base.F64_mul(aN, float64(2.3283064365386963e-10))), l3)), aN)
	if base.F64_lt(c9, float64(0)) != 0 {
		goto f0
	}
	l4 = c9
f1:
	e3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
fZ:
	e4 = e3
	goto fY
f0:
	l4 = base.F64_add(c9, l3)
	goto f1
c2:
	if iW == 1 {
		e5 = a + 7104
		goto f2
	}
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = wY
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = wZ
	Fn9067(m, a+6544, a+3040)
	b = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	e5 = a + 6544
f2:
	aO = *(*float64)(unsafe.Add(b, uint32(e5)))
	if base.F64_lt(base.F64_abs(aO), float64(9.223372036854776e+18)) == 0 {
		goto f3
	}
	e7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
f4:
	aP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	if base.F64_lt(base.F64_abs(aP), float64(9.223372036854776e+18)) == 0 {
		goto f5
	}
	e9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
f6:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_s(e9 ^ e7)
	fa = 1
	goto c3
f3:
	if 9218868437227405311 < base.I64_reinterpret_f64(aO)&9223372036854775807 {
		e6 = 0
		goto f7
	}
	l5 = float64(4.294967296e+09)
	da = base.F64_copysign(base.F64_sub(aO, base.F64_mul(base.F64_trunc(base.F64_mul(aO, float64(2.3283064365386963e-10))), l5)), aO)
	if base.F64_lt(da, float64(0)) != 0 {
		goto f8
	}
	l6 = da
f9:
	e6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l6))
f7:
	e7 = e6
	goto f4
f8:
	l6 = base.F64_add(da, l5)
	goto f9
f5:
	if 9218868437227405311 < base.I64_reinterpret_f64(aP)&9223372036854775807 {
		e8 = 0
		goto ga
	}
	l7 = float64(4.294967296e+09)
	db = base.F64_copysign(base.F64_sub(aP, base.F64_mul(base.F64_trunc(base.F64_mul(aP, float64(2.3283064365386963e-10))), l7)), aP)
	if base.F64_lt(db, float64(0)) != 0 {
		goto gb
	}
	l8 = db
gc:
	e8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l8))
ga:
	e9 = e8
	goto f6
gb:
	l8 = base.F64_add(db, l7)
	goto gc
aA:
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = w1
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = w2
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = w3
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = w4
	Fn9558(m, a+7024, a+2992, a+2976)
	b = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto c4
c6:
	fc = -1
	goto c7
y:
	iX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = iX
	goto z
aB:
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = w5
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = w6
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = w7
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = w8
	Fn9290(m, a+6992, a+2960, a+2944)
	b = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto da
c8:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto z
aC:
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = xh
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = xj
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = xk
	Fn9558(m, a+6544, a+2912, a+2896)
	b = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = xl
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = xm
	goto db
A:
	i0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = i0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = i0
	goto B
aD:
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = xo
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = xp
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = xq
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = xr
	Fn9290(m, a+6544, a+2880, a+2864)
	b = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = xs
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = xt
	goto de
dc:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto B
C:
	i5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = i5
	goto D
aE:
	xF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = xF
	xG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = xG
	xH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = xH
	xI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = xI
	Fn9290(m, a+6848, a+2768, a+2752)
	b = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	goto dh
df:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto D
dj:
	if ja == 1 {
		fg = a + 6896
		goto gd
	}
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = xX
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = xY
	Fn9067(m, a+6544, a+2656)
	b = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	fg = a + 6544
gd:
	aR = *(*float64)(unsafe.Add(b, uint32(fg)))
	if base.F64_lt(base.F64_abs(aR), float64(9.223372036854776e+18)) == 0 {
		goto ge
	}
	fi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
gf:
	if cC == 1 {
		fj = a + 6832
		goto gg
	}
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = xZ
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = x0
	Fn9067(m, a+6176, a+2640)
	b = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	fj = a + 6176
gg:
	aS = *(*float64)(unsafe.Add(b, uint32(fj)))
	if base.F64_lt(base.F64_abs(aS), float64(9.223372036854776e+18)) == 0 {
		goto gh
	}
	fl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
gi:
	bR = 1
	dg = base.F64_convert_i32_s(fl ^ fi)
	goto dk
ge:
	if 9218868437227405311 < base.I64_reinterpret_f64(aR)&9223372036854775807 {
		fh = 0
		goto gj
	}
	l9 = float64(4.294967296e+09)
	de = base.F64_copysign(base.F64_sub(aR, base.F64_mul(base.F64_trunc(base.F64_mul(aR, float64(2.3283064365386963e-10))), l9)), aR)
	if base.F64_lt(de, float64(0)) != 0 {
		goto gk
	}
	ma = de
gl:
	fh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ma))
gj:
	fi = fh
	goto gf
gk:
	ma = base.F64_add(de, l9)
	goto gl
gh:
	if 9218868437227405311 < base.I64_reinterpret_f64(aS)&9223372036854775807 {
		fk = 0
		goto gm
	}
	mb = float64(4.294967296e+09)
	df = base.F64_copysign(base.F64_sub(aS, base.F64_mul(base.F64_trunc(base.F64_mul(aS, float64(2.3283064365386963e-10))), mb)), aS)
	if base.F64_lt(df, float64(0)) != 0 {
		goto gn
	}
	mc = df
gp:
	fk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mc))
gm:
	fl = fk
	goto gi
gn:
	mc = base.F64_add(df, mb)
	goto gp
E:
	jb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jb
	goto F
aF:
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = x1
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = x2
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = x3
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = x4
	Fn9290(m, a+6784, a+2592, a+2576)
	b = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto dn
dl:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto F
do:
	if je == 1 {
		fn = a + 6784
		goto gq
	}
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = yd
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ye
	Fn9067(m, a+6544, a+2544)
	b = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	fn = a + 6544
gq:
	aT = *(*float64)(unsafe.Add(b, uint32(fn)))
	if base.F64_lt(base.F64_abs(aT), float64(9.223372036854776e+18)) == 0 {
		goto gr
	}
	fp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
gs:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = base.F64_convert_i32_u(int32(uint32(fp) >> 10))
	goto dp
gr:
	if 9218868437227405311 < base.I64_reinterpret_f64(aT)&9223372036854775807 {
		fo = 0
		goto gt
	}
	md = float64(4.294967296e+09)
	dh = base.F64_copysign(base.F64_sub(aT, base.F64_mul(base.F64_trunc(base.F64_mul(aT, float64(2.3283064365386963e-10))), md)), aT)
	if base.F64_lt(dh, float64(0)) != 0 {
		goto gu
	}
	me = dh
gv:
	fo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(me))
gt:
	fp = fo
	goto gs
gu:
	me = base.F64_add(dh, md)
	goto gv
dq:
	if bR == 1 {
		aj = dg
		goto gw
	}
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = yk
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = yl
	Fn9067(m, a+6544, a+2496)
	b = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	GB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	aj = GB
gw:
	if base.F64_lt(base.F64_abs(aj), float64(9.223372036854776e+18)) == 0 {
		goto gx
	}
	fr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
gy:
	aU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	if base.F64_lt(base.F64_abs(aU), float64(9.223372036854776e+18)) == 0 {
		goto gz
	}
	ft = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
gA:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = base.F64_convert_i32_s(ft ^ fr)
	fu = 1
	goto dr
gx:
	if 9218868437227405311 < base.I64_reinterpret_f64(aj)&9223372036854775807 {
		fq = 0
		goto gB
	}
	mf = float64(4.294967296e+09)
	di = base.F64_copysign(base.F64_sub(aj, base.F64_mul(base.F64_trunc(base.F64_mul(aj, float64(2.3283064365386963e-10))), mf)), aj)
	if base.F64_lt(di, float64(0)) != 0 {
		goto gC
	}
	mg = di
gD:
	fq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mg))
gB:
	fr = fq
	goto gy
gC:
	mg = base.F64_add(di, mf)
	goto gD
gz:
	if 9218868437227405311 < base.I64_reinterpret_f64(aU)&9223372036854775807 {
		fs = 0
		goto gE
	}
	mh = float64(4.294967296e+09)
	dj = base.F64_copysign(base.F64_sub(aU, base.F64_mul(base.F64_trunc(base.F64_mul(aU, float64(2.3283064365386963e-10))), mh)), aU)
	if base.F64_lt(dj, float64(0)) != 0 {
		goto gF
	}
	mi = dj
gG:
	fs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mi))
gE:
	ft = fs
	goto gA
gF:
	mi = base.F64_add(dj, mh)
	goto gG
aG:
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = yn
	yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = yo
	yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = yp
	yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = yq
	Fn9558(m, a+6736, a+2448, a+2432)
	b = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	if base.I32_wrap_i64(jh) != 4 {
		goto gH
	}
	ji = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = ji
	yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = yr
	ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ys
	jj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ji
	Fn9070(m, a+6720, 7, a+2400, a+2384)
	b = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto du
gH:
	if jh == 1 {
		ch = a + 6736
		goto aH
	}
	yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = yt
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = yu
	Fn9067(m, a+6544, a+2416)
	b = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	ch = a + 6544
	goto aH
ds:
	if 9218868437227405311 < base.I64_reinterpret_f64(aV)&9223372036854775807 {
		fv = 0
		goto gI
	}
	mj = float64(4.294967296e+09)
	dk = base.F64_copysign(base.F64_sub(aV, base.F64_mul(base.F64_trunc(base.F64_mul(aV, float64(2.3283064365386963e-10))), mj)), aV)
	if base.F64_lt(dk, float64(0)) != 0 {
		goto gJ
	}
	mk = dk
gK:
	fv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mk))
gI:
	fw = fv
	goto dt
gJ:
	mk = base.F64_add(dk, mj)
	goto gK
aI:
	if base.F64_gt(bu, float64(0)) != 0 {
		goto gL
	}
	fx = 0
gM:
	bA = fx
	goto dv
gL:
	fx = -1
	goto gM
aJ:
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = yx
	yy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = yy
	yz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = yz
	yA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = yA
	yB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = yB
	yC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = yC
	Fn9292(m, a+6544, a+2368, a+2352, a+2336)
	b = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	goto dw
G:
	jk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jk
	goto H
dx:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto H
I:
	jp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jp
	goto J
dz:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto J
K:
	ju = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = ju
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = ju
	goto L
dB:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto L
M:
	jz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jz
	goto N
dD:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto N
O:
	jE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jE
	goto P
dF:
	if Y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto P
Q:
	jJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jJ
	goto R
dH:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto R
S:
	jO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jO
	goto T
dJ:
	if aa&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto T
U:
	jT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jT
	goto V
dL:
	if ab&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto V
dP:
	if j4 == 1 {
		fz = a + 7312
		goto gN
	}
	zm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = zm
	zn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = zn
	Fn9067(m, a+6544, a+2048)
	b = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	fz = a + 6544
gN:
	aW = *(*float64)(unsafe.Add(b, uint32(fz)))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto gO
	}
	fB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
gP:
	if cD == 1 {
		fC = a + 7264
		goto gQ
	}
	zo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = zo
	zp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = zp
	Fn9067(m, a+6176, a+2032)
	b = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	fC = a + 6176
gQ:
	aX = *(*float64)(unsafe.Add(b, uint32(fC)))
	if base.F64_lt(base.F64_abs(aX), float64(9.223372036854776e+18)) == 0 {
		goto gR
	}
	fE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
gS:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_s(fE ^ fB)
	goto dQ
gO:
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		fA = 0
		goto gT
	}
	ml = float64(4.294967296e+09)
	dm = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), ml)), aW)
	if base.F64_lt(dm, float64(0)) != 0 {
		goto gU
	}
	mm = dm
gV:
	fA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mm))
gT:
	fB = fA
	goto gP
gU:
	mm = base.F64_add(dm, ml)
	goto gV
gR:
	if 9218868437227405311 < base.I64_reinterpret_f64(aX)&9223372036854775807 {
		fD = 0
		goto gW
	}
	mn = float64(4.294967296e+09)
	dn = base.F64_copysign(base.F64_sub(aX, base.F64_mul(base.F64_trunc(base.F64_mul(aX, float64(2.3283064365386963e-10))), mn)), aX)
	if base.F64_lt(dn, float64(0)) != 0 {
		goto gX
	}
	mo = dn
gY:
	fD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mo))
gW:
	fE = fD
	goto gS
gX:
	mo = base.F64_add(dn, mn)
	goto gY
dS:
	if j8 == 1 {
		fF = a + 7232
		goto gZ
	}
	zA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = zA
	zB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = zB
	Fn9067(m, a+6544, a+1920)
	b = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	fF = a + 6544
gZ:
	aY = *(*float64)(unsafe.Add(b, uint32(fF)))
	if base.F64_lt(base.F64_abs(aY), float64(9.223372036854776e+18)) == 0 {
		goto g0
	}
	fH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
g1:
	if j9 == 1 {
		fI = a + 7184
		goto g2
	}
	zC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = zC
	zD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = zD
	Fn9067(m, a+6176, a+1904)
	b = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	fI = a + 6176
g2:
	aZ = *(*float64)(unsafe.Add(b, uint32(fI)))
	if base.F64_lt(base.F64_abs(aZ), float64(9.223372036854776e+18)) == 0 {
		goto g3
	}
	fK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
g4:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_s(fK ^ fH)
	fL = 1
	goto dT
g0:
	if 9218868437227405311 < base.I64_reinterpret_f64(aY)&9223372036854775807 {
		fG = 0
		goto g5
	}
	mp = float64(4.294967296e+09)
	do = base.F64_copysign(base.F64_sub(aY, base.F64_mul(base.F64_trunc(base.F64_mul(aY, float64(2.3283064365386963e-10))), mp)), aY)
	if base.F64_lt(do, float64(0)) != 0 {
		goto g6
	}
	mq = do
g7:
	fG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mq))
g5:
	fH = fG
	goto g1
g6:
	mq = base.F64_add(do, mp)
	goto g7
g3:
	if 9218868437227405311 < base.I64_reinterpret_f64(aZ)&9223372036854775807 {
		fJ = 0
		goto g8
	}
	mr = float64(4.294967296e+09)
	dp = base.F64_copysign(base.F64_sub(aZ, base.F64_mul(base.F64_trunc(base.F64_mul(aZ, float64(2.3283064365386963e-10))), mr)), aZ)
	if base.F64_lt(dp, float64(0)) != 0 {
		goto g9
	}
	ms = dp
ha:
	fJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ms))
g8:
	fK = fJ
	goto g4
g9:
	ms = base.F64_add(dp, mr)
	goto ha
aK:
	zF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = zF
	zG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = zG
	zH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = zH
	zI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = zI
	Fn9558(m, a+6544, a+1856, a+1840)
	b = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	zJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = zJ
	zK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = zK
	goto dU
dW:
	if kb == 1 {
		fM = a + 6640
		goto hb
	}
	zR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = zR
	zS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = zS
	Fn9067(m, a+6544, a+1824)
	b = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	fM = a + 6544
hb:
	a0 = *(*float64)(unsafe.Add(b, uint32(fM)))
	if base.F64_lt(base.F64_abs(a0), float64(9.223372036854776e+18)) == 0 {
		goto hc
	}
	fO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
hd:
	if kc == 1 {
		fP = a + 6624
		goto he
	}
	zT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = zT
	zU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = zU
	Fn9067(m, a+6176, a+1808)
	b = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	fP = a + 6176
he:
	a1 = *(*float64)(unsafe.Add(b, uint32(fP)))
	if base.F64_lt(base.F64_abs(a1), float64(9.223372036854776e+18)) == 0 {
		goto hf
	}
	fR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
hg:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = base.F64_convert_i32_s(fR & fO)
	goto dX
hc:
	if 9218868437227405311 < base.I64_reinterpret_f64(a0)&9223372036854775807 {
		fN = 0
		goto hh
	}
	mt = float64(4.294967296e+09)
	dq = base.F64_copysign(base.F64_sub(a0, base.F64_mul(base.F64_trunc(base.F64_mul(a0, float64(2.3283064365386963e-10))), mt)), a0)
	if base.F64_lt(dq, float64(0)) != 0 {
		goto hi
	}
	mu = dq
hj:
	fN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mu))
hh:
	fO = fN
	goto hd
hi:
	mu = base.F64_add(dq, mt)
	goto hj
hf:
	if 9218868437227405311 < base.I64_reinterpret_f64(a1)&9223372036854775807 {
		fQ = 0
		goto hk
	}
	mv = float64(4.294967296e+09)
	dr = base.F64_copysign(base.F64_sub(a1, base.F64_mul(base.F64_trunc(base.F64_mul(a1, float64(2.3283064365386963e-10))), mv)), a1)
	if base.F64_lt(dr, float64(0)) != 0 {
		goto hl
	}
	mw = dr
hm:
	fQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mw))
hk:
	fR = fQ
	goto hg
hl:
	mw = base.F64_add(dr, mv)
	goto hm
dY:
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	if base.F64_lt(base.F64_abs(a2), float64(9.223372036854776e+18)) == 0 {
		goto hn
	}
	fT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
ho:
	kd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = kd
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_s(fT ^ -1)
	cE = kd
	goto dZ
hn:
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		fS = 0
		goto hp
	}
	mx = float64(4.294967296e+09)
	ds = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), mx)), a2)
	if base.F64_lt(ds, float64(0)) != 0 {
		goto hq
	}
	my = ds
hr:
	fS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(my))
hp:
	fT = fS
	goto ho
hq:
	my = base.F64_add(ds, mx)
	goto hr
d1:
	if cE == 1 {
		fU = a + 7088
		goto hs
	}
	z5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = z5
	z6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = z6
	Fn9067(m, a+6544, a+1744)
	b = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	fU = a + 6544
hs:
	a3 = *(*float64)(unsafe.Add(b, uint32(fU)))
	if base.F64_lt(base.F64_abs(a3), float64(9.223372036854776e+18)) == 0 {
		goto ht
	}
	fW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
hu:
	if ke == 1 {
		fX = a + 6608
		goto hv
	}
	z7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = z7
	z8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = z8
	Fn9067(m, a+6176, a+1728)
	b = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	fX = a + 6176
hv:
	a4 = *(*float64)(unsafe.Add(b, uint32(fX)))
	if base.F64_lt(base.F64_abs(a4), float64(9.223372036854776e+18)) == 0 {
		goto hw
	}
	fZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
hx:
	kg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kg
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = base.F64_convert_i32_s(fZ & fW)
	cF = kg
	goto d2
ht:
	if 9218868437227405311 < base.I64_reinterpret_f64(a3)&9223372036854775807 {
		fV = 0
		goto hy
	}
	mz = float64(4.294967296e+09)
	dt = base.F64_copysign(base.F64_sub(a3, base.F64_mul(base.F64_trunc(base.F64_mul(a3, float64(2.3283064365386963e-10))), mz)), a3)
	if base.F64_lt(dt, float64(0)) != 0 {
		goto hz
	}
	mA = dt
hA:
	fV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mA))
hy:
	fW = fV
	goto hu
hz:
	mA = base.F64_add(dt, mz)
	goto hA
hw:
	if 9218868437227405311 < base.I64_reinterpret_f64(a4)&9223372036854775807 {
		fY = 0
		goto hB
	}
	mB = float64(4.294967296e+09)
	du = base.F64_copysign(base.F64_sub(a4, base.F64_mul(base.F64_trunc(base.F64_mul(a4, float64(2.3283064365386963e-10))), mB)), a4)
	if base.F64_lt(du, float64(0)) != 0 {
		goto hC
	}
	mC = du
hD:
	fY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mC))
hB:
	fZ = fY
	goto hx
hC:
	mC = base.F64_add(du, mB)
	goto hD
d4:
	if kh == 1 {
		f0 = a + 7120
		goto hE
	}
	Ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = Ae
	Af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = Af
	Fn9067(m, a+6544, a+1680)
	b = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	f0 = a + 6544
hE:
	a5 = *(*float64)(unsafe.Add(b, uint32(f0)))
	if base.F64_lt(base.F64_abs(a5), float64(9.223372036854776e+18)) == 0 {
		goto hF
	}
	f2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
hG:
	if cF == 1 {
		f3 = a + 7072
		goto hH
	}
	Ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = Ag
	Ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = Ah
	Fn9067(m, a+6176, a+1664)
	b = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	f3 = a + 6176
hH:
	a6 = *(*float64)(unsafe.Add(b, uint32(f3)))
	if base.F64_lt(base.F64_abs(a6), float64(9.223372036854776e+18)) == 0 {
		goto hI
	}
	f5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
hJ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = base.F64_convert_i32_s(f5 ^ f2)
	f6 = 1
	goto d5
hF:
	if 9218868437227405311 < base.I64_reinterpret_f64(a5)&9223372036854775807 {
		f1 = 0
		goto hK
	}
	mD = float64(4.294967296e+09)
	dv = base.F64_copysign(base.F64_sub(a5, base.F64_mul(base.F64_trunc(base.F64_mul(a5, float64(2.3283064365386963e-10))), mD)), a5)
	if base.F64_lt(dv, float64(0)) != 0 {
		goto hL
	}
	mE = dv
hM:
	f1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mE))
hK:
	f2 = f1
	goto hG
hL:
	mE = base.F64_add(dv, mD)
	goto hM
hI:
	if 9218868437227405311 < base.I64_reinterpret_f64(a6)&9223372036854775807 {
		f4 = 0
		goto hN
	}
	mF = float64(4.294967296e+09)
	dw = base.F64_copysign(base.F64_sub(a6, base.F64_mul(base.F64_trunc(base.F64_mul(a6, float64(2.3283064365386963e-10))), mF)), a6)
	if base.F64_lt(dw, float64(0)) != 0 {
		goto hO
	}
	mG = dw
hP:
	f4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mG))
hN:
	f5 = f4
	goto hJ
hO:
	mG = base.F64_add(dw, mF)
	goto hP
aL:
	Aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = Aj
	Ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = Ak
	Al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = Al
	Am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = Am
	Fn9558(m, a+6544, a+1616, a+1600)
	b = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	An = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = An
	Ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Ao
	goto d6
W:
	kj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = kj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = kj
	goto X
d7:
	if ci&127 != 67 {
		goto hQ
	}
	Av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = Av
	Aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Aw
	Ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = Ax
	Ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = Ay
	Fn9060(m, a+6544, a+1552, a+1536)
	b = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	Az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = Az
	AA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = AA
	goto Y
aM:
	Ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = Ap
	Aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Aq
	Ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = Ar
	As = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = As
	Fn9878(m, a+6544, a+1520, a+1504)
	b = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	At = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = At
	Au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = Au
	goto Y
d8:
	if ac&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto X
hQ:
	AB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = AB
	AC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = AC
	AD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = AD
	AE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = AE
	Fn9878(m, a+6544, a+1584, a+1568)
	b = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	AF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = AF
	AG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = AG
	goto Y
aN:
	AP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = AP
	AQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = AQ
	AR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = AR
	AS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = AS
	Fn9558(m, a+6544, a+1472, a+1456)
	b = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	AT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = AT
	AU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = AU
	goto ea
Z:
	km = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = km
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = km
	goto aa
aO:
	AV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = AV
	AW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = AW
	AX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = AX
	AY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = AY
	Fn9290(m, a+6928, a+1440, a+1424)
	b = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto ed
eb:
	if ad&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto aa
aP:
	A7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = A7
	A8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = A8
	A9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = A9
	Ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = Ba
	Fn9558(m, a+6544, a+1392, a+1376)
	b = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = cG
	Bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = Bb
	if base.I32_wrap_i64(cG) != 4 {
		goto hR
	}
	kp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = kp
	kq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = kq
	Bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = Bc
	Bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = Bd
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = kp
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = kq
	Fn9070(m, a+6544, 7, a+1344, a+1328)
	b = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	Be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = Be
	Bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = Bf
	GU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	ak = GU
	goto eg
hR:
	if cG == 1 {
		cl = a + 6912
		goto aQ
	}
	Bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = Bg
	Bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Bh
	Fn9067(m, a+6544, a+1360)
	b = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	cl = a + 6544
	goto aQ
ee:
	if 9218868437227405311 < base.I64_reinterpret_f64(a7)&9223372036854775807 {
		f9 = 0
		goto hS
	}
	mI = float64(4.294967296e+09)
	dx = base.F64_copysign(base.F64_sub(a7, base.F64_mul(base.F64_trunc(base.F64_mul(a7, float64(2.3283064365386963e-10))), mI)), a7)
	if base.F64_lt(dx, float64(0)) != 0 {
		goto hT
	}
	mJ = dx
hU:
	f9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mJ))
hS:
	ga = f9
	goto ef
hT:
	mJ = base.F64_add(dx, mI)
	goto hU
aR:
	if base.F64_lt(ak, float64(0)) != 0 {
		goto hV
	}
	gb = 2147483647
hW:
	if base.F64_ne(ak, ak) != 0 {
		goto hX
	}
	gc = gb
hY:
	cm = gc
	goto eh
hV:
	gb = -2147483648
	goto hW
hX:
	gc = 0
	goto hY
ej:
	if kx == 1 {
		gd = a + 7328
		goto hZ
	}
	Bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Bx
	By = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = By
	Fn9067(m, a+6544, a+1184)
	b = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	gd = a + 6544
hZ:
	a8 = *(*float64)(unsafe.Add(b, uint32(gd)))
	if base.F64_lt(base.F64_abs(a8), float64(9.223372036854776e+18)) == 0 {
		goto h0
	}
	gf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
h1:
	if cH == 1 {
		gg = a + 7280
		goto h2
	}
	Bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = Bz
	BA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = BA
	Fn9067(m, a+6176, a+1168)
	b = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	gg = a + 6176
h2:
	a9 = *(*float64)(unsafe.Add(b, uint32(gg)))
	if base.F64_lt(base.F64_abs(a9), float64(9.223372036854776e+18)) == 0 {
		goto h3
	}
	gi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
h4:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_s(gi ^ gf)
	goto ek
h0:
	if 9218868437227405311 < base.I64_reinterpret_f64(a8)&9223372036854775807 {
		ge = 0
		goto h5
	}
	mL = float64(4.294967296e+09)
	dy = base.F64_copysign(base.F64_sub(a8, base.F64_mul(base.F64_trunc(base.F64_mul(a8, float64(2.3283064365386963e-10))), mL)), a8)
	if base.F64_lt(dy, float64(0)) != 0 {
		goto h6
	}
	mM = dy
h7:
	ge = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mM))
h5:
	gf = ge
	goto h1
h6:
	mM = base.F64_add(dy, mL)
	goto h7
h3:
	if 9218868437227405311 < base.I64_reinterpret_f64(a9)&9223372036854775807 {
		gh = 0
		goto h8
	}
	mN = float64(4.294967296e+09)
	dz = base.F64_copysign(base.F64_sub(a9, base.F64_mul(base.F64_trunc(base.F64_mul(a9, float64(2.3283064365386963e-10))), mN)), a9)
	if base.F64_lt(dz, float64(0)) != 0 {
		goto h9
	}
	mO = dz
ia:
	gh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mO))
h8:
	gi = gh
	goto h4
h9:
	mO = base.F64_add(dz, mN)
	goto ia
em:
	if kB == 1 {
		gj = a + 7248
		goto ib
	}
	BM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = BM
	BN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = BN
	Fn9067(m, a+6544, a+1056)
	b = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	gj = a + 6544
ib:
	ba = *(*float64)(unsafe.Add(b, uint32(gj)))
	if base.F64_lt(base.F64_abs(ba), float64(9.223372036854776e+18)) == 0 {
		goto ic
	}
	gl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
id:
	if kC == 1 {
		gm = a + 7200
		goto ie
	}
	BO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = BO
	BP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = BP
	Fn9067(m, a+6176, a+1040)
	b = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	gm = a + 6176
ie:
	bb = *(*float64)(unsafe.Add(b, uint32(gm)))
	if base.F64_lt(base.F64_abs(bb), float64(9.223372036854776e+18)) == 0 {
		goto ig
	}
	gp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
ih:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_convert_i32_s(gp ^ gl)
	goto en
ic:
	if 9218868437227405311 < base.I64_reinterpret_f64(ba)&9223372036854775807 {
		gk = 0
		goto ii
	}
	mP = float64(4.294967296e+09)
	dA = base.F64_copysign(base.F64_sub(ba, base.F64_mul(base.F64_trunc(base.F64_mul(ba, float64(2.3283064365386963e-10))), mP)), ba)
	if base.F64_lt(dA, float64(0)) != 0 {
		goto ij
	}
	mQ = dA
ik:
	gk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mQ))
ii:
	gl = gk
	goto id
ij:
	mQ = base.F64_add(dA, mP)
	goto ik
ig:
	if 9218868437227405311 < base.I64_reinterpret_f64(bb)&9223372036854775807 {
		gn = 0
		goto il
	}
	mR = float64(4.294967296e+09)
	dB = base.F64_copysign(base.F64_sub(bb, base.F64_mul(base.F64_trunc(base.F64_mul(bb, float64(2.3283064365386963e-10))), mR)), bb)
	if base.F64_lt(dB, float64(0)) != 0 {
		goto im
	}
	mS = dB
in:
	gn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mS))
il:
	gp = gn
	goto ih
im:
	mS = base.F64_add(dB, mR)
	goto in
ep:
	if bs == 1 {
		gq = a + 6704
		goto io
	}
	BY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = BY
	BZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = BZ
	Fn9067(m, a+6544, a+992)
	b = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	gq = a + 6544
io:
	bc = *(*float64)(unsafe.Add(b, uint32(gq)))
	if base.F64_lt(base.F64_abs(bc), float64(9.223372036854776e+18)) == 0 {
		goto ip
	}
	gs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
iq:
	if cI == 1 {
		gt = a + 6688
		goto ir
	}
	B0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = B0
	B1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = B1
	Fn9067(m, a+6176, a+976)
	b = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	gt = a + 6176
ir:
	bd = *(*float64)(unsafe.Add(b, uint32(gt)))
	if base.F64_lt(base.F64_abs(bd), float64(9.223372036854776e+18)) == 0 {
		goto is
	}
	gv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
it:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_s(gv & gs)
	goto eq
ip:
	if 9218868437227405311 < base.I64_reinterpret_f64(bc)&9223372036854775807 {
		gr = 0
		goto iu
	}
	mT = float64(4.294967296e+09)
	dC = base.F64_copysign(base.F64_sub(bc, base.F64_mul(base.F64_trunc(base.F64_mul(bc, float64(2.3283064365386963e-10))), mT)), bc)
	if base.F64_lt(dC, float64(0)) != 0 {
		goto iv
	}
	mU = dC
iw:
	gr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mU))
iu:
	gs = gr
	goto iq
iv:
	mU = base.F64_add(dC, mT)
	goto iw
is:
	if 9218868437227405311 < base.I64_reinterpret_f64(bd)&9223372036854775807 {
		gu = 0
		goto ix
	}
	mV = float64(4.294967296e+09)
	dD = base.F64_copysign(base.F64_sub(bd, base.F64_mul(base.F64_trunc(base.F64_mul(bd, float64(2.3283064365386963e-10))), mV)), bd)
	if base.F64_lt(dD, float64(0)) != 0 {
		goto iy
	}
	mW = dD
iz:
	gu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mW))
ix:
	gv = gu
	goto it
iy:
	mW = base.F64_add(dD, mV)
	goto iz
es:
	if bs == 1 {
		gw = a + 6704
		goto iA
	}
	B9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = B9
	Ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Ca
	Fn9067(m, a+6544, a+928)
	b = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	gw = a + 6544
iA:
	be = *(*float64)(unsafe.Add(b, uint32(gw)))
	if base.F64_lt(base.F64_abs(be), float64(9.223372036854776e+18)) == 0 {
		goto iB
	}
	gy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
iC:
	if cJ == 1 {
		gz = a + 6672
		goto iD
	}
	Cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Cb
	Cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Cc
	Fn9067(m, a+6176, a+912)
	b = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	gz = a + 6176
iD:
	bf = *(*float64)(unsafe.Add(b, uint32(gz)))
	if base.F64_lt(base.F64_abs(bf), float64(9.223372036854776e+18)) == 0 {
		goto iE
	}
	gB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
iF:
	kG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = kG
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_s(gB & gy)
	cK = kG
	goto et
iB:
	if 9218868437227405311 < base.I64_reinterpret_f64(be)&9223372036854775807 {
		gx = 0
		goto iG
	}
	mX = float64(4.294967296e+09)
	dE = base.F64_copysign(base.F64_sub(be, base.F64_mul(base.F64_trunc(base.F64_mul(be, float64(2.3283064365386963e-10))), mX)), be)
	if base.F64_lt(dE, float64(0)) != 0 {
		goto iH
	}
	mY = dE
iI:
	gx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mY))
iG:
	gy = gx
	goto iC
iH:
	mY = base.F64_add(dE, mX)
	goto iI
iE:
	if 9218868437227405311 < base.I64_reinterpret_f64(bf)&9223372036854775807 {
		gA = 0
		goto iJ
	}
	mZ = float64(4.294967296e+09)
	dF = base.F64_copysign(base.F64_sub(bf, base.F64_mul(base.F64_trunc(base.F64_mul(bf, float64(2.3283064365386963e-10))), mZ)), bf)
	if base.F64_lt(dF, float64(0)) != 0 {
		goto iK
	}
	m0 = dF
iL:
	gA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m0))
iJ:
	gB = gA
	goto iF
iK:
	m0 = base.F64_add(dF, mZ)
	goto iL
ev:
	if kH == 1 {
		gC = a + 7136
		goto iM
	}
	Cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = Cj
	Ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = Ck
	Fn9067(m, a+6544, a+864)
	b = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	gC = a + 6544
iM:
	bg = *(*float64)(unsafe.Add(b, uint32(gC)))
	if base.F64_lt(base.F64_abs(bg), float64(9.223372036854776e+18)) == 0 {
		goto iN
	}
	gE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
iO:
	if cK == 1 {
		gF = a + 7120
		goto iP
	}
	Cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = Cl
	Cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Cm
	Fn9067(m, a+6176, a+848)
	b = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	gF = a + 6176
iP:
	bh = *(*float64)(unsafe.Add(b, uint32(gF)))
	if base.F64_lt(base.F64_abs(bh), float64(9.223372036854776e+18)) == 0 {
		goto iQ
	}
	gH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
iR:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = base.F64_convert_i32_s(gH ^ gE)
	goto ew
iN:
	if 9218868437227405311 < base.I64_reinterpret_f64(bg)&9223372036854775807 {
		gD = 0
		goto iS
	}
	m1 = float64(4.294967296e+09)
	dG = base.F64_copysign(base.F64_sub(bg, base.F64_mul(base.F64_trunc(base.F64_mul(bg, float64(2.3283064365386963e-10))), m1)), bg)
	if base.F64_lt(dG, float64(0)) != 0 {
		goto iT
	}
	m2 = dG
iU:
	gD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m2))
iS:
	gE = gD
	goto iO
iT:
	m2 = base.F64_add(dG, m1)
	goto iU
iQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(bh)&9223372036854775807 {
		gG = 0
		goto iV
	}
	m3 = float64(4.294967296e+09)
	dH = base.F64_copysign(base.F64_sub(bh, base.F64_mul(base.F64_trunc(base.F64_mul(bh, float64(2.3283064365386963e-10))), m3)), bh)
	if base.F64_lt(dH, float64(0)) != 0 {
		goto iW
	}
	m4 = dH
iX:
	gG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m4))
iV:
	gH = gG
	goto iR
iW:
	m4 = base.F64_add(dH, m3)
	goto iX
ey:
	if cI == 1 {
		gI = a + 6688
		goto iY
	}
	Cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Cu
	Cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = Cv
	Fn9067(m, a+6544, a+800)
	b = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	gI = a + 6544
iY:
	bi = *(*float64)(unsafe.Add(b, uint32(gI)))
	if base.F64_lt(base.F64_abs(bi), float64(9.223372036854776e+18)) == 0 {
		goto iZ
	}
	gK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
i0:
	if cJ == 1 {
		gL = a + 6672
		goto i1
	}
	Cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Cw
	Cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Cx
	Fn9067(m, a+6176, a+784)
	b = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	gL = a + 6176
i1:
	bj = *(*float64)(unsafe.Add(b, uint32(gL)))
	if base.F64_lt(base.F64_abs(bj), float64(9.223372036854776e+18)) == 0 {
		goto i2
	}
	gN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
i3:
	kJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kJ
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = base.F64_convert_i32_s(gN & gK)
	cL = kJ
	goto ez
iZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(bi)&9223372036854775807 {
		gJ = 0
		goto i4
	}
	m5 = float64(4.294967296e+09)
	dI = base.F64_copysign(base.F64_sub(bi, base.F64_mul(base.F64_trunc(base.F64_mul(bi, float64(2.3283064365386963e-10))), m5)), bi)
	if base.F64_lt(dI, float64(0)) != 0 {
		goto i5
	}
	m6 = dI
i6:
	gJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m6))
i4:
	gK = gJ
	goto i0
i5:
	m6 = base.F64_add(dI, m5)
	goto i6
i2:
	if 9218868437227405311 < base.I64_reinterpret_f64(bj)&9223372036854775807 {
		gM = 0
		goto i7
	}
	m7 = float64(4.294967296e+09)
	dJ = base.F64_copysign(base.F64_sub(bj, base.F64_mul(base.F64_trunc(base.F64_mul(bj, float64(2.3283064365386963e-10))), m7)), bj)
	if base.F64_lt(dJ, float64(0)) != 0 {
		goto i8
	}
	m8 = dJ
i9:
	gM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(m8))
i7:
	gN = gM
	goto i3
i8:
	m8 = base.F64_add(dJ, m7)
	goto i9
eB:
	if kK == 1 {
		gO = a + 7088
		goto ja
	}
	CD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = CD
	CE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = CE
	Fn9067(m, a+6544, a+736)
	b = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	gO = a + 6544
ja:
	bk = *(*float64)(unsafe.Add(b, uint32(gO)))
	if base.F64_lt(base.F64_abs(bk), float64(9.223372036854776e+18)) == 0 {
		goto jb
	}
	gQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
jc:
	if cL == 1 {
		gR = a + 7072
		goto jd
	}
	CF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = CF
	CG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = CG
	Fn9067(m, a+6176, a+720)
	b = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	gR = a + 6176
jd:
	bl = *(*float64)(unsafe.Add(b, uint32(gR)))
	if base.F64_lt(base.F64_abs(bl), float64(9.223372036854776e+18)) == 0 {
		goto je
	}
	gT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
jf:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = base.F64_convert_i32_s(gT ^ gQ)
	gU = 1
	goto eC
jb:
	if 9218868437227405311 < base.I64_reinterpret_f64(bk)&9223372036854775807 {
		gP = 0
		goto jg
	}
	m9 = float64(4.294967296e+09)
	dK = base.F64_copysign(base.F64_sub(bk, base.F64_mul(base.F64_trunc(base.F64_mul(bk, float64(2.3283064365386963e-10))), m9)), bk)
	if base.F64_lt(dK, float64(0)) != 0 {
		goto jh
	}
	na = dK
ji:
	gP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(na))
jg:
	gQ = gP
	goto jc
jh:
	na = base.F64_add(dK, m9)
	goto ji
je:
	if 9218868437227405311 < base.I64_reinterpret_f64(bl)&9223372036854775807 {
		gS = 0
		goto jj
	}
	nb = float64(4.294967296e+09)
	dL = base.F64_copysign(base.F64_sub(bl, base.F64_mul(base.F64_trunc(base.F64_mul(bl, float64(2.3283064365386963e-10))), nb)), bl)
	if base.F64_lt(dL, float64(0)) != 0 {
		goto jk
	}
	nc = dL
jl:
	gS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nc))
jj:
	gT = gS
	goto jf
jk:
	nc = base.F64_add(dL, nb)
	goto jl
aS:
	CI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = CI
	CJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = CJ
	CK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = CK
	CL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = CL
	Fn9558(m, a+6544, a+672, a+656)
	b = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = cM
	CM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = CM
	if base.I32_wrap_i64(cM) != 4 {
		goto jm
	}
	kM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = kM
	kN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = kN
	CN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = CN
	CO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = CO
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = kM
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = kN
	Fn9070(m, a+6544, 7, a+624, a+608)
	b = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	CP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = CP
	CQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = CQ
	G1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	al = G1
	goto eF
jm:
	if cM == 1 {
		cn = a + 7040
		goto aT
	}
	CR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = CR
	CS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = CS
	Fn9067(m, a+6544, a+640)
	b = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	cn = a + 6544
	goto aT
eD:
	if 9218868437227405311 < base.I64_reinterpret_f64(bm)&9223372036854775807 {
		gV = 0
		goto jn
	}
	nd = float64(4.294967296e+09)
	dM = base.F64_copysign(base.F64_sub(bm, base.F64_mul(base.F64_trunc(base.F64_mul(bm, float64(2.3283064365386963e-10))), nd)), bm)
	if base.F64_lt(dM, float64(0)) != 0 {
		goto jo
	}
	ne = dM
jp:
	gV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ne))
jn:
	gW = gV
	goto eE
jo:
	ne = base.F64_add(dM, nd)
	goto jp
aU:
	if base.F64_lt(al, float64(0)) != 0 {
		goto jq
	}
	gX = 2147483647
jr:
	if base.F64_ne(al, al) != 0 {
		goto js
	}
	gY = gX
jt:
	gZ = gY
	goto eG
jq:
	gX = -2147483648
	goto jr
js:
	gY = 0
	goto jt
eH:
	C0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C0
	C1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = C1
	C2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = C2
	C3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = C3
	Fn9558(m, a+6544, a+592, a+576)
	b = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cN
	C4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = C4
	if base.I32_wrap_i64(cN) != 4 {
		goto ju
	}
	kP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = kP
	kQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = kQ
	C5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = C5
	C6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C6
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = kP
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = kQ
	Fn9070(m, a+6544, 7, a+544, a+528)
	b = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	C7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = C7
	C8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = C8
	goto eK
ju:
	if cN == 1 {
		co = a + 7344
		goto aV
	}
	C9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = C9
	Da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = Da
	Fn9067(m, a+6544, a+560)
	b = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	co = a + 6544
	goto aV
eI:
	if 9218868437227405311 < base.I64_reinterpret_f64(bn)&9223372036854775807 {
		g0 = 0
		goto jv
	}
	nh = float64(4.294967296e+09)
	dN = base.F64_copysign(base.F64_sub(bn, base.F64_mul(base.F64_trunc(base.F64_mul(bn, float64(2.3283064365386963e-10))), nh)), bn)
	if base.F64_lt(dN, float64(0)) != 0 {
		goto jw
	}
	ni = dN
jx:
	g0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ni))
jv:
	g1 = g0
	goto eJ
jw:
	ni = base.F64_add(dN, nh)
	goto jx
eL:
	rU = Fn10019(m, g4, 72)
	b = m.M
	j = rU
	goto eM
ab:
	kS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = kS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = kS
	goto ac
aW:
	DB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = DB
	DC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = DC
	DD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = DD
	DE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = DE
	Fn9290(m, a+6544, a+384, a+368)
	b = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	DF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = DF
	DG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = DG
	goto eQ
eO:
	if ae&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto ac
ad:
	kV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = kV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = kV
	goto ae
aX:
	DP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = DP
	DQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = DQ
	DR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = DR
	DS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = DS
	Fn9290(m, a+6544, a+336, a+320)
	b = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	DT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = DT
	DU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = DU
	goto eT
eR:
	if af&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(af)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto ae
aY:
	D3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D3
	D4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = D4
	D5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D5
	D6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = D6
	Fn9558(m, a+6544, a+288, a+272)
	b = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cO
	D7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = D7
	if base.I32_wrap_i64(cO) != 4 {
		goto jy
	}
	kY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = kY
	kZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = kZ
	D8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D8
	D9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = D9
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = kY
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = kZ
	Fn9070(m, a+6544, 7, a+240, a+224)
	b = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	Ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = Ea
	Eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = Eb
	goto eW
jy:
	if cO == 1 {
		cs = a + 7248
		goto aZ
	}
	Ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Ec
	Ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Ed
	Fn9067(m, a+6544, a+256)
	b = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	cs = a + 6544
	goto aZ
eU:
	if 9218868437227405311 < base.I64_reinterpret_f64(bo)&9223372036854775807 {
		g8 = 0
		goto jz
	}
	nk = float64(4.294967296e+09)
	dP = base.F64_copysign(base.F64_sub(bo, base.F64_mul(base.F64_trunc(base.F64_mul(bo, float64(2.3283064365386963e-10))), nk)), bo)
	if base.F64_lt(dP, float64(0)) != 0 {
		goto jA
	}
	nl = dP
jB:
	g8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nl))
jz:
	g9 = g8
	goto eV
jA:
	nl = base.F64_add(dP, nk)
	goto jB
a0:
	Ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Ei
	Ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Ej
	Ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Ek
	El = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = El
	Em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Em
	En = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = En
	Fn9292(m, a+6544, a+208, a+192, a+176)
	b = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	Eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = Eo
	Ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = Ep
	goto eX
c:
	k0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = k0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = k0
	goto d
bo:
	if ag&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto d
bq:
	sr = base.B2i32(g&4294967295 != 4)
	if g&4294967295 != 4 {
		goto jC
	}
	ld = 4627448617123184640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = ld
	le = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = le
	Ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = Ff
	Fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = Fg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = ld
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = le
	Fn9070(m, a+6544, 11, a+4448, a+4432)
	b = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	Fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Fh
	Fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Fi
	Hf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	au = Hf
jD:
	if base.F64_lt(base.F64_abs(au), float64(9.223372036854776e+18)) == 0 {
		goto jE
	}
	hz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
jF:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = base.F64_convert_i32_u(hz & 255)
	if g&4294967295 != 4 {
		goto jG
	}
	lf = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = lf
	lg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = lg
	Fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = Fl
	Fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = Fm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = lf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = lg
	Fn9070(m, a+6544, 11, a+4400, a+4384)
	b = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	Fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = Fn
	Fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = Fo
	Hh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	aw = Hh
jH:
	if base.F64_lt(base.F64_abs(aw), float64(9.223372036854776e+18)) == 0 {
		goto jI
	}
	hD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
jJ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_convert_i32_u(hD & 255)
	if g&4294967295 != 4 {
		goto jK
	}
	lh = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = lh
	li = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = li
	Fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = Fr
	Fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = Fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = lh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = li
	Fn9070(m, a+6544, 11, a+4352, a+4336)
	b = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	Ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = Ft
	Fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = Fu
	Hj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	ay = Hj
jL:
	if base.F64_lt(base.F64_abs(ay), float64(9.223372036854776e+18)) == 0 {
		goto jM
	}
	hH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
jN:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(hH & 255)
	if g&4294967295 != 4 {
		goto jO
	}
	lj = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = lj
	lk = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = lk
	Fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = Fx
	Fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = Fy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = lj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = lk
	Fn9070(m, a+6544, 6, a+4304, a+4288)
	b = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	Fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = Fz
	FA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = FA
jP:
	G = Fn10049(m, sb, 72)
	b = m.M
	bG = d + G
	*(*int64)(unsafe.Add(b, uint32(bG)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(bG)+4)) = G + 16
	hK = 0
	*(*int32)(unsafe.Add(b, uint32(bG))) = hK
	FD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = FD
	FE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = FE
	Fn10109(m, G, hK, a+4272)
	b = m.M
	FF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = FF
	FG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = FG
	Fn10109(m, G, 1, a+4256)
	b = m.M
	FH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = FH
	FI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = FI
	Fn10109(m, G, 2, a+4240)
	b = m.M
	FJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = FJ
	FK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = FK
	Fn10109(m, G, 3, a+4224)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(bG))) = 4
	ll = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = ll
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = base.F64_convert_i32_u(G)
	FL = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	FM = *(*int64)(unsafe.Add(b, uint32(l0)))
	FN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = FN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = ll
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = FM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = FL
	Fn9301(m, a+6544, a+4208, a+4192)
	b = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	FO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = FO
	FP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = FP
	goto bF
br:
	if g == 1 {
		am = w
		goto jQ
	}
	EH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = EH
	EI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = EI
	Fn9067(m, a+6544, a+4752)
	b = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	G9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	am = G9
jQ:
	if base.F64_lt(base.F64_abs(am), float64(9.223372036854776e+18)) == 0 {
		goto jR
	}
	hj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
jS:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 1
	no = base.F64_convert_i32_u(int32(uint32(hj) >> 24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = no
	an = no
	goto bs
jR:
	if 9218868437227405311 < base.I64_reinterpret_f64(am)&9223372036854775807 {
		hi = 0
		goto jT
	}
	nm = float64(4.294967296e+09)
	dQ = base.F64_copysign(base.F64_sub(am, base.F64_mul(base.F64_trunc(base.F64_mul(am, float64(2.3283064365386963e-10))), nm)), am)
	if base.F64_lt(dQ, float64(0)) != 0 {
		goto jU
	}
	nn = dQ
jV:
	hi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nn))
jT:
	hj = hi
	goto jS
jU:
	nn = base.F64_add(dQ, nm)
	goto jV
bt:
	if 9218868437227405311 < base.I64_reinterpret_f64(an)&9223372036854775807 {
		hk = 0
		goto jW
	}
	np = float64(4.294967296e+09)
	dR = base.F64_copysign(base.F64_sub(an, base.F64_mul(base.F64_trunc(base.F64_mul(an, float64(2.3283064365386963e-10))), np)), an)
	if base.F64_lt(dR, float64(0)) != 0 {
		goto jX
	}
	nq = dR
jY:
	hk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nq))
jW:
	hl = hk
	goto bu
jX:
	nq = base.F64_add(dR, np)
	goto jY
bv:
	if g == 1 {
		ao = w
		goto jZ
	}
	EN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = EN
	EO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = EO
	Fn9067(m, a+6544, a+4704)
	b = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	Hb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	ao = Hb
jZ:
	if base.F64_lt(base.F64_abs(ao), float64(9.223372036854776e+18)) == 0 {
		goto j0
	}
	hn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
j1:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 1
	nt = base.F64_convert_i32_u(int32(uint32(hn) >> 16))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = nt
	ap = nt
	goto bw
j0:
	if 9218868437227405311 < base.I64_reinterpret_f64(ao)&9223372036854775807 {
		hm = 0
		goto j2
	}
	nr = float64(4.294967296e+09)
	dS = base.F64_copysign(base.F64_sub(ao, base.F64_mul(base.F64_trunc(base.F64_mul(ao, float64(2.3283064365386963e-10))), nr)), ao)
	if base.F64_lt(dS, float64(0)) != 0 {
		goto j3
	}
	ns = dS
j4:
	hm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ns))
j2:
	hn = hm
	goto j1
j3:
	ns = base.F64_add(dS, nr)
	goto j4
bx:
	if 9218868437227405311 < base.I64_reinterpret_f64(ap)&9223372036854775807 {
		ho = 0
		goto j5
	}
	nu = float64(4.294967296e+09)
	dT = base.F64_copysign(base.F64_sub(ap, base.F64_mul(base.F64_trunc(base.F64_mul(ap, float64(2.3283064365386963e-10))), nu)), ap)
	if base.F64_lt(dT, float64(0)) != 0 {
		goto j6
	}
	nv = dT
j7:
	ho = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nv))
j5:
	hp = ho
	goto by
j6:
	nv = base.F64_add(dT, nu)
	goto j7
bz:
	if g == 1 {
		aq = w
		goto j8
	}
	ET = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = ET
	EU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = EU
	Fn9067(m, a+6544, a+4656)
	b = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	Hd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	aq = Hd
j8:
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) == 0 {
		goto j9
	}
	hr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
ka:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	ny = base.F64_convert_i32_u(int32(uint32(hr) >> 8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ny
	ar = ny
	goto bA
j9:
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		hq = 0
		goto kb
	}
	nw = float64(4.294967296e+09)
	dU = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), nw)), aq)
	if base.F64_lt(dU, float64(0)) != 0 {
		goto kc
	}
	nx = dU
kd:
	hq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nx))
kb:
	hr = hq
	goto ka
kc:
	nx = base.F64_add(dU, nw)
	goto kd
bB:
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		hs = 0
		goto ke
	}
	nz = float64(4.294967296e+09)
	dV = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), nz)), ar)
	if base.F64_lt(dV, float64(0)) != 0 {
		goto kf
	}
	nA = dV
kg:
	hs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nA))
ke:
	ht = hs
	goto bC
kf:
	nA = base.F64_add(dV, nz)
	goto kg
bD:
	if g == 1 {
		as = w
		goto kh
	}
	EZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = EZ
	E0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = E0
	Fn9067(m, a+6544, a+4608)
	b = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	He = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	as = He
kh:
	if base.F64_lt(base.F64_abs(as), float64(9.223372036854776e+18)) == 0 {
		goto ki
	}
	hv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
kj:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(hv & 255)
	goto bE
ki:
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		hu = 0
		goto kk
	}
	nB = float64(4.294967296e+09)
	dW = base.F64_copysign(base.F64_sub(as, base.F64_mul(base.F64_trunc(base.F64_mul(as, float64(2.3283064365386963e-10))), nB)), as)
	if base.F64_lt(dW, float64(0)) != 0 {
		goto kl
	}
	nC = dW
km:
	hu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nC))
kk:
	hv = hu
	goto kj
kl:
	nC = base.F64_add(dW, nB)
	goto km
jC:
	if g == 1 {
		at = w
		goto kn
	}
	Fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = Fj
	Fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = Fk
	Fn9067(m, a+6544, a+4464)
	b = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	Hg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	at = Hg
kn:
	if base.F64_lt(base.F64_abs(at), float64(9.223372036854776e+18)) == 0 {
		goto ko
	}
	hx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
kp:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 1
	nF = base.F64_convert_i32_u(int32(uint32(hx) >> 24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = nF
	au = nF
	goto jD
ko:
	if 9218868437227405311 < base.I64_reinterpret_f64(at)&9223372036854775807 {
		hw = 0
		goto kq
	}
	nD = float64(4.294967296e+09)
	dX = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), nD)), at)
	if base.F64_lt(dX, float64(0)) != 0 {
		goto kr
	}
	nE = dX
ks:
	hw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nE))
kq:
	hx = hw
	goto kp
kr:
	nE = base.F64_add(dX, nD)
	goto ks
jE:
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		hy = 0
		goto kt
	}
	nG = float64(4.294967296e+09)
	dY = base.F64_copysign(base.F64_sub(au, base.F64_mul(base.F64_trunc(base.F64_mul(au, float64(2.3283064365386963e-10))), nG)), au)
	if base.F64_lt(dY, float64(0)) != 0 {
		goto ku
	}
	nH = dY
kv:
	hy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nH))
kt:
	hz = hy
	goto jF
ku:
	nH = base.F64_add(dY, nG)
	goto kv
jG:
	if g == 1 {
		av = w
		goto kw
	}
	Fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = Fp
	Fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = Fq
	Fn9067(m, a+6544, a+4416)
	b = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	Hi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	av = Hi
kw:
	if base.F64_lt(base.F64_abs(av), float64(9.223372036854776e+18)) == 0 {
		goto kx
	}
	hB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
ky:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 1
	nK = base.F64_convert_i32_u(int32(uint32(hB) >> 16))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = nK
	aw = nK
	goto jH
kx:
	if 9218868437227405311 < base.I64_reinterpret_f64(av)&9223372036854775807 {
		hA = 0
		goto kz
	}
	nI = float64(4.294967296e+09)
	dZ = base.F64_copysign(base.F64_sub(av, base.F64_mul(base.F64_trunc(base.F64_mul(av, float64(2.3283064365386963e-10))), nI)), av)
	if base.F64_lt(dZ, float64(0)) != 0 {
		goto kA
	}
	nJ = dZ
kB:
	hA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nJ))
kz:
	hB = hA
	goto ky
kA:
	nJ = base.F64_add(dZ, nI)
	goto kB
jI:
	if 9218868437227405311 < base.I64_reinterpret_f64(aw)&9223372036854775807 {
		hC = 0
		goto kC
	}
	nL = float64(4.294967296e+09)
	d0 = base.F64_copysign(base.F64_sub(aw, base.F64_mul(base.F64_trunc(base.F64_mul(aw, float64(2.3283064365386963e-10))), nL)), aw)
	if base.F64_lt(d0, float64(0)) != 0 {
		goto kD
	}
	nM = d0
kE:
	hC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nM))
kC:
	hD = hC
	goto jJ
kD:
	nM = base.F64_add(d0, nL)
	goto kE
jK:
	if g == 1 {
		ax = w
		goto kF
	}
	Fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = Fv
	Fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = Fw
	Fn9067(m, a+6544, a+4368)
	b = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	Hk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	ax = Hk
kF:
	if base.F64_lt(base.F64_abs(ax), float64(9.223372036854776e+18)) == 0 {
		goto kG
	}
	hF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
kH:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 1
	nP = base.F64_convert_i32_u(int32(uint32(hF) >> 8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = nP
	ay = nP
	goto jL
kG:
	if 9218868437227405311 < base.I64_reinterpret_f64(ax)&9223372036854775807 {
		hE = 0
		goto kI
	}
	nN = float64(4.294967296e+09)
	d1 = base.F64_copysign(base.F64_sub(ax, base.F64_mul(base.F64_trunc(base.F64_mul(ax, float64(2.3283064365386963e-10))), nN)), ax)
	if base.F64_lt(d1, float64(0)) != 0 {
		goto kJ
	}
	nO = d1
kK:
	hE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nO))
kI:
	hF = hE
	goto kH
kJ:
	nO = base.F64_add(d1, nN)
	goto kK
jM:
	if 9218868437227405311 < base.I64_reinterpret_f64(ay)&9223372036854775807 {
		hG = 0
		goto kL
	}
	nQ = float64(4.294967296e+09)
	d2 = base.F64_copysign(base.F64_sub(ay, base.F64_mul(base.F64_trunc(base.F64_mul(ay, float64(2.3283064365386963e-10))), nQ)), ay)
	if base.F64_lt(d2, float64(0)) != 0 {
		goto kM
	}
	nR = d2
kN:
	hG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nR))
kL:
	hH = hG
	goto jN
kM:
	nR = base.F64_add(d2, nQ)
	goto kN
jO:
	if g == 1 {
		az = w
		goto kO
	}
	FB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = FB
	FC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = FC
	Fn9067(m, a+6544, a+4320)
	b = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	Hl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	az = Hl
kO:
	if base.F64_lt(base.F64_abs(az), float64(9.223372036854776e+18)) == 0 {
		goto kP
	}
	hJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
kQ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(hJ & 255)
	goto jP
kP:
	if 9218868437227405311 < base.I64_reinterpret_f64(az)&9223372036854775807 {
		hI = 0
		goto kR
	}
	nS = float64(4.294967296e+09)
	d3 = base.F64_copysign(base.F64_sub(az, base.F64_mul(base.F64_trunc(base.F64_mul(az, float64(2.3283064365386963e-10))), nS)), az)
	if base.F64_lt(d3, float64(0)) != 0 {
		goto kS
	}
	nT = d3
kT:
	hI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nT))
kR:
	hJ = hI
	goto kQ
kS:
	nT = base.F64_add(d3, nS)
	goto kT
bc:
	cu = Fn10049(m, d9, 72)
	b = m.M
	bH = d + cu
	*(*int64)(unsafe.Add(b, uint32(bH)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(b, uint32(bH)+8)) = 2
	hN = 16
	*(*int32)(unsafe.Add(b, uint32(bH)+4)) = cu + hN
	*(*int32)(unsafe.Add(b, uint32(bH))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = base.F64_convert_i32_u(cu)
	lq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = lq
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = lq
	FU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = FU
	FV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = FV
	FW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a))) = FW
	Fn9301(m, a+6544, a+hN, a)
	b = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	FX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = FX
	FY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = FY
	goto bd
}
func Fn8243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, d, q, e, r, s, t, u, v, w int32
	var f, x, y, g, c, z, A, B, C, D, E, F, G, H, I, h int64
	var J, K, L, N, O int64
	var i, j, P, k float64
	_ = s
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(f+-1) {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
c:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2320
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto e
	}
	if g != 7 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto e
	}
g:
	d = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	e = Fn10106(m, d, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+e))) = d
	r = *(*int32)(unsafe.Add(a, _consts[427]))
	s = Fn10113(m, r+3648, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	k = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn8244(m, b+224, b+128, l1, b+112, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn9212(m, b+176, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9899(m, b+176, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	if f == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	p = Fn10003(m, b+144)
	a = m.M
	if p == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aU, b, aV, aW, l, f, n, k, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, o, d, bY, bZ, p, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, g, h, q, cc, cd, ce, cf, cg int32
	var ch, i, j, r, ci, cj int32
	var c, ck, cl, cm, cn, co, cp, s, cq, cr, t, u, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, v, w, cC, cD, x, y, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, z, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, A, cY, cZ, c0, c1, B, C, c2, c3, D, c4, c5, c6, c7, E int64
	var F, c8, c9, G, da, db, H, I, dc, dd, J, K, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, L, N, dq, dr, O, ds, dt, du int64
	var dv, dw, dx, dy, dz, P, dA, dB, Q, R, dC, dD, S, T, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, U, V, dO, dP, W, dQ, dR, X int64
	var Y, dS, dT, e, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, Z, ec, ed, aa, ab, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, ac, ad, eo, ep, ae, af, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, ag, eC, eD, ah, ai, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var aj, eY, eZ, ak, al, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, am, fk, fl, an, ao, fm, fn int64
	var fo, fp, fq, ap, aq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, ar, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, as, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, at, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ float64
	var aK, aL, aM, aN, aO, aP, aQ, aR, gm, gn, aS, aT float64
	_ = bx
	aU = m.G0
	b = aU - 4912
	m.G0 = b
	if 33030144 <= uint32(b+2864) {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+2864)) < 131073 {
		goto l
	}
	Fn8678(m, b+2864)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	n = Fn10106(m, l, 2)
	a = m.M
	k = f + n
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(n)
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cl
	Fn10157(m, b+2832, b+2144, 104192, 4159176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cp
	Fn9881(m, b+2608, b+2128, b+2112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(s+-1) {
		goto A
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto m
	}
n:
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cL
	Fn10157(m, b+2816, b+1920, 100760, 4159248)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cP
	Fn9881(m, b+2544, b+1904, b+1888)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(z+-1) {
		goto B
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto e
	}
c:
	H = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = I
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = I
	Fn9900(m, b+2576, b+1664, b+1648)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = J
	de = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dh
	Fn8243(m, b+2784, l2, b+1632, b+1616, b+1600)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto C
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dl
	Fn10004(m, l0, b+1584, b+1568)
	a = m.M
b:
	m.G0 = b + 4912
	return
a:
	return
d:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj == 0 {
		goto D
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gj
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
m:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = t
	u = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = u
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = t
	Fn9900(m, b+2816, b+2080, b+2064)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cz
	Fn8243(m, b+2576, l2, b+2048, b+2032, b+2016)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cB
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = v
	w = 4683467635046744064
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = w
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cC
	Fn9900(m, b+2576, b+2000, b+1984)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = x
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cH
	Fn8243(m, b+2576, l2, b+1968, b+1952, b+1936)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cJ
	goto d
A:
	if s == 0 {
		goto n
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cr
	aZ = Fn10003(m, b+2096)
	a = m.M
	if aZ == 0 {
		goto n
	}
	goto m
f:
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dp
	Fn10157(m, b+2576, b+1552, 106808, 4159536)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = L
	dq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dr
	Fn9881(m, b+2464, b+1536, b+1520)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(O+-1) {
		goto E
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto g
	}
h:
	Q = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = R
	dC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = R
	Fn9900(m, b+2576, b+1424, b+1408)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = S
	dE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dF
	Fn8245(m, b+2768, l2, b+1392, b+1376)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br == 0 {
		goto F
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dJ
	Fn10004(m, l0, b+1360, b+1344)
	a = m.M
	goto b
e:
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cT
	Fn10157(m, b+2800, b+1856, 103800, 4159320)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cX
	Fn9881(m, b+2528, b+1840, b+1824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(A+-1) {
		goto G
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto i
	}
	goto c
B:
	if z == 0 {
		goto e
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cR
	a6 = Fn10003(m, b+1872)
	a = m.M
	if a6 != 0 {
		goto c
	}
	goto e
i:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c1
	Fn10157(m, b+2576, b+1792, 111448, 4159392)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = B
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c3
	Fn9881(m, b+2512, b+1776, b+1760)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(D+-1) {
		goto H
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto j
	}
	goto c
G:
	if A == 0 {
		goto i
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cZ
	a9 = Fn10003(m, b+1808)
	a = m.M
	if a9 != 0 {
		goto c
	}
	goto i
j:
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c7
	Fn10157(m, b+2576, b+1728, 105512, 4159464)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = E
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c9
	Fn9881(m, b+2496, b+1712, b+1696)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(G+-1) {
		goto I
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto c
	}
	goto f
H:
	if D == 0 {
		goto j
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c5
	bc = Fn10003(m, b+1744)
	a = m.M
	if bc != 0 {
		goto c
	}
	goto j
I:
	if G == 0 {
		goto f
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = db
	bf = Fn10003(m, b+1680)
	a = m.M
	if bf == 0 {
		goto f
	}
	goto c
C:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto b
k:
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dN
	Fn10157(m, b+2576, b+1328, 103912, 4162200)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = U
	dO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dP
	Fn9881(m, b+2416, b+1312, b+1296)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(W+-1) {
		goto J
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto o
	}
p:
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d7
	Fn10157(m, b+2768, b+1120, 110896, 4162272)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eb
	Fn9881(m, b+2352, b+1104, b+1088)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(Z+-1) {
		goto K
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto q
	}
r:
	ew = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ex
	Fn10157(m, b+2736, b+896, 98928, 4162344)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eB
	Fn9881(m, b+2304, b+880, b+864)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(ag+-1) {
		goto L
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto s
	}
t:
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eT
	Fn10157(m, b+2720, b+720, 107568, 4162416)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eX
	Fn9881(m, b+2272, b+704, b+688)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(aj+-1) {
		goto M
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto u
	}
v:
	fe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ff
	Fn10157(m, b+2704, b+544, 107552, 4162632)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fj
	Fn9881(m, b+2240, b+528, b+512)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(am+-1) {
		goto N
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto w
	}
x:
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fF
	Fn10157(m, b+2688, b+336, 98832, 4162776)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fJ
	Fn9881(m, b+2192, b+320, b+304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(ar+-1) {
		goto O
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto y
	}
z:
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f2
	Fn8241(m, b+2672, l2, b+144)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ce == 0 {
		goto P
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f4
	Fn10157(m, b+2624, b+128, 111680, 4162920)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ga
	Fn9870(m, b+2656, b+112, b+96, b+80)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto d
g:
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dv
	Fn10157(m, b+2784, b+1488, 98624, 4159608)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dz
	Fn9881(m, b+2448, b+1472, b+1456)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(P+-1) {
		goto Q
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto h
	}
	goto k
E:
	if O == 0 {
		goto g
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dt
	bl = Fn10003(m, b+1504)
	a = m.M
	if bl != 0 {
		goto h
	}
	goto g
Q:
	if P == 0 {
		goto k
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dB
	bo = Fn10003(m, b+1440)
	a = m.M
	if bo == 0 {
		goto k
	}
	goto h
F:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
	goto b
o:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = X
	Y = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = Y
	dS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	Fn9900(m, b+2768, b+1264, b+1248)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[427]))
	bx = Fn10113(m, bw+3648, l2)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dZ
	Fn8244(m, b+2736, b+1232, l2, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz == 0 {
		goto R
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d3
	Fn10004(m, l0, b+1152, b+1136)
	a = m.M
	goto b
J:
	if W == 0 {
		goto p
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dR
	bu = Fn10003(m, b+1280)
	a = m.M
	if bu == 0 {
		goto p
	}
	goto o
R:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d5
	goto b
q:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aa
	ab = 4684135863238524928
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ab
	ee = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	Fn9900(m, b+2736, b+1056, b+1040)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = el
	Fn8243(m, b+2576, l2, b+1024, b+1008, b+992)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = en
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ac
	ad = 4684136412994338816
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ad
	eo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eo
	Fn9900(m, b+2576, b+976, b+960)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = et
	Fn8243(m, b+2576, l2, b+944, b+928, b+912)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ev
	goto d
K:
	if Z == 0 {
		goto r
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ed
	bC = Fn10003(m, b+1072)
	a = m.M
	if bC == 0 {
		goto r
	}
	goto q
s:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ah
	ai = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ai
	eE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ah
	Fn9900(m, b+2720, b+832, b+816)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eL
	Fn8243(m, b+2704, l2, b+800, b+784, b+768)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM == 0 {
		goto S
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eP
	Fn10004(m, l0, b+752, b+736)
	a = m.M
	goto b
L:
	if ag == 0 {
		goto t
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eD
	bJ = Fn10003(m, b+848)
	a = m.M
	if bJ == 0 {
		goto t
	}
	goto s
S:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto b
u:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ak
	al = 4684122669098991616
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = al
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	Fn9900(m, b+2704, b+656, b+640)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e7
	Fn8246(m, b+2688, l2, b+624, b+608, b+592)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS == 0 {
		goto T
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fb
	Fn10004(m, l0, b+576, b+560)
	a = m.M
	goto b
M:
	if aj == 0 {
		goto v
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eZ
	bP = Fn10003(m, b+672)
	a = m.M
	if bP == 0 {
		goto v
	}
	goto u
T:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
	goto b
w:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = an
	ao = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ao
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	Fn9900(m, b+2688, b+480, b+464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fp
	Fn10157(m, b+2672, b+448, 462632, 4162704)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	o = 4
	Fn9120(m, b+2656, o)
	a = m.M
	gn = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	d = f + base.I32_trunc_sat_f64_u(gn)
	bY = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(bY)
	bZ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fq)
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = gm
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[428])))
	if p != 0 {
		goto U
	}
	b0 = Fn10115(m, 462680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(b0)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ft
	Fn9394(m, b+2576, b+432, 2277528, b+416)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
V:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fx
	Fn8245(m, b+2640, l2, b+400, b+384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 == 0 {
		goto W
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fB
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto b
N:
	if am == 0 {
		goto x
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fl
	bV = Fn10003(m, b+496)
	a = m.M
	if bV == 0 {
		goto x
	}
	goto w
U:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto V
W:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto b
y:
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fN
	Fn8242(m, b+2672, l2, b+272)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b8 == 0 {
		goto X
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	Fn10157(m, b+2624, b+256, 111680, 4162848)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fV
	Fn9870(m, b+2656, b+240, b+224, b+208)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
O:
	if ar == 0 {
		goto z
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fL
	b6 = Fn10003(m, b+288)
	a = m.M
	if b6 == 0 {
		goto z
	}
	goto y
X:
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	g = Fn10049(m, cb, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	Fn10109(m, g, q, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(g)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f0
	Fn9301(m, b+2656, b+176, b+160)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
P:
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	i = Fn10049(m, ch, 72)
	a = m.M
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gc
	Fn10109(m, i, r, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(i)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gf
	Fn9301(m, b+2656, b+48, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
D:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gl
	goto b
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ev, a, ew, ex, aO, aP, c, aQ, ey, ez, ad, aR, y, z, ae, A int32
	var eA, aS, eB, eC, eD, eE, aT, l, aU, af, eF, eG, eH, eI, eJ, eK int32
	var eL, ag, B, eM, aV, eN, eO, v, C, aW, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, aX, e8, aY int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aZ, fm, a0 int32
	var fn, a1, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, a2, a3, fD, fE, a4, a5, fF, fG, a6, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, a7, a8, fP, fQ, a9, ba, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, bb, bc, f1, f2, bd, be, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ah, ge, gf, bf, bg, gg, gh, bh, bi, bj, D, gi, gj int32
	var gk, gl, gm, bk, n, bl, ai, gn, gp, gq, gr, gs, gt, gu, gv, w int32
	var bm, gw, gx, gy, gz, gA, E, F, bn, gB, gC, x, bo, gD, gE, gF int32
	var gG, gH, G, H, bp, gI, bq, br, gJ, gK, gL, gM, bs, gN, gO, gP int32
	var aj, gQ, gR, bt, bu, bv, o, bw, ak, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, u, g1, g2, g3, g4, g5, g6, g7, g8, bx, by, al, g9, ha int32
	var hb, hc, hd, he, hf, hg, bz, am, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, bA, bB, ht, hu, bC, bD, hv, hw int32
	var d, hx, hy, bE, hz, hA, bF, hB, hC, bG, hD, hE, hF, hG, hH, p int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int64
	var bH, bI, hY, bJ, hZ, h0, h1, h2, h3, h4, h5, h6, h7, bK, h8, h9 int64
	var ia, ib, ic, id, ie, bL, ig, ih, ii, ij, ik, bM, bN, il, im, bO int64
	var in, io, ip, iq, an, ir, is, it, iu, iv, ao, iw, ix, iy, bP, bQ int64
	var iz, iA, iB, iC, bR, bS, iD, iE, iF, iG, h, iH, iI, iJ, iK, iL int64
	var iM, bT, iN, iO, iP, iQ, bU, iR, iS, iT, iU, iV, I, iW, bV, bW int64
	var bX, bY, iX, iY, iZ, i0, J, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, bZ, jb, jc, b0, b1, ap, aq, jd, je, jf, jg, jh, ji, b2, b3 int64
	var b4, b5, jj, jk, jl, jm, jn, jo, K, jp, jq, jr, js, jt, ju, jv int64
	var jw, b6, jx, jy, L, jz, b7, b8, b9, ca, jA, jB, jC, jD, N, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, cb, jO, jP, cc, cd, ar, as int64
	var jQ, jR, jS, jT, jU, jV, ce, cf, cg, ch, jW, jX, jY, jZ, j0, j1 int64
	var O, j2, j3, j4, j5, j6, j7, j8, j9, ci, ka, kb, kc, kd, ke, kf int64
	var cj, ck, kg, kh, ki, kj, cl, kk, kl, km, P, cm, kn, ko, kp, kq int64
	var kr, ks, kt, cn, ku, kv, kw, Q, co, kx, ky, kz, kA, kB, kC, kD int64
	var cp, cq, at, au, kE, kF, kG, kH, kI, kJ, R, kK, kL, kM, kN, kO int64
	var kP, av, kQ, kR, kS, kT, kU, cr, cs, kV, kW, kX, kY, ct, kZ, k0 int64
	var k1, S, cu, k2, k3, k4, k5, k6, k7, k8, cv, k9, la, lb, T, cw int64
	var lc, ld, le, lf, lg, lh, li, lj, lk, aw, ll, lm, ln, cx, cy, lo int64
	var lp, lq, lr, ax, ls, lt, lu, cz, cA, lv, lw, lx, ly, cB, cC, lz int64
	var lA, lB, lC, cD, lD, lE, lF, U, cE, lG, lH, lI, lJ, lK, lL, lM int64
	var cF, lN, lO, lP, V, cG, lQ, lR, lS, lT, lU, lV, lW, lX, lY, ay int64
	var lZ, l4, l5, l6, l7, az, l8, l9, ma, cH, cI, mb, mc, md, me, aA int64
	var mf, cJ, cK, mg, mh, mi, mj, mk, ml, mm, mn, cL, cM, mo, mp, mq int64
	var mr, cN, ms, mt, mu, W, cO, mv, mw, mx, my, mz, mA, mB, mC, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, q, mM, mN, mO, mP, mQ, mR, mS int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, cP, cQ, m4, cR, m5 int64
	var m6, m7, m8, m9, cS, cT, aB, na, nb, nc, nd, ne, nf, ng, nh, ni int64
	var nj, nk, cU, cV, nl, nm, cW, cX, nn, no, np, nq, nr, ns, nt, nu int64
	var cY, nv, nw, nx, ny, nz, nA, nB, aC, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, nK, cZ, c0, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, c1, nV int64
	var nW, nX, nY, nZ, n0, n1, c2, n2, n3, n4, X, c3, n5, n6, n7, n8 int64
	var n9, oa, ob, c4, oc, od, aD, oe, of, og, oh, aE, oi, c5, c6, oj int64
	var ok, ol, om, on, oo, r, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, oF, oG, c7, c8, oH, c9, oI, oJ, oK, oL int64
	var oM, oN, oO, i, oP, oQ, oR, oS, oT, oU, oV, oW, da, oX, oY, oZ int64
	var o0, o1, o2, o3, aF, o4, db, dc, o5, o6, o7, o8, dd, de, o9, pa int64
	var pb, pc, s, df, dg, pd, dh, pe, pf, pg, ph, pi, pj, pk, di, dj int64
	var dk, dl, pl, pm, dm, pn, po, t, dn, do, pp, pq, pr, ps, dp, dq int64
	var pt, pu, pv, pw, dr, ds, px, dt, py, pz, pA, pB, pC, pD, pE, du int64
	var dv, dw, dx, pF, pG, dy, pH, pI, pJ, pK, dz, dA, pL, pM, pN, pO int64
	var dB, pP, pQ, pR, Y, dC, pS, pT, pU, pV, pW, dD, pX, pY, pZ, Z int64
	var dE, p0, p1, p2, p3, p4 int64
	var dF, dG, dH, dI, dJ, aG, aa, e, p5, p6, p7, p8, dK, dL, dM, dN float64
	var dO, dP, p9, qa, qb, dQ, dR, dS, dT, dU, qc, dV, dW, dX, dY, dZ float64
	var d0, d1, d2, qd, d3, d4, d5, d6, d7, d8, qe, d9, ea, eb, ec, ed float64
	var ee, qf, qg, qh, ef, eg, aH, eh, aI, f, g, qi, qj, qk, ql, aJ float64
	var ei, aK, j, aL, ej, ek, ab, ac, aM, qm, el, qn, qo, em, aN, k float64
	var qp, qq, qr, en, qs, qt, eo, ep, qu, eq, er, es, et, eu float64
	_, _, _, _ = eA, gi, gZ, g1
	ev = m.G0
	a = ev - 7568
	m.G0 = a
	if 33030144 <= uint32(a+5504) {
		goto M
	}
	ew = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ew-(a+5504)) < 131073 {
		goto M
	}
	Fn8678(m, a+5504)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
M:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = d
	aO = 0
	aP = Fn10106(m, aO, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	dF = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(b, uint32(l0))) = dF
	c = *(*int32)(unsafe.Add(b, _consts[113]))
	aQ = aP + c
	*(*int32)(unsafe.Add(b, uint32(aQ))) = aO
	hx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = hy
	Fn10157(m, a+5488, a+4048, 462528, 4159680)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	if 1 < uint64(bE+-1) {
		goto ap
	}
	dG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) == 1 {
		goto N
	}
O:
	c4 = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if c4 == 72 {
		goto aq
	}
	oc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = od
	Fn9872(m, a+7552, a+880)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = aM
	if uint64(aD+-1) < 2 {
		goto ar
	}
	if aD == 0 {
		goto b
	}
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = of
	gM = Fn10003(m, a+864)
	b = m.M
	if gM != 0 {
		goto P
	}
b:
	m.G0 = a + 7568
	return
a:
	return
N:
	ad = 0
	aR = Fn10106(m, ad, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+aR))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = 72
	dI = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = dI
	y = c + l1
	z = *(*int32)(unsafe.Add(b, _consts[427]))
	bF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dJ = base.F64_convert_i32_u(l1)
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	A = base.I32_wrap_i64(bF)
	eA = base.B2i32(A != 72)
	aG = dF
	aa = dI
	aS = ad
	e = float64(0)
as:
	if A != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = 1
	p5 = *(*float64)(unsafe.Add(b, uint32(l2)))
	eB = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(p5))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = base.F64_convert_i32_u(eB)
au:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = e
	bG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = bG
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	if hD != bG {
		goto av
	}
	p6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	if base.F64_lt(e, p6) != 0 {
		goto Q
	}
	goto b
ap:
	if bE == 0 {
		goto O
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hA
	ez = Fn10003(m, a+4032)
	b = m.M
	if ez == 0 {
		goto O
	}
	goto N
at:
	hB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = hC
	Fn9872(m, a+5456, a+4016)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto au
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = e
	if A != 72 {
		goto aw
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto R
	}
	l = base.I32_trunc_sat_f64_u(e)
ax:
	if 2147483646 < uint32(l) {
		goto S
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto S
	}
	p7 = *(*float64)(unsafe.Add(b, uint32(l2)))
	aU = base.I32_trunc_sat_f64_u(p7)
	af = c + aU
	eF = *(*int32)(unsafe.Add(b, uint32(af)))
	if uint32(eF) <= uint32(l) {
		goto l
	}
	eG = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(eG) <= uint32(l) {
		goto l
	}
	eH = *(*int32)(unsafe.Add(b, uint32(af)+4))
	p = *(*int64)(unsafe.Add(b, uint32(c+eH+l<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = p
m:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = bI
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = hY
	if base.I32_wrap_i64(bI) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = base.F64_convert_i32_u(aU)
	bJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = bJ
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = hZ
	Fn9424(m, a+5392, a+3872, l)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
az:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = h1
n:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = h3
	ag = 2
	Fn9120(m, a+5424, ag)
	b = m.M
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = h7
	Fn9120(m, a+5360, ag)
	b = m.M
	p8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	B = c + base.I32_trunc_sat_f64_u(p8)
	*(*uint8)(unsafe.Add(b, uint32(B)+16)) = uint8(ag)
	*(*int64)(unsafe.Add(b, uint32(B)+24)) = 0
	eM = 1
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(eM)
	aV = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[431])))
	if aV != 0 {
		goto aA
	}
	eN = Fn10115(m, 462560)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = base.F64_convert_i32_u(eN)
	bK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = bK
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ia
	Fn9394(m, a+7552, a+3856, 2277312, a+3840)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
aB:
	v = Fn10049(m, ae, 72)
	b = m.M
	C = c + v
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = v + 16
	aW = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = aW
	ib = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ic
	Fn10109(m, v, aW, a+3824)
	b = m.M
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ie
	Fn10109(m, v, 1, a+3808)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(C))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = base.F64_convert_i32_u(v)
	bL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bL
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ii
	Fn9309(m, a+5376, a+3792, a+3776)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = ik
	Fn10157(m, a+7552, a+3760, 98624, 4159752)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bM
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = im
	Fn9881(m, a+5120, a+3744, a+3728)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if 1 < uint64(bO+-1) {
		goto aC
	}
	dK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[154])))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) == 1 {
		goto T
	}
f:
	e0 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	if e0 == 0 {
		goto aD
	}
	bR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = bR
	bS = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = bS
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bS
	Fn9166(m, a+7552, a+3600, 462584, a+3584, 4160040, 1)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = iG
aE:
	if aS&1 != 0 {
		goto aF
	}
	e2 = Fn10113(m, z+3648, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = base.F64_convert_i32_u(e2)
aF:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = h
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = h
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = iM
	Fn8244(m, a+5344, a+3568, l1, a+3552, a+3536, a+3520, a+3504)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bT = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))))
	if bT != 72 {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = 1
	p9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	e4 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(p9))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = base.F64_convert_i32_u(e4)
aH:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = 0
	bU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = bU
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	if iR != bU {
		goto aI
	}
	qa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	if base.F64_gt(qa, float64(0)) != 0 {
		goto U
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = e
	if bF&4294967295 != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = 1
	qf = *(*float64)(unsafe.Add(b, uint32(l2)))
	ga = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qf))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = base.F64_convert_i32_u(ga)
	ah = a + 5408
V:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = 1
	qh = *(*float64)(unsafe.Add(b, uint32(ah)))
	ef = base.F64_add(qh, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = ef
	eg = ef
aK:
	if base.F64_ne(e, eg) != 0 {
		goto aL
	}
	aH = *(*float64)(unsafe.Add(b, uint32(l0)))
	ge = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aH))+12))
	if ge == 0 {
		goto aM
	}
	mm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = mn
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = cL
	cM = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = cM
	mo = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	mp = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = mp
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = mo
	Fn9303(m, a+7552, a+1104, a+1088, -378767545)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = mr
	bf = 0
	bg = Fn10106(m, bf, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+bg))) = bf
	eh = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = eh
	cN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cN
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = mu
	Fn9212(m, a+7552, a+1072, a+1056)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = W
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = eh
	cO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cO
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	my = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = mz
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = my
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = mx
	Fn9894(m, a+7552, a+1040, a+1024, a+1008, a+992)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = mB
	ab = aH
	ac = aa
o:
	aG = ab
	aa = ac
	aS = 1
	e = base.F64_add(e, float64(1))
	goto as
av:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = hH
	eD = Fn10149(m, a+4000, a+3984)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != -1 {
		goto b
	}
	goto Q
l:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = bH
	goto m
aw:
	if A&-129 != 67 {
		goto aN
	}
	hM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = hP
	Fn9060(m, a+7552, a+3936, a+3920)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = hR
	goto n
R:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aO
	}
	aT = 0
aP:
	l = aT
	goto ax
aO:
	aT = -1
	goto aP
S:
	hI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = hL
	Fn9878(m, a+5408, a+3904, a+3888)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto n
ay:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
aN:
	hS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = hV
	Fn9878(m, a+7552, a+3968, a+3952)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = hX
	goto n
aA:
	*(*uint16)(unsafe.Add(b, uint32(B)+6)) = uint16(aV)
	goto aB
p:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	if 1 < uint64(b6+-1) {
		goto aQ
	}
	dS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) != 1 {
		goto h
	}
aR:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = 1
	aZ = c + base.I32_trunc_sat_f64_u(aa)
	fm = *(*int32)(unsafe.Add(b, uint32(aZ)))
	dU = base.F64_convert_i32_u(fm)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = dU
	if base.F64_gt(dU, float64(0)) == 0 {
		goto q
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = L
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = jz
	if L == 0 {
		goto W
	}
	qc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	a0 = base.I32_trunc_sat_f64_u(qc)
	if L != 7 {
		goto aS
	}
	if a0 == 0 {
		goto W
	}
aS:
	fn = Fn10113(m, z+3646, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = base.F64_convert_i32_u(fn)
	a1 = base.I32_wrap_i64(L)
	if a1 == 81 {
		goto aT
	}
	if a1 != 72 {
		goto aU
	}
	fo = *(*int32)(unsafe.Add(b, uint32(c+a0)+12))
	if fo == 0 {
		goto aV
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = b7
	Fn10157(m, a+5264, a+2960, 269488, 4160472)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = b9
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = jD
	Fn9870(m, a+5296, a+2944, a+2928, a+2912)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
aW:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = jL
X:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if 1 < uint64(ci+-1) {
		goto aX
	}
	dX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto Y
	}
q:
	qe = *(*float64)(unsafe.Add(b, uint32(l0)))
	fZ = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qe))+12))
	if fZ == 0 {
		goto aY
	}
	lx = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = ly
	cB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = cB
	cC = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = cC
	lz = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lA = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = lA
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = lz
	Fn9303(m, a+7552, a+2048, a+2032, -378767545)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = lC
	bb = 0
	bc = Fn10106(m, bb, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+bc))) = bb
	d9 = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = d9
	cD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cD
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = lF
	Fn9212(m, a+7552, a+2016, a+2000)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = U
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = d9
	cE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = cE
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lJ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = U
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = lK
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = lJ
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = lI
	Fn9894(m, a+7552, a+1984, a+1968, a+1952, a+1936)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = lM
aZ:
	lX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = lY
	Fn10157(m, a+7552, a+1824, 462584, 4161552)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = ay
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = lZ
	if 1 < uint64(ay+-1) {
		goto a0
	}
	eb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) != 1 {
		goto r
	}
	goto b
Z:
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = jw
	goto p
s:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = K
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = js
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = K
	Fn9051(m, a+7552, a+3344, a+3328, a+3312)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = ju
	goto Z
aa:
	Fn10017(m, 42, 97192)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 42, 96824)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ip = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = iq
	Fn10157(m, a+7552, a+3696, 462544, 4159824)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = an
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = ir
	if 1 < uint64(an+-1) {
		goto a1
	}
	dM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	dN = float64(0)
	if base.F64_gt(dM, dN)|base.F64_lt(dM, dN) != 1 {
		goto t
	}
u:
	eX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	if eX == 0 {
		goto a2
	}
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = bP
	bQ = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = bQ
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bQ
	Fn9166(m, a+7552, a+3632, 462584, a+3616, 4159968, 1)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = iC
	goto aE
aC:
	if bO == 0 {
		goto f
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = io
	eS = Fn10003(m, a+3712)
	b = m.M
	if eS == 0 {
		goto f
	}
	goto T
t:
	iu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = iv
	Fn10157(m, a+7552, a+3664, 462584, 4159896)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = ao
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = iw
	if 1 < uint64(ao+-1) {
		goto a3
	}
	dO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto f
	}
	goto u
a1:
	if an == 0 {
		goto t
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = it
	eU = Fn10003(m, a+3680)
	b = m.M
	if eU != 0 {
		goto u
	}
	goto t
a3:
	if ao == 0 {
		goto f
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = iy
	eW = Fn10003(m, a+3648)
	b = m.M
	if eW == 0 {
		goto f
	}
	goto u
a2:
	Fn10017(m, 42, 96824)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iO
	Fn9872(m, a+7552, a+3488)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = iQ
	goto aH
U:
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = I
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = iW
	if I == 0 {
		goto aa
	}
	qb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	aX = base.I32_trunc_sat_f64_u(qb)
	if I != 7 {
		goto a4
	}
	if aX == 0 {
		goto aa
	}
a4:
	e8 = Fn10113(m, z+3645, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = base.F64_convert_i32_u(e8)
	aY = base.I32_wrap_i64(I)
	if aY == 81 {
		goto a5
	}
	if aY != 72 {
		goto a6
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(c+aX)+12))
	if e9 == 0 {
		goto a7
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bV
	Fn10157(m, a+5280, a+3296, 269488, 4160184)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bX
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = i0
	Fn9870(m, a+5312, a+3280, a+3264, a+3248)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
a8:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = i8
	goto p
aI:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = iV
	e6 = Fn10149(m, a+3472, a+3456)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 != 1 {
		goto h
	}
	goto U
a6:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = b2
	Fn10157(m, a+5248, a+3184, 269488, 6235152)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = b4
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = jm
	Fn9870(m, a+7552, a+3168, a+3152, a+3136)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = jo
	goto p
a5:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ja
	Fn8778(m, a+5024, a+3440)
	b = m.M
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	if 1 < uint64(bZ+-1) {
		goto a9
	}
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto ab
	}
	goto s
a7:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = J
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = J
	Fn9187(m, a+7552, a+3232, a+3216, a+3200)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = i6
	goto a8
ab:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = b0
	Fn10157(m, a+7552, a+3408, 269488, 4160256)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ap
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = jg
	Fn9870(m, a+7552, a+3392, a+3376, a+3360)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = ji
	goto Z
a9:
	if bZ == 0 {
		goto s
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = jc
	fd = Fn10003(m, a+3424)
	b = m.M
	if fd == 0 {
		goto s
	}
	goto ab
aQ:
	if b6 == 0 {
		goto h
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = jy
	fl = Fn10003(m, a+3120)
	b = m.M
	if fl == 0 {
		goto h
	}
	goto aR
ac:
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = j9
	goto X
v:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = O
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = j5
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = O
	Fn9051(m, a+7552, a+3008, a+2992, a+2976)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = j7
	goto ac
W:
	Fn10017(m, 42, 97192)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ce
	Fn10157(m, a+5216, a+2848, 269488, 6235224)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cg
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jZ
	Fn9870(m, a+7552, a+2832, a+2816, a+2800)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = j1
	goto X
aT:
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = jN
	Fn8778(m, a+4976, a+3104)
	b = m.M
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	if 1 < uint64(cb+-1) {
		goto ba
	}
	dV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) == 1 {
		goto ad
	}
	goto v
aV:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = N
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = jH
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = N
	Fn9187(m, a+7552, a+2896, a+2880, a+2864)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = jJ
	goto aW
ad:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cc
	Fn10157(m, a+7552, a+3072, 269488, 4160544)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ar
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jT
	Fn9870(m, a+7552, a+3056, a+3040, a+3024)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = jV
	goto ac
ba:
	if cb == 0 {
		goto v
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = jP
	fs = Fn10003(m, a+3088)
	b = m.M
	if fs == 0 {
		goto v
	}
	goto ad
Y:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = kd
	Fn8247(m, a+7552, l1, a+2768)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aG))+12))
	if fB == 0 {
		goto bb
	}
	ke = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = kf
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = cj
	ck = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = ck
	kg = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kh = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = kh
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = kg
	Fn9303(m, a+7552, a+2752, a+2736, -378767545)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = kj
	a2 = 0
	a3 = Fn10106(m, a2, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+a3))) = a2
	dZ = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = dZ
	cl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cl
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = km
	Fn9212(m, a+7552, a+2720, a+2704)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = P
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = dZ
	cm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = cm
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kq = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = P
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = kr
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = kq
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = kp
	Fn9894(m, a+7552, a+2688, a+2672, a+2656, a+2640)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = kt
bc:
	a6 = 0
	fH = Fn10113(m, z+3647, a6)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = base.F64_convert_i32_u(fH)
	fI = *(*int32)(unsafe.Add(b, uint32(aZ)+12))
	if fI == a6 {
		goto bd
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cp
	Fn10157(m, a+7552, a+2528, 266656, 4160832)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = at
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = kH
	Fn9870(m, a+7552, a+2512, a+2496, a+2480)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = kJ
be:
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = av
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = kQ
	if 1 < uint64(av+-1) {
		goto bf
	}
	d1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) == 1 {
		goto ae
	}
g:
	lq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = lr
	Fn10157(m, a+7552, a+2112, 462632, 4161480)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = ax
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = ls
	if 1 < uint64(ax+-1) {
		goto bg
	}
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) != 1 {
		goto w
	}
	goto b
aX:
	if ci == 0 {
		goto q
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = kb
	fz = Fn10003(m, a+2784)
	b = m.M
	if fz == 0 {
		goto q
	}
	goto Y
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 4680794722279620608
	a4 = 0
	a5 = Fn10106(m, a4, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+a5))) = a4
	d0 = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = d0
	cn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cn
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = kw
	Fn9212(m, a+7552, a+2624, a+2608)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = d0
	co = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = co
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kA = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = Q
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = kB
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = kA
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = kz
	Fn9894(m, a+7552, a+2592, a+2576, a+2560, a+2544)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = kD
	goto bc
bd:
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = R
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = kN
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = R
	Fn9195(m, a+7552, a+2464, a+2448, a+2432)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = kP
	goto be
ae:
	qd = *(*float64)(unsafe.Add(b, uint32(l0)))
	fN = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qd))+12))
	if fN == 0 {
		goto bh
	}
	kT = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = kU
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = cr
	cs = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = cs
	kV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kW = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = kW
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = kV
	Fn9303(m, a+7552, a+2400, a+2384, -378767545)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = kY
	a7 = 0
	a8 = Fn10106(m, a7, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+a8))) = a7
	d3 = base.F64_convert_i32_u(a8)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = d3
	ct = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ct
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = k1
	Fn9212(m, a+7552, a+2368, a+2352)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = S
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = d3
	cu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = cu
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	k5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = S
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = k6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = k5
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = k4
	Fn9894(m, a+7552, a+2336, a+2320, a+2304, a+2288)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = k8
bi:
	lj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = lk
	Fn10157(m, a+7552, a+2176, 462632, 4160976)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = aw
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = ll
	if 1 < uint64(aw+-1) {
		goto bj
	}
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) != 1 {
		goto x
	}
	goto g
bf:
	if av == 0 {
		goto g
	}
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = kS
	fM = Fn10003(m, a+2416)
	b = m.M
	if fM == 0 {
		goto g
	}
	goto ae
bh:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = 4680794722279620608
	a9 = 0
	ba = Fn10106(m, a9, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+ba))) = a9
	d4 = base.F64_convert_i32_u(ba)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = d4
	cv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cv
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = lb
	Fn9212(m, a+7552, a+2272, a+2256)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = T
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = d4
	cw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = cw
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lf = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = T
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = lg
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = lf
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = le
	Fn9894(m, a+7552, a+2240, a+2224, a+2208, a+2192)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = li
	goto bi
x:
	cx = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = cx
	cy = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = cy
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = lp
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cx
	Fn8248(m, a+7552, l1, a+2144, a+2128)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto g
bj:
	if aw == 0 {
		goto x
	}
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ln
	fU = Fn10003(m, a+2160)
	b = m.M
	if fU != 0 {
		goto g
	}
	goto x
w:
	cz = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = cz
	cA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = cA
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = lw
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cz
	Fn8248(m, a+7552, l1, a+2080, a+2064)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto b
bg:
	if ax == 0 {
		goto w
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = lu
	fX = Fn10003(m, a+2096)
	b = m.M
	if fX != 0 {
		goto b
	}
	goto w
aY:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = 4680794722279620608
	bd = 0
	be = Fn10106(m, bd, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+be))) = bd
	ea = base.F64_convert_i32_u(be)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = ea
	cF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = cF
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = lP
	Fn9212(m, a+7552, a+1920, a+1904)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = V
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = ea
	cG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = cG
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lT = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = V
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = lU
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = lT
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = lS
	Fn9894(m, a+7552, a+1888, a+1872, a+1856, a+1840)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = lW
	goto aZ
r:
	l6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = l7
	Fn10157(m, a+7552, a+1792, 462632, 4161624)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = az
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = l8
	if 1 < uint64(az+-1) {
		goto bk
	}
	ed = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) != 1 {
		goto y
	}
	goto b
a0:
	if ay == 0 {
		goto r
	}
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = l5
	f6 = Fn10003(m, a+1808)
	b = m.M
	if f6 != 0 {
		goto b
	}
	goto r
y:
	cH = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = cH
	cI = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = cI
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = mc
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cH
	Fn8248(m, a+7552, l1, a+1760, a+1744)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto b
bk:
	if az == 0 {
		goto y
	}
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ma
	f8 = Fn10003(m, a+1776)
	b = m.M
	if f8 != 0 {
		goto b
	}
	goto y
aJ:
	md = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = md
	me = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = me
	Fn9872(m, a+7552, a+1728)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = aA
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = mf
	if base.I32_wrap_i64(aA) != 4 {
		goto bl
	}
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = cJ
	cK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = cK
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = mh
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cK
	Fn9070(m, a+7552, 1, a+1696, a+1680)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = mj
	qg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	eg = qg
	goto aK
bl:
	if aA == 1 {
		ah = a + 5408
		goto V
	}
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ml
	Fn9067(m, a+7552, a+1712)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ah = a + 7552
	goto V
aM:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = 4680794722279620608
	bq = 0
	br = Fn10106(m, bq, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+br))) = bq
	ek = base.F64_convert_i32_u(br)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = ek
	c2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c2
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = n4
	Fn9212(m, a+7552, a+976, a+960)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = X
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = ek
	c3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = c3
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	n8 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = X
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = n9
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = n8
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = n7
	Fn9894(m, a+7552, a+944, a+928, a+912, a+896)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = ob
	ab = aH
	ac = aa
	goto o
aL:
	bh = 0
	bi = Fn10106(m, bh, 2)
	b = m.M
	bj = c + bi
	*(*int32)(unsafe.Add(b, uint32(bj))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = 72
	aI = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = aI
	D = base.I32_wrap_i64(bT)
	f = aG
	g = float64(0)
bm:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = g
	gi = base.B2i32(D != 72)
	if D != 72 {
		goto bn
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = 1
	qi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	gj = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qi))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = base.F64_convert_i32_u(gj)
bo:
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	if mG != 1 {
		goto af
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if mH != 1 {
		goto af
	}
	qj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	qk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	if base.F64_lt(qj, qk) != 0 {
		goto ag
	}
	ab = f
	ac = aI
	goto o
bn:
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = mD
	Fn9872(m, a+7552, a+1664)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = mF
	goto bo
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = g
	if D != 72 {
		goto bp
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	n = base.I32_trunc_sat_f64_u(g)
bq:
	if 2147483646 < uint32(n) {
		goto ai
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto ai
	}
	ql = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	bl = base.I32_trunc_sat_f64_u(ql)
	ai = c + bl
	gn = *(*int32)(unsafe.Add(b, uint32(ai)))
	if uint32(gn) <= uint32(n) {
		goto z
	}
	gp = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if uint32(gp) <= uint32(n) {
		goto z
	}
	gq = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	q = *(*int64)(unsafe.Add(b, uint32(c+gq+n<<3)))
	if q == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(q) {
		goto br
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = q
A:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = cQ
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = m4
	if base.I32_wrap_i64(cQ) != 0 {
		goto bs
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = base.F64_convert_i32_u(bl)
	cR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cR
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = m5
	Fn9424(m, a+7552, a+1520, n)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = m7
bs:
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = m9
B:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cS
	Fn10157(m, a+7552, a+1504, 97528, 4161696)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = aB
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = na
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 37
	aJ = *(*float64)(unsafe.Add(b, uint32(y)+24))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(y)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = aJ
	ei = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	if aB != 1 {
		goto bt
	}
	if w != 1 {
		j = f
		goto d
	}
	if base.F64_eq(ei, aJ) != 0 {
		goto i
	}
	j = f
d:
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = nB
	Fn10157(m, a+7552, a+1296, 97528, 4161768)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = aC
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = nC
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 37
	aL = *(*float64)(unsafe.Add(b, uint32(y)+8))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(y)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = aL
	ej = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	if aC != 1 {
		goto bu
	}
	if x != 1 {
		goto e
	}
	if base.F64_eq(ej, aL) != 0 {
		goto j
	}
e:
	f = j
	g = base.F64_add(g, float64(1))
	goto bm
af:
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = mL
	gl = Fn10149(m, a+1648, a+1632)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl != -1 {
		ab = f
		ac = aI
		goto o
	}
	goto ag
z:
	cP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = cP
	goto A
bp:
	if D&-129 != 67 {
		goto bv
	}
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = mV
	Fn9060(m, a+7552, a+1584, a+1568)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = mX
	goto B
ah:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bw
	}
	bk = 0
bx:
	n = bk
	goto bq
bw:
	bk = -1
	goto bx
ai:
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = mP
	Fn9878(m, a+7552, a+1552, a+1536)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = mR
	goto B
br:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto A
bv:
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = m1
	Fn9878(m, a+7552, a+1616, a+1600)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = m3
	goto B
i:
	aK = *(*float64)(unsafe.Add(b, uint32(l0)))
	gy = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aK))+12))
	if gy == 0 {
		goto by
	}
	nj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = nk
	cU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = cU
	cV = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = cV
	nl = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	nm = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = nm
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = nl
	Fn9303(m, a+7552, a+1424, a+1408, -378767545)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cW
	nn = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	no = *(*int64)(unsafe.Add(b, uint32(l0)))
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = nq
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = no
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = nn
	Fn9870(m, a+7552, a+1392, a+1376, a+1360)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = ns
	j = aK
	goto d
bt:
	bm = base.I32_wrap_i64(aB)
	if bm&-129 != 67 {
		goto bz
	}
	if w&127 == 67 {
		goto bA
	}
bz:
	if bm != w {
		j = f
		goto d
	}
	if w != 4 {
		goto bB
	}
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ne
	gw = Fn10146(m, a+1488, a+1472)
	b = m.M
	if gw == 0 {
		goto i
	}
	j = f
	goto d
bA:
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ni
	gx = Fn10130(m, a+1456, a+1440)
	b = m.M
	if gx == 0 {
		j = f
		goto d
	}
	goto i
bB:
	if base.I32_trunc_sat_f64_u(ei) == base.I32_trunc_sat_f64_u(aJ) {
		goto i
	}
	j = f
	goto d
by:
	E = Fn10049(m, ae, 72)
	b = m.M
	F = c + E
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(F)+4)) = E + 16
	bn = 0
	*(*int32)(unsafe.Add(b, uint32(F))) = bn
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = nu
	Fn10109(m, E, bn, a+1344)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(F))) = 1
	cY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = cY
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = base.F64_convert_i32_u(E)
	nv = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	nw = *(*int64)(unsafe.Add(b, uint32(l0)))
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = nx
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = nw
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = nv
	Fn9301(m, a+7552, a+1328, a+1312)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = nz
	j = aK
	goto d
j:
	gF = *(*int32)(unsafe.Add(b, uint32(bj)+12))
	if gF == 0 {
		goto bC
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cZ
	Fn10157(m, a+5200, a+1216, 111680, 4161840)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = nQ
	Fn9870(m, a+7552, a+1200, a+1184, a+1168)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = nS
bD:
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = n1
	goto e
bu:
	bo = base.I32_wrap_i64(aC)
	if bo&-129 != 67 {
		goto bE
	}
	if x&127 == 67 {
		goto bF
	}
bE:
	if bo != x {
		goto e
	}
	if x != 4 {
		goto bG
	}
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = nG
	gD = Fn10146(m, a+1280, a+1264)
	b = m.M
	if gD == 0 {
		goto j
	}
	goto e
bF:
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = nK
	gE = Fn10130(m, a+1248, a+1232)
	b = m.M
	if gE == 0 {
		goto e
	}
	goto j
bG:
	if base.I32_trunc_sat_f64_u(ej) == base.I32_trunc_sat_f64_u(aL) {
		goto j
	}
	goto e
bC:
	G = Fn10049(m, ae, 72)
	b = m.M
	H = c + G
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(H)+4)) = G + 16
	bp = 0
	*(*int32)(unsafe.Add(b, uint32(H))) = bp
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = nU
	Fn10109(m, G, bp, a+1152)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(H))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = base.F64_convert_i32_u(G)
	c1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c1
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = nX
	Fn9301(m, a+7552, a+1136, a+1120)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = nZ
	goto bD
aj:
	if base.F64_ge(aN, float64(0)) == 0 {
		goto b
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(b, _consts[427]))
	bt = base.I32_wrap_i64(c4)
	bu = gQ
	k = aN
bH:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = k
	if bt != 72 {
		goto bI
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	o = base.I32_trunc_sat_f64_u(k)
bJ:
	if 2147483646 < uint32(o) {
		goto al
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto al
	}
	qp = *(*float64)(unsafe.Add(b, uint32(l2)))
	bw = base.I32_trunc_sat_f64_u(qp)
	ak = c + bw
	gS = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(gS) <= uint32(o) {
		goto C
	}
	gT = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(gT) <= uint32(o) {
		goto C
	}
	gU = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	r = *(*int64)(unsafe.Add(b, uint32(c+gU+o<<3)))
	if r == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(r) {
		goto bK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = r
D:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = c8
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = oH
	if base.I32_wrap_i64(c8) != 0 {
		goto bL
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = base.F64_convert_i32_u(bw)
	c9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c9
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = oI
	Fn9424(m, a+7552, a+688, o)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = oK
bL:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = oM
E:
	if bu&1 != 0 {
		goto bM
	}
	gZ = Fn10113(m, gR+3648, l1)
	b = m.M
bM:
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = oO
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = i
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = oQ
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = i
	oR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = oS
	Fn8244(m, a+5184, a+672, l1, a+656, a+640, a+624, a+608)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	g1 = base.B2i32(u != 72)
	if u != 72 {
		goto bN
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = 1
	qq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	g2 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qq))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = base.F64_convert_i32_u(g2)
bO:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = 4607182418800017408
	da = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = da
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	if oX != da {
		goto bP
	}
	qr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	if base.F64_gt(qr, float64(1)) == 0 {
		goto am
	}
k:
	hr = *(*int32)(unsafe.Add(b, uint32(aQ)+12))
	if hr == 0 {
		goto bQ
	}
	pJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = pK
	dz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = dz
	dA = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = dA
	pL = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	pM = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = pM
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = pL
	Fn9303(m, a+7552, a+208, a+192, -378767545)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = pO
	bA = 0
	bB = Fn10106(m, bA, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+bB))) = bA
	es = base.F64_convert_i32_u(bB)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = es
	dB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dB
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = pQ
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = pR
	Fn9212(m, a+7552, a+176, a+160)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = es
	dC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = dC
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	pV = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = pW
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = pV
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = pU
	Fn9894(m, a+7552, a+144, a+128, a+112, a+96)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto b
F:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = 1
	qo = *(*float64)(unsafe.Add(b, uint32(aj)))
	em = base.F64_add(qo, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = em
	aN = em
	goto aj
P:
	og = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = og
	oh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = oh
	Fn9872(m, a+7552, a+848)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = aE
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = oi
	if base.I32_wrap_i64(aE) != 4 {
		goto bR
	}
	c5 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = c5
	c6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = c6
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ok
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c6
	Fn9070(m, a+7552, 1, a+816, a+800)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = ol
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = om
	qn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	aN = qn
	goto aj
ar:
	el = float64(0)
	if base.F64_gt(aM, el)|base.F64_lt(aM, el) != 1 {
		goto b
	}
	goto P
aq:
	qm = *(*float64)(unsafe.Add(b, uint32(l2)))
	bs = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qm))))
	if bs == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = base.F64_convert_i32_u(bs)
	aj = a + 5456
	goto F
bR:
	if aE == 1 {
		aj = a + 5456
		goto F
	}
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = oo
	Fn9067(m, a+7552, a+832)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	aj = a + 7552
	goto F
C:
	c7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = c7
	goto D
bI:
	if bt&-129 != 67 {
		goto bS
	}
	ov = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = oy
	Fn9060(m, a+7552, a+752, a+736)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = oA
	goto E
ak:
	if base.F64_gt(k, float64(0)) != 0 {
		goto bT
	}
	bv = 0
bU:
	o = bv
	goto bJ
bT:
	bv = -1
	goto bU
al:
	op = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = os
	Fn9878(m, a+7552, a+720, a+704)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = ou
	goto E
bK:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto D
bS:
	oB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = oE
	Fn9878(m, a+7552, a+784, a+768)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = oG
	goto E
bN:
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = oU
	Fn9872(m, a+7552, a+592)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = oW
	goto bO
c:
	eu = base.F64_add(k, float64(-1))
	if base.F64_ge(eu, float64(0)) != 0 {
		bu = 1
		k = eu
		goto bH
	}
	goto b
am:
	if u == 72 {
		goto bV
	}
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o3
	Fn9872(m, a+7552, a+544)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = aF
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = o4
	en = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371])))
	if aF != 1 {
		goto bW
	}
	if base.F64_eq(en, float64(1)) != 0 {
		goto an
	}
	goto c
bP:
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o1
	g4 = Fn10149(m, a+576, a+560)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 == 1 {
		goto k
	}
	goto am
G:
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = pk
	Fn10157(m, a+7552, a+448, 430584, 4161912)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = di
	Fn10157(m, a+7552, a+432, 111328, 4161984)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = pm
	Fn9881(m, a+4240, a+416, a+400)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	if 1 < uint64(dm+-1) {
		goto bX
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		goto H
	}
	goto c
bV:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = 1
	qs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	bx = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(qs))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = base.F64_convert_i32_u(bx)
	if bx != 1 {
		goto c
	}
	qt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	by = base.I32_trunc_sat_f64_u(qt)
	al = c + by
	g9 = *(*int32)(unsafe.Add(b, uint32(al)))
	if g9 == 0 {
		goto I
	}
	ha = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if ha == 0 {
		goto I
	}
	hb = *(*int32)(unsafe.Add(b, uint32(al)+4))
	s = *(*int64)(unsafe.Add(b, uint32(c+hb)))
	if s == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(s) {
		goto bY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = s
J:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = dg
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = pd
	if base.I32_wrap_i64(dg) != 0 {
		goto bZ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = base.F64_convert_i32_u(by)
	dh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dh
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = pe
	Fn9424(m, a+7552, a+464, 0)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = pg
bZ:
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = pi
	goto G
an:
	if u&-129 != 67 {
		goto b0
	}
	db = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = db
	dc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = dc
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o6
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dc
	Fn9060(m, a+7552, a+496, a+480)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = o8
	goto G
bW:
	if base.I32_wrap_i64(aF) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(en) != 1 {
		goto c
	}
	goto an
b0:
	dd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = dd
	de = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = de
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = pa
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = de
	Fn9878(m, a+7552, a+528, a+512)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = pc
	goto G
I:
	df = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = df
	goto J
bY:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto J
H:
	if u != 72 {
		goto b1
	}
	qu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	bz = base.I32_trunc_sat_f64_u(qu)
	am = c + bz
	hh = *(*int32)(unsafe.Add(b, uint32(am)))
	if hh == 0 {
		goto K
	}
	hi = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if hi == 0 {
		goto K
	}
	hj = *(*int32)(unsafe.Add(b, uint32(am)+4))
	t = *(*int64)(unsafe.Add(b, uint32(c+hj)))
	if t == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(t) {
		goto b2
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = t
L:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = ds
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = px
	if base.I32_wrap_i64(ds) != 0 {
		goto b3
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = base.F64_convert_i32_u(bz)
	dt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dt
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = py
	Fn9424(m, a+7552, a+304, 0)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = pA
b3:
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = pC
ao:
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = pE
	Fn10157(m, a+7552, a+288, 430584, 4162056)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = du
	Fn10157(m, a+7552, a+272, 100824, 4162128)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dw
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = pG
	Fn9881(m, a+4176, a+256, a+240)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	if 1 < uint64(dy+-1) {
		goto b4
	}
	eq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) != 1 {
		goto k
	}
	goto c
bX:
	if dm == 0 {
		goto H
	}
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = po
	hg = Fn10003(m, a+384)
	b = m.M
	if hg != 0 {
		goto c
	}
	goto H
K:
	dr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = dr
	goto L
b1:
	if u&-129 != 67 {
		goto b5
	}
	dn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = dn
	do = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = do
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = pq
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = do
	Fn9060(m, a+7552, a+336, a+320)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = ps
	goto ao
b2:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto L
b5:
	dp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = dp
	dq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = dq
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = pu
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dq
	Fn9878(m, a+7552, a+368, a+352)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = pw
	goto ao
b4:
	if dy == 0 {
		goto k
	}
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = pI
	hq = Fn10003(m, a+224)
	b = m.M
	if hq != 0 {
		goto c
	}
	goto k
bQ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = 4680794722279620608
	bC = 0
	bD = Fn10106(m, bC, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+bD))) = bC
	et = base.F64_convert_i32_u(bD)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = et
	dD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dD
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = pZ
	Fn9212(m, a+7552, a+80, a+64)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = et
	dE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = dE
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	p3 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a))) = p4
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p3
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p2
	Fn9894(m, a+7552, a+48, a+32, a+16, a)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, aW, aX, y, e, S, q, aY, T, U, V, aZ, a0, a1, a2 int32
	var a3, W, r, a4, a5, X, Y, a6, a7, Z, i, a8, a9, ba, aa, bb int32
	var bc, bd, be, s, ab, ac, z, ad, ae, bf, af, A, c, ag, bg, bh int32
	var ah, bi, bj, B, bk, bl, bm, ai, bn, g, bo, n, aj, bp, bq, br int32
	var bs, bt, t, u, ak, bu, bv, o, al, bw, bx, by, bz, bA, v, w int32
	var am, bB, bC, bD, bE, an, ao, bF, bG int32
	var d, bH, bI, ap, aq, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, ar, as, bZ, b0, b1, at, b2, b3, b4, b5, b6 int64
	var j, b7, C, au, b8, b9, D, ca, cb, cc, cd, ce, cf, h, cg, ch int64
	var ci, cj, E, av, aw, ck, ax, cl, cm, ay, az, k, cn, F, aA, co int64
	var cp, G, cq, cr, H, l, aB, aC, cs, ct, p, cu, I, cv, cw, cx int64
	var cy, cz, cA, cB, cC, aD, cD, cE, aE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, aF, cN, cO, cP, cQ, cR, J, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var aG, aH, c0, c1, aI, aJ, c2, c3, c4, c5, c6, c7, aK, c8, c9, da int64
	var db, dc, dd, de, df, aL, aM, dg, dh, di, aN, dj, dk, dl int64
	var f, aO, dm, dn, aP, do, aQ, dp, K, dq, dr, aR, ds, L, N, dt float64
	var aS, aT, x, O, P, Q, R, du, dv, aU float64
	aV = m.G0
	b = aV - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1232)) < 131073 {
		goto m
	}
	Fn8678(m, b+1232)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	S = Fn10106(m, y, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+S))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(S)
	q = e + l1
	aY = *(*int32)(unsafe.Add(a, _consts[427]))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = y
	f = float64(0)
v:
	if U == 72 {
		goto w
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	Fn9872(m, b+3296, b+864)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = aO
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aq
	if ap != aq {
		goto x
	}
	if base.F64_lt(f, aO) != 0 {
		goto n
	}
o:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ar == 0 {
		goto y
	}
	if ar != 7 {
		goto p
	}
	dn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dn) != 0 {
		goto p
	}
y:
	Fn10017(m, 42, 97192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if V&1 != 0 {
		goto z
	}
	bd = Fn10113(m, aY+3648, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bd)
z:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	Fn8244(m, b+1168, b+704, l1, b+688, b+672, b+656, b+640)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = 0
	ab = 2
	ac = Fn10106(m, s, ab)
	a = m.M
	z = e + ac
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(ac)
	ad = Fn10106(m, s, ab)
	a = m.M
	ae = e + ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ad)
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ck
	ax = aw & 4294967295
	if ax == E {
		goto A
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	Fn9115(m, b+3296, b+624)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	Fn10116(m, b+608)
	a = m.M
A:
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	af = base.I32_trunc_sat_f64_u(dq)
	A = e + af
	c = 0
b:
	if ax != 72 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if ag <= c {
		goto h
	}
	if uint32(ag) <= uint32(c) {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bg) <= uint32(c) {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bh+c<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto C
	}
	L = base.F64_reinterpret_i64(k)
	G = 1
q:
	x = L
	p = G
	g = c + 1
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	Fn10157(m, b+3296, b+464, 97528, 4162488)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	P = *(*float64)(unsafe.Add(a, uint32(q)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = P
	if I != 1 {
		goto D
	}
	if n != 1 {
		goto c
	}
	if base.F64_eq(O, P) != 0 {
		goto f
	}
c:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cR
	Fn10157(m, b+3296, b+256, 97528, 4162560)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	R = *(*float64)(unsafe.Add(a, uint32(q)+24))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = R
	if J != 1 {
		goto E
	}
	if o != 1 {
		c = g
		goto b
	}
	if base.F64_ne(Q, R) != 0 {
		c = g
		goto b
	}
j:
	by = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if by == 0 {
		goto F
	}
	aG = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aH
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn9303(m, b+3296, b+176, b+160, -378767545)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	Fn9870(m, b+3296, b+144, b+128, b+112)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = g
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(f)
H:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a8) <= uint32(i) {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a9) <= uint32(i) {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+ba+i<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	K = base.F64_reinterpret_i64(j)
	D = 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = K
	goto d
w:
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = base.I32_trunc_sat_f64_u(dm)
	r = e + W
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(f, base.F64_convert_i32_u(a4)) != 0 {
		goto G
	}
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = f
	if U&-129 != 67 {
		goto J
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	Fn9060(m, b+3296, b+784, b+768)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bS
	goto d
x:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bM
	a0 = Fn10149(m, b+848, b+832)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != -1 {
		goto o
	}
	goto n
J:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	Fn9878(m, b+3296, b+816, b+800)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bY
	goto d
p:
	X = 0
	Y = Fn10106(m, X, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = X
	aP = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aP
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn9212(m, b+3296, b+48, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aP
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9899(m, b+3296, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	m.G0 = b + 3312
	return
r:
	if base.F64_gt(f, float64(0)) != 0 {
		goto K
	}
	Z = 0
L:
	i = Z
	goto H
K:
	Z = -1
	goto L
s:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	Fn9878(m, b+1184, b+752, b+736)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(W)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	Fn9424(m, b+3296, b+720, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	K = dp
	D = b9
	goto t
I:
	if j&4398046511104 == 0 {
		goto M
	}
	aa = b + 3296
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	do = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aQ = do
	C = b7
N:
	if base.I32_wrap_i64(C) != 0 {
		K = aQ
		D = C
		goto t
	}
	goto g
M:
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	C = int64(uint64(j)>>43) & 255
	goto N
h:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if db != 0 {
		goto O
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(du) == 0 {
		goto P
	}
O:
	Fn10117(m)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dd
	Fn9116(m, b+3296, b+560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
P:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if bD == 0 {
		goto Q
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = df
Q:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aL == 0 {
		goto R
	}
	if aL != 7 {
		goto u
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto u
	}
R:
	Fn10017(m, 42, 97192)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cr
	Fn9207(m, b+3296, b+592)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	N = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	B = e + base.I32_trunc_sat_f64_u(dt)
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bk) < 3 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bl) <= 2 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bm)+16))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
l:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aC+-1) {
		goto T
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		x = N
		p = H
		g = c
		goto i
	}
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(af)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	co = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = co
	Fn9424(m, b+3296, b+480, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	L = ds
	G = cp
	goto q
C:
	if k&4398046511104 == 0 {
		goto U
	}
	ah = b + 3296
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aR = dr
	F = cn
V:
	if base.I32_wrap_i64(F) != 0 {
		L = aR
		G = F
		goto q
	}
	goto e
U:
	aR = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	F = int64(uint64(k)>>43) & 255
	goto V
k:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aB
	goto l
S:
	if l&4398046511104 != 0 {
		ai = b + 1008
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
T:
	if aC == 0 {
		x = N
		p = H
		g = c
		goto i
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ct
	bn = Fn10003(m, b+576)
	a = m.M
	if bn != 0 {
		goto h
	}
	x = N
	p = H
	g = c
	goto i
f:
	br = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if br == 0 {
		goto W
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aD
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cE
	aE = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	Fn9303(m, b+1088, b+384, b+368, -378767545)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	Fn9870(m, b+3296, b+352, b+336, b+320)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
D:
	aj = base.I32_wrap_i64(I)
	if aj&-129 != 67 {
		goto X
	}
	if n&127 == 67 {
		goto Y
	}
X:
	if aj != n {
		goto c
	}
	if n != 4 {
		goto Z
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	bp = Fn10146(m, b+448, b+432)
	a = m.M
	if bp == 0 {
		goto f
	}
	goto c
Y:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cC
	bq = Fn10130(m, b+416, b+400)
	a = m.M
	if bq == 0 {
		goto c
	}
	goto f
Z:
	if base.I32_trunc_sat_f64_u(O) == base.I32_trunc_sat_f64_u(P) {
		goto f
	}
	goto c
W:
	t = Fn10049(m, T, 72)
	a = m.M
	u = e + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	Fn10109(m, t, ak, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(t)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	Fn9301(m, b+3296, b+288, b+272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
E:
	al = base.I32_wrap_i64(J)
	if al&-129 != 67 {
		goto aa
	}
	if o&127 == 67 {
		goto ab
	}
aa:
	if al != o {
		c = g
		goto b
	}
	if o != 4 {
		goto ac
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	bw = Fn10146(m, b+240, b+224)
	a = m.M
	if bw != 0 {
		c = g
		goto b
	}
	goto j
ab:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cZ
	bx = Fn10130(m, b+208, b+192)
	a = m.M
	if bx == 0 {
		c = g
		goto b
	}
	goto j
ac:
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(R) {
		c = g
		goto b
	}
	goto j
F:
	v = Fn10049(m, T, 72)
	a = m.M
	w = e + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	Fn10109(m, v, am, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(v)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	Fn9301(m, b+3296, b+80, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = g
	goto b
u:
	an = 0
	ao = Fn10106(m, an, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+ao))) = an
	aU = base.F64_convert_i32_u(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aU
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	dg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = di
	Fn9212(m, b+3296, b+544, b+528)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aU
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	Fn9899(m, b+3296, b+512, b+496)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	V = 1
	f = base.F64_add(f, float64(1))
	goto v
}
func Fn8719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, f, o, g, h, p, q, c, i, e, r, s, t, u int32
	var v, w, x, y, j, d, k, z, A, B, C int64
	var D, l float64
	n = m.G0
	b = n - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 33 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn8720(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	g = b + 48
	h = 16
	p = 0
	q = m.G0
	c = q - h
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*float64)(unsafe.Add(a, uint32(b+h)))
	e = i + base.I32_trunc_sat_f64_u(D)
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == p {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto e
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
a:
	z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	m.G0 = c + 16
	B = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn8719(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
f:
	m.G0 = b + 64
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f == 72 {
		goto g
	}
	l = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto f
b:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+t)))
	if d == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(c))) = k
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn9998(m, c, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
g:
	l = float64(1)
	goto h
}
