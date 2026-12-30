package p23

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p22"
	"unsafe"
)

func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var kz, b, kA, kB, dj, e, ah, dk, at, kC, kD, kE, kF, kG, kH, au int32
	var kI, kJ, kK, kL, kM, kN, kO, bM, dl, bN, bO, kP, j, bP, av, ai int32
	var aw, bQ, kQ, kR, kS, bR, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, dm, dn, bS, ax, k5, k6, k7, k8, H, do, k9, ay, az, la int32
	var lb, bT, lc, ld, le, lf, dp, dq, bU, aA, lg, lh, li, lj, I, dr int32
	var lk, aB, aC, ll, lm, bV, ln, lo, ds, dt, du, bW, aD, lp, lq, lr int32
	var aj, aE, dv, ls, lt, lu, dw, dx, bX, aF, lv, lw, lx, ly, J, dy int32
	var lz, aG, aH, lA, lB, bY, lC, lD, lE, lF, lG, dz, lH, dA, dB, bZ int32
	var aI, lI, lJ, lK, lL, K, dC, lM, aJ, lN, lO, dD, lP, lQ, lR, lS int32
	var dE, dF, b0, aK, lT, lU, lV, ak, aL, dG, lW, lX, lY, dH, dI, dJ int32
	var b1, al, dK, aM, lZ, l9, ma, mb, mc, md, aN, me, mf, mg, mh, mi int32
	var mj, mk, dL, b2, b3, aO, ml, d, dM, mm, b4, dN, b5, k, r, s int32
	var b6, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, dO, dP, b7, aP, mD, mE, mF, mG, L, dQ, mH, aQ, aR, mI, mJ int32
	var b8, mK, mL, mM, mN, dR, dS, b9, aS, mO, mP, mQ, mR, N, dT, mS int32
	var aT, aU, mT, mU, ca, mV, mW, dU, dV, dW, dX, cb, aV, mX, mY, mZ int32
	var am, aW, dY, m0, m1, m2, dZ, d0, cc, aX, m3, m4, m5, m6, O, d1 int32
	var m7, aY, aZ, m8, m9, cd, na, nb, nc, nd, d2, d3, x, d4, ce, ne int32
	var nf, ng, nh, ni, nj, d5, nk, d6, d7, cf, a0, nl, nm, nn, no, P int32
	var d8, np, a1, nq, nr, d9, ns, nt, nu, nv, ea, eb, cg, a2, nw, nx int32
	var ny, an, a3, ec, nz, nA, nB, nC, nD, ch, nE, nF, nG, nH, nI, h int32
	var ed, ee, nJ, ci, nK, ef, eg, eh, y, ei, cj, nL, nM, nN, nO, nP int32
	var nQ, nR, ej, ek, nS, nT, nU, nV, nW, nX, nY, nZ, el, em, ck, a4 int32
	var n0, n1, n2, n3, Q, en, n4, a5, n5, n6, eo, ep, cl, a6, n7, n8 int32
	var n9, oa, R, eq, ob, a7, oc, od, oe, er, es, cm, a8, of, og, oh int32
	var oi, S, et, oj, a9, ok, ol, eu, ev, cn, ba, om, on, oo, op, T int32
	var ew, oq, bb, or, ex, ey, ez, co, bc, os, ot, ou, U, bd, eA, ov int32
	var ow, ox, eB, eC, cp, be, oy, oz, oA, oB, V, eD, oC, bf, oD, oE int32
	var eE, eF, cq, bg, oF, oG, oH, oI, W, eG, oJ, bh, oK, oL, oM, oN int32
	var X, oO, oP, cr, oQ, oR, oS, eH, eI, oT, oU, bi, eJ, oV, oW, oX int32
	var oY, oZ, o0, o1, o2, o3, o4, eK, o5, eL, o6, o7, o8, o9, cs, pa int32
	var pb, ct, pc, pd, pe, pf, pg, ph, eM, eN, cu, bj, pi, pj, pk, pl int32
	var Y, eO, pm, bk, pn, po, eP, eQ, cv, bl, pp, pq, pr, ps, Z, eR int32
	var pt, bm, pu, pv, pw, eS, eT, cw, bn, px, py, pz, pA, aa, eU, pB int32
	var bo, pC, pD, eV, eW, cx, bp, pE, pF, pG, pH, ab, eX, pI, bq, pJ int32
	var eY, eZ, e0, cy, br, pK, pL, pM, ac, bs, e1, pN, pO, pP, e2, e3 int32
	var cz, bt, pQ, pR, pS, pT, ad, e4, pU, bu, pV, pW, e5, e6, cA, bv int32
	var pX, pY, pZ, p0, ae, e7, p1, bw, p2, p3, p4, p5, p6, p7, p8, p9 int32
	var qa, qb, qc, qd, qe, qf, e8, e9, cB, bx, qg, qh, qi, qj, z, fa int32
	var qk, by, ql, qm, fb, qn, qo, qp, fc, qq, qr, qs, fd, fe, cC, bz int32
	var qt, qu, qv, ao, bA, ff, qw, qx, qy, qz, qA, qB, qC, qD, fg, qE int32
	var fh, qF, qG, qH, qI, fi, qJ, fj, qK, qL, qM, fk, fl, qN, qO, qP int32
	var qQ, qR, fm, fn, qS, qT, qU, qV, qW, qX, qY, qZ, q0, fo, fp, q1 int32
	var q2, cD, q3, q4, cE, q5, q6, fq, q7, fr, fs, cF, bB, q8, q9, ra int32
	var rb, af, ft, rc, bC, rd, re, fu, rf, cG, rg, rh, ri, rj, rk, fv int32
	var fw, cH, bD, rl, rm, rn, ap, bE, fx, ro, rp, rq, rr, rs, fy, rt int32
	var fz, ru, rv, fA, rw, fB, rx, fC, ry, cI, cJ, cK, rz int32
	var c, rA, rB, fD, rC, rD, rE, rF, l, A, fE, fF, rG, rH, rI, rJ int64
	var rK, rL, fG, rM, rN, rO, rP, fH, fI, rQ, rR, rS, rT, rU, rV, rW int64
	var rX, rY, rZ, fJ, r0, r1, fK, r2, r3, fL, fM, r4, r5, fN, r6, r7 int64
	var fO, r8, r9, fP, sa, sb, fQ, sc, sd, fR, fS, fT, se, sf, sg, sh int64
	var si, fU, sj, sk, fV, sl, sm, fW, fX, sn, so, fY, sp, sq, fZ, sr int64
	var ss, f0, st, su, f1, sv, sw, f2, f3, sx, sy, f4, sz, sA, sB, sC int64
	var sD, sE, sF, sG, sH, sI, sJ, f5, f6, f7, f8, sK, sL, sM, sN, sO int64
	var sP, f9, ga, sQ, sR, gb, sS, sT, gc, sU, sV, gd, sW, sX, ge, sY int64
	var sZ, gf, gg, gh, s0, s1, s2, s3, s4, s5, s6, s7, s8, cL, s9, ta int64
	var tb, bF, tc, gi, gj, gk, td, te, gl, tf, tg, th, ti, tj, gm, tk int64
	var tl, tm, tn, to, tp, tq, tr, gn, gp, ts, tt, tu, tv, cM, cN, tw int64
	var tx, ty, tz, tA, tB, tC, tD, gq, tE, tF, tG, tH, tI, tJ, tK, tL int64
	var tM, tN, tO, gr, tP, tQ, tR, tS, tT, tU, tV, cO, B, tW, gs, tX int64
	var tY, tZ, t0, C, gt, gu, t1, t2, t3, t4, t5, t6, gv, t7, t8, t9 int64
	var ua, gw, gx, ub, uc, ud, ue, uf, ug, uh, ui, gy, gz, gA, gB, uj int64
	var uk, ul, um, un, uo, gC, gD, up, uq, gE, ur, gF, gG, us, ut, uu int64
	var uv, uw, ux, gH, uy, uz, gI, uA, uB, gJ, gK, gL, uC, uD, uE, uF int64
	var uG, uH, uI, gM, gN, uJ, uK, uL, uM, uN, uO, gO, gP, uP, uQ, gQ int64
	var uR, gR, gS, uS, uT, uU, uV, uW, uX, gT, uY, uZ, gU, u0, u1, gV int64
	var gW, u2, u3, gX, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, gY, ve int64
	var vf, gZ, vg, vh, g0, g1, vi, vj, g2, vk, vl, g3, vm, vn, g4, vo int64
	var vp, g5, vq, vr, g6, g7, g8, vs, vt, vu, vv, vw, vx, vy, vz, vA int64
	var vB, vC, g9, D, vD, vE, vF, vG, vH, vI, cP, vJ, vK, vL, vM, vN int64
	var vO, cQ, vP, vQ, vR, vS, vT, vU, bG, vV, ha, hb, hc, vW, vX, hd int64
	var vY, vZ, v0, v1, v2, he, v3, v4, v5, v6, v7, v8, v9, wa, hf, hg int64
	var wb, wc, wd, we, cR, cS, wf, wg, wh, wi, wj, wk, wl, wm, hh, wn int64
	var wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, cT, cU, wy, wz, wA, wB int64
	var wC, wD, hi, hj, wE, hk, wF, wG, wH, wI, wJ, n, wK, wL, wM, wN int64
	var aq, hl, wO, wP, wQ, wR, wS, E, wT, wU, wV, wW, wX, wY, wZ, w0 int64
	var w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, hm, hn, xb, ho, xc, xd int64
	var xe, xf, xg, cV, xh, hp, xi, xj, xk, xl, xm, xn, xo, hq, hr, xp int64
	var xq, hs, xr, xs, xt, xu, xv, xw, xx, xy, xz, ht, hu, hv, hw, xA int64
	var xB, xC, xD, xE, xF, hx, hy, hz, xG, xH, xI, xJ, xK, xL, hA, hB int64
	var hC, xM, xN, xO, xP, xQ, xR, xS, xT, xU, hD, hE, xV, xW, xX, xY int64
	var xZ, x0, hF, hG, hH, x1, x2, x3, x4, x5, x6, hI, hJ, x7, x8, x9 int64
	var ya, hK, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, hL, hM int64
	var yn, yo, yp, yq, yr, ys, hN, hO, hP, yt, yu, yv, yw, yx, yy, hQ int64
	var hR, hS, yz, yA, yB, yC, yD, yE, yF, yG, yH, hT, yI, yJ, yK, yL int64
	var yM, hU, yN, yO, yP, yQ, hV, hW, yR, yS, yT, yU, yV, yW, yX, yY int64
	var hX, yZ, y0, y1, y2, y3, y4, y5, hY, y6, y7, y8, y9, za, zb, hZ int64
	var h0, zc, zd, h1, h2, ze, zf, zg, zh, h3, h4, zi, zj, h5, h6, zk int64
	var zl, zm, zn, zo, zp, t, zq, zr, zs, zt, cW, zu, zv, zw, zx, zy int64
	var h7, h8, zz, zA, h9, zB, zC, zD, zE, zF, zG, zH, ia, ib, zI, zJ int64
	var zK, zL, zM, zN, ic, id, zO, zP, ie, zQ, ig, ih, zR, zS, zT, zU int64
	var zV, zW, ii, zX, zY, ij, zZ, z0, z1, z2, ik, il, im, in, z3, z4 int64
	var z5, z6, z7, z8, z9, Aa, io, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, ip int64
	var Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, iq, ir, As, At, Au, Av, Aw int64
	var Ax, Ay, Az, is, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL int64
	var it, AM, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, iu, iv, AY int64
	var AZ, A0, A1, A2, A3, A4, A5, iw, A6, A7, A8, A9, Ba, Bb, Bc, Bd int64
	var ix, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, iy, iz, iA, Bn, Bo, iB int64
	var iC, cX, cY, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB int64
	var BC, iD, iE, iF, BD, BE, iG, iH, cZ, c0, BF, BG, BH, BI, BJ, BK int64
	var BL, BM, BN, BO, BP, BQ, iI, iJ, BR, BS, BT, BU, BV, BW, iK, iL int64
	var iM, BX, BY, iN, BZ, B0, B1, B2, B3, iO, B4, B5, B6, B7, B8, B9 int64
	var Ca, Cb, Cc, iP, Cd, bH, c1, Ce, Cf, Cg, Ch, c2, c3, Ci, Cj, Ck int64
	var Cl, Cm, Cn, Co, Cp, iQ, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz int64
	var CA, iR, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO int64
	var CP, CQ, iS, iT, CR, CS, CT, CU, CV, CW, u, CX, CY, CZ, C0, C1 int64
	var C2, C3, C4, iU, C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg int64
	var bI, bJ, Dh, Di, iV, iW, Dj, Dk, Dl, Dm, iX, Dn, Do, Dp, Dq, Dr int64
	var Ds, iY, iZ, Dt, Du, c4, Dv, i0, Dw, Dx, Dy, Dz, DA, DB, DC, DD int64
	var DE, DF, DG, DH, DI, DJ, i1, i2, DK, DL, DM, DN, i3, i4, i5, DO int64
	var DP, i6, i7, c5, c6, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0 int64
	var D1, D2, D3, i8, i9, ja, D4, D5, jb, jc, c7, c8, D6, D7, D8, D9 int64
	var Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, c9, Ei, jd, Ej, Ek, El, Em, En int64
	var Eo, je, jf, Ep, Eq, jg, Er, jh, ji, Es, Et, Eu, Ev, Ew, Ex, jj int64
	var jk, Ey, Ez, EA, EB, EC, ED, EE, bK, jl, jm, jn, EF, EG, jo, EH int64
	var EI, EJ, EK, EL, jp, EM, EN, EO, EP, EQ, ER, ES, jq, jr, ET, EU int64
	var EV, EW, EX, EY, js, EZ, E0, jt, E1, E2, E3, E4, E5, E6, ju, E7 int64
	var E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, jv, Fg, Fh, Fi, Fj, Fk, Fl, Fm int64
	var Fn, Fo, Fp, Fq, jw, jx, Fr, Fs, Ft, Fu, Fv, Fw, Fx, jy, jz, v int64
	var Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, w, FL, FM int64
	var FN, FO, FP, FQ, FR, FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, F2 int64
	var F3, F4 int64
	var F5, jA, da, bL, jB, o, p, q, jC, jD, jE, F6, jF, F7, jG, F8 float64
	var jH, F9, jI, jJ, Ga, jK, Gb, Gc, Gd, Ge, db, dc, F, G, ag, jL float64
	var jM, dd, Gf, jN, jO, f, g, jP, jQ, jR, Gg, jS, Gh, jT, Gi, Gj float64
	var jU, Gk, Gl, ar, Gm, Gn, jV, Go, Gp, Gq, Gr, Gs, Gt, jW, Gu, as float64
	var Gv, jX, jY, Gw, Gx, Gy, Gz, jZ, GA, j0, GB, j1, GC, j2, GD, GE float64
	var j3, GF, j4, GG, GH, de, df, GI, GJ, j5, GK, GL, dg, GM, GN, j6 float64
	var j7, GO, GP, GQ, GR, GS, j8, GT, j9, GU, ka, GV, kb, GW, GX, kc float64
	var GY, kd, GZ, ke, kf, kg, kh, ki, G1, G2, G3, kj, G4, G5, G6, kk float64
	var kl, G7, km, dh, kn, di, ko, kp, G8, G9, kq, kr, ks, kt, ku, kv float64
	var kw, kx, Ha, Hb, ky, Hc, Hd, He, Hf, Hg, Hh, Hi, i, Hj float64
	_, _, _, _, _, _ = kE, kL, ma, mh, oO, qp
	kz = m.G0
	b = kz - 10720
	m.G0 = b
	if 33030144 <= uint32(b+8640) {
		goto T
	}
	kA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kA-(b+8640)) < 131073 {
		goto T
	}
	Fn1427(m, b+8640)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4607182418800017408
	rA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = rB
	dj = 0
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))))
	if fD != 7 {
		au = dj
		goto n
	}
	F5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	ah = base.I32_trunc_sat_f64_u(F5)
	dk = e + ah
	at = int32(*(*uint16)(unsafe.Add(a, uint32(dk)+6)))
	if at == 0 {
		au = ah
		goto n
	}
	rC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = rD
	kC = Fn1796(m, b+6528)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		au = ah
		goto n
	}
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[63]))
	kG = *(*int32)(unsafe.Add(a, _consts[66]))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kF+kG+at*24)+22)))
	if kH == 0 {
		goto aV
	}
	au = ah
n:
	rE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = rF
	Fn1594(m, b+10704, b+6512)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	kJ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jA))))
	bM = dj
	dl = au
	bN = 65536
	da = jA
	bO = kJ
aW:
	kP = *(*int32)(unsafe.Add(a, _consts[70]))
	if bO != 0 {
		goto aX
	}
	dJ = bM
	jL = float64(0)
	jM = float64(1)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jL
	b1 = dJ
	dd = jM
U:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = dd
	tW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = tW
	gs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gs
	if base.I32_wrap_i64(gs) != 7 {
		aN = 0
		goto o
	}
	Gf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	al = base.I32_trunc_sat_f64_u(Gf)
	dK = e + al
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(dK)+6)))
	if aM == 0 {
		aN = al
		goto o
	}
	tX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = tY
	lZ = Fn1796(m, b+5408)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if lZ != 0 {
		aN = al
		goto o
	}
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[63]))
	mc = *(*int32)(unsafe.Add(a, _consts[66]))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(mb+mc+aM*24)+22)))
	if md == 0 {
		goto aZ
	}
	aN = al
o:
	tZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = t0
	Fn1594(m, b+10704, b+5392)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	jN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	mf = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jN))))
	dL = b1
	jO = jN
	b2 = mf
	b3 = aN
	aO = 65536
a0:
	ml = *(*int32)(unsafe.Add(a, _consts[70]))
	if b2 == 0 {
		goto V
	}
	d = e + l2
	dM = e + b3
	mm = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[75]))
	dN = b4 + 419
	b5 = e + base.I32_trunc_sat_f64_u(jO)
	k = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	f = base.F64_convert_i32_u(l2)
	r = mm
	s = dL + e + 9
	b6 = e
	g = float64(0)
a1:
	if aO != 65536 {
		goto a2
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(mn) <= uint32(r) {
		goto p
	}
	mo = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if uint32(mo) <= uint32(r) {
		goto p
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	C = *(*int64)(unsafe.Add(a, uint32(b6+mp)))
	if C == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(C) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = C
q:
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t2
a4:
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+6)))
	if aO == ms {
		goto i
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if mt != 7 {
		goto a5
	}
	mu = *(*int32)(unsafe.Add(a, _consts[70]))
	if mu == ml {
		goto i
	}
a5:
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = t6
	Fn1877(m, b+7760, b+5376, b+5360)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if 1 < uint64(gv+-1) {
		goto a6
	}
	jP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	jQ = float64(0)
	if base.F64_gt(jP, jQ)|base.F64_lt(jP, jQ) == 1 {
		goto i
	}
	i = g
c:
	fC = r + 1
	if b2 != fC {
		r = fC
		s = s + 12
		b6 = b6 + 8
		g = i
		goto a1
	}
V:
	ry = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ry == 0 {
		goto a7
	}
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F0
	cI = b + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if cJ < 6 {
		goto W
	}
	if cJ&2147483519 == 67 {
		goto W
	}
	Hj = *(*float64)(unsafe.Add(a, uint32(cI)))
	if base.B2i32(cJ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Hj) != 0) != 0 {
		cK = cI
		goto a8
	}
W:
	cK = b
a8:
	F1 = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F2
a9:
	m.G0 = b + 10720
	return
a:
	return
aV:
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[63]))
	kN = *(*int32)(unsafe.Add(a, _consts[66]))
	kO = *(*int32)(unsafe.Add(a, uint32(kM+kN+at*24)+8))
	bM = kO + 8
	dl = ah
	bN = at
	da = float64(0)
	bO = kK
	goto aW
X:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = p
	Fn3694(m, 42, 87936)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	j = e + l2
	bP = e + base.I32_trunc_sat_f64_u(da)
	av = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bL = base.F64_convert_i32_u(l2)
	jB = float64(0)
	ai = bM
	aw = 0
	bQ = e
	o = jB
	p = float64(1)
	l = 0
	q = jB
ba:
	if bN != 65536 {
		goto bb
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(kQ) <= uint32(aw) {
		goto r
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if uint32(kR) <= uint32(aw) {
		goto r
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	A = *(*int64)(unsafe.Add(a, uint32(bQ+kS)))
	if A == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(A) {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = A
s:
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rH
bd:
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(e+dl)+6)))
	if bN == kV {
		goto j
	}
	if fD != 7 {
		goto be
	}
	kW = *(*int32)(unsafe.Add(a, _consts[70]))
	if kW == kP {
		goto j
	}
be:
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = rL
	Fn1877(m, b+8128, b+6496, b+6480)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	if 1 < uint64(fG+-1) {
		goto bf
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	jD = float64(0)
	if base.F64_gt(jC, jD)|base.F64_lt(jC, jD) == 1 {
		goto j
	}
	F = o
	G = p
	B = l
	ag = q
f:
	dH = ai + 12
	dI = aw + 1
	if bO != dI {
		ai = dH
		aw = dI
		bQ = bQ + 8
		o = F
		p = G
		l = B
		q = ag
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	dJ = dH
	jL = F
	jM = G
	goto aY
r:
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = fF
	goto s
bb:
	bR = e + ai
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(bR+8))))
	if kT&4 == 0 {
		F = o
		G = p
		B = l
		ag = q
		goto f
	}
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(bR+9))))
	if fE == 5 {
		F = o
		G = p
		B = l
		ag = q
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fE
	kU = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(kU)
	goto bd
bc:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto s
j:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rP
	jE = *(*float64)(unsafe.Add(a, uint32(j)+2824))
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2832)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = fH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = jE
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = fI
	if fH != fI {
		goto bg
	}
	if base.F64_gt(q, jE) != 0 {
		goto Y
	}
bh:
	s5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = s8
	Fn1878(m, b+10704, b+6416, b+6400)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cL
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = s9
	if 1 < uint64(cL+-1) {
		goto bi
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	jJ = float64(0)
	if base.F64_gt(jI, jJ)|base.F64_lt(jI, jJ) != 1 {
		goto t
	}
	db = o
	dc = p
	cO = l
Z:
	F = db
	G = dc
	B = cO
	ag = base.F64_add(q, float64(1))
	goto f
bf:
	if fG == 0 {
		F = o
		G = p
		B = l
		ag = q
		goto f
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = rN
	kY = Fn3680(m, b+6464)
	a = m.M
	if kY == 0 {
		F = o
		G = p
		B = l
		ag = q
		goto f
	}
	goto j
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = p
	k1 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if k1 != 72 {
		goto bj
	}
	F6 = *(*float64)(unsafe.Add(a, uint32(l7)))
	k2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(F6))+12))
	if k2 == 0 {
		goto bk
	}
	rU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = rX
	Fn3806(m, b+8512, b+5840, 88560, 1327400)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rZ
	k4 = 2
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[100]))))
	bS = dm * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[102])))
	if uint32(k5) <= uint32(ax) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101]))) = ax + dn
	k6 = *(*int32)(unsafe.Add(a, _consts[103]))
	k7 = 72
	*(*uint8)(unsafe.Add(a, uint32(k6+int32(uint32(ax)>>4)))) = uint8(k7)
	H = ax
bm:
	do = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = k9 + H
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = k4
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ay))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2832)))
	jF = *(*float64)(unsafe.Add(a, uint32(j)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.I64_extend_i32_u(az)
	if uint32(az) < 6 {
		goto u
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(jF) == 0)&base.B2i32(az == 7) != 0 {
		goto u
	}
	if az|128 == 195 {
		goto u
	}
	fJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fJ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = r1
	fK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = fJ
	Fn1765(m, b+8448, b+5824, b+5808)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
bn:
	fL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = fL
	fM = 4685304918976757760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = fL
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = r5
	Fn1710(m, b+8432, b+5792, b+5776)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if bT < 6 {
		goto v
	}
	F7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.B2i32(bT == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F7) == 0) != 0 {
		goto v
	}
	if bT|128 == 195 {
		goto v
	}
	fN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = fN
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = r7
	fO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = fN
	Fn1765(m, b+8416, b+5760, b+5744)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
bo:
	fP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fP
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = sb
	fQ = 4685306293366292480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = fP
	Fn1710(m, b+8064, b+5728, b+5712)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = sd
	Fn3771(m, H, 0, b+5696)
	a = m.M
	fR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = fR
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = fR
	Fn3771(m, H, 1, b+5680)
	a = m.M
	fT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(H)
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	sh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = fT
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = si
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = sh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = sg
	Fn2464(m, b+8544, b+5664, b+5648, b+5632)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
bp:
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sF
	b1 = ai
	dd = float64(0)
	goto U
bg:
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = rT
	kZ = Fn3800(m, b+6448, b+6432)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != 1 {
		goto bh
	}
	goto Y
bj:
	sG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = sJ
	Fn3806(m, b+10704, b+6064, 88560, 1685456)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = f5
	lu = 2
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[100]))))
	bX = dw * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[101])))
	lv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[102])))
	if uint32(lv) <= uint32(aF) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[101]))) = aF + dx
	lw = *(*int32)(unsafe.Add(a, _consts[103]))
	lx = 72
	*(*uint8)(unsafe.Add(a, uint32(lw+int32(uint32(aF)>>4)))) = uint8(lx)
	J = aF
br:
	dy = 0
	lz = *(*int32)(unsafe.Add(a, _consts[63]))
	aG = lz + J
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = lu
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bL
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2832)))
	jH = *(*float64)(unsafe.Add(a, uint32(j)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.I64_extend_i32_u(aH)
	if uint32(aH) < 6 {
		goto w
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(jH) == 0)&base.B2i32(aH == 7) != 0 {
		goto w
	}
	if aH|128 == 195 {
		goto w
	}
	f7 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = f7
	f8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = f8
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = f8
	Fn1765(m, b+10704, b+6048, b+6032)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = sN
bs:
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = f9
	ga = 4685304918976757760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = f9
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = sR
	Fn1710(m, b+8400, b+6016, b+6000)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if bY < 6 {
		goto x
	}
	F9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.B2i32(bY == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F9) == 0) != 0 {
		goto x
	}
	if bY|128 == 195 {
		goto x
	}
	gb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gb
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sT
	gc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = gb
	Fn1765(m, b+8384, b+5984, b+5968)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
bt:
	gd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = gd
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = sX
	ge = 4685306293366292480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = gd
	Fn1710(m, b+7856, b+5952, b+5936)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = sZ
	Fn3771(m, J, 0, b+5920)
	a = m.M
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = gf
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = gf
	Fn3771(m, J, 1, b+5904)
	a = m.M
	gh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(J)
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	s3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = gh
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = s2
	Fn2464(m, b+8560, b+5888, b+5872, b+5856)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	b1 = ai
	dd = float64(0)
	goto U
bk:
	lf = 2
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(dp<<1)+uint32(_consts[100]))))
	bU = dp * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[101])))
	lg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
	if uint32(lg) <= uint32(aA) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[101]))) = aA + dq
	lh = *(*int32)(unsafe.Add(a, _consts[103]))
	li = 72
	*(*uint8)(unsafe.Add(a, uint32(lh+int32(uint32(aA)>>4)))) = uint8(li)
	I = aA
bv:
	dr = 0
	lk = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = lk + I
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = lf
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(aB))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bL
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2832)))
	jG = *(*float64)(unsafe.Add(a, uint32(j)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.I64_extend_i32_u(aC)
	if uint32(aC) < 6 {
		goto y
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(jG) == 0)&base.B2i32(aC == 7) != 0 {
		goto y
	}
	if aC|128 == 195 {
		goto y
	}
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = fU
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = sk
	fV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = fU
	Fn1765(m, b+8496, b+5616, b+5600)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
bw:
	fW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = fW
	fX = 4685304918976757760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = fW
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = so
	Fn1710(m, b+8480, b+5584, b+5568)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bV < 6 {
		goto z
	}
	F8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.B2i32(bV == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F8) == 0) != 0 {
		goto z
	}
	if bV|128 == 195 {
		goto z
	}
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = fY
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = sq
	fZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fY
	Fn1765(m, b+8464, b+5552, b+5536)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
bx:
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = f0
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = su
	f1 = 4685306293366292480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = f0
	Fn1710(m, b+7968, b+5520, b+5504)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = sw
	Fn3771(m, I, 0, b+5488)
	a = m.M
	f2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = f2
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = f2
	ds = 1
	Fn3771(m, I, ds, b+5472)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(I)
	dt = 72
	du = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(ds)%32))+uint32(_consts[100]))))
	bW = av * 12
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[101])))
	lp = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[102])))
	if uint32(lp) <= uint32(aD) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[101]))) = aD + du
	lq = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(lq+int32(uint32(aD)>>4)))) = uint8(dt)
	aj = aD
bz:
	aE = e + aj
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aj + 16
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = sy
	Fn3768(m, aj, dv, b+5456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	f4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = f4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = base.F64_convert_i32_u(aj)
	sz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	sA = *(*int64)(unsafe.Add(a, uint32(l7)))
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = sz
	Fn1774(m, b+10704, b+5440, b+5424)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sD
	goto bp
bl:
	k8 = Fn3696(m, dn, 72)
	a = m.M
	H = k8
	goto bm
u:
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r3
	goto bn
v:
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = r9
	goto bo
bu:
	lj = Fn3696(m, dq, 72)
	a = m.M
	I = lj
	goto bv
y:
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sm
	goto bw
z:
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ss
	goto bx
by:
	lr = Fn3696(m, du, dt)
	a = m.M
	aj = lr
	goto bz
bq:
	ly = Fn3696(m, dx, 72)
	a = m.M
	J = ly
	goto br
w:
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = sP
	goto bs
x:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sV
	goto bt
t:
	bF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bF
	tc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = tc
	if bF == 0 {
		goto X
	}
	Ga = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	dz = base.I32_trunc_sat_f64_u(Ga)
	if bF != 7 {
		goto bA
	}
	if dz == 0 {
		goto X
	}
bA:
	lH = 2
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[100]))))
	bZ = dA * 12
	aI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	lI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	if uint32(lI) <= uint32(aI) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101]))) = aI + dB
	lJ = *(*int32)(unsafe.Add(a, _consts[103]))
	lK = 72
	*(*uint8)(unsafe.Add(a, uint32(lJ+int32(uint32(aI)>>4)))) = uint8(lK)
	K = aI
bC:
	dC = 0
	lM = *(*int32)(unsafe.Add(a, _consts[63]))
	aJ = lM + K
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = lH
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dC
	jK = *(*float64)(unsafe.Add(a, uint32(j)+2920))
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2928)))
	gj = 4684815086546583552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jK
	gk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gj
	td = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = te
	Fn2106(m, b+10704, b+6368, b+6352)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gl
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = tf
	if gi != 1 {
		goto aa
	}
	if gl != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	Gb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_add(jK, Gb)
	dD = 1
bD:
	if dD == 0 {
		goto ab
	}
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if tl != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = 1
	Gc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	Gd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = base.F64_add(Gc, Gd)
bE:
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = tr
	Fn3771(m, K, 0, b+6272)
	a = m.M
	gn = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = gn
	gp = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = gn
	Fn3771(m, K, 1, b+6256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(K)
	if base.I32_wrap_i64(bF) != 72 {
		goto bF
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(e+dz)+12))
	if lQ == 0 {
		goto bG
	}
	ts = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = tv
	Fn3806(m, b+10704, b+6176, 88560, 1327472)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = cM
	tw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = tz
	Fn2464(m, b+10704, b+6160, b+6144, b+6128)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = tB
bH:
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = tK
bI:
	db = bL
	dc = float64(0)
	cO = 37
	goto Z
bi:
	if cL == 0 {
		goto t
	}
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = tb
	lG = Fn3680(m, b+6384)
	a = m.M
	if lG != 0 {
		db = o
		dc = p
		cO = l
		goto Z
	}
	goto t
bB:
	lL = Fn3696(m, dB, 72)
	a = m.M
	K = lL
	goto bC
aa:
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = tj
	Fn1974(m, b+10704, b+6336, b+6320)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gm
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = tk
	dD = base.B2i32(gm == 1)
	goto bD
ab:
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = tp
	Fn1974(m, b+7808, b+6304, b+6288)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto bE
bF:
	tL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = tO
	Fn3806(m, b+10704, b+6240, 88560, 1685528)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	Ge = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Ge
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = gr
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	tR = *(*int64)(unsafe.Add(a, uint32(l7)))
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = tT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = tR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = tQ
	Fn2464(m, b+10704, b+6224, b+6208, b+6192)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = tV
	goto bI
bG:
	dE = 72
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[100]))))
	b0 = av * 12
	aK = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[101])))
	lT = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[102])))
	if uint32(lT) <= uint32(aK) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[101]))) = aK + dF
	lU = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(lU+int32(uint32(aK)>>4)))) = uint8(dE)
	ak = aK
bK:
	aL = e + ak
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ak + 16
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = tD
	Fn3768(m, ak, dG, b+6112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	gq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = gq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = base.F64_convert_i32_u(ak)
	tE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	tF = *(*int64)(unsafe.Add(a, uint32(l7)))
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = tE
	Fn1774(m, b+10704, b+6096, b+6080)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = tI
	goto bH
bJ:
	lV = Fn3696(m, dF, dE)
	a = m.M
	ak = lV
	goto bK
aZ:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	mh = 0
	mi = *(*int32)(unsafe.Add(a, _consts[63]))
	mj = *(*int32)(unsafe.Add(a, _consts[66]))
	mk = *(*int32)(unsafe.Add(a, uint32(mi+mj+aM*24)+8))
	dL = mk + 8
	jO = da
	b2 = mg
	b3 = al
	aO = aM
	goto a0
p:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = gu
	goto q
a2:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if mq&4 == 0 {
		i = g
		goto c
	}
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	if gt == 5 {
		i = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gt
	mr = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(mr)
	goto a4
a3:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto q
i:
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ua
	jR = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2832)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = gw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = jR
	gx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = gx
	if gw != gx {
		goto bL
	}
	if base.F64_gt(g, jR) != 0 {
		goto ac
	}
bM:
	vz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = vC
	Fn1878(m, b+10704, b+5296, b+5280)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	Gl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if base.F64_eq(Gl, float64(0)) != 0 {
		goto bN
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if d2 != 72 {
		goto bO
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if g9 != 1 {
		cQ = g9
		goto A
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if base.F64_gt(ar, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	x = base.I32_trunc_sat_f64_u(ar)
bP:
	if 2147483646 < uint32(x) {
		goto ae
	}
	if base.F64_ne(ar, base.F64_convert_i32_u(x)) != 0 {
		goto ae
	}
	Gm = *(*float64)(unsafe.Add(a, uint32(l5)))
	d4 = base.I32_trunc_sat_f64_u(Gm)
	ce = e + d4
	ne = *(*int32)(unsafe.Add(a, uint32(ce)))
	if uint32(ne) <= uint32(x) {
		goto B
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if uint32(nf) <= uint32(x) {
		goto B
	}
	ng = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	D = *(*int64)(unsafe.Add(a, uint32(e+ng+x<<3)))
	if D == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(D) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = D
C:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hj
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wE
	if base.I32_wrap_i64(hj) != 0 {
		goto bR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = base.F64_convert_i32_u(d4)
	hk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = hk
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = wF
	Fn2157(m, b+10704, b+4864, x)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wH
bR:
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wJ
	n = 1
D:
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = wL
	ch = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ch == 72 {
		goto bS
	}
	if ch != 7 {
		goto bT
	}
	Gr = *(*float64)(unsafe.Add(a, uint32(l6)))
	if b3 != base.I32_trunc_sat_f64_u(Gr) {
		goto e
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+6)))
	if aO != nE {
		goto e
	}
	nF = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	Gs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if nF != base.I32_trunc_sat_f64_u(Gs) {
		goto e
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.I32_wrap_i64(n) != nG {
		goto e
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if nH&1 != 0 {
		goto e
	}
	wM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = wN
	nI = m.G0
	h = nI - 48
	m.G0 = h
	ed = *(*int32)(unsafe.Add(a, _consts[63]))
	Gt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	ee = ed + base.I32_trunc_sat_f64_u(Gt)
	nJ = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ci = ed + nJ
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+6)))
	if nK != 0 {
		goto bU
	}
	ef = ci + r*20
	jW = *(*float64)(unsafe.Add(a, uint32(ef)+8))
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(ef)+17)))
	if aq != 58 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aq
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = jW
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aq
	hl = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hl
	*(*int64)(unsafe.Add(a, uint32(h))) = hl
	Fn3784(m, h+32, h)
	a = m.M
	wO = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = wP
af:
	m.G0 = h + 48
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wS
bW:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cV
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = xh
	jX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	jY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if hp != 1 {
		goto bX
	}
	if cV != 1 {
		goto g
	}
	if base.F64_ne(jX, jY) != 0 {
		goto g
	}
E:
	i = base.F64_add(g, float64(1))
	goto c
a6:
	if gv == 0 {
		i = g
		goto c
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = t8
	mw = Fn3680(m, b+5344)
	a = m.M
	if mw == 0 {
		i = g
		goto c
	}
	goto i
ac:
	mz = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if mz != 72 {
		goto bY
	}
	Gg = *(*float64)(unsafe.Add(a, uint32(l7)))
	mA = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(Gg))+12))
	if mA == 0 {
		goto bZ
	}
	uf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ui
	Fn3806(m, b+10704, b+448, 88560, 1327544)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gy
	mC = 2
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dO<<1)+uint32(_consts[100]))))
	b7 = dO * 12
	aP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[101])))
	mD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[102])))
	if uint32(mD) <= uint32(aP) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[101]))) = aP + dP
	mE = *(*int32)(unsafe.Add(a, _consts[103]))
	mF = 72
	*(*uint8)(unsafe.Add(a, uint32(mE+int32(uint32(aP)>>4)))) = uint8(mF)
	L = aP
b1:
	dQ = 0
	mH = *(*int32)(unsafe.Add(a, _consts[63]))
	aQ = mH + L
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = mC
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2832)))
	jS = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.I64_extend_i32_u(aR)
	if uint32(aR) < 6 {
		goto F
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(jS) == 0)&base.B2i32(aR == 7) != 0 {
		goto F
	}
	if aR|128 == 195 {
		goto F
	}
	gA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = gA
	gB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = gB
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uk
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gB
	Fn1765(m, b+10704, b+432, b+416)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = um
b2:
	gC = 4685309317023268864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = gC
	gD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gD
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uq
	Fn1710(m, b+10704, b+400, b+384)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gE
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ur
	b8 = base.I32_wrap_i64(gE)
	if b8 < 6 {
		goto G
	}
	Gh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.B2i32(b8 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Gh) == 0) != 0 {
		goto G
	}
	if b8|128 == 195 {
		goto G
	}
	gF = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = gF
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = gG
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	Fn1765(m, b+10704, b+368, b+352)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uv
b3:
	gH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = gH
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uz
	gI = 4685306293366292480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gH
	Fn1710(m, b+7696, b+336, b+320)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = uB
	Fn3771(m, L, 0, b+304)
	a = m.M
	gJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = gJ
	gK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gJ
	Fn3771(m, L, 1, b+288)
	a = m.M
	gL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(L)
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	uF = *(*int64)(unsafe.Add(a, uint32(l7)))
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = uF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = uE
	Fn2464(m, b+10704, b+272, b+256, b+240)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uI
b4:
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = va
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 0
	goto V
bL:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = ue
	mx = Fn3800(m, b+5328, b+5312)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	if mx != 1 {
		goto bM
	}
	goto ac
bY:
	vb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vc
	Fn3806(m, b+10704, b+672, 88560, 1685600)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = vd
	Gj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Gj
	m2 = 2
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ<<1)+uint32(_consts[100]))))
	cc = dZ * 12
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[101])))
	m3 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[102])))
	if uint32(m3) <= uint32(aX) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[101]))) = aX + d0
	m4 = *(*int32)(unsafe.Add(a, _consts[103]))
	m5 = 72
	*(*uint8)(unsafe.Add(a, uint32(m4+int32(uint32(aX)>>4)))) = uint8(m5)
	O = aX
b7:
	d1 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[63]))
	aY = m7 + O
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = m2
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(aY))) = d1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	jU = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = jU
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.I64_extend_i32_u(aZ)
	if uint32(aZ) < 6 {
		goto H
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(jU) == 0)&base.B2i32(aZ == 7) != 0 {
		goto H
	}
	if aZ|128 == 195 {
		goto H
	}
	gY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = gY
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = vf
	gZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gY
	Fn1765(m, b+8192, b+656, b+640)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
b8:
	g0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = g0
	g1 = 4685309317023268864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g0
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = vj
	Fn1710(m, b+8176, b+624, b+608)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if cd < 6 {
		goto I
	}
	Gk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if base.B2i32(cd == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Gk) == 0) != 0 {
		goto I
	}
	if cd|128 == 195 {
		goto I
	}
	g2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = g2
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = vl
	g3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g2
	Fn1765(m, b+8160, b+592, b+576)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
b9:
	g4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = g4
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = vp
	g5 = 4685306293366292480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g4
	Fn1710(m, b+7488, b+560, b+544)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = vr
	Fn3771(m, O, 0, b+528)
	a = m.M
	g6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = g6
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g6
	Fn3771(m, O, 1, b+512)
	a = m.M
	g8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(O)
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	vv = *(*int64)(unsafe.Add(a, uint32(l7)))
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = vw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = vu
	Fn2464(m, b+10704, b+496, b+480, b+464)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vy
	goto b5
bZ:
	mN = 2
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR<<1)+uint32(_consts[100]))))
	b9 = dR * 12
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101])))
	mO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	if uint32(mO) <= uint32(aS) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101]))) = aS + dS
	mP = *(*int32)(unsafe.Add(a, _consts[103]))
	mQ = 72
	*(*uint8)(unsafe.Add(a, uint32(mP+int32(uint32(aS)>>4)))) = uint8(mQ)
	N = aS
cb:
	dT = 0
	mS = *(*int32)(unsafe.Add(a, _consts[63]))
	aT = mS + N
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = mN
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(aT))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2832)))
	jT = *(*float64)(unsafe.Add(a, uint32(d)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.I64_extend_i32_u(aU)
	if uint32(aU) < 6 {
		goto J
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(jT) == 0)&base.B2i32(aU == 7) != 0 {
		goto J
	}
	if aU|128 == 195 {
		goto J
	}
	gM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = gM
	gN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = gN
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gN
	Fn1765(m, b+10704, b+224, b+208)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uM
cc:
	gO = 4685309317023268864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = gO
	gP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gP
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = uQ
	Fn1710(m, b+10704, b+192, b+176)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uR
	ca = base.I32_wrap_i64(gQ)
	if ca < 6 {
		goto K
	}
	Gi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.B2i32(ca == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Gi) == 0) != 0 {
		goto K
	}
	if ca|128 == 195 {
		goto K
	}
	gR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = gR
	gS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = gS
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gS
	Fn1765(m, b+10704, b+160, b+144)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uV
cd:
	gT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = gT
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = uZ
	gU = 4685306293366292480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gT
	Fn1710(m, b+7600, b+128, b+112)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u1
	Fn3771(m, N, 0, b+96)
	a = m.M
	gV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = gV
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gV
	dU = 1
	Fn3771(m, N, dU, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(N)
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dW = 72
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dV<<(uint(dU)%32))+uint32(_consts[100]))))
	cb = dV * 12
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101])))
	mX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[102])))
	if uint32(mX) <= uint32(aV) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101]))) = aV + dX
	mY = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(mY+int32(uint32(aV)>>4)))) = uint8(dW)
	am = aV
cf:
	aW = e + am
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = am + 16
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = dY
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u3
	Fn3768(m, am, dY, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	gX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = gX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = base.F64_convert_i32_u(am)
	u4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	u5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u4
	Fn1774(m, b+10704, b+48, b+32)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u8
	goto b4
b0:
	mG = Fn3696(m, dP, 72)
	a = m.M
	L = mG
	goto b1
F:
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uo
	goto b2
G:
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ux
	goto b3
ca:
	mR = Fn3696(m, dS, 72)
	a = m.M
	N = mR
	goto cb
J:
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uO
	goto cc
K:
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uX
	goto cd
ce:
	mZ = Fn3696(m, dX, dW)
	a = m.M
	am = mZ
	goto cf
b6:
	m6 = Fn3696(m, d0, 72)
	a = m.M
	O = m6
	goto b7
H:
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = vh
	goto b8
I:
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vn
	goto b9
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 0
	i = g
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 0
	goto E
B:
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = hi
	goto C
bN:
	bG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bG
	vV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vV
	if bG == 0 {
		goto ag
	}
	Gn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	d5 = base.I32_trunc_sat_f64_u(Gn)
	if bG != 7 {
		goto cg
	}
	if d5 == 0 {
		goto ag
	}
cg:
	nk = 2
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6<<1)+uint32(_consts[100]))))
	cf = d6 * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[101])))
	nl = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[102])))
	if uint32(nl) <= uint32(a0) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[101]))) = a0 + d7
	nm = *(*int32)(unsafe.Add(a, _consts[103]))
	nn = 72
	*(*uint8)(unsafe.Add(a, uint32(nm+int32(uint32(a0)>>4)))) = uint8(nn)
	P = a0
ci:
	d8 = 0
	np = *(*int32)(unsafe.Add(a, _consts[63]))
	a1 = np + P
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = nk
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(a1))) = d8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	jV = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	hb = 4684815086546583552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ha
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jV
	hc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = hb
	vW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = vX
	Fn2106(m, b+10704, b+5264, b+5248)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hd
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vY
	if ha != 1 {
		goto ah
	}
	if hd != 1 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	Go = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_add(jV, Go)
	d9 = 1
cj:
	if d9 == 0 {
		goto ai
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if v4 != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = 1
	Gp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Gq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = base.F64_add(Gp, Gq)
ck:
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = wa
	Fn3771(m, P, 0, b+5168)
	a = m.M
	hf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = hf
	hg = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = hf
	Fn3771(m, P, 1, b+5152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(P)
	if base.I32_wrap_i64(bG) != 72 {
		goto cl
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e+d5)+12))
	if nt == 0 {
		goto cm
	}
	wb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = we
	Fn3806(m, b+10704, b+5072, 88560, 1328840)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = cR
	wf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = wi
	Fn2464(m, b+10704, b+5056, b+5040, b+5024)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wk
cn:
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wt
	goto L
A:
	vP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = vS
	Fn2471(m, b+10704, b+4928, b+4912)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vU
	n = cQ
	goto D
bO:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if d2&-129 != 67 {
		cQ = cP
		goto A
	}
	if cP != 1 {
		cQ = cP
		goto A
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = vM
	Fn1679(m, b+10704, b+4960, b+4944)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vO
	n = 1
	goto D
ad:
	if base.F64_gt(ar, float64(0)) != 0 {
		goto co
	}
	d3 = 0
cp:
	x = d3
	goto bP
co:
	d3 = -1
	goto cp
ae:
	vD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = vG
	Fn2471(m, b+10704, b+4896, b+4880)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vI
	n = 1
	goto D
bQ:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto C
ag:
	Fn3694(m, 42, 87936)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	no = Fn3696(m, d7, 72)
	a = m.M
	P = no
	goto ci
ah:
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = v2
	Fn1974(m, b+10704, b+5232, b+5216)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = he
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = v3
	d9 = base.B2i32(he == 1)
	goto cj
ai:
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = v8
	Fn1974(m, b+6576, b+5200, b+5184)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto ck
cl:
	wu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = wx
	Fn3806(m, b+10704, b+5136, 88560, 1685960)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = cT
	wy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = wB
	Fn2464(m, b+10704, b+5120, b+5104, b+5088)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wD
	goto L
cm:
	ea = 72
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[100]))))
	cg = k * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[101])))
	nw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	if uint32(nw) <= uint32(a2) {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[101]))) = a2 + eb
	nx = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(a2)>>4)))) = uint8(ea)
	an = a2
cr:
	a3 = e + an
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = an + 16
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = ec
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = wm
	Fn3768(m, an, ec, b+5008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	hh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = hh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = base.F64_convert_i32_u(an)
	wn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	wo = *(*int64)(unsafe.Add(a, uint32(l7)))
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = wp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = wn
	Fn1774(m, b+10704, b+4992, b+4976)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wr
	goto cn
cq:
	ny = Fn3696(m, eb, ea)
	a = m.M
	an = ny
	goto cr
l:
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xg
	goto bW
m:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hn
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = xb
	if base.I32_wrap_i64(hn) != 0 {
		goto cs
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = base.F64_convert_i32_u(ei)
	ho = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = ho
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = xc
	Fn2157(m, b+8528, b+4816, y)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
cs:
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xe
	goto l
M:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = hm
	goto m
e:
	w5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = w8
	Fn2471(m, b+10704, b+4784, b+4768)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xa
	goto l
bT:
	if ch&-129 != 67 {
		goto e
	}
	if n != 1 {
		goto e
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = w2
	Fn1679(m, b+10704, b+4752, b+4736)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w4
	goto l
bS:
	if n != 1 {
		goto e
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if base.F64_gt(as, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(as, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	y = base.I32_trunc_sat_f64_u(as)
ct:
	if 2147483646 < uint32(y) {
		goto ak
	}
	if base.F64_ne(as, base.F64_convert_i32_u(y)) != 0 {
		goto ak
	}
	Gv = *(*float64)(unsafe.Add(a, uint32(l6)))
	ei = base.I32_trunc_sat_f64_u(Gv)
	cj = e + ei
	nL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(nL) <= uint32(y) {
		goto M
	}
	nM = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if uint32(nM) <= uint32(y) {
		goto M
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	E = *(*int64)(unsafe.Add(a, uint32(e+nN+y<<3)))
	if E == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(E) {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = E
	goto m
bU:
	eg = r << 3
	wQ = int64(*(*uint8)(unsafe.Add(a, uint32(ci+r+eg&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = wQ
	Gu = *(*float64)(unsafe.Add(a, uint32(ci+eg+r&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Gu
	goto af
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = jW
	goto af
aj:
	if base.F64_gt(as, float64(0)) != 0 {
		goto cv
	}
	eh = 0
cw:
	y = eh
	goto ct
cv:
	eh = -1
	goto cw
ak:
	wT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = wW
	Fn2471(m, b+10704, b+4848, b+4832)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wY
	goto l
cu:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
g:
	xm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if xm != 1 {
		goto N
	}
	Gw = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.F64_ne(Gw, float64(0)) != 0 {
		goto N
	}
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = xo
	nT = Fn3786(m, b+4688, 90728, 8)
	a = m.M
	if nT == 0 {
		goto N
	}
	hq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hq
	hr = 4684815086546583552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = hq
	xp = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = xq
	Fn2106(m, b+10704, b+4672, b+4656)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hs
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xr
	if hs != 1 {
		goto al
	}
	if n != 1 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 1
	Gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Gy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(Gx, Gy)
cx:
	nW = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if nW != 72 {
		goto cy
	}
	Gz = *(*float64)(unsafe.Add(a, uint32(l7)))
	nX = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(Gz))+12))
	if nX == 0 {
		goto cz
	}
	xw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = xz
	Fn3806(m, b+10704, b+4400, 88560, 1327616)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ht
	nZ = 2
	el = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el<<1)+uint32(_consts[100]))))
	ck = el * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[101])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[102])))
	if uint32(n0) <= uint32(a4) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[101]))) = a4 + em
	n1 = *(*int32)(unsafe.Add(a, _consts[103]))
	n2 = 72
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(a4)>>4)))) = uint8(n2)
	Q = a4
cB:
	en = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[63]))
	a5 = n4 + Q
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = nZ
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = Q + 16
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hv
	jZ = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jZ
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if hv != 1 {
		goto am
	}
	if hw != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = 1
	GA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = base.F64_add(jZ, GA)
cC:
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = xF
	Fn3771(m, Q, 0, b+4352)
	a = m.M
	hx = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = hx
	hy = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = hx
	Fn3771(m, Q, 1, b+4336)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(Q)
	n6 = 2
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo<<1)+uint32(_consts[100]))))
	cl = eo * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[101])))
	n7 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[102])))
	if uint32(n7) <= uint32(a6) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[101]))) = a6 + ep
	n8 = *(*int32)(unsafe.Add(a, _consts[103]))
	n9 = 72
	*(*uint8)(unsafe.Add(a, uint32(n8+int32(uint32(a6)>>4)))) = uint8(n9)
	R = a6
cE:
	eq = 0
	ob = *(*int32)(unsafe.Add(a, _consts[63]))
	a7 = ob + R
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = n6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = R + 16
	*(*int32)(unsafe.Add(a, uint32(a7))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = hz
	j0 = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = j0
	if hz != 1 {
		goto an
	}
	if hw != 1 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = 1
	GB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = base.F64_add(j0, GB)
cF:
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = xL
	Fn3771(m, R, 0, b+4288)
	a = m.M
	hA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = hA
	hB = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = hA
	Fn3771(m, R, 1, b+4272)
	a = m.M
	hC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(R)
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	xP = *(*int64)(unsafe.Add(a, uint32(l7)))
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = xS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = xP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = xO
	Fn2469(m, b+10704, b+4256, b+4240, b+4224, b+4208)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xU
cG:
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yh
	goto k
bX:
	ej = base.I32_wrap_i64(cV)
	ek = base.I32_wrap_i64(hp)
	if ek&-129 != 67 {
		goto cH
	}
	if ej&-129 == 67 {
		goto cI
	}
cH:
	if ek != ej {
		goto g
	}
	if base.I32_trunc_sat_f64_u(jX) != base.I32_trunc_sat_f64_u(jY) {
		goto g
	}
	goto E
cI:
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = xl
	nS = Fn3787(m, b+4720, b+4704)
	a = m.M
	if nS != 0 {
		goto E
	}
	goto g
N:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 4613937818241073152
	hT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = hT
	yI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if yI != hT {
		goto cJ
	}
	GH = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.F64_ge(GH, float64(3)) == 0 {
		goto ao
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	Fx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Fx
	Hh = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Hh
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))))
	if jy == 6 {
		jz = jy
		goto cK
	}
	rs = 0
	fy = Fn3674(m, rs, 6)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, _consts[63]))
	fz = fy + rt
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(fz))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(fy)
	jz = 6
cK:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = v
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Fz
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = FJ
	Fn358(m, b+10704, b+928, l2, b+912, b+896, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	FK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = FK
	Hi = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Hi
	if base.I32_wrap_i64(jz) == 6 {
		goto cL
	}
	rv = 0
	fA = Fn3674(m, rv, 6)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, _consts[63]))
	fB = fA + rw
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(fB))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(fA)
cL:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = w
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = FL
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = FM
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = FT
	FU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = FW
	Fn358(m, b+10704, b+800, l2, b+784, b+768, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	goto L
al:
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = xv
	Fn1974(m, b+8624, b+4640, b+4624)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	goto cx
cy:
	yi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = yl
	Fn3806(m, b+10704, b+4608, 88560, 1685672)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ym
	GE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = GE
	ox = 2
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(eB<<1)+uint32(_consts[100]))))
	cp = eB * 12
	be = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[101])))
	oy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[102])))
	if uint32(oy) <= uint32(be) {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[101]))) = be + eC
	oz = *(*int32)(unsafe.Add(a, _consts[103]))
	oA = 72
	*(*uint8)(unsafe.Add(a, uint32(oz+int32(uint32(be)>>4)))) = uint8(oA)
	V = be
cN:
	eD = 0
	oC = *(*int32)(unsafe.Add(a, _consts[63]))
	bf = oC + V
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = ox
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = V + 16
	*(*int32)(unsafe.Add(a, uint32(bf))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hL
	j3 = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = j3
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if hL != 1 {
		goto ap
	}
	if hM != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = 1
	GF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = base.F64_add(j3, GF)
cO:
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = ys
	Fn3771(m, V, 0, b+4560)
	a = m.M
	hN = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = hN
	hO = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = hN
	Fn3771(m, V, 1, b+4544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(V)
	oE = 2
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(eE<<1)+uint32(_consts[100]))))
	cq = eE * 12
	bg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[101])))
	oF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[102])))
	if uint32(oF) <= uint32(bg) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[101]))) = bg + eF
	oG = *(*int32)(unsafe.Add(a, _consts[103]))
	oH = 72
	*(*uint8)(unsafe.Add(a, uint32(oG+int32(uint32(bg)>>4)))) = uint8(oH)
	W = bg
cQ:
	eG = 0
	oJ = *(*int32)(unsafe.Add(a, _consts[63]))
	bh = oJ + W
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = oE
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = W + 16
	*(*int32)(unsafe.Add(a, uint32(bh))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hP
	j4 = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = j4
	if hP != 1 {
		goto aq
	}
	if hM != 1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = 1
	GG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_add(j4, GG)
cR:
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = yy
	Fn3771(m, W, 0, b+4496)
	a = m.M
	hQ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = hQ
	hR = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = hQ
	Fn3771(m, W, 1, b+4480)
	a = m.M
	hS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(W)
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	yC = *(*int64)(unsafe.Add(a, uint32(l7)))
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = yF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = yC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = yB
	Fn2469(m, b+10704, b+4464, b+4448, b+4432, b+4416)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yH
	goto k
cz:
	oe = 2
	er = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[100]))))
	cm = er * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[101])))
	of = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[102])))
	if uint32(of) <= uint32(a8) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[101]))) = a8 + es
	og = *(*int32)(unsafe.Add(a, _consts[103]))
	oh = 72
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(a8)>>4)))) = uint8(oh)
	S = a8
cT:
	et = 0
	oj = *(*int32)(unsafe.Add(a, _consts[63]))
	a9 = oj + S
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = oe
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = S + 16
	*(*int32)(unsafe.Add(a, uint32(a9))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hD
	j1 = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j1
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if hD != 1 {
		goto ar
	}
	if hE != 1 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = 1
	GC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = base.F64_add(j1, GC)
cU:
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = x0
	Fn3771(m, S, 0, b+4160)
	a = m.M
	hF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = hF
	hG = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = hF
	Fn3771(m, S, 1, b+4144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(S)
	ol = 2
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<1)+uint32(_consts[100]))))
	cn = eu * 12
	ba = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[101])))
	om = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[102])))
	if uint32(om) <= uint32(ba) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[101]))) = ba + ev
	on = *(*int32)(unsafe.Add(a, _consts[103]))
	oo = 72
	*(*uint8)(unsafe.Add(a, uint32(on+int32(uint32(ba)>>4)))) = uint8(oo)
	T = ba
cW:
	ew = 0
	oq = *(*int32)(unsafe.Add(a, _consts[63]))
	bb = oq + T
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ol
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = T + 16
	*(*int32)(unsafe.Add(a, uint32(bb))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f
	hH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hH
	j2 = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = j2
	if hH != 1 {
		goto as
	}
	if hE != 1 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = 1
	GD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = base.F64_add(j2, GD)
cX:
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = x6
	Fn3771(m, T, 0, b+4096)
	a = m.M
	hI = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = hI
	hJ = 4684813987034955776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hI
	ex = 1
	Fn3771(m, T, ex, b+4080)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(T)
	ey = 72
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(ex)%32))+uint32(_consts[100]))))
	co = k * 12
	bc = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
	os = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	if uint32(os) <= uint32(bc) {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101]))) = bc + ez
	ot = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(ot+int32(uint32(bc)>>4)))) = uint8(ey)
	U = bc
cZ:
	bd = e + U
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = U + 16
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = eA
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = x8
	Fn3768(m, U, eA, b+4064)
	a = m.M
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ya
	Fn3768(m, U, 1, b+4048)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd))) = 2
	hK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = hK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = base.F64_convert_i32_u(U)
	yb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	yc = *(*int64)(unsafe.Add(a, uint32(l7)))
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = yd
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = yb
	Fn1774(m, b+10704, b+4032, b+4016)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yf
	goto cG
cA:
	n3 = Fn3696(m, em, 72)
	a = m.M
	Q = n3
	goto cB
am:
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = xD
	Fn1974(m, b+7408, b+4384, b+4368)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto cC
cD:
	oa = Fn3696(m, ep, 72)
	a = m.M
	R = oa
	goto cE
an:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = xJ
	Fn1974(m, b+7376, b+4320, b+4304)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto cF
cS:
	oi = Fn3696(m, es, 72)
	a = m.M
	S = oi
	goto cT
ar:
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = xY
	Fn1974(m, b+7344, b+4192, b+4176)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	goto cU
cV:
	op = Fn3696(m, ev, 72)
	a = m.M
	T = op
	goto cW
as:
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = x4
	Fn1974(m, b+7312, b+4128, b+4112)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto cX
cY:
	ou = Fn3696(m, ez, ey)
	a = m.M
	U = ou
	goto cZ
cM:
	oB = Fn3696(m, eC, 72)
	a = m.M
	V = oB
	goto cN
ap:
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = yq
	Fn1974(m, b+7264, b+4592, b+4576)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto cO
cP:
	oI = Fn3696(m, eF, 72)
	a = m.M
	W = oI
	goto cQ
aq:
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = yw
	Fn1974(m, b+7232, b+4528, b+4512)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto cR
ao:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	X = base.I32_wrap_i64(hU)
	oO = base.B2i32(X != 33)
	if X != 33 {
		goto c0
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = yO
	Fn1896(m, b+7200, b+3968)
	a = m.M
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = yQ
	oP = Fn3786(m, b+3952, 26712, 6)
	a = m.M
	de = base.F64_convert_i32_s(oP)
c1:
	hV = hU & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = de
	if base.F64_eq(de, float64(0)) != 0 {
		goto d
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	cr = base.I32_wrap_i64(hW)
	if cr != 33 {
		goto c2
	}
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = yS
	Fn1896(m, b+7184, b+3936)
	a = m.M
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = yU
	oQ = Fn3786(m, b+3920, 26712, 6)
	a = m.M
	df = base.F64_convert_i32_s(oQ)
c3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = df
	if base.F64_eq(df, float64(0)) != 0 {
		goto d
	}
	if hV != 7 {
		goto c4
	}
	GI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_trunc_sat_f64_u(GI) == 0 {
		goto d
	}
c4:
	if hW&4294967295 != 7 {
		goto c5
	}
	GJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(GJ) == 0 {
		goto d
	}
c5:
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = yW
	Fn359(m, b+8544, l2, b+3904)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = yY
	Fn359(m, b+10704, l2, b+3888)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if hX != 1 {
		goto c6
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if yZ != 1 {
		goto d
	}
	GK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if base.F64_ne(j5, GK) != 0 {
		goto d
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = y5
	Fn359(m, b+10688, l2, b+3840)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.I64_extend_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dg
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	if hY != 1 {
		goto c7
	}
	if bi != 1 {
		goto h
	}
	GM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if base.F64_ne(GM, dg) != 0 {
		goto h
	}
au:
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = zb
	Fn3806(m, b+10704, b+3792, 86568, 1327688)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hZ
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = zd
	Fn3806(m, b+10704, b+3776, 86568, 1327760)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = h2
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = zf
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = h1
	oY = Fn3804(m, b+3760, b+3744)
	a = m.M
	if oY == 0 {
		goto b
	}
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = zh
	Fn3806(m, b+10704, b+3728, 87736, 1327832)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h3
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = zj
	Fn3806(m, b+10704, b+3712, 87736, 1327904)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = h6
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = zl
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h5
	o1 = Fn3804(m, b+3696, b+3680)
	a = m.M
	if o1 == 0 {
		goto b
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = zn
	Fn3806(m, b+10704, b+3664, 86568, 1327976)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = zp
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if o3 == 6 {
		goto c8
	}
	o4 = 0
	eK = Fn3674(m, o4, 6)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, _consts[63]))
	eL = eK + o5
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(eL))) = b4 + 231
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(eK)
c8:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = t
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = zr
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = t
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = zt
	Fn355(m, b+10704, b+3648, l2, b+3632, b+3616, b+3600)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cW
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = zu
	if 1 < uint64(cW+-1) {
		goto c9
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	j7 = float64(0)
	if base.F64_gt(j6, j7)|base.F64_lt(j6, j7) != 1 {
		goto O
	}
av:
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zy
	h7 = 4684815086546583552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = h7
	h8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = h8
	zz = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = zA
	Fn2106(m, b+10704, b+3568, b+3552)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h9
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = zB
	if h9 != 1 {
		goto aw
	}
	if n != 1 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 1
	GO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	GP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(GO, GP)
da:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if cs < 6 {
		goto P
	}
	GQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.B2i32(cs == 7)&base.B2i32(base.I32_trunc_sat_f64_u(GQ) == 0) != 0 {
		goto P
	}
	if cs|128 == 195 {
		goto P
	}
	ia = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = ia
	ib = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = ib
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = zJ
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ib
	Fn1765(m, b+10704, b+3504, b+3488)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = zL
db:
	ic = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = ic
	id = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = id
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = zP
	Fn1710(m, b+10704, b+3472, b+3456)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ie
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = zQ
	ct = base.I32_wrap_i64(ie)
	if ct < 6 {
		goto Q
	}
	GR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.B2i32(ct == 7)&base.B2i32(base.I32_trunc_sat_f64_u(GR) == 0) != 0 {
		goto Q
	}
	if ct|128 == 195 {
		goto Q
	}
	ig = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = ig
	ih = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = ih
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = zS
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ih
	Fn1765(m, b+10704, b+3440, b+3424)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = zU
dc:
	ii = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = ii
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = zY
	ij = 4684814536790769664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ii
	Fn1710(m, b+8592, b+3408, b+3392)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if pe != 72 {
		goto dd
	}
	GS = *(*float64)(unsafe.Add(a, uint32(l7)))
	pf = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(GS))+12))
	if pf == 0 {
		goto de
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = z2
	Fn3806(m, b+10704, b+3168, 88560, 1328048)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ik
	ph = 2
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(eM<<1)+uint32(_consts[100]))))
	cu = eM * 12
	bj = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[101])))
	pi = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	if uint32(pi) <= uint32(bj) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[101]))) = bj + eN
	pj = *(*int32)(unsafe.Add(a, _consts[103]))
	pk = 72
	*(*uint8)(unsafe.Add(a, uint32(pj+int32(uint32(bj)>>4)))) = uint8(pk)
	Y = bj
dg:
	eO = 0
	pm = *(*int32)(unsafe.Add(a, _consts[63]))
	bk = pm + Y
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = eO
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = ph
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(bk))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	im = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = im
	j8 = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j8
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if im != 1 {
		goto ax
	}
	if in != 1 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = 1
	GT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = base.F64_add(j8, GT)
dh:
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = z8
	Fn3771(m, Y, 0, b+3120)
	a = m.M
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Aa
	Fn3771(m, Y, 1, b+3104)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(Y)
	po = 2
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eP<<1)+uint32(_consts[100]))))
	cv = eP * 12
	bl = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101])))
	pp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[102])))
	if uint32(pp) <= uint32(bl) {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101]))) = bl + eQ
	pq = *(*int32)(unsafe.Add(a, _consts[103]))
	pr = 72
	*(*uint8)(unsafe.Add(a, uint32(pq+int32(uint32(bl)>>4)))) = uint8(pr)
	Z = bl
dj:
	eR = 0
	pt = *(*int32)(unsafe.Add(a, _consts[63]))
	bm = pt + Z
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = po
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(bm))) = eR
	io = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = io
	j9 = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j9
	if io != 1 {
		goto ay
	}
	if in != 1 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = 1
	GU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = base.F64_add(j9, GU)
dk:
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Ag
	Fn3771(m, Z, 0, b+3056)
	a = m.M
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = Ai
	Fn3771(m, Z, 1, b+3040)
	a = m.M
	ip = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ip
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(Z)
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Am = *(*int64)(unsafe.Add(a, uint32(l7)))
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Ap
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = Am
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Al
	Fn2469(m, b+10704, b+3024, b+3008, b+2992, b+2976)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ar
dl:
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = AS
	goto k
cJ:
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = yM
	oM = Fn3800(m, b+4000, b+3984)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if oM < 1 {
		goto b
	}
	goto ao
c0:
	de = base.F64_convert_i32_u(base.B2i32(2 < uint32(X&-5)) & base.B2i32(X&-129 != 67))
	goto c1
d:
	if X != 33 {
		goto dm
	}
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Dk
	Fn1896(m, b+6816, b+1888)
	a = m.M
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Dm
	qJ = Fn3786(m, b+1872, 26696, 8)
	a = m.M
	dh = base.F64_convert_i32_s(qJ)
dn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dh
	if base.F64_eq(dh, float64(0)) != 0 {
		goto b
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	fj = base.I32_wrap_i64(iX)
	if fj != 33 {
		goto do
	}
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Do
	Fn1896(m, b+6800, b+1856)
	a = m.M
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Dq
	qK = Fn3786(m, b+1840, 26696, 8)
	a = m.M
	di = base.F64_convert_i32_s(qK)
dp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = di
	if base.F64_eq(di, float64(0)) != 0 {
		goto b
	}
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Ds
	Fn3806(m, b+10704, b+1824, 368, 1328336)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iY
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Du
	Fn3806(m, b+10704, b+1808, 368, 1328408)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c4
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Dv
	ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if i0 != 1 {
		goto dq
	}
	if c4 != 1 {
		goto b
	}
	if base.F64_ne(ko, kp) != 0 {
		goto b
	}
az:
	if hV != 72 {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	G8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	qO = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(G8))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(qO)
ds:
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = DF
	if iX&4294967295 != 72 {
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	G9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	qQ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(G9))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(qQ)
du:
	kq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if i2 != 1 {
		goto dv
	}
	if i1 != 1 {
		goto b
	}
	if base.F64_ne(kq, kr) != 0 {
		goto b
	}
aA:
	i3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i3
	i4 = 4679853540326244352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i3
	Fn1927(m, b+6784, b+1696)
	a = m.M
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	if 1 < uint64(i5+-1) {
		goto dw
	}
	ks = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	kt = float64(0)
	if base.F64_gt(ks, kt)|base.F64_lt(ks, kt) == 1 {
		goto aB
	}
aC:
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = DX
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = DZ
	Fn2475(m, b+10704, b+1600, b+1584)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = D1
dx:
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = D3
	i8 = 4679853540326244352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i8
	i9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i9
	Fn1927(m, b+6768, b+1568)
	a = m.M
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	if 1 < uint64(ja+-1) {
		goto dy
	}
	ku = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	kv = float64(0)
	if base.F64_gt(ku, kv)|base.F64_lt(ku, kv) == 1 {
		goto aD
	}
aE:
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Ef
	Fn2475(m, b+10704, b+1472, b+1456)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Eh
dz:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c9
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Ei
	kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if jd != 1 {
		goto dA
	}
	if c9 != 1 {
		goto b
	}
	if base.F64_ne(kw, kx) != 0 {
		goto b
	}
aF:
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Eo
	Fn3806(m, b+10704, b+1408, 368, 1328624)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = je
	cD = 0
	q3 = Fn3786(m, b+1392, cD, cD)
	a = m.M
	if q3 == cD {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4684821408738443264
dC:
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = EE
	bK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bK
	if bK == 0 {
		goto aG
	}
	Hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	fq = base.I32_trunc_sat_f64_u(Hb)
	if bK != 7 {
		goto dD
	}
	if fq == 0 {
		goto aG
	}
dD:
	q7 = 2
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fr<<1)+uint32(_consts[100]))))
	cF = fr * 12
	bB = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[101])))
	q8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[102])))
	if uint32(q8) <= uint32(bB) {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[101]))) = bB + fs
	q9 = *(*int32)(unsafe.Add(a, _consts[103]))
	ra = 72
	*(*uint8)(unsafe.Add(a, uint32(q9+int32(uint32(bB)>>4)))) = uint8(ra)
	af = bB
dF:
	ft = 0
	rc = *(*int32)(unsafe.Add(a, _consts[63]))
	bC = rc + af
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = q7
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = af + 16
	*(*int32)(unsafe.Add(a, uint32(bC))) = ft
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	ky = *(*float64)(unsafe.Add(a, uint32(d)+2952))
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2960)))
	jm = 4684815086546583552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ky
	jn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jm
	EF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = EG
	Fn2106(m, b+10704, b+1296, b+1280)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jo
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = EH
	if jl != 1 {
		goto aH
	}
	if jo != 1 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 1
	Hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_add(ky, Hc)
	fu = 1
dG:
	if fu == 0 {
		goto aI
	}
	if n != 1 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = 1
	Hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	He = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = base.F64_add(Hd, He)
dH:
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ES
	Fn3771(m, af, 0, b+1200)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if cG < 6 {
		goto R
	}
	Hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.B2i32(cG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Hf) == 0) != 0 {
		goto R
	}
	if cG|128 == 195 {
		goto R
	}
	jq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = jq
	jr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = jr
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = EU
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jr
	Fn1765(m, b+10704, b+1184, b+1168)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = EW
dI:
	js = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = js
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = E0
	jt = 4685313989947686912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = js
	Fn1710(m, b+6688, b+1152, b+1136)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = E2
	Fn3771(m, af, 1, b+1120)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(af)
	if base.I32_wrap_i64(bK) != 72 {
		goto dJ
	}
	ri = *(*int32)(unsafe.Add(a, uint32(e+fq)+12))
	if ri == 0 {
		goto dK
	}
	E3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = E4
	E5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E6
	Fn3806(m, b+10704, b+1040, 88560, 1328768)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	Hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Hg
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ju
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	E9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Fb
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = E9
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E8
	Fn2464(m, b+10704, b+1024, b+1008, b+992)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Fd
dL:
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Fm
	i = g
	goto c
c2:
	df = base.F64_convert_i32_u(base.B2i32(2 < uint32(cr&-5)) & base.B2i32(cr&-129 != 67))
	goto c3
c6:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	eI = base.I32_wrap_i64(hX)
	if eI&-129 != 67 {
		goto dM
	}
	if eH&-129 == 67 {
		goto dN
	}
dM:
	if eI != eH {
		goto d
	}
	GL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if base.I32_trunc_sat_f64_u(j5) == base.I32_trunc_sat_f64_u(GL) {
		goto at
	}
	goto d
dN:
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = y3
	oT = Fn3787(m, b+3872, b+3856)
	a = m.M
	if oT == 0 {
		goto d
	}
	goto at
h:
	iy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iy
	iz = 4679905767128563712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iy
	Fn1927(m, b+6960, b+2768)
	a = m.M
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	if 1 < uint64(iA+-1) {
		goto dO
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	kf = float64(0)
	if base.F64_gt(ke, kf)|base.F64_lt(ke, kf) == 1 {
		goto aJ
	}
aK:
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = By
	Fn2475(m, b+10704, b+2672, b+2656)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = BA
dP:
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = BC
	iD = 4679905767128563712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iD
	iE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iE
	Fn1927(m, b+6944, b+2640)
	a = m.M
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	if 1 < uint64(iF+-1) {
		goto dQ
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	kh = float64(0)
	if base.F64_gt(kg, kh)|base.F64_lt(kg, kh) == 1 {
		goto aL
	}
aM:
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = BO
	Fn2475(m, b+10704, b+2544, b+2528)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = BQ
dR:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = iJ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = BS
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iI
	qc = Fn3804(m, b+2512, b+2496)
	a = m.M
	if qc == 0 {
		goto b
	}
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = BU
	qd = Fn3786(m, b+2480, 88832, 15)
	a = m.M
	if qd != 0 {
		goto dS
	}
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = BW
	qe = Fn3786(m, b+2464, 176672, 14)
	a = m.M
	if qe == 0 {
		goto b
	}
dS:
	qf = 2
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e8<<1)+uint32(_consts[100]))))
	cB = e8 * 12
	bx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	qg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[102])))
	if uint32(qg) <= uint32(bx) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101]))) = bx + e9
	qh = *(*int32)(unsafe.Add(a, _consts[103]))
	qi = 72
	*(*uint8)(unsafe.Add(a, uint32(qh+int32(uint32(bx)>>4)))) = uint8(qi)
	z = bx
dU:
	fa = 0
	qk = *(*int32)(unsafe.Add(a, _consts[63]))
	by = qk + z
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = fa
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = qf
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(by))) = fa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	ki = *(*float64)(unsafe.Add(a, uint32(d)+2952))
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2960)))
	iL = 4684815086546583552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ki
	iM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iL
	BX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = BY
	Fn2106(m, b+10704, b+2448, b+2432)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iN
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = BZ
	if iK != 1 {
		goto aN
	}
	if iN != 1 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	G1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_add(ki, G1)
	fb = 1
dV:
	if fb == 0 {
		goto aO
	}
	if n != 1 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = 1
	G2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	G3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = base.F64_add(G2, G3)
dW:
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Ca
	Fn3771(m, z, 0, b+2352)
	a = m.M
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Cc
	qo = Fn3786(m, b+2336, 176672, 14)
	a = m.M
	if qo != 0 {
		goto dX
	}
	kj = float64(0)
dY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kj
	iP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iP
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Cd
	Fn3771(m, z, 1, b+2320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(z)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bH
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	qp = base.B2i32(c1 != bH)
	if c1 != bH {
		goto dZ
	}
	G4 = *(*float64)(unsafe.Add(a, uint32(l7)))
	fc = e + base.I32_trunc_sat_f64_u(G4)
	qq = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	if qq == 0 {
		goto d0
	}
	Ce = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Ch
	Fn3806(m, b+10704, b+2224, 88560, 1328264)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c2
	Ci = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Cl
	Fn2464(m, b+10704, b+2208, b+2192, b+2176)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Cn
d1:
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	qx = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(qx)
d2:
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if CQ != 1 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	G6 = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_add(G6, float64(1))
d4:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if qC == 6 {
		goto d5
	}
	qD = 0
	fg = Fn3674(m, qD, 6)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, _consts[63]))
	fh = fg + qE
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(fh))) = b4 + 420
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(fg)
d5:
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = CW
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = u
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = CY
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = u
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = C4
	Fn360(m, b+6880, b+2080, l2, b+2064, b+2048, b+2032, b+2016, b+2000, b+1984)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	if 1 < uint64(iU+-1) {
		goto d6
	}
	kk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	kl = float64(0)
	if base.F64_gt(kk, kl)|base.F64_lt(kk, kl) == 1 {
		goto aP
	}
aQ:
	iV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = iV
	iW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iV
	i = g
	goto c
c7:
	eJ = base.I32_wrap_i64(hY)
	if eJ&-129 != 67 {
		goto d7
	}
	if bi&127 == 67 {
		goto d8
	}
d7:
	if eJ != bi {
		goto h
	}
	GN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if base.I32_trunc_sat_f64_u(GN) == base.I32_trunc_sat_f64_u(dg) {
		goto au
	}
	goto h
d8:
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = y9
	oV = Fn3787(m, b+3824, b+3808)
	a = m.M
	if oV == 0 {
		goto h
	}
	goto au
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4684813987034955776
	goto av
c9:
	if cW == 0 {
		goto O
	}
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = zw
	o7 = Fn3680(m, b+3584)
	a = m.M
	if o7 != 0 {
		goto av
	}
	goto O
aw:
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = zF
	Fn1974(m, b+10704, b+3536, b+3520)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = zH
	goto da
P:
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = zN
	goto db
Q:
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = zW
	goto dc
dd:
	AT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = AW
	Fn3806(m, b+10704, b+3376, 88560, 1685744)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = AX
	GX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = GX
	pP = 2
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2<<1)+uint32(_consts[100]))))
	cz = e2 * 12
	bt = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[101])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[102])))
	if uint32(pQ) <= uint32(bt) {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[101]))) = bt + e3
	pR = *(*int32)(unsafe.Add(a, _consts[103]))
	pS = 72
	*(*uint8)(unsafe.Add(a, uint32(pR+int32(uint32(bt)>>4)))) = uint8(pS)
	ad = bt
ea:
	e4 = 0
	pU = *(*int32)(unsafe.Add(a, _consts[63]))
	bu = pU + ad
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = pP
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(bu))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f
	iu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = iu
	kc = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = kc
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if iu != 1 {
		goto aR
	}
	if iv != 1 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = 1
	GY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = base.F64_add(kc, GY)
eb:
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = A3
	Fn3771(m, ad, 0, b+3328)
	a = m.M
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = A5
	Fn3771(m, ad, 1, b+3312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(ad)
	pW = 2
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e5<<1)+uint32(_consts[100]))))
	cA = e5 * 12
	bv = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[101])))
	pX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[102])))
	if uint32(pX) <= uint32(bv) {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[101]))) = bv + e6
	pY = *(*int32)(unsafe.Add(a, _consts[103]))
	pZ = 72
	*(*uint8)(unsafe.Add(a, uint32(pY+int32(uint32(bv)>>4)))) = uint8(pZ)
	ae = bv
ed:
	e7 = 0
	p1 = *(*int32)(unsafe.Add(a, _consts[63]))
	bw = p1 + ae
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = e7
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = pW
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ae + 16
	*(*int32)(unsafe.Add(a, uint32(bw))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = iw
	kd = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = kd
	if iw != 1 {
		goto aS
	}
	if iv != 1 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = 1
	GZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = base.F64_add(kd, GZ)
ee:
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Bb
	Fn3771(m, ae, 0, b+3264)
	a = m.M
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Bd
	Fn3771(m, ae, 1, b+3248)
	a = m.M
	ix = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ix
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(ae)
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Bh = *(*int64)(unsafe.Add(a, uint32(l7)))
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Bh
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Bg
	Fn2469(m, b+10704, b+3232, b+3216, b+3200, b+3184)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Bm
	goto k
de:
	pw = 2
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(eS<<1)+uint32(_consts[100]))))
	cw = eS * 12
	bn = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[101])))
	px = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[102])))
	if uint32(px) <= uint32(bn) {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[101]))) = bn + eT
	py = *(*int32)(unsafe.Add(a, _consts[103]))
	pz = 72
	*(*uint8)(unsafe.Add(a, uint32(py+int32(uint32(bn)>>4)))) = uint8(pz)
	aa = bn
eg:
	eU = 0
	pB = *(*int32)(unsafe.Add(a, _consts[63]))
	bo = pB + aa
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = pw
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(bo))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	iq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iq
	ka = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ka
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if iq != 1 {
		goto aT
	}
	if ir != 1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = 1
	GV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = base.F64_add(ka, GV)
eh:
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Ax
	Fn3771(m, aa, 0, b+2928)
	a = m.M
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Az
	Fn3771(m, aa, 1, b+2912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(aa)
	pD = 2
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(eV<<1)+uint32(_consts[100]))))
	cx = eV * 12
	bp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101])))
	pE = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	if uint32(pE) <= uint32(bp) {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101]))) = bp + eW
	pF = *(*int32)(unsafe.Add(a, _consts[103]))
	pG = 72
	*(*uint8)(unsafe.Add(a, uint32(pF+int32(uint32(bp)>>4)))) = uint8(pG)
	ab = bp
ej:
	eX = 0
	pI = *(*int32)(unsafe.Add(a, _consts[63]))
	bq = pI + ab
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = pD
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ab + 16
	*(*int32)(unsafe.Add(a, uint32(bq))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	is = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = is
	kb = *(*float64)(unsafe.Add(a, uint32(d)+2936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = kb
	if is != 1 {
		goto aU
	}
	if ir != 1 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = 1
	GW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = base.F64_add(kb, GW)
ek:
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = AF
	Fn3771(m, ab, 0, b+2864)
	a = m.M
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = AH
	eY = 1
	Fn3771(m, ab, eY, b+2848)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(ab)
	eZ = 72
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(eY)%32))+uint32(_consts[100]))))
	cy = k * 12
	br = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[101])))
	pK = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[102])))
	if uint32(pK) <= uint32(br) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[101]))) = br + e0
	pL = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(pL+int32(uint32(br)>>4)))) = uint8(eZ)
	ac = br
em:
	bs = e + ac
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ac + 16
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = e1
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = AJ
	Fn3768(m, ac, e1, b+2832)
	a = m.M
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = AL
	Fn3768(m, ac, 1, b+2816)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs))) = 2
	it = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = it
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = base.F64_convert_i32_u(ac)
	AM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	AN = *(*int64)(unsafe.Add(a, uint32(l7)))
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = AO
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = AN
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = AM
	Fn1774(m, b+10704, b+2800, b+2784)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = AQ
	goto dl
df:
	pl = Fn3696(m, eN, 72)
	a = m.M
	Y = pl
	goto dg
ax:
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = z6
	Fn1974(m, b+7072, b+3152, b+3136)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto dh
di:
	ps = Fn3696(m, eQ, 72)
	a = m.M
	Z = ps
	goto dj
ay:
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Ae
	Fn1974(m, b+7056, b+3088, b+3072)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto dk
ef:
	pA = Fn3696(m, eT, 72)
	a = m.M
	aa = pA
	goto eg
aT:
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = As
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Av
	Fn1974(m, b+7040, b+2960, b+2944)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto eh
ei:
	pH = Fn3696(m, eW, 72)
	a = m.M
	ab = pH
	goto ej
aU:
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = AD
	Fn1974(m, b+7024, b+2896, b+2880)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	goto ek
el:
	pM = Fn3696(m, e0, eZ)
	a = m.M
	ac = pM
	goto em
d9:
	pT = Fn3696(m, e3, 72)
	a = m.M
	ad = pT
	goto ea
aR:
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = A1
	Fn1974(m, b+6992, b+3360, b+3344)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	goto eb
ec:
	p0 = Fn3696(m, e6, 72)
	a = m.M
	ae = p0
	goto ed
aS:
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = A9
	Fn1974(m, b+6976, b+3296, b+3280)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	goto ee
aJ:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iB
	Fn3806(m, b+10704, b+2736, 84024, 1328120)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cX
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Bs
	Fn2464(m, b+10704, b+2720, b+2704, b+2688)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Bu
	goto dP
dO:
	if iA == 0 {
		goto aK
	}
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Bo
	p4 = Fn3680(m, b+2752)
	a = m.M
	if p4 == 0 {
		goto aK
	}
	goto aJ
aL:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iG
	Fn3806(m, b+10704, b+2608, 84024, 1328192)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cZ
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = BI
	Fn2464(m, b+10704, b+2592, b+2576, b+2560)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = BK
	goto dR
dQ:
	if iF == 0 {
		goto aM
	}
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = BE
	p8 = Fn3680(m, b+2624)
	a = m.M
	if p8 == 0 {
		goto aM
	}
	goto aL
dT:
	qj = Fn3696(m, e9, 72)
	a = m.M
	z = qj
	goto dU
aN:
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = B3
	Fn1974(m, b+10704, b+2416, b+2400)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iO
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = B4
	fb = base.B2i32(iO == 1)
	goto dV
aO:
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = B8
	Fn1974(m, b+6928, b+2384, b+2368)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto dW
dX:
	kj = float64(47872)
	goto dY
dZ:
	Cx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = CA
	Fn3806(m, b+10704, b+2304, 88560, 1685816)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	G5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = G5
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iR
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	CD = *(*int64)(unsafe.Add(a, uint32(l7)))
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = CF
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = CD
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = CC
	Fn2464(m, b+10704, b+2288, b+2272, b+2256)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = CJ
	Fn2465(m, b+10704, b+2240)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CL
	goto d2
d0:
	fd = 72
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[100]))))
	cC = k * 12
	bz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[101])))
	qt = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[102])))
	if uint32(qt) <= uint32(bz) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[101]))) = bz + fe
	qu = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(qu+int32(uint32(bz)>>4)))) = uint8(fd)
	ao = bz
eo:
	bA = e + ao
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ao + 16
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = ff
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = Cp
	Fn3768(m, ao, ff, b+2160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	iQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = iQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = base.F64_convert_i32_u(ao)
	Cq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Cr = *(*int64)(unsafe.Add(a, uint32(l7)))
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = Cs
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = Cr
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Cq
	Fn1774(m, b+10704, b+2144, b+2128)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Cu
	goto d1
en:
	qv = Fn3696(m, fe, fd)
	a = m.M
	ao = qv
	goto eo
d3:
	iS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = iS
	iT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = iT
	CR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	CS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = CS
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = CR
	Fn1974(m, b+10704, b+2112, b+2096)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = CU
	goto d4
aP:
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = C8
	if c1 != bH {
		goto ep
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	G7 = *(*float64)(unsafe.Add(a, uint32(l7)))
	qH = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(G7))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(qH)
eq:
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Dg
	fi = Fn3804(m, b+1936, b+1920)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_s(fi)
	if fi == 0 {
		goto er
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = bI
	bJ = 4685311241168617472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bI
	Fn3771(m, z, 1, b+1904)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bI
er:
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Di
	i = g
	goto c
d6:
	if iU == 0 {
		goto aQ
	}
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = C6
	qG = Fn3680(m, b+1968)
	a = m.M
	if qG == 0 {
		goto aQ
	}
	goto aP
ep:
	C9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Da
	Fn2465(m, b+10704, b+1952)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Dc
	goto eq
dm:
	if X == 6 {
		goto es
	}
	km = float64(0)
et:
	dh = km
	goto dn
es:
	km = float64(1)
	goto et
do:
	if fj == 6 {
		goto eu
	}
	kn = float64(0)
ev:
	di = kn
	goto dp
eu:
	kn = float64(1)
	goto ev
dq:
	fk = base.I32_wrap_i64(c4)
	fl = base.I32_wrap_i64(i0)
	if fl&-129 != 67 {
		goto ew
	}
	if fk&-129 == 67 {
		goto ex
	}
ew:
	if fl != fk {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ko) != base.I32_trunc_sat_f64_u(kp) {
		goto b
	}
	goto az
ex:
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Dz
	qN = Fn3787(m, b+1792, b+1776)
	a = m.M
	if qN == 0 {
		goto b
	}
	goto az
dr:
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = DB
	Fn2465(m, b+10704, b+1760)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = DD
	goto ds
dt:
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = DH
	Fn2465(m, b+10704, b+1744)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = DJ
	goto du
dv:
	fm = base.I32_wrap_i64(i1)
	fn = base.I32_wrap_i64(i2)
	if fn&-129 != 67 {
		goto ey
	}
	if fm&-129 == 67 {
		goto ez
	}
ey:
	if fn != fm {
		goto b
	}
	if base.I32_trunc_sat_f64_u(kq) != base.I32_trunc_sat_f64_u(kr) {
		goto b
	}
	goto aA
ez:
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = DN
	qS = Fn3787(m, b+1728, b+1712)
	a = m.M
	if qS == 0 {
		goto b
	}
	goto aA
aB:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i6
	Fn3806(m, b+10704, b+1664, 84024, 1328480)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c5
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = DT
	Fn2464(m, b+10704, b+1648, b+1632, b+1616)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = DV
	goto dx
dw:
	if i5 == 0 {
		goto aC
	}
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = DP
	qT = Fn3680(m, b+1680)
	a = m.M
	if qT == 0 {
		goto aC
	}
	goto aB
aD:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jb
	Fn3806(m, b+10704, b+1536, 84024, 1328552)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c7
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = D9
	Fn2464(m, b+10704, b+1520, b+1504, b+1488)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Eb
	goto dz
dy:
	if ja == 0 {
		goto aE
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = D5
	qX = Fn3680(m, b+1552)
	a = m.M
	if qX == 0 {
		goto aE
	}
	goto aD
dA:
	fo = base.I32_wrap_i64(c9)
	fp = base.I32_wrap_i64(jd)
	if fp&-129 != 67 {
		goto eA
	}
	if fo&-129 == 67 {
		goto eB
	}
eA:
	if fp != fo {
		goto b
	}
	if base.I32_trunc_sat_f64_u(kw) != base.I32_trunc_sat_f64_u(kx) {
		goto b
	}
	goto aF
eB:
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Em
	q1 = Fn3787(m, b+1440, b+1424)
	a = m.M
	if q1 == 0 {
		goto b
	}
	goto aF
dB:
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Eq
	Fn3806(m, b+10704, b+1376, 368, 1328696)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jg
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Er
	cE = base.I32_wrap_i64(jg)
	if cE < 6 {
		goto S
	}
	Ha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.B2i32(cE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Ha) == 0) != 0 {
		goto S
	}
	if cE|128 == 195 {
		goto S
	}
	jh = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = jh
	ji = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = ji
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Et
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ji
	Fn1765(m, b+10704, b+1360, b+1344)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ev
eC:
	jj = 4684821958494257152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = jj
	jk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = jk
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Ez
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jk
	Fn1710(m, b+10704, b+1328, b+1312)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = EB
	goto dC
S:
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ex
	goto eC
aG:
	Fn3694(m, 42, 87936)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	rb = Fn3696(m, fs, 72)
	a = m.M
	af = rb
	goto dF
aH:
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = EL
	Fn1974(m, b+10704, b+1264, b+1248)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jp
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = EM
	fu = base.B2i32(jp == 1)
	goto dG
aI:
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = EQ
	Fn1974(m, b+6720, b+1232, b+1216)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	goto dH
R:
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = EY
	goto dI
dJ:
	Fn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Fq
	Fn3806(m, b+8288, b+1104, 88560, 1685888)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jw
	Fr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Fs = *(*int64)(unsafe.Add(a, uint32(l7)))
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Fu
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Fs
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Fr
	Fn2464(m, b+10704, b+1088, b+1072, b+1056)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Fw
	i = g
	goto c
dK:
	fv = 72
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[100]))))
	cH = k * 12
	bD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[101])))
	rl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[102])))
	if uint32(rl) <= uint32(bD) {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[101]))) = bD + fw
	rm = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(rm+int32(uint32(bD)>>4)))) = uint8(fv)
	ap = bD
eE:
	bE = e + ap
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = ap + 16
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Ff
	Fn3768(m, ap, fx, b+976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE))) = 1
	jv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = jv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = base.F64_convert_i32_u(ap)
	Fg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	Fh = *(*int64)(unsafe.Add(a, uint32(l7)))
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Fi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Fh
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Fg
	Fn1774(m, b+10704, b+960, b+944)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Fk
	goto dL
eD:
	rn = Fn3696(m, fw, fv)
	a = m.M
	ap = rn
	goto eE
a7:
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F4
	goto a9
}
func Fn998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var kG, b, kH, kI, bU, dN, dO, kJ, kK, kL, dP, kM, kN, dQ, kO, kP int32
	var kQ, dR, kR, dS, u, at, dT, aY, kS, kT, kU, kV, kW, kX, aZ, kY int32
	var dU, kZ, k0, k1, k2, k3, k4, dV, bV, bW, dW, a0, k5, dX, bX, bY int32
	var bZ, b0, v, w, b1, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, i, dY, dZ, lo, b2, lp, d0, d1, d2 int32
	var B, lq, lr, ls, lt, lu, lv, lw, lx, d3, d4, d5, g, d6, au, d7 int32
	var a1, ly, lz, lA, lB, lC, lD, a2, lE, lF, lG, lH, lI, lJ, lK, d8 int32
	var b3, b4, b5, lL, d9, b6, b7, av, lM, lN, lO, b8, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, lY, lZ, l5, b9, ea, C, eb, ca, l6, l7, l8 int32
	var l9, ma, mb, mc, md, ec, ed, cb, a3, me, mf, mg, mh, an, mi, ee int32
	var a4, ef, eg, a5, eh, a6, mj, mk, ml, mm, mn, ei, D, mo, mp, mq int32
	var mr, ms, mt, mu, mv, mw, ej, a7, mx, my, mz, a8, mA, ek, el, a9 int32
	var d, aw, em, ba, mB, mC, mD, mE, mF, mG, bb, mH, mI, mJ, mK, mL int32
	var mM, mN, cc, cd, bc, ce, mO, en, eo, cf, bd, o, mP, mQ, mR, cg int32
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, ep, eq, E, er, ch, m2 int32
	var m3, m4, m5, m6, m7, m8, ci, m9, cj, na, nb, nc, nd, j, es, et int32
	var ne, ck, nf, eu, ev, ew, F, ex, cl, ng, nh, ni, nj, nk, nl, nm int32
	var ey, ez, nn, cm, eA, G, eB, cn, no, np, nq, nr, ns, nt, nu, nv int32
	var eC, eD, co, be, nw, nx, ny, nz, ao, nA, eE, bf, eF, eG, bg, eH int32
	var bh, nB, nC, nD, nE, nF, eI, H, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, eJ, bi, nP, nQ, nR, bj, nS, eK, eL, eM, ax, eN, bk, nT, nU int32
	var nV, nW, nX, nY, bl, nZ, n0, n1, n2, n3, n4, n5, eO, cp, cq, cr int32
	var n6, eP, cs, ct, ay, n7, n8, n9, cu, oa, ob, oc, od, oe, of, cv int32
	var eQ, I, eR, cw, og, oh, oi, oj, ok, ol, om, on, eS, eT, cx, bm int32
	var oo, op, oq, or, ap, os, eU, bn, eV, eW, bo, eX, bp, ot, ou, ov int32
	var ow, ox, eY, J, oy, oz, oA, oB, oC, oD, oE, oF, oG, eZ, bq, oH int32
	var oI, oJ, br, oK, e0, e1, e2, oL, h, az, e3, bs, oM, oN, oO, oP int32
	var oQ, oR, bt, oS, oT, oU, oV, oW, oX, oY, cy, bu, cz, cA, oZ, e4 int32
	var cB, e5, x, bv, cC, o0, o1, o2, cD, o3, o4, o5, o6, o7, o8, o9 int32
	var cE, pa, cF, pb, pc, pd, pe, pf, k, e6, e7, pg, cG, ph, e8, e9 int32
	var fa, K, fb, cH, pi, pj, pk, pl, pm, pn, po, fc, fd, L, fe, cI int32
	var pp, pq, pr, ps, pt, pu, pv, pw, ff, fg, px, bw, py, cJ, pz, pA int32
	var pB, fh, fi, N, fj, cK, pC, pD, pE, pF, pG, pH, pI, pJ, cL, pK int32
	var pL, fk, pM, fl, bx, pN, pO, pP, by, pQ, fm, fn, O, fo, cM, pR int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, fp, fq, p2, p3, fr, p4 int32
	var cN, fs, ft, p5, fu, p6, cO, fv, fw, p7, fx, p8, cP, fy, fz, p9 int32
	var qa, fA, fB, qb, qc, fC, qd, cQ, fD, fE, qe, fF, qf, cR, fG, fH int32
	var qg, fI, qh, cS, fJ, fK, qi, fL, fM, qj, qk, fN, fO, aA, ql, f int32
	var aB, fP, bz, qm, qn, qo, qp, qq, qr, bA, qs, qt, qu, qv, qw, qx int32
	var qy, fQ, cT, cU, cV, qz, fR, cW, fS, bB, cX, cY, qA, qB, qC, cZ int32
	var qD, qE, qF, qG, qH, qI, qJ, qK, qL, c0, fT, qM, qN, qO, qP, qQ int32
	var qR, qS, qT, qU, fU, qV, fV, bC, qW, qX, qY, bD, qZ, fW, fX, fY int32
	var aC, fZ, bE, q0, q1, q2, q3, q4, q5, bF, q6, q7, q8, q9, ra, rb int32
	var rc, f0, bG, c1, c2, rd, f1, f2, c3, y, z, c4, re, rf, rg, rh int32
	var ri, rj, rk, rl, rm, c5, rn, ro, rp, rq, rr, rs, l, f3, f4, rt int32
	var c6, ru, f5, f6, f7, P, f8, c7, rv, rw, rx, ry, rz, rA, rB, rC int32
	var rD, rE, f9, ga, Q, gb, c8, rF, rG, rH, rI, rJ, rK, rL, gc, gd int32
	var rM, bH, rN, rO, rP, ge, rQ, rR, rS, rT int32
	var c, bI, rU, rV, rW, rX, c9, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int64
	var gf, gg, r7, r8, gh, gi, gj, r9, sa, gk, sb, gl, sc, sd, se, sf int64
	var R, gm, gn, sg, sh, si, sj, sk, sl, gp, sm, sn, so, sp, sq, sr int64
	var gq, ss, st, su, sv, sw, da, sx, sy, sz, sA, sB, sC, aD, gr, sD int64
	var sE, sF, sG, sH, sI, S, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS int64
	var sT, sU, sV, sW, sX, sY, sZ, s0, s1, gs, gt, s2, gu, s3, s4, s5 int64
	var s6, s7, s8, s9, ta, tb, tc, td, te, tf, gv, tg, gw, th, ti, tj int64
	var tk, T, gx, gy, tl, tm, tn, to, tp, tq, gz, tr, ts, tt, tu, tv int64
	var tw, tx, ty, gA, gB, tz, tA, tB, tC, db, tD, tE, tF, tG, tH, tI int64
	var gC, gD, tJ, tK, tL, tM, gE, tN, tO, tP, U, tQ, tR, tS, tT, tU int64
	var tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, gF, gG int64
	var t9, gH, ua, ub, uc, dc, ud, ue, uf, ug, uh, ui, gI, gJ, gK, uj int64
	var uk, ul, um, un, uo, up, uq, ur, us, ut, V, uu, uv, uw, ux, uy int64
	var uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, gL, gM, uM int64
	var gN, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1 int64
	var u2, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh int64
	var vi, vj, vk, vl, gO, vm, gP, vn, vo, vp, vq, W, gQ, gR, vr, vs int64
	var vt, vu, vv, vw, gS, vx, vy, vz, vA, vB, vC, vD, vE, gT, gU, vF int64
	var vG, vH, vI, dd, vJ, vK, gV, vL, vM, gW, X, vN, vO, vP, vQ, vR int64
	var vS, de, vT, vU, vV, vW, vX, vY, df, vZ, v0, v1, v2, v3, v4, gX int64
	var gY, v5, gZ, v6, v7, v8, v9, wa, aq, wb, wc, wd, we, aE, g0, wf int64
	var wg, wh, wi, wj, Y, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu int64
	var wv, ww, wx, wy, wz, wA, wB, g1, g2, wC, g3, wD, wE, wF, wG, wH int64
	var wI, wJ, g4, g5, wK, wL, wM, wN, wO, Z, wP, wQ, wR, wS, wT, wU int64
	var wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, g6, g7, w8 int64
	var g8, w9, xa, xb, xc, xd, dg, xe, xf, xg, xh, xi, xj, g9, ha, hb int64
	var xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, aa, xv, xw, xx, xy int64
	var xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, hc, hd int64
	var xN, he, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int64
	var x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh int64
	var yi, yj, yk, yl, ym, yn, yo, yp, yq, hf, hg, hh, yr, hi, ys, yt int64
	var yu, yv, ab, hj, hk, yw, yx, yy, yz, yA, yB, hl, yC, yD, yE, yF int64
	var yG, ac, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU int64
	var yV, yW, yX, yY, yZ, hm, hn, y0, ho, y1, y2, y3, y4, y5, dh, y6 int64
	var y7, y8, y9, za, zb, hp, hq, zc, zd, ze, zf, hr, zg, zh, zi, zj int64
	var zk, ad, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, zy int64
	var zz, zA, zB, zC, hs, ht, zD, hu, zE, zF, zG, zH, zI, zJ, zK, zL int64
	var zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1 int64
	var z2, z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, hv int64
	var hw, hx, Ah, Ai, Aj, Ak, Al, ae, hy, hz, Am, An, Ao, Ap, Aq, Ar int64
	var hA, As, At, Au, Av, Aw, Ax, aF, hB, Ay, Az, AA, AB, AC, af, AD int64
	var AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT int64
	var AU, AV, hC, hD, AW, hE, AX, AY, AZ, A0, A1, A2, p, A3, ag, A4 int64
	var A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk int64
	var Bl, Bm, hF, hG, Bn, hH, Bo, Bp, Bq, Br, Bs, bJ, hI, Bt, Bu, hJ int64
	var hK, Bv, Bw, Bx, By, di, Bz, BA, BB, hL, hM, BC, BD, BE, BF, BG int64
	var BH, hN, hO, BI, BJ, hP, BK, BL, BM, BN, BO, BP, BQ, ah, BR, BS int64
	var BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8 int64
	var B9, hQ, hR, Ca, hS, Cb, Cc, Cd, Ce, Cf, hT, Cg, Ch, hU, Ci, Cj int64
	var hV, dj, dk, hW, hX, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, hY, hZ, Cs int64
	var Ct, Cu, Cv, Cw, Cx, h0, h1, Cy, Cz, CA, CB, CC, CD, CE, CF, CG int64
	var CH, h2, h3, ai, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT int64
	var CU, CV, CW, CX, CY, CZ, h4, h5, C0, h6, C1, C2, C3, C4, C5, C6 int64
	var C7, C8, C9, h7, Da, Db, Dc, h8, Dd, De, h9, ia, Df, Dg, dl, dm int64
	var Dh, Di, ib, bK, ic, id, ie, ig, ih, ii, dn, ij, ik, il, im, do int64
	var in, io, ip, iq, ir, dp, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, is, it int64
	var Dr, dq, dr, Ds, Dt, iu, bL, iv, iw, ix, iy, iz, iA, ds, iB, iC int64
	var iD, iE, dt, iF, iG, iH, iI, iJ, du, Du, Dv, Dw, Dx, Dy, Dz, DA int64
	var DB, DC, DD, dv, DE, DF, bM, iK, DG, DH, DI, DJ, DK, DL, DM, DN int64
	var DO, DP, DQ, DR, DS, iL, DT, iM, DU, DV, DW, DX, aj, iN, iO, DY int64
	var DZ, D0, D1, D2, D3, iP, D4, D5, D6, D7, D8, D9, Ea, iQ, Eb, Ec int64
	var Ed, Ee, Ef, dw, Eg, Eh, iR, Ei, Ej, Ek, El, iS, Em, En, Eo, Ep int64
	var Eq, iT, iU, Er, Es, dx, Et, Eu, Ev, iV, Ew, Ex, iW, Ey, Ez, EA int64
	var EB, EC, dy, dz, iX, iY, ED, EE, EF, EG, EH, EI, EJ, EK, iZ, i0 int64
	var EL, EM, EN, EO, i1, dA, dB, i2, i3, EP, EQ, ER, ES, ET, EU, EV int64
	var EW, i4, i5, EX, EY, EZ, E0, E1, E2, i6, i7, E3, E4, E5, E6, E7 int64
	var E8, i8, i9, ja, E9, jb, Fa, Fb, Fc, Fd, ak, jc, jd, Fe, Ff, Fg int64
	var Fh, Fi, Fj, je, Fk, Fl, Fm, Fn, Fo, Fp, aG, jf, Fq, Fr, Fs, Ft int64
	var Fu, al, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI int64
	var FJ, FK, FL, FM, FN, jg, jh, FO, ji, FP, FQ, FR, FS, FT, FU, bN int64
	var FV, FW, FX, FY, jj, FZ, F0, F1, F2, F3, bO, jk, F4, F5, F6, am int64
	var F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm int64
	var Gn, Go, Gp, jl, jm, Gq, jn, Gr, Gs, Gt, Gu, Gv, jo, Gw, Gx, Gy int64
	var Gz, dC, GA, GB, GC, GD, GE, GF, GG, GH, GI, jp, jq, n, jr, js int64
	var GJ, GK int64
	var GL, jt, ju, jv, GM, dD, jw, jx, dE, jy, GN, GO, GP, jz, jA, GQ float64
	var GR, jB, jC, GS, GT, jD, GU, aH, GV, jE, bP, jF, jG, dF, jH, jI float64
	var jJ, jK, aI, jL, jM, GW, GX, ar, GY, GZ, aJ, G1, jN, bQ, G2, jO float64
	var dG, jP, jQ, dH, jR, jS, jT, aK, G3, G4, G5, G6, jU, G7, aL, G8 float64
	var jV, jW, jX, aM, jY, jZ, G9, Ha, as, Hb, Hc, aN, Hd, j0, He, j1 float64
	var dI, j2, j3, j4, aO, j5, j6, Hf, Hg, A, Hh, aP, Hi, j7, Hj, j8 float64
	var bR, j9, ka, Hk, Hl, Hm, kb, Hn, Ho, aQ, Hp, Hq, e, aR, Hr, kc float64
	var kd, ke, kf, kg, kh, Hs, Ht, aS, Hu, ki, kj, kk, kl, Hv, aT, Hw float64
	var km, kn, Hx, q, r, Hy, Hz, s, t, dJ, HA, ko, bS, aU, HB, kp float64
	var dK, kq, kr, aV, HC, dL, ks, dM, kt, HD, HE, ku, kv, HF, HG, HH float64
	var kw, kx, ky, kz, HI, HJ, HK, kA, HL, HM, aW, HN, HO, bT, HP, kB float64
	var kC, aX, HQ, kD, kE, kF float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kU, k1, lA, lH, mj, mD, mK, nB, nV, n2, ot, oO, oV, qo, qv, q2
	_ = q9
	kG = m.G0
	b = kG - 8192
	m.G0 = b
	if 33030144 <= uint32(b+6128) {
		goto bk
	}
	kH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kH-(b+6128)) < 131073 {
		goto bk
	}
	Fn1427(m, b+6128)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
bk:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bI == c {
		goto n
	}
	if bI != 7 {
		goto cD
	}
	GL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(GL) == 0 {
		goto n
	}
cD:
	bU = base.I32_wrap_i64(bI)
	if bU != 33 {
		goto cE
	}
	rU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = rV
	Fn1896(m, b+5776, b+4960)
	a = m.M
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = rX
	dN = Fn3786(m, b+4944, 26712, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 2
	if dN != 0 {
		goto cF
	}
	jt = float64(1)
cG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = jt
	if dN != 0 {
		goto n
	}
cH:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = n
	jr = 4684428333331513344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = jr
	js = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = js
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = js
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = n
	Fn1509(m, b+5760, b+4928, b+4912, b+4896, b+4880)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = GK
	Fn3692(m, b+4864)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = c9
	rY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = rY
	if 1 < uint64(c9+-1) {
		goto cI
	}
	ju = *(*float64)(unsafe.Add(a, uint32(l3)))
	jv = float64(0)
	if base.F64_gt(ju, jv)|base.F64_lt(ju, jv) == 1 {
		goto bl
	}
H:
	r3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = r4
	Fn3806(m, b+6112, b+4816, 99032, 1182032)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = r6
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if gf == 0 {
		goto bm
	}
	if gf != 7 {
		goto cJ
	}
	GM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(GM) == 0 {
		goto bm
	}
cJ:
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(gg+-1) {
		goto cK
	}
	dD = float64(0)
	jw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(jw, dD)|base.F64_lt(jw, dD) == 1 {
		goto bn
	}
	aU = dD
	aA = 0
o:
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = iL
	DT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = DT
	ql = 0
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	iM = iL & 4294967295
	if iM != 7 {
		bA = ql
		goto I
	}
	HB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	aB = base.I32_trunc_sat_f64_u(HB)
	fP = f + aB
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(fP)+6)))
	if bz == 0 {
		bA = aB
		goto I
	}
	DU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = DV
	qm = Fn1796(m, b+1376)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	if qm != 0 {
		bA = aB
		goto I
	}
	qo = 0
	qp = *(*int32)(unsafe.Add(a, _consts[63]))
	qq = *(*int32)(unsafe.Add(a, _consts[66]))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qp+qq+bz*24)+22)))
	if qr == 0 {
		goto cL
	}
	bA = aB
I:
	DW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = DX
	Fn1594(m, b+8176, b+1360)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	qt = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(kp))))
	fQ = bA
	dK = kp
	cT = aA
	cU = 65536
	cV = qt
cM:
	qz = *(*int32)(unsafe.Add(a, _consts[70]))
	if cV == 0 {
		fY = cT
		goto cN
	}
	fR = f + l1
	cW = f + base.I32_trunc_sat_f64_u(dK)
	fS = 0
	bB = fS
	cX = cT
	cY = fS
cO:
	if cU != 65536 {
		goto cP
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(qA) <= uint32(bB) {
		goto J
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if uint32(qB) <= uint32(bB) {
		goto J
	}
	qC = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aj = *(*int64)(unsafe.Add(a, uint32(f+(cY+qC))))
	if aj == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(aj) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aj
K:
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = DZ
cR:
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(f+fQ)+6)))
	if cU == qF {
		goto p
	}
	if iM != 7 {
		goto cS
	}
	qG = *(*int32)(unsafe.Add(a, _consts[70]))
	if qG == qz {
		goto p
	}
cS:
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = D3
	Fn1877(m, b+5184, b+1344, b+1328)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	if 1 < uint64(iP+-1) {
		goto cT
	}
	kq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	kr = float64(0)
	if base.F64_gt(kq, kr)|base.F64_lt(kq, kr) == 1 {
		goto p
	}
k:
	fW = cX + 12
	fX = bB + 1
	if cV != fX {
		bB = fX
		cX = fW
		cY = cY + 8
		goto cO
	}
	fY = fW
cN:
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = ja
	E9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = E9
	jb = ja & 4294967295
	if jb != 7 {
		bF = 0
		goto L
	}
	HH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	aC = base.I32_trunc_sat_f64_u(HH)
	fZ = f + aC
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(fZ)+6)))
	if bE == 0 {
		bF = aC
		goto L
	}
	Fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Fb
	q0 = Fn1796(m, b+816)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	if q0 != 0 {
		bF = aC
		goto L
	}
	q2 = 0
	q3 = *(*int32)(unsafe.Add(a, _consts[63]))
	q4 = *(*int32)(unsafe.Add(a, _consts[66]))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q3+q4+bE*24)+22)))
	if q5 == 0 {
		goto cU
	}
	bF = aC
L:
	Fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Fd
	Fn1594(m, b+8176, b+800)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	q7 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(kw))))
	kx = kw
	f0 = fY
	bG = 65536
	c1 = q7
	c2 = bF
cV:
	rd = *(*int32)(unsafe.Add(a, _consts[70]))
	if c1 == 0 {
		goto M
	}
	f1 = f + l1
	f2 = f + c2
	c3 = f + base.I32_trunc_sat_f64_u(kx)
	y = f0 + f + 9
	z = 0
	c4 = f
cW:
	if bG != 65536 {
		goto cX
	}
	re = *(*int32)(unsafe.Add(a, uint32(c3)))
	if uint32(re) <= uint32(z) {
		goto N
	}
	rf = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if uint32(rf) <= uint32(z) {
		goto N
	}
	rg = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	ak = *(*int64)(unsafe.Add(a, uint32(c4+rg)))
	if ak == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(ak) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ak
O:
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = Ff
cZ:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(f2)+6)))
	if bG == rj {
		goto q
	}
	if jb != 7 {
		goto c0
	}
	rk = *(*int32)(unsafe.Add(a, _consts[70]))
	if rk == rd {
		goto q
	}
c0:
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Fj
	Fn1877(m, b+5040, b+784, b+768)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	if 1 < uint64(je+-1) {
		goto c1
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	kz = float64(0)
	if base.F64_gt(ky, kz)|base.F64_lt(ky, kz) == 1 {
		goto q
	}
e:
	ge = z + 1
	if c1 != ge {
		y = y + 12
		z = ge
		c4 = c4 + 8
		goto cW
	}
M:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jq
	*(*int64)(unsafe.Add(a, uint32(l0))) = jq
	m.G0 = b + 8192
	return
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 2
	dO = base.B2i32(uint32(bU&-5) < 3) | base.B2i32(bU&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = base.F64_convert_i32_u(dO)
	if dO != 0 {
		goto cH
	}
	goto n
cF:
	jt = float64(0)
	goto cG
bl:
	r1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = r2
	Fn1868(m, b+8176, b+4832)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto H
cI:
	if c9 == 0 {
		goto H
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = r0
	kJ = Fn3680(m, b+4848)
	a = m.M
	if kJ == 0 {
		goto H
	}
	goto bl
c2:
	Fn3694(m, 42, 85048)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn3694(m, 42, 85048)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = gO
	vm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = vm
	gP = gO & 4294967295
	if gP != 7 {
		bb = 0
		goto P
	}
	G2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	aw = base.I32_trunc_sat_f64_u(G2)
	em = d + aw
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(em)+6)))
	if ba == 0 {
		bb = aw
		goto P
	}
	vn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = vo
	mB = Fn1796(m, b+4064)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if mB != 0 {
		bb = aw
		goto P
	}
	mD = 0
	mE = *(*int32)(unsafe.Add(a, _consts[63]))
	mF = *(*int32)(unsafe.Add(a, _consts[66]))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(mE+mF+ba*24)+22)))
	if mG == 0 {
		goto c4
	}
	bb = aw
P:
	vp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = vq
	Fn1594(m, b+8176, b+4048)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	jO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	mI = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jO))))
	dG = jO
	cc = a9
	cd = mI
	bc = 65536
	ce = bb
c5:
	mO = *(*int32)(unsafe.Add(a, _consts[70]))
	if cd == 0 {
		eM = cc
		goto c6
	}
	en = d + l1
	eo = d + ce
	cf = d + base.I32_trunc_sat_f64_u(dG)
	bd = cc
	o = 0
c7:
	if bc != 65536 {
		goto c8
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(mP) <= uint32(o) {
		goto Q
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if uint32(mQ) <= uint32(o) {
		goto Q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	W = *(*int64)(unsafe.Add(a, uint32(d+mR+o<<3)))
	if W == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(W) {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = W
R:
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = vs
da:
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+6)))
	if bc == mU {
		goto s
	}
	if gP != 7 {
		goto db
	}
	mV = *(*int32)(unsafe.Add(a, _consts[70]))
	if mV == mO {
		goto s
	}
db:
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = vw
	Fn1877(m, b+5632, b+4032, b+4016)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if 1 < uint64(gS+-1) {
		goto dc
	}
	jP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	jQ = float64(0)
	if base.F64_gt(jP, jQ)|base.F64_lt(jP, jQ) == 1 {
		goto s
	}
b:
	eK = bd + 12
	eL = o + 1
	if eL != cd {
		bd = eK
		o = eL
		goto c7
	}
	eM = eK
c6:
	Fn1511(m, b+8176, 2)
	a = m.M
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = hf
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = hh
	yr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = yr
	hi = hh & 4294967295
	if hi != 7 {
		bl = 0
		goto S
	}
	He = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	ax = base.I32_trunc_sat_f64_u(He)
	eN = d + ax
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(eN)+6)))
	if bk == 0 {
		bl = ax
		goto S
	}
	ys = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = yt
	nT = Fn1796(m, b+3152)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	if nT != 0 {
		bl = ax
		goto S
	}
	nV = 0
	nW = *(*int32)(unsafe.Add(a, _consts[63]))
	nX = *(*int32)(unsafe.Add(a, _consts[66]))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nW+nX+bk*24)+22)))
	if nY == 0 {
		goto dd
	}
	bl = ax
S:
	yu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = yv
	Fn1594(m, b+8176, b+3136)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	n0 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(j1))))
	eO = bl
	dI = j1
	cp = eM
	cq = n0
	cr = 65536
de:
	n6 = *(*int32)(unsafe.Add(a, _consts[70]))
	if cq == 0 {
		e2 = cp
		goto df
	}
	eP = d + l1
	cs = d + base.I32_trunc_sat_f64_u(dI)
	ct = cp
	ay = 0
dg:
	if cr != 65536 {
		goto dh
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if uint32(n7) <= uint32(ay) {
		goto T
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if uint32(n8) <= uint32(ay) {
		goto T
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(d+n9+ay<<3)))
	if ab == 0 {
		goto T
	}
	if 18444492273895866367 < uint64(ab) {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ab
U:
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = yx
dj:
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(d+eO)+6)))
	if cr == oc {
		goto t
	}
	if hi != 7 {
		goto dk
	}
	od = *(*int32)(unsafe.Add(a, _consts[70]))
	if od == n6 {
		goto t
	}
dk:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = yB
	Fn1877(m, b+5552, b+3120, b+3104)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	if 1 < uint64(hl+-1) {
		goto dl
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	j3 = float64(0)
	if base.F64_gt(j2, j3)|base.F64_lt(j2, j3) == 1 {
		goto t
	}
m:
	e0 = ct + 12
	e1 = ay + 1
	if e1 != cq {
		ct = e0
		ay = e1
		goto dg
	}
	e2 = e0
df:
	Fn1511(m, b+8176, 2)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = hv
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = hx
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = Ah
	oL = 0
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	if base.I32_wrap_i64(hx) != 7 {
		bt = oL
		goto V
	}
	Hj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	az = base.I32_trunc_sat_f64_u(Hj)
	e3 = h + az
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e3)+6)))
	if bs == 0 {
		bt = az
		goto V
	}
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Aj
	oM = Fn1796(m, b+2608)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if oM != 0 {
		bt = az
		goto V
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[63]))
	oQ = *(*int32)(unsafe.Add(a, _consts[66]))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(oP+oQ+bs*24)+22)))
	if oR == 0 {
		goto dm
	}
	bt = az
V:
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Al
	Fn1594(m, b+8176, b+2592)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	oT = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(j8))))
	bR = j8
	cy = e2
	bu = 65536
	cz = bt
	cA = oT
dn:
	oZ = *(*int32)(unsafe.Add(a, _consts[70]))
	if cA == 0 {
		aU = bR
		aA = cy
		goto o
	}
	e4 = h + cz
	cB = h + base.I32_trunc_sat_f64_u(bR)
	e5 = 0
	x = e5
	bv = cy
	cC = e5
do:
	if bu != 65536 {
		goto dp
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(o0) <= uint32(x) {
		goto W
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if uint32(o1) <= uint32(x) {
		goto W
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ae = *(*int64)(unsafe.Add(a, uint32(h+(cC+o2))))
	if ae == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(ae) {
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ae
X:
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = An
dr:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(e4)+6)))
	if bu == o5 {
		goto u
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	if o6 != 7 {
		goto ds
	}
	o7 = *(*int32)(unsafe.Add(a, _consts[70]))
	if o7 == oZ {
		goto u
	}
ds:
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Ar
	Fn1877(m, b+5504, b+2576, b+2560)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	if 1 < uint64(hA+-1) {
		goto dt
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	ka = float64(0)
	if base.F64_gt(j9, ka)|base.F64_lt(j9, ka) == 1 {
		goto u
	}
d:
	fN = bv + 12
	fO = x + 1
	if cA != fO {
		x = fO
		bv = fN
		cC = cC + 8
		goto do
	}
	aU = bR
	aA = fN
	goto o
bo:
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = gv
	tg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = tg
	d6 = 0
	gw = gv & 4294967295
	if gw != 7 {
		a2 = d6
		goto Y
	}
	GV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	au = base.I32_trunc_sat_f64_u(GV)
	d7 = g + au
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+6)))
	if a1 == 0 {
		a2 = au
		goto Y
	}
	th = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = ti
	ly = Fn1796(m, b+4768)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly != 0 {
		a2 = au
		goto Y
	}
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[63]))
	lC = *(*int32)(unsafe.Add(a, _consts[66]))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lB+lC+a1*24)+22)))
	if lD == 0 {
		goto du
	}
	a2 = au
Y:
	tj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = tk
	Fn1594(m, b+8176, b+4752)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	lF = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(jE))))
	d8 = a2
	bP = jE
	b3 = d6
	b4 = lF
	b5 = 65536
dv:
	lL = *(*int32)(unsafe.Add(a, _consts[70]))
	if b4 == 0 {
		bQ = bP
		a9 = b3
		d = g
		goto r
	}
	d9 = g + l1
	b6 = g + base.I32_trunc_sat_f64_u(bP)
	b7 = b3
	av = 0
dw:
	if b5 != 65536 {
		goto dx
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(lM) <= uint32(av) {
		goto Z
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if uint32(lN) <= uint32(av) {
		goto Z
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	T = *(*int64)(unsafe.Add(a, uint32(g+lO+av<<3)))
	if T == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(T) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = T
aa:
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = tm
dz:
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(g+d8)+6)))
	if b5 == lR {
		goto v
	}
	if gw != 7 {
		goto dA
	}
	lS = *(*int32)(unsafe.Add(a, _consts[70]))
	if lS == lL {
		goto v
	}
dA:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = tq
	Fn1877(m, b+5680, b+4736, b+4720)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if 1 < uint64(gz+-1) {
		goto dB
	}
	jF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	jG = float64(0)
	if base.F64_gt(jF, jG)|base.F64_lt(jF, jG) == 1 {
		goto v
	}
c:
	ek = b7 + 12
	el = av + 1
	if el != b4 {
		b7 = ek
		av = el
		goto dw
	}
	bQ = bP
	a9 = ek
	d = g
	goto r
bp:
	bQ = float64(0)
	a9 = d4
	d = d5
	goto r
bm:
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = gk
	sb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = sb
	dS = 0
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	gl = gk & 4294967295
	if gl != 7 {
		aZ = dS
		goto ab
	}
	GN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	at = base.I32_trunc_sat_f64_u(GN)
	dT = u + at
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+6)))
	if aY == 0 {
		aZ = at
		goto ab
	}
	sc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sd
	kS = Fn1796(m, b+320)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if kS != 0 {
		aZ = at
		goto ab
	}
	kU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[63]))
	kW = *(*int32)(unsafe.Add(a, _consts[66]))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kV+kW+aY*24)+22)))
	if kX == 0 {
		goto dC
	}
	aZ = at
ab:
	se = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sf
	Fn1594(m, b+8176, b+304)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	GO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dU = base.I32_trunc_sat_f64_u(GO)
	kZ = *(*int32)(unsafe.Add(a, uint32(u+dU)))
	dV = dS
	bV = kZ
	bW = aZ
	dW = dU
	a0 = 65536
dD:
	k5 = *(*int32)(unsafe.Add(a, _consts[70]))
	if bV == 0 {
		goto M
	}
	dX = u + bW
	bX = u + dW
	GP = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = base.I32_trunc_sat_f64_u(GP)
	bZ = u + bY
	b0 = base.I32_wrap_i64(bI)
	v = dV + u + 9
	w = 0
	b1 = u
dE:
	if a0 != 65536 {
		goto dF
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(k6) <= uint32(w) {
		goto ac
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if uint32(k7) <= uint32(w) {
		goto ac
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	R = *(*int64)(unsafe.Add(a, uint32(b1+k8)))
	if R == 0 {
		goto ac
	}
	if 18444492273895866367 < uint64(R) {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = R
ad:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = sh
dH:
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+6)))
	if a0 == lb {
		goto w
	}
	if gl != 7 {
		goto dI
	}
	lc = *(*int32)(unsafe.Add(a, _consts[70]))
	if lc == k5 {
		goto w
	}
dI:
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sl
	Fn1877(m, b+4992, b+288, b+272)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	if 1 < uint64(gp+-1) {
		goto dJ
	}
	jz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	jA = float64(0)
	if base.F64_gt(jz, jA)|base.F64_lt(jz, jA) == 1 {
		goto w
	}
f:
	d3 = w + 1
	if bV != d3 {
		v = v + 12
		w = d3
		b1 = b1 + 8
		goto dE
	}
	goto M
bn:
	Fn1511(m, b+8176, 2)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = gh
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(gj+-1) {
		goto dK
	}
	dE = float64(0)
	kN = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[63]))
	jy = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(jy, dE)|base.F64_lt(jy, dE) != 1 {
		bQ = dE
		a9 = kN
		d = dQ
		goto r
	}
	g = dQ
	goto bo
cK:
	jx = float64(0)
	dP = 0
	if gg == 0 {
		aU = jx
		aA = dP
		goto o
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = r8
	kM = Fn3680(m, b+4800)
	a = m.M
	if kM == 0 {
		aU = jx
		aA = dP
		goto o
	}
	goto bn
dK:
	if gj == 0 {
		kO = 0
		kP = *(*int32)(unsafe.Add(a, _consts[63]))
		d4 = kO
		d5 = kP
		goto bp
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = sa
	kQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[63]))
	kR = Fn3680(m, b+4784)
	a = m.M
	if kR != 0 {
		g = dR
		goto bo
	}
	d4 = kQ
	d5 = dR
	goto bp
dC:
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, _consts[63]))
	k3 = *(*int32)(unsafe.Add(a, _consts[66]))
	k4 = *(*int32)(unsafe.Add(a, uint32(k2+k3+aY*24)+8))
	dV = k4 + 8
	bV = k0
	bW = at
	dW = 0
	a0 = aY
	goto dD
ac:
	gn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gn
	goto ad
dF:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+-1))))
	if k9&4 == 0 {
		goto f
	}
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gm == 5 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = gm
	la = *(*int32)(unsafe.Add(a, uint32(v+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(la)
	goto dH
dG:
	if R&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto ad
w:
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sr
	Fn3806(m, b+8176, b+240, 84000, 1675088)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	GQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = GQ
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gq
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	su = *(*int64)(unsafe.Add(a, uint32(l3)))
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = su
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = st
	Fn2464(m, b+8176, b+224, b+208, b+192)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = da
	GR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = GR
	if 1 < uint64(da+-1) {
		goto dL
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	jC = float64(0)
	if base.F64_gt(jB, jC)|base.F64_lt(jB, jC) == 1 {
		goto bq
	}
	goto f
dJ:
	if gp == 0 {
		goto f
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sn
	le = Fn3680(m, b+256)
	a = m.M
	if le == 0 {
		goto f
	}
	goto w
bq:
	sz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = sA
	if b0 == 72 {
		goto dM
	}
	if b0 != 7 {
		goto dN
	}
	if bW != bY {
		goto g
	}
	li = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+6)))
	if a0 != li {
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(v+-5)))
	GS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	if lj != base.I32_trunc_sat_f64_u(GS) {
		goto g
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if lk != ll {
		goto g
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(v+-1))))
	if lm&1 != 0 {
		goto g
	}
	sB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sC
	ln = m.G0
	i = ln - 48
	m.G0 = i
	dY = *(*int32)(unsafe.Add(a, _consts[63]))
	GT = *(*float64)(unsafe.Add(a, uint32(b+112)))
	dZ = dY + base.I32_trunc_sat_f64_u(GT)
	lo = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	b2 = dY + lo
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if lp != 0 {
		goto dO
	}
	d0 = b2 + w*20
	jD = *(*float64)(unsafe.Add(a, uint32(d0)+8))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d0)+17)))
	if aD != 58 {
		goto dP
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aD
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = jD
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aD
	gr = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = gr
	*(*int64)(unsafe.Add(a, uint32(i))) = gr
	Fn3784(m, i+32, i)
	a = m.M
	sD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sE
br:
	m.G0 = i + 48
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = sH
dQ:
	ta = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tf
	Fn470(m, b+8176, l1, b+32, b+16, b)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto f
dL:
	if da == 0 {
		goto f
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sy
	lh = Fn3680(m, b+176)
	a = m.M
	if lh == 0 {
		goto f
	}
	goto bq
x:
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = s9
	goto dQ
y:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = gt
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = s2
	if base.I32_wrap_i64(gt) != 0 {
		goto dR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = base.F64_convert_i32_u(bY)
	gu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gu
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s3
	Fn2157(m, b+8176, b+128, B)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = s5
dR:
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = s7
	goto x
ae:
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gs
	goto y
g:
	sW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sZ
	Fn2471(m, b+8176, b+96, b+80)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = s1
	goto x
dN:
	if b0&-129 != 67 {
		goto g
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	if sP != 1 {
		goto g
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sT
	Fn1679(m, b+8176, b+64, b+48)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = sV
	goto x
dM:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	if sI != 1 {
		goto g
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	if base.F64_gt(aH, float64(-1)) == 0 {
		goto bs
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) == 0 {
		goto bs
	}
	B = base.I32_trunc_sat_f64_u(aH)
dS:
	if 2147483646 < uint32(B) {
		goto bt
	}
	if base.F64_ne(aH, base.F64_convert_i32_u(B)) != 0 {
		goto bt
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(lq) <= uint32(B) {
		goto ae
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(lr) <= uint32(B) {
		goto ae
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	S = *(*int64)(unsafe.Add(a, uint32(u+ls+B<<3)))
	if S == 0 {
		goto ae
	}
	if 18444492273895866367 < uint64(S) {
		goto dT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = S
	goto y
dO:
	d1 = w << 3
	sF = int64(*(*uint8)(unsafe.Add(a, uint32(b2+w+d1&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sF
	GU = *(*float64)(unsafe.Add(a, uint32(b2+d1+w&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = GU
	goto br
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jD
	goto br
bs:
	if base.F64_gt(aH, float64(0)) != 0 {
		goto dU
	}
	d2 = 0
dV:
	B = d2
	goto dS
dU:
	d2 = -1
	goto dV
bt:
	sJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sM
	Fn2471(m, b+8176, b+160, b+144)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = sO
	goto x
dT:
	if S&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto y
du:
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[63]))
	lJ = *(*int32)(unsafe.Add(a, _consts[66]))
	lK = *(*int32)(unsafe.Add(a, uint32(lI+lJ+a1*24)+8))
	d8 = au
	bP = float64(0)
	b3 = lK + 8
	b4 = lG
	b5 = a1
	goto dv
Z:
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gy
	goto aa
dx:
	b8 = g + b7
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+8)))
	if lP&4 == 0 {
		goto c
	}
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+9)))
	if gx == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = gx
	lQ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(lQ)
	goto dz
dy:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto aa
v:
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = ty
	Fn3806(m, b+6016, b+4688, 84000, 1674224)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = gA
	tz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	tA = *(*int64)(unsafe.Add(a, uint32(l4)))
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = tA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = tz
	Fn2464(m, b+8176, b+4672, b+4656, b+4640)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = db
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dF
	if 1 < uint64(db+-1) {
		goto dW
	}
	jH = float64(0)
	if base.F64_gt(dF, jH)|base.F64_lt(dF, jH) != 1 {
		goto c
	}
dX:
	tF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = tI
	Fn3806(m, b+6000, b+4608, 84000, 1674296)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = gD
	tJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tK = *(*int64)(unsafe.Add(a, uint32(l3)))
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = tJ
	Fn2464(m, b+6048, b+4592, b+4576, b+4560)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if 1 < uint64(gE+-1) {
		goto dY
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	jJ = float64(0)
	if base.F64_gt(jI, jJ)|base.F64_lt(jI, jJ) == 1 {
		goto c
	}
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(l1)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+1984)))
	jK = *(*float64)(unsafe.Add(a, uint32(d9)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.I64_extend_i32_u(b9)
	if b9 != 72 {
		goto dZ
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	if tP != 1 {
		goto af
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	if base.F64_gt(aI, float64(-1)) == 0 {
		goto bv
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) == 0 {
		goto bv
	}
	C = base.I32_trunc_sat_f64_u(aI)
d0:
	if 2147483646 < uint32(C) {
		goto bw
	}
	if base.F64_ne(aI, base.F64_convert_i32_u(C)) != 0 {
		goto bw
	}
	eb = base.I32_trunc_sat_f64_u(jK)
	ca = g + eb
	l6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(l6) <= uint32(C) {
		goto ag
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if uint32(l7) <= uint32(C) {
		goto ag
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	U = *(*int64)(unsafe.Add(a, uint32(g+l8+C<<3)))
	if U == 0 {
		goto ag
	}
	if 18444492273895866367 < uint64(U) {
		goto d1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = U
ah:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gG
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = t9
	if base.I32_wrap_i64(gG) != 0 {
		goto d2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = base.F64_convert_i32_u(eb)
	gH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = gH
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = ua
	Fn2157(m, b+5984, b+4432, C)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
d2:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uc
ai:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = dc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ud
	if 1 < uint64(dc+-1) {
		goto d3
	}
	jL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	jM = float64(0)
	if base.F64_gt(jL, jM)|base.F64_lt(jL, jM) != 1 {
		goto aj
	}
bx:
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = ui
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = 0
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	GW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	eg = base.I32_trunc_sat_f64_u(GW)
	a5 = g + eg
	GX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	eh = base.I32_wrap_i64(gJ)
	a6 = base.I32_wrap_i64(gI)
	ar = float64(0)
d4:
	gK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = gK
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = gK
	mj = base.B2i32(a6 != 72)
	if a6 != 72 {
		goto d5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	mk = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(mk)
d6:
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if uo != 1 {
		goto by
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if up != 1 {
		goto by
	}
	GY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	GZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	if base.F64_lt(GY, GZ) == 0 {
		goto c
	}
d7:
	if a6 != 72 {
		goto d8
	}
	if base.F64_gt(ar, float64(-1)) == 0 {
		goto bz
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) == 0 {
		goto bz
	}
	D = base.I32_trunc_sat_f64_u(ar)
d9:
	if 2147483646 < uint32(D) {
		goto bA
	}
	if base.F64_ne(ar, base.F64_convert_i32_u(D)) != 0 {
		goto bA
	}
	mo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(mo) <= uint32(D) {
		goto ak
	}
	mp = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(mp) <= uint32(D) {
		goto ak
	}
	mq = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	V = *(*int64)(unsafe.Add(a, uint32(g+mq+D<<3)))
	if V == 0 {
		goto ak
	}
	if 18444492273895866367 < uint64(V) {
		goto ea
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = V
al:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gM
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = uM
	if base.I32_wrap_i64(gM) != 0 {
		goto eb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = base.F64_convert_i32_u(eg)
	gN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = gN
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = uN
	Fn2157(m, b+8176, b+4240, D)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = uP
eb:
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uR
am:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	if mv != 1 {
		goto ec
	}
	if eh == 72 {
		goto ed
	}
	if eh != 0 {
		goto ee
	}
	Fn3694(m, 42, 85048)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	if gz == 0 {
		goto c
	}
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = ts
	lU = Fn3680(m, b+4704)
	a = m.M
	if lU == 0 {
		goto c
	}
	goto v
dW:
	if db == 0 {
		goto c
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = tE
	lX = Fn3680(m, b+4624)
	a = m.M
	if lX == 0 {
		goto c
	}
	goto dX
dY:
	if gE == 0 {
		goto bu
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = tO
	l5 = Fn3680(m, b+4544)
	a = m.M
	if l5 != 0 {
		goto c
	}
	goto bu
ag:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gF
	goto ah
af:
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = t6
	Fn2471(m, b+8176, b+4496, b+4480)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = t8
	goto ai
dZ:
	if b9&127 != 67 {
		goto af
	}
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	if tW != 1 {
		goto af
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = t0
	Fn1679(m, b+8176, b+4528, b+4512)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = t2
	goto ai
bv:
	if base.F64_gt(aI, float64(0)) != 0 {
		goto ef
	}
	ea = 0
eg:
	C = ea
	goto d0
ef:
	ea = -1
	goto eg
bw:
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = tT
	Fn2471(m, b+8176, b+4464, b+4448)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = tV
	goto ai
d1:
	if U&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto ah
aj:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[582])))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<1)+uint32(_consts[100]))))
	cb = ec * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101])))
	me = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[102])))
	if uint32(me) <= uint32(a3) {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101]))) = a3 + ed
	mf = *(*int32)(unsafe.Add(a, _consts[103]))
	mg = 72
	*(*uint8)(unsafe.Add(a, uint32(mf+int32(uint32(a3)>>4)))) = uint8(mg)
	an = a3
ei:
	mi = 0
	ee = *(*int32)(unsafe.Add(a, _consts[63]))
	a4 = ee + an
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = mi
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 4
	ef = an + 16
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	base.MemoryFill(m, ee+ef, int32(0), int32(32))
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = uh
	Fn3768(m, an, 0, b+4400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+an))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = base.F64_convert_i32_u(an)
	goto bx
d3:
	if dc == 0 {
		goto aj
	}
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = uf
	md = Fn3680(m, b+4416)
	a = m.M
	if md != 0 {
		goto bx
	}
	goto aj
eh:
	mh = Fn3696(m, ed, 72)
	a = m.M
	an = mh
	goto ei
ej:
	Fn3694(m, 42, 85048)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = ul
	Fn2465(m, b+8176, b+4384)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = un
	goto d6
by:
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = ut
	mm = Fn3800(m, b+4368, b+4352)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm != -1 {
		goto c
	}
	goto d7
ak:
	gL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gL
	goto al
d8:
	if a6&-129 != 67 {
		goto ek
	}
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = uD
	Fn1679(m, b+8176, b+4304, b+4288)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uF
	goto am
bz:
	if base.F64_gt(ar, float64(0)) != 0 {
		goto el
	}
	ei = 0
em:
	D = ei
	goto d9
el:
	ei = -1
	goto em
bA:
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = ux
	Fn2471(m, b+8176, b+4272, b+4256)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uz
	goto am
ea:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto al
ek:
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = uJ
	Fn2471(m, b+8176, b+4336, b+4320)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uL
	goto am
an:
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = vl
	G1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	jN = base.F64_add(G1, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = jN
	ar = jN
	goto d4
ec:
	if gJ&4294967295 == 0 {
		goto ej
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = vf
	Fn1764(m, b+8176, b+4224, b+4208, b+4192)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = vh
	a8 = b + 5936
	goto an
ee:
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = u9
	Fn1764(m, b+5952, b+4112, b+4096, b+4080)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	a8 = b + 5952
	goto an
ed:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	if base.F64_gt(aJ, float64(-1)) == 0 {
		goto bB
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) == 0 {
		goto bB
	}
	a7 = base.I32_trunc_sat_f64_u(aJ)
en:
	if 2147483646 < uint32(a7) {
		goto bC
	}
	if base.F64_ne(aJ, base.F64_convert_i32_u(a7)) != 0 {
		goto bC
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = uT
	Fn3771(m, base.I32_trunc_sat_f64_u(GX), a7, b+4128)
	a = m.M
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = uV
eo:
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = u3
	a8 = b + 5952
	goto an
bB:
	if base.F64_gt(aJ, float64(0)) != 0 {
		goto ep
	}
	ej = 0
eq:
	a7 = ej
	goto en
ep:
	ej = -1
	goto eq
bC:
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = u1
	Fn1764(m, b+5936, b+4176, b+4160, b+4144)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto eo
c4:
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	mK = 0
	mL = *(*int32)(unsafe.Add(a, _consts[63]))
	mM = *(*int32)(unsafe.Add(a, _consts[66]))
	mN = *(*int32)(unsafe.Add(a, uint32(mL+mM+ba*24)+8))
	dG = bQ
	cc = mN + 8
	cd = mJ
	bc = ba
	ce = aw
	goto c5
Q:
	gR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gR
	goto R
c8:
	cg = d + bd
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if mS&4 == 0 {
		goto b
	}
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(cg)+9)))
	if gQ == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = gQ
	mT = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(mT)
	goto da
c9:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto R
s:
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = vE
	Fn3806(m, b+5872, b+3984, 84000, 1674368)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = gT
	vF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vG = *(*int64)(unsafe.Add(a, uint32(l3)))
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = vG
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = vF
	Fn2464(m, b+8176, b+3968, b+3952, b+3936)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dH
	if 1 < uint64(dd+-1) {
		goto er
	}
	jR = float64(0)
	if base.F64_gt(dH, jR)|base.F64_lt(dH, jR) != 1 {
		goto b
	}
es:
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(gV+-1) {
		goto et
	}
	jS = *(*float64)(unsafe.Add(a, uint32(l4)))
	jT = float64(0)
	if base.F64_gt(jS, jT)|base.F64_lt(jS, jT) == 1 {
		goto bD
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(l1)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(en)+1984)))
	jX = *(*float64)(unsafe.Add(a, uint32(en)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.I64_extend_i32_u(cm)
	if cm != 72 {
		goto eu
	}
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if wO != 1 {
		goto ao
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if base.F64_gt(aM, float64(-1)) == 0 {
		goto bE
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) == 0 {
		goto bE
	}
	G = base.I32_trunc_sat_f64_u(aM)
ev:
	if 2147483646 < uint32(G) {
		goto bF
	}
	if base.F64_ne(aM, base.F64_convert_i32_u(G)) != 0 {
		goto bF
	}
	eB = base.I32_trunc_sat_f64_u(jX)
	cn = d + eB
	no = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(no) <= uint32(G) {
		goto ap
	}
	np = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if uint32(np) <= uint32(G) {
		goto ap
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(d+nq+G<<3)))
	if Z == 0 {
		goto ap
	}
	if 18444492273895866367 < uint64(Z) {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Z
aq:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = g7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = w8
	if base.I32_wrap_i64(g7) != 0 {
		goto ex
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.F64_convert_i32_u(eB)
	g8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = w9
	Fn2157(m, b+8176, b+3520, G)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = xb
ex:
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xd
ar:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = dg
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = xe
	if 1 < uint64(dg+-1) {
		goto ey
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	jZ = float64(0)
	if base.F64_gt(jY, jZ)|base.F64_lt(jY, jZ) != 1 {
		goto as
	}
bG:
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = xj
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 0
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	G9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	eG = base.I32_trunc_sat_f64_u(G9)
	bg = d + eG
	Ha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	eH = base.I32_wrap_i64(ha)
	bh = base.I32_wrap_i64(g9)
	as = float64(0)
ez:
	hb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = hb
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = xk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = hb
	nB = base.B2i32(bh != 72)
	if bh != 72 {
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	nC = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(nC)
eB:
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if xp != 1 {
		goto bH
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if xq != 1 {
		goto bH
	}
	Hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	Hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	if base.F64_lt(Hb, Hc) == 0 {
		goto b
	}
eC:
	if bh != 72 {
		goto eD
	}
	if base.F64_gt(as, float64(-1)) == 0 {
		goto bI
	}
	if base.F64_lt(as, float64(4.294967296e+09)) == 0 {
		goto bI
	}
	H = base.I32_trunc_sat_f64_u(as)
eE:
	if 2147483646 < uint32(H) {
		goto bJ
	}
	if base.F64_ne(as, base.F64_convert_i32_u(H)) != 0 {
		goto bJ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(nG) <= uint32(H) {
		goto at
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if uint32(nH) <= uint32(H) {
		goto at
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	aa = *(*int64)(unsafe.Add(a, uint32(d+nI+H<<3)))
	if aa == 0 {
		goto at
	}
	if 18444492273895866367 < uint64(aa) {
		goto eF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aa
au:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = hd
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = xN
	if base.I32_wrap_i64(hd) != 0 {
		goto eG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_convert_i32_u(eG)
	he = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = he
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = xO
	Fn2157(m, b+8176, b+3328, H)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = xQ
eG:
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xS
av:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	if nN != 1 {
		goto eH
	}
	if eH == 72 {
		goto eI
	}
	if eH != 0 {
		goto eJ
	}
	Fn3694(m, 42, 85048)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	if gS == 0 {
		goto b
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = vy
	mX = Fn3680(m, b+4000)
	a = m.M
	if mX == 0 {
		goto b
	}
	goto s
er:
	if dd == 0 {
		goto b
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = vK
	m0 = Fn3680(m, b+3920)
	a = m.M
	if m0 == 0 {
		goto b
	}
	goto es
bD:
	ep = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ep != 72 {
		goto eK
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if gW != 1 {
		df = gW
		goto aw
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if base.F64_gt(aK, float64(-1)) == 0 {
		goto bK
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) == 0 {
		goto bK
	}
	E = base.I32_trunc_sat_f64_u(aK)
eL:
	if 2147483646 < uint32(E) {
		goto bL
	}
	if base.F64_ne(aK, base.F64_convert_i32_u(E)) != 0 {
		goto bL
	}
	G3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	er = base.I32_trunc_sat_f64_u(G3)
	ch = d + er
	m2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(m2) <= uint32(E) {
		goto ax
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if uint32(m3) <= uint32(E) {
		goto ax
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	X = *(*int64)(unsafe.Add(a, uint32(d+m4+E<<3)))
	if X == 0 {
		goto ax
	}
	if 18444492273895866367 < uint64(X) {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = X
ay:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = gY
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = v5
	if base.I32_wrap_i64(gY) != 0 {
		goto eN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = base.F64_convert_i32_u(er)
	gZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gZ
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = v6
	Fn2157(m, b+8176, b+3792, E)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = v8
eN:
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = wa
	aq = 1
az:
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = wc
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci == 72 {
		goto eO
	}
	if ci != 7 {
		goto eP
	}
	G4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if ce != base.I32_trunc_sat_f64_u(G4) {
		goto h
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+6)))
	if bc != m9 {
		goto h
	}
	cj = d + bd
	na = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	G5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if na != base.I32_trunc_sat_f64_u(G5) {
		goto h
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+9)))
	if base.I32_wrap_i64(aq) != nb {
		goto h
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	if nc&1 != 0 {
		goto h
	}
	wd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = we
	nd = m.G0
	j = nd - 48
	m.G0 = j
	es = *(*int32)(unsafe.Add(a, _consts[63]))
	G6 = *(*float64)(unsafe.Add(a, uint32(b+3728)))
	et = es + base.I32_trunc_sat_f64_u(G6)
	ne = *(*int32)(unsafe.Add(a, uint32(et)+12))
	ck = es + ne
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(et)+6)))
	if nf != 0 {
		goto eQ
	}
	eu = ck + o*20
	jU = *(*float64)(unsafe.Add(a, uint32(eu)+8))
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(eu)+17)))
	if aE != 58 {
		goto eR
	}
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aE
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = jU
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aE
	g0 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = g0
	*(*int64)(unsafe.Add(a, uint32(j))) = g0
	Fn3784(m, j+32, j)
	a = m.M
	wf = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = wg
bM:
	m.G0 = j + 48
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = wj
eS:
	jV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	jW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if g5 != 1 {
		goto eT
	}
	if g4 != 1 {
		goto l
	}
	if base.F64_eq(jV, jW) != 0 {
		goto b
	}
	goto l
et:
	if gV == 0 {
		goto l
	}
	vL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = vM
	m1 = Fn3680(m, b+3904)
	a = m.M
	if m1 == 0 {
		goto l
	}
	goto bD
ax:
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gX
	goto ay
aw:
	vZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = v2
	Fn2471(m, b+8176, b+3856, b+3840)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = v4
	aq = df
	goto az
eK:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if ep&-129 != 67 {
		df = de
		goto aw
	}
	if de != 1 {
		df = de
		goto aw
	}
	vT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = vW
	Fn1679(m, b+8176, b+3888, b+3872)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = vY
	aq = 1
	goto az
bK:
	if base.F64_gt(aK, float64(0)) != 0 {
		goto eU
	}
	eq = 0
eV:
	E = eq
	goto eL
eU:
	eq = -1
	goto eV
bL:
	vN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = vQ
	Fn2471(m, b+8176, b+3824, b+3808)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = vS
	aq = 1
	goto az
eM:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto ay
z:
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = wJ
	goto eS
A:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = g2
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = wC
	if base.I32_wrap_i64(g2) != 0 {
		goto eW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = base.F64_convert_i32_u(ex)
	g3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = g3
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = wD
	Fn2157(m, b+8176, b+3744, F)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = wF
eW:
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = wH
	goto z
aA:
	g1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g1
	goto A
h:
	ww = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = wz
	Fn2471(m, b+8176, b+3712, b+3696)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = wB
	goto z
eP:
	if ci&-129 != 67 {
		goto h
	}
	if aq != 1 {
		goto h
	}
	wq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = wt
	Fn1679(m, b+8176, b+3680, b+3664)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = wv
	goto z
eO:
	if aq != 1 {
		goto h
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if base.F64_gt(aL, float64(-1)) == 0 {
		goto bN
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) == 0 {
		goto bN
	}
	F = base.I32_trunc_sat_f64_u(aL)
eX:
	if 2147483646 < uint32(F) {
		goto bO
	}
	if base.F64_ne(aL, base.F64_convert_i32_u(F)) != 0 {
		goto bO
	}
	G8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ex = base.I32_trunc_sat_f64_u(G8)
	cl = d + ex
	ng = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(ng) <= uint32(F) {
		goto aA
	}
	nh = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if uint32(nh) <= uint32(F) {
		goto aA
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(d+ni+F<<3)))
	if Y == 0 {
		goto aA
	}
	if 18444492273895866367 < uint64(Y) {
		goto eY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Y
	goto A
eQ:
	ev = o << 3
	wh = int64(*(*uint8)(unsafe.Add(a, uint32(ck+o+ev&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = wh
	G7 = *(*float64)(unsafe.Add(a, uint32(ck+ev+o&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G7
	goto bM
eR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jU
	goto bM
bN:
	if base.F64_gt(aL, float64(0)) != 0 {
		goto eZ
	}
	ew = 0
e0:
	F = ew
	goto eX
eZ:
	ew = -1
	goto e0
bO:
	wk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = wn
	Fn2471(m, b+8176, b+3776, b+3760)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = wp
	goto z
eY:
	if Y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto A
eT:
	ey = base.I32_wrap_i64(g4)
	ez = base.I32_wrap_i64(g5)
	if ez&-129 != 67 {
		goto e1
	}
	if ey&-129 == 67 {
		goto e2
	}
e1:
	if ez != ey {
		goto l
	}
	if base.I32_trunc_sat_f64_u(jV) == base.I32_trunc_sat_f64_u(jW) {
		goto b
	}
	goto l
e2:
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = wN
	nn = Fn3787(m, b+3648, b+3632)
	a = m.M
	if nn != 0 {
		goto b
	}
	goto l
ap:
	g6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g6
	goto aq
ao:
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = w5
	Fn2471(m, b+8176, b+3584, b+3568)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = w7
	goto ar
eu:
	if cm&127 != 67 {
		goto ao
	}
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if wV != 1 {
		goto ao
	}
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = wZ
	Fn1679(m, b+8176, b+3616, b+3600)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = w1
	goto ar
bE:
	if base.F64_gt(aM, float64(0)) != 0 {
		goto e3
	}
	eA = 0
e4:
	G = eA
	goto ev
e3:
	eA = -1
	goto e4
bF:
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = wS
	Fn2471(m, b+8176, b+3552, b+3536)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = wU
	goto ar
ew:
	if Z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto aq
as:
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[582])))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eC<<1)+uint32(_consts[100]))))
	co = eC * 12
	be = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
	nw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	if uint32(nw) <= uint32(be) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101]))) = be + eD
	nx = *(*int32)(unsafe.Add(a, _consts[103]))
	ny = 72
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(be)>>4)))) = uint8(ny)
	ao = be
e6:
	nA = 0
	eE = *(*int32)(unsafe.Add(a, _consts[63]))
	bf = eE + ao
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = nA
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 4
	eF = ao + 16
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	base.MemoryFill(m, eE+eF, int32(0), int32(32))
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = xi
	Fn3768(m, ao, 0, b+3488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ao))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = base.F64_convert_i32_u(ao)
	goto bG
ey:
	if dg == 0 {
		goto as
	}
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = xg
	nv = Fn3680(m, b+3504)
	a = m.M
	if nv != 0 {
		goto bG
	}
	goto as
e5:
	nz = Fn3696(m, eD, 72)
	a = m.M
	ao = nz
	goto e6
e7:
	Fn3694(m, 42, 85048)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = xm
	Fn2465(m, b+8176, b+3472)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = xo
	goto eB
bH:
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = xu
	nE = Fn3800(m, b+3456, b+3440)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if nE != -1 {
		goto b
	}
	goto eC
at:
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hc
	goto au
eD:
	if bh&-129 != 67 {
		goto e8
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = xE
	Fn1679(m, b+8176, b+3392, b+3376)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xG
	goto av
bI:
	if base.F64_gt(as, float64(0)) != 0 {
		goto e9
	}
	eI = 0
fa:
	H = eI
	goto eE
e9:
	eI = -1
	goto fa
bJ:
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = xy
	Fn2471(m, b+8176, b+3360, b+3344)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xA
	goto av
eF:
	if aa&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto au
e8:
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = xK
	Fn2471(m, b+8176, b+3424, b+3408)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = xM
	goto av
aB:
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = yq
	Hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	j0 = base.F64_add(Hd, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = j0
	as = j0
	goto ez
eH:
	if ha&4294967295 == 0 {
		goto e7
	}
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = yk
	Fn1764(m, b+8176, b+3312, b+3296, b+3280)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ym
	bj = b + 5936
	goto aB
eJ:
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = yc
	Fn1764(m, b+8176, b+3200, b+3184, b+3168)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ye
	bj = b + 5952
	goto aB
eI:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	if base.F64_gt(aN, float64(-1)) == 0 {
		goto bP
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) == 0 {
		goto bP
	}
	bi = base.I32_trunc_sat_f64_u(aN)
fb:
	if 2147483646 < uint32(bi) {
		goto bQ
	}
	if base.F64_ne(aN, base.F64_convert_i32_u(bi)) != 0 {
		goto bQ
	}
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = xU
	Fn3771(m, base.I32_trunc_sat_f64_u(Ha), bi, b+3216)
	a = m.M
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = xW
fc:
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = x6
	bj = b + 5952
	goto aB
bP:
	if base.F64_gt(aN, float64(0)) != 0 {
		goto fd
	}
	eJ = 0
fe:
	bi = eJ
	goto fb
fd:
	eJ = -1
	goto fe
bQ:
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = x2
	Fn1764(m, b+8176, b+3264, b+3248, b+3232)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = x4
	goto fc
dd:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
	n2 = 0
	n3 = *(*int32)(unsafe.Add(a, _consts[63]))
	n4 = *(*int32)(unsafe.Add(a, _consts[66]))
	n5 = *(*int32)(unsafe.Add(a, uint32(n3+n4+bk*24)+8))
	eO = ax
	dI = dG
	cp = n5 + 8
	cq = n1
	cr = bk
	goto de
T:
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hk
	goto U
dh:
	cu = d + ct
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+8)))
	if oa&4 == 0 {
		goto m
	}
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(cu)+9)))
	if hj == 5 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = hj
	ob = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(ob)
	goto dj
di:
	if ab&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto U
t:
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = yF
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+1984)))
	j4 = *(*float64)(unsafe.Add(a, uint32(eP)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.I64_extend_i32_u(cv)
	if cv != 72 {
		goto ff
	}
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if yG != 1 {
		goto aC
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	if base.F64_gt(aO, float64(-1)) == 0 {
		goto bR
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) == 0 {
		goto bR
	}
	I = base.I32_trunc_sat_f64_u(aO)
fg:
	if 2147483646 < uint32(I) {
		goto bS
	}
	if base.F64_ne(aO, base.F64_convert_i32_u(I)) != 0 {
		goto bS
	}
	eR = base.I32_trunc_sat_f64_u(j4)
	cw = d + eR
	og = *(*int32)(unsafe.Add(a, uint32(cw)))
	if uint32(og) <= uint32(I) {
		goto aD
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if uint32(oh) <= uint32(I) {
		goto aD
	}
	oi = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	ac = *(*int64)(unsafe.Add(a, uint32(d+oi+I<<3)))
	if ac == 0 {
		goto aD
	}
	if 18444492273895866367 < uint64(ac) {
		goto fh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ac
aE:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = hn
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = y0
	if base.I32_wrap_i64(hn) != 0 {
		goto fi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = base.F64_convert_i32_u(eR)
	ho = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ho
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = y1
	Fn2157(m, b+8176, b+2976, I)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = y3
fi:
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = y5
aF:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dh
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = y6
	if 1 < uint64(dh+-1) {
		goto fj
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	j6 = float64(0)
	if base.F64_gt(j5, j6)|base.F64_lt(j5, j6) != 1 {
		goto aG
	}
bT:
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = zb
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 0
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	Hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	eW = base.I32_trunc_sat_f64_u(Hf)
	bo = d + eW
	Hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	eX = base.I32_wrap_i64(hq)
	bp = base.I32_wrap_i64(hp)
	A = float64(0)
fk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 1
	ot = base.B2i32(bp != 72)
	if bp != 72 {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 1
	ou = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(ou)
fm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	hr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hr
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	if zg != hr {
		goto fn
	}
	Hh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	if base.F64_lt(A, Hh) == 0 {
		goto m
	}
fo:
	if bp != 72 {
		goto fp
	}
	if base.F64_gt(A, float64(-1)) == 0 {
		goto bU
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto bU
	}
	J = base.I32_trunc_sat_f64_u(A)
fq:
	if 2147483646 < uint32(J) {
		goto bV
	}
	if base.F64_ne(A, base.F64_convert_i32_u(J)) != 0 {
		goto bV
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(oy) <= uint32(J) {
		goto aH
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(oz) <= uint32(J) {
		goto aH
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(d+oA+J<<3)))
	if ad == 0 {
		goto aH
	}
	if 18444492273895866367 < uint64(ad) {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ad
aI:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ht
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = zD
	if base.I32_wrap_i64(ht) != 0 {
		goto fs
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = base.F64_convert_i32_u(eW)
	hu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hu
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = zE
	Fn2157(m, b+8176, b+2784, J)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = zG
fs:
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zI
aJ:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if oF != 1 {
		goto ft
	}
	if eX == 72 {
		goto fu
	}
	if eX != 0 {
		goto fv
	}
	Fn3694(m, 42, 85048)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	if hl == 0 {
		goto m
	}
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = yD
	of = Fn3680(m, b+3088)
	a = m.M
	if of == 0 {
		goto m
	}
	goto t
aD:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hm
	goto aE
aC:
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = yX
	Fn2471(m, b+8176, b+3040, b+3024)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = yZ
	goto aF
ff:
	if cv&127 != 67 {
		goto aC
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if yN != 1 {
		goto aC
	}
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = yR
	Fn1679(m, b+8176, b+3072, b+3056)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = yT
	goto aF
bR:
	if base.F64_gt(aO, float64(0)) != 0 {
		goto fw
	}
	eQ = 0
fx:
	I = eQ
	goto fg
fw:
	eQ = -1
	goto fx
bS:
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = yK
	Fn2471(m, b+8176, b+3008, b+2992)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = yM
	goto aF
fh:
	if ac&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto aE
aG:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[582])))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(eS<<1)+uint32(_consts[100]))))
	cx = eS * 12
	bm = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101])))
	oo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	if uint32(oo) <= uint32(bm) {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101]))) = bm + eT
	op = *(*int32)(unsafe.Add(a, _consts[103]))
	oq = 72
	*(*uint8)(unsafe.Add(a, uint32(op+int32(uint32(bm)>>4)))) = uint8(oq)
	ap = bm
fz:
	os = 0
	eU = *(*int32)(unsafe.Add(a, _consts[63]))
	bn = eU + ap
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = os
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 4
	eV = ap + 16
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	base.MemoryFill(m, eU+eV, int32(0), int32(32))
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = za
	Fn3768(m, ap, 0, b+2944)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(ap)
	goto bT
fj:
	if dh == 0 {
		goto aG
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = y8
	on = Fn3680(m, b+2960)
	a = m.M
	if on != 0 {
		goto bT
	}
	goto aG
fy:
	or = Fn3696(m, eT, 72)
	a = m.M
	ap = or
	goto fz
fA:
	Fn3694(m, 42, 85048)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = zd
	Fn2465(m, b+8176, b+2928)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = zf
	goto fm
fn:
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = zk
	ow = Fn3800(m, b+2912, b+2896)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow != -1 {
		goto m
	}
	goto fo
aH:
	hs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hs
	goto aI
fp:
	if bp&-129 != 67 {
		goto fB
	}
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = zu
	Fn1679(m, b+8176, b+2848, b+2832)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zw
	goto aJ
bU:
	if base.F64_gt(A, float64(0)) != 0 {
		goto fC
	}
	eY = 0
fD:
	J = eY
	goto fq
fC:
	eY = -1
	goto fD
bV:
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = zo
	Fn2471(m, b+8176, b+2816, b+2800)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zq
	goto aJ
fr:
	if ad&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto aI
fB:
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = zA
	Fn2471(m, b+8176, b+2880, b+2864)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = zC
	goto aJ
aK:
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Ag
	Hi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	j7 = base.F64_add(Hi, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = j7
	A = j7
	goto fk
ft:
	if hq&4294967295 == 0 {
		goto fA
	}
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = Aa
	Fn1764(m, b+8176, b+2768, b+2752, b+2736)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Ac
	br = b + 5936
	goto aK
fv:
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = z2
	Fn1764(m, b+8176, b+2656, b+2640, b+2624)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = z4
	br = b + 5984
	goto aK
fu:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	if base.F64_gt(aP, float64(-1)) == 0 {
		goto bW
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) == 0 {
		goto bW
	}
	bq = base.I32_trunc_sat_f64_u(aP)
fE:
	if 2147483646 < uint32(bq) {
		goto bX
	}
	if base.F64_ne(aP, base.F64_convert_i32_u(bq)) != 0 {
		goto bX
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = zK
	Fn3771(m, base.I32_trunc_sat_f64_u(Hg), bq, b+2672)
	a = m.M
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = zM
fF:
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = zW
	br = b + 5984
	goto aK
bW:
	if base.F64_gt(aP, float64(0)) != 0 {
		goto fG
	}
	eZ = 0
fH:
	bq = eZ
	goto fE
fG:
	eZ = -1
	goto fH
bX:
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = zS
	Fn1764(m, b+8176, b+2720, b+2704, b+2688)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = zU
	goto fF
dm:
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	oV = 0
	oW = *(*int32)(unsafe.Add(a, _consts[63]))
	oX = *(*int32)(unsafe.Add(a, _consts[66]))
	oY = *(*int32)(unsafe.Add(a, uint32(oW+oX+bs*24)+8))
	bR = dI
	cy = oY + 8
	bu = bs
	cz = az
	cA = oU
	goto dn
W:
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hz
	goto X
dp:
	cD = h + bv
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(cD+8))))
	if o3&4 == 0 {
		goto d
	}
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(cD+9))))
	if hy == 5 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = hy
	o4 = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(o4)
	goto dr
dq:
	if ae&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto X
u:
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = Av
	cE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	if cE == 72 {
		goto fI
	}
	if cE != 7 {
		goto fJ
	}
	Hk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	if cz != base.I32_trunc_sat_f64_u(Hk) {
		goto i
	}
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(e4)+6)))
	if bu != pa {
		goto i
	}
	cF = h + bv
	pb = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	Hl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if pb != base.I32_trunc_sat_f64_u(Hl) {
		goto i
	}
	pc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(cF+9))))
	if pc != pd {
		goto i
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(cF+8))))
	if pe&1 != 0 {
		goto i
	}
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Ax
	pf = m.G0
	k = pf - 48
	m.G0 = k
	e6 = *(*int32)(unsafe.Add(a, _consts[63]))
	Hm = *(*float64)(unsafe.Add(a, uint32(b+2480)))
	e7 = e6 + base.I32_trunc_sat_f64_u(Hm)
	pg = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	cG = e6 + pg
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(e7)+6)))
	if ph != 0 {
		goto fK
	}
	e8 = cG + x*20
	kb = *(*float64)(unsafe.Add(a, uint32(e8)+8))
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e8)+17)))
	if aF != 58 {
		goto fL
	}
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aF
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = kb
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = aF
	hB = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = hB
	*(*int64)(unsafe.Add(a, uint32(k))) = hB
	Fn3784(m, k+32, k)
	a = m.M
	Ay = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Az
bY:
	m.G0 = k + 48
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	Ho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	p = AB
	e = Ho
fM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = e
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if fc != 72 {
		goto fN
	}
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if A3 != 1 {
		goto aL
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_gt(aR, float64(-1)) == 0 {
		goto bZ
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) == 0 {
		goto bZ
	}
	L = base.I32_trunc_sat_f64_u(aR)
fO:
	if 2147483646 < uint32(L) {
		goto b0
	}
	if base.F64_ne(aR, base.F64_convert_i32_u(L)) != 0 {
		goto b0
	}
	Hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	fe = base.I32_trunc_sat_f64_u(Hr)
	cI = h + fe
	pp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(pp) <= uint32(L) {
		goto aM
	}
	pq = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(pq) <= uint32(L) {
		goto aM
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	ag = *(*int64)(unsafe.Add(a, uint32(h+pr+L<<3)))
	if ag == 0 {
		goto aM
	}
	if 18444492273895866367 < uint64(ag) {
		goto fP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ag
aN:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = hG
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Bn
	if base.I32_wrap_i64(hG) != 0 {
		goto fQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(fe)
	hH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hH
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Bo
	Fn2157(m, b+8176, b+2304, L)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Bq
fQ:
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Bs
aO:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = bJ
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = bJ
	if 1 < uint64(bJ+-1) {
		goto fR
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	kd = float64(0)
	if base.F64_gt(kc, kd)|base.F64_lt(kc, kd) == 1 {
		goto b1
	}
aP:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = di
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Bz
	if 1 < uint64(di+-1) {
		goto fS
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	kh = float64(0)
	if base.F64_gt(kg, kh)|base.F64_lt(kg, kh) == 1 {
		goto b2
	}
aQ:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	if 1 < uint64(hU+-1) {
		goto fT
	}
	kk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	kl = float64(0)
	if base.F64_gt(kk, kl)|base.F64_lt(kk, kl) == 1 {
		goto b3
	}
	goto d
dt:
	if hA == 0 {
		goto d
	}
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = As
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = At
	o9 = Fn3680(m, b+2544)
	a = m.M
	if o9 == 0 {
		goto d
	}
	goto u
B:
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	Hq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	p = A2
	e = Hq
	goto fM
C:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = hD
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = AW
	if base.I32_wrap_i64(hD) != 0 {
		goto fU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = base.F64_convert_i32_u(fb)
	hE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hE
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = AX
	Fn2157(m, b+8176, b+2496, K)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = AZ
fU:
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = A1
	goto B
aR:
	hC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hC
	goto C
i:
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = AT
	Fn2471(m, b+8176, b+2464, b+2448)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = AV
	goto B
fJ:
	if cE&-129 != 67 {
		goto i
	}
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if AJ != 1 {
		goto i
	}
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = AN
	Fn1679(m, b+8176, b+2432, b+2416)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = AP
	goto B
fI:
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if AC != 1 {
		goto i
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_gt(aQ, float64(-1)) == 0 {
		goto b4
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) == 0 {
		goto b4
	}
	K = base.I32_trunc_sat_f64_u(aQ)
fV:
	if 2147483646 < uint32(K) {
		goto b5
	}
	if base.F64_ne(aQ, base.F64_convert_i32_u(K)) != 0 {
		goto b5
	}
	Hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	fb = base.I32_trunc_sat_f64_u(Hp)
	cH = h + fb
	pi = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(pi) <= uint32(K) {
		goto aR
	}
	pj = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if uint32(pj) <= uint32(K) {
		goto aR
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	af = *(*int64)(unsafe.Add(a, uint32(h+pk+K<<3)))
	if af == 0 {
		goto aR
	}
	if 18444492273895866367 < uint64(af) {
		goto fW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = af
	goto C
fK:
	e9 = x << 3
	AA = int64(*(*uint8)(unsafe.Add(a, uint32(cG+x+e9&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = AA
	Hn = *(*float64)(unsafe.Add(a, uint32(cG+e9+x&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Hn
	goto bY
fL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kb
	goto bY
b4:
	if base.F64_gt(aQ, float64(0)) != 0 {
		goto fX
	}
	fa = 0
fY:
	K = fa
	goto fV
fX:
	fa = -1
	goto fY
b5:
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = AG
	Fn2471(m, b+8176, b+2528, b+2512)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = AI
	goto B
fW:
	if af&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(af)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto C
aM:
	hF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hF
	goto aN
aL:
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Bk
	Fn2471(m, b+8176, b+2368, b+2352)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Bm
	goto aO
fN:
	if fc&-129 != 67 {
		goto aL
	}
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if Ba != 1 {
		goto aL
	}
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Be
	Fn1679(m, b+8176, b+2400, b+2384)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Bg
	goto aO
bZ:
	if base.F64_gt(aR, float64(0)) != 0 {
		goto fZ
	}
	fd = 0
f0:
	L = fd
	goto fO
fZ:
	fd = -1
	goto f0
b0:
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = A7
	Fn2471(m, b+8176, b+2336, b+2320)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = A9
	goto aO
fP:
	if ag&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto aN
b1:
	ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	kf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	if hK != 1 {
		goto f1
	}
	bw = base.B2i32(hJ != 1) | base.F64_ne(ke, kf)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(bw)
	goto aP
fR:
	if bJ == 0 {
		goto aP
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Bu
	pw = Fn3680(m, b+2288)
	a = m.M
	if pw == 0 {
		goto aP
	}
	goto b1
f1:
	ff = base.I32_wrap_i64(hJ)
	fg = base.I32_wrap_i64(hK)
	if fg&-129 != 67 {
		goto f2
	}
	if ff&-129 == 67 {
		Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
		*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Bv
		Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
		*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Bw
		Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
		*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Bx
		By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
		*(*int64)(unsafe.Add(a, uint32(b)+2264)) = By
		px = Fn3787(m, b+2272, b+2256)
		a = m.M
		bw = base.B2i32(px == 0)
		goto aS
	}
f2:
	if fg != ff {
		bw = 1
		goto aS
	}
	bw = base.B2i32(base.I32_trunc_sat_f64_u(ke) != base.I32_trunc_sat_f64_u(kf))
	goto aS
b2:
	cJ = base.I32_wrap_i64(p)
	if cJ < 6 {
		goto aT
	}
	if base.B2i32(cJ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(e) == 0) != 0 {
		goto aT
	}
	if cJ|128 == 195 {
		goto aT
	}
	hL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = hL
	hM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = hM
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = BD
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hM
	Fn1765(m, b+8176, b+2224, b+2208)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = BF
f3:
	hN = 4676946431582404608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = hN
	hO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = hO
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = BJ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hO
	Fn1710(m, b+8176, b+2192, b+2176)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = hP
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = BK
	if hP != 1 {
		goto b6
	}
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if BL != 1 {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 1
	Hs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	Ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.F64_add(Hs, Ht)
f4:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if fh != 72 {
		goto f5
	}
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if BQ != 1 {
		goto aU
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if base.F64_gt(aS, float64(-1)) == 0 {
		goto b7
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) == 0 {
		goto b7
	}
	N = base.I32_trunc_sat_f64_u(aS)
f6:
	if 2147483646 < uint32(N) {
		goto b8
	}
	if base.F64_ne(aS, base.F64_convert_i32_u(N)) != 0 {
		goto b8
	}
	Hu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	fj = base.I32_trunc_sat_f64_u(Hu)
	cK = h + fj
	pC = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(pC) <= uint32(N) {
		goto aV
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if uint32(pD) <= uint32(N) {
		goto aV
	}
	pE = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(h+pE+N<<3)))
	if ah == 0 {
		goto aV
	}
	if 18444492273895866367 < uint64(ah) {
		goto f7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ah
aW:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = hR
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Ca
	if base.I32_wrap_i64(hR) != 0 {
		goto f8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = base.F64_convert_i32_u(fj)
	hS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hS
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Cb
	Fn2157(m, b+8176, b+2032, N)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Cd
f8:
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Cf
aX:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if 1 < uint64(hT+-1) {
		goto f9
	}
	ki = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	kj = float64(0)
	cL = base.F64_gt(ki, kj) | base.F64_lt(ki, kj) ^ 1
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(cL)
	goto aQ
fS:
	if di == 0 {
		goto aQ
	}
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = BB
	py = Fn3680(m, b+2240)
	a = m.M
	if py == 0 {
		goto aQ
	}
	goto b2
aT:
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = BH
	goto f3
b6:
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = BP
	Fn1974(m, b+5968, b+2160, b+2144)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto f4
aV:
	hQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hQ
	goto aW
aU:
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = B7
	Fn2471(m, b+8176, b+2096, b+2080)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = B9
	goto aX
f5:
	if fh&-129 != 67 {
		goto aU
	}
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if BX != 1 {
		goto aU
	}
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = B1
	Fn1679(m, b+8176, b+2128, b+2112)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = B3
	goto aX
b7:
	if base.F64_gt(aS, float64(0)) != 0 {
		goto ga
	}
	fi = 0
gb:
	N = fi
	goto f6
ga:
	fi = -1
	goto gb
b8:
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = BU
	Fn2471(m, b+8176, b+2064, b+2048)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = BW
	goto aX
f7:
	if ah&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ah)), float64(2.251799813685248e+15))
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ah)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ah))
	goto aW
f9:
	if base.B2i32(hT == 0) != 0 {
		cL = 1
		goto b9
	}
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = Ch
	pJ = Fn3680(m, b+2016)
	a = m.M
	cL = base.B2i32(pJ == 0)
	goto b9
b3:
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))))
	pL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if pL != 1 {
		goto gc
	}
	fk = base.I32_wrap_i64(hV)
	if fk == 72 {
		goto gd
	}
	if fk != 0 {
		goto ge
	}
	Fn3694(m, 42, 85048)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	if hU == 0 {
		goto d
	}
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Cj
	pK = Fn3680(m, b+2000)
	a = m.M
	if pK == 0 {
		goto d
	}
	goto b3
D:
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = C9
	Fn3806(m, b+8176, b+1696, 84576, 1182176)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = h7
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Da
	if base.I32_wrap_i64(h7) != 6 {
		goto gf
	}
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Dc
	Fn1927(m, b+5328, b+1600)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	if 1 < uint64(h8+-1) {
		goto gg
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	kn = float64(0)
	if base.F64_gt(km, kn)|base.F64_lt(km, kn) == 1 {
		goto ca
	}
cb:
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = DD
	dJ = float64(151400)
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	if dv == 0 {
		bS = dJ
		goto aY
	}
	if base.I32_wrap_i64(dv) == 2 {
		bS = dJ
		goto aY
	}
	HA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	fL = 0
	if base.B2i32(dv != 7)|base.B2i32(base.I32_trunc_sat_f64_u(HA) != fL) == fL {
		bS = dJ
		goto aY
	}
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = DF
	fM = 0
	qj = Fn3786(m, b+1488, fM, fM)
	a = m.M
	if qj != 0 {
		goto gh
	}
	ko = float64(151416)
gi:
	bS = ko
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bS
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = bM
	iK = 4684433556011745280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = bM
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = DJ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bM
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = DO
	Fn2507(m, b+8176, b+1472, b+1456, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = DQ
gj:
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = DS
	goto d
E:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = h5
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = C0
	if base.I32_wrap_i64(h5) != 0 {
		goto gk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = base.F64_convert_i32_u(fo)
	h6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h6
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = C1
	Fn2157(m, b+8176, b+1712, O)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = C3
gk:
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = C5
	goto D
aZ:
	h4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h4
	goto E
gl:
	Fn3694(m, 42, 85048)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	CE = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = CF
	CG = *(*int64)(unsafe.Add(a, _consts[583]))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = CG
	CH = *(*int64)(unsafe.Add(a, _consts[584]))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = CH
	Fn3806(m, b+8176, b+1824, 84560, 1182104)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = h2
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fm != 72 {
		goto gm
	}
	if p != 1 {
		goto a1
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto cc
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto cc
	}
	O = base.I32_trunc_sat_f64_u(e)
gn:
	if 2147483646 < uint32(O) {
		goto cd
	}
	if base.F64_ne(e, base.F64_convert_i32_u(O)) != 0 {
		goto cd
	}
	Hw = *(*float64)(unsafe.Add(a, uint32(l3)))
	fo = base.I32_trunc_sat_f64_u(Hw)
	cM = h + fo
	pR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if uint32(pR) <= uint32(O) {
		goto aZ
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if uint32(pS) <= uint32(O) {
		goto aZ
	}
	pT = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(h+pT+O<<3)))
	if ai == 0 {
		goto aZ
	}
	if 18444492273895866367 < uint64(ai) {
		goto gp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ai
	goto E
gc:
	if hV == 0 {
		goto gl
	}
	h0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = h0
	h1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = h1
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = CB
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = h1
	Fn1764(m, b+8176, b+1984, b+1968, b+1952)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = CD
	by = b + 5936
	goto a0
ge:
	hY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = hY
	hZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = hZ
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Cv
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hZ
	Fn1764(m, b+8176, b+1872, b+1856, b+1840)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Cx
	by = b + 5952
	goto a0
gd:
	Hv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto ce
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto ce
	}
	bx = base.I32_trunc_sat_f64_u(aT)
gq:
	if 2147483646 < uint32(bx) {
		goto cf
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(bx)) != 0 {
		goto cf
	}
	dj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = dj
	dk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dj
	Fn3771(m, base.I32_trunc_sat_f64_u(Hv), bx, b+1888)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = dk
gr:
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Cr
	by = b + 5952
	goto a0
ce:
	if base.F64_gt(aT, float64(0)) != 0 {
		goto gs
	}
	fl = 0
gt:
	bx = fl
	goto gq
gs:
	fl = -1
	goto gt
cf:
	hW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = hW
	hX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = hX
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Cn
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hX
	Fn1764(m, b+8176, b+1936, b+1920, b+1904)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Cp
	goto gr
a1:
	CU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = CX
	Fn2471(m, b+8176, b+1776, b+1760)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = CZ
	goto D
gm:
	if fm&-129 != 67 {
		goto a1
	}
	if p != 1 {
		goto a1
	}
	CO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = CR
	Fn1679(m, b+8176, b+1808, b+1792)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = CT
	goto D
cc:
	if base.F64_gt(e, float64(0)) != 0 {
		goto gu
	}
	fn = 0
gv:
	O = fn
	goto gn
gu:
	fn = -1
	goto gv
cd:
	CI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = CL
	Fn2471(m, b+8176, b+1744, b+1728)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = CN
	goto D
gp:
	if ai&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ai)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto E
gf:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = is
	Fn3806(m, b+8176, b+1680, 84024, 1674440)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Dr
	Hy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = Hy
	dq = -536561674203288
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	if dr == 0 {
		bL = dq
		goto a2
	}
	if base.I32_wrap_i64(dr) == 2 {
		bL = dq
		goto a2
	}
	Hz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	fA = 0
	if base.B2i32(dr != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Hz) != fA) == fA {
		bL = dq
		goto a2
	}
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Dt
	fB = 0
	qb = Fn3786(m, b+1664, fB, fB)
	a = m.M
	if qb != 0 {
		goto gw
	}
	iu = -536561674203272
gx:
	bL = iu
a2:
	iv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = iv
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	ix = iw + -1
	if 3 < uint64(ix) {
		goto a3
	}
	switch base.I32_wrap_i64(ix) {
	default:
	case 1, 2:
		goto a3
	case 3:
		goto gy
	}
	iy = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(iy) {
		goto gz
	}
	iz = iy
gA:
	ds = iz
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = -536561674203536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = ds
	iB = p + -1
	if 3 < uint64(iB) {
		goto a4
	}
	switch base.I32_wrap_i64(iB) {
	default:
	case 1, 2:
		goto a4
	case 3:
		goto gB
	}
	iC = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(iC) {
		goto gC
	}
	iD = iC
gD:
	dt = iD
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = dt
	t = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	iG = iF + -1
	if 3 < uint64(iG) {
		goto a5
	}
	switch base.I32_wrap_i64(iG) {
	default:
	case 1, 2:
		goto a5
	case 3:
		goto gE
	}
	iH = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(iH) {
		goto gF
	}
	iI = iH
gG:
	du = iI
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = du
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Dz
	Fn2513(m, b+8176, b+1648, b+1632, b+1616, 5, b+5200)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = DB
	goto d
ca:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h9
	Fn3806(m, b+5840, b+1568, 84024, 1182248)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Dg
	dl = -536561674203288
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	if dm == 0 {
		bK = dl
		goto a6
	}
	if base.I32_wrap_i64(dm) == 2 {
		bK = dl
		goto a6
	}
	Hx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	fp = 0
	if base.B2i32(dm != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Hx) != fp) == fp {
		bK = dl
		goto a6
	}
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Di
	fq = 0
	p2 = Fn3786(m, b+1552, fq, fq)
	a = m.M
	if p2 != 0 {
		goto gH
	}
	ib = -536561674203272
gI:
	bK = ib
a6:
	ic = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = ic
	q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	ie = id + -1
	if 3 < uint64(ie) {
		goto a7
	}
	switch base.I32_wrap_i64(ie) {
	default:
	case 1, 2:
		goto a7
	case 3:
		goto gJ
	}
	ig = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ig) {
		goto gK
	}
	ih = ig
gL:
	dn = ih
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = -536561674203536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = dn
	ij = p + -1
	if 3 < uint64(ij) {
		goto a8
	}
	switch base.I32_wrap_i64(ij) {
	default:
	case 1, 2:
		goto a8
	case 3:
		goto gM
	}
	ik = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ik) {
		goto gN
	}
	il = ik
gO:
	do = il
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = do
	r = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	io = in + -1
	if 3 < uint64(io) {
		goto a9
	}
	switch base.I32_wrap_i64(io) {
	default:
	case 1, 2:
		goto a9
	case 3:
		goto gP
	}
	ip = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ip) {
		goto gQ
	}
	iq = ip
gR:
	dp = iq
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = dp
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Do
	Fn2513(m, b+8176, b+1536, b+1520, b+1504, 5, b+5272)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Dq
	goto gj
gg:
	if h8 == 0 {
		goto cb
	}
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = De
	p0 = Fn3680(m, b+1584)
	a = m.M
	if p0 == 0 {
		goto cb
	}
	goto ca
gH:
	ib = -536561674203288
	goto gI
a7:
	dn = id<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto cj
gJ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto gS
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto a7
	}
gS:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto cm
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto cm
	}
	ft = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
gT:
	dn = base.I64_extend_i32_u(ft) | -2212217395085312
	goto cj
gK:
	ih = 9221120237041090560
	goto gL
cm:
	p3 = 0
	fr = Fn3674(m, p3, 4)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, _consts[63]))
	cN = fr + p4
	ii = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = ii
	*(*int32)(unsafe.Add(a, uint32(cN))) = base.F64_lt(q, float64(0))
	if uint64(ii) < 4294967296 {
		goto gU
	}
	fs = 2
gV:
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = fs
	ft = fr
	goto gT
gU:
	fs = 1
	goto gV
a8:
	do = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto ck
gM:
	if base.F64_ge(e, float64(0)) == 0 {
		goto gW
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto a8
	}
gW:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto cn
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto cn
	}
	fw = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
gX:
	do = base.I64_extend_i32_u(fw) | -2212217395085312
	goto ck
gN:
	il = 9221120237041090560
	goto gO
cn:
	p5 = 0
	fu = Fn3674(m, p5, 4)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, _consts[63]))
	cO = fu + p6
	im = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(cO))) = base.F64_lt(e, float64(0))
	if uint64(im) < 4294967296 {
		goto gY
	}
	fv = 2
gZ:
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = fv
	fw = fu
	goto gX
gY:
	fv = 1
	goto gZ
a9:
	dp = in<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto cl
gP:
	if base.F64_ge(r, float64(0)) == 0 {
		goto g0
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto a9
	}
g0:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto co
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto co
	}
	fz = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
g1:
	dp = base.I64_extend_i32_u(fz) | -2212217395085312
	goto cl
gQ:
	iq = 9221120237041090560
	goto gR
co:
	p7 = 0
	fx = Fn3674(m, p7, 4)
	a = m.M
	p8 = *(*int32)(unsafe.Add(a, _consts[63]))
	cP = fx + p8
	ir = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = ir
	*(*int32)(unsafe.Add(a, uint32(cP))) = base.F64_lt(r, float64(0))
	if uint64(ir) < 4294967296 {
		goto g2
	}
	fy = 2
g3:
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = fy
	fz = fx
	goto g1
g2:
	fy = 1
	goto g3
gw:
	iu = -536561674203288
	goto gx
a3:
	ds = iw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto cg
gy:
	if base.F64_ge(s, float64(0)) == 0 {
		goto g4
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto a3
	}
g4:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto cp
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto cp
	}
	fE = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
g5:
	ds = base.I64_extend_i32_u(fE) | -2212217395085312
	goto cg
gz:
	iz = 9221120237041090560
	goto gA
cp:
	qc = 0
	fC = Fn3674(m, qc, 4)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, _consts[63]))
	cQ = fC + qd
	iA = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(cQ))) = base.F64_lt(s, float64(0))
	if uint64(iA) < 4294967296 {
		goto g6
	}
	fD = 2
g7:
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = fD
	fE = fC
	goto g5
g6:
	fD = 1
	goto g7
a4:
	dt = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto ch
gB:
	if base.F64_ge(e, float64(0)) == 0 {
		goto g8
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto a4
	}
g8:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto cq
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto cq
	}
	fH = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
g9:
	dt = base.I64_extend_i32_u(fH) | -2212217395085312
	goto ch
gC:
	iD = 9221120237041090560
	goto gD
cq:
	qe = 0
	fF = Fn3674(m, qe, 4)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, _consts[63]))
	cR = fF + qf
	iE = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(cR))) = base.F64_lt(e, float64(0))
	if uint64(iE) < 4294967296 {
		goto ha
	}
	fG = 2
hb:
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = fG
	fH = fF
	goto g9
ha:
	fG = 1
	goto hb
a5:
	du = iF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ci
gE:
	if base.F64_ge(t, float64(0)) == 0 {
		goto hc
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto a5
	}
hc:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto cr
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto cr
	}
	fK = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
hd:
	du = base.I64_extend_i32_u(fK) | -2212217395085312
	goto ci
gF:
	iI = 9221120237041090560
	goto gG
cr:
	qg = 0
	fI = Fn3674(m, qg, 4)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, _consts[63]))
	cS = fI + qh
	iJ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(cS))) = base.F64_lt(t, float64(0))
	if uint64(iJ) < 4294967296 {
		goto he
	}
	fJ = 2
hf:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = fJ
	fK = fI
	goto hd
he:
	fJ = 1
	goto hf
gh:
	ko = float64(151400)
	goto gi
cL:
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	qv = 0
	qw = *(*int32)(unsafe.Add(a, _consts[63]))
	qx = *(*int32)(unsafe.Add(a, _consts[66]))
	qy = *(*int32)(unsafe.Add(a, uint32(qw+qx+bz*24)+8))
	fQ = aB
	dK = aU
	cT = qy + 8
	cU = bz
	cV = qu
	goto cM
J:
	iO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = iO
	goto K
cP:
	cZ = f + cX
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+8))))
	if qD&4 == 0 {
		goto k
	}
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+9))))
	if iN == 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = iN
	qE = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(qE)
	goto cR
cQ:
	if aj&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aj)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(aj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aj))
	goto K
p:
	D6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = D7
	D8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	D9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Ea
	Fn3806(m, b+8176, b+1296, 84000, 1674512)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	HC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = HC
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iQ
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Ef
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Ed
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Ec
	Fn2464(m, b+8176, b+1280, b+1264, b+1248)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dL
	if 1 < uint64(dw+-1) {
		goto hg
	}
	ks = float64(0)
	c0 = base.F64_gt(dL, ks) | base.F64_lt(dL, ks) ^ 1
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = 2
	dM = base.F64_convert_i32_u(c0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = dM
	kt = float64(0)
	if base.F64_gt(dM, kt)|base.F64_lt(dM, kt) != 0 {
		goto hh
	}
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iR != 0 {
		goto hi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 0
ct:
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Es
hh:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = dx
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Et
	if 1 < uint64(dx+-1) {
		goto hj
	}
	ku = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	kv = float64(0)
	if base.F64_gt(ku, kv)|base.F64_lt(ku, kv) != 1 {
		goto ba
	}
	goto k
cT:
	if iP == 0 {
		goto k
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D5
	qI = Fn3680(m, b+1312)
	a = m.M
	if qI == 0 {
		goto k
	}
	goto p
hg:
	if base.B2i32(dw == 0) != 0 {
		c0 = 1
		goto cs
	}
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Eh
	qL = Fn3680(m, b+1232)
	a = m.M
	c0 = base.B2i32(qL == 0)
	goto cs
hi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 2
	HD = *(*float64)(unsafe.Add(a, uint32(l3)))
	fT = base.B2i32(iR != 7) | base.B2i32(base.I32_trunc_sat_f64_u(HD) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(fT)
	if fT != 1 {
		goto ct
	}
	Ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = El
	Fn3806(m, b+8176, b+1216, 84000, 1674584)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	HE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = HE
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iS
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Eq
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Eo
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = En
	Fn2464(m, b+8176, b+1200, b+1184, b+1168)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = iT
	goto ct
ba:
	iV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = iV
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Ex
	iW = 4684443176738488320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iV
	Fn2472(m, b+5168, b+1136, b+1120)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if Ey != 1 {
		goto cu
	}
	HF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	if base.F64_ne(HF, float64(0)) != 0 {
		goto cu
	}
	Ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = EC
	Fn3806(m, b+8176, b+1104, 151440, 1182320)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = dy
	iX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = iX
	iY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dy
	ED = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = EE
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iY
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = EG
	Fn2469(m, b+8176, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = EI
hk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = base.F64_convert_i32_u(l1)
	qZ = 2
	*(*uint8)(unsafe.Add(a, uint32(fR)+1472)) = uint8(qZ)
	*(*int64)(unsafe.Add(a, uint32(fR)+1464)) = 4607182418800017408
	goto k
hj:
	if dx == 0 {
		goto ba
	}
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Ev
	qO = Fn3680(m, b+1152)
	a = m.M
	if qO != 0 {
		goto k
	}
	goto ba
cu:
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = EK
	qS = Fn3786(m, b+1024, 151456, 5)
	a = m.M
	if qS == 0 {
		goto hl
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qT == 0 {
		goto c2
	}
	iZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = iZ
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = i0
	EL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	EM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = EM
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = EL
	Fn1559(m, b+8176, b+1008, 151472, b+992, 1182392, 1)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = EO
hm:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i8
	goto hk
hl:
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if D8 != 1 {
		goto hn
	}
	fU = base.I32_wrap_i64(i1)
	if fU == 72 {
		goto ho
	}
	if fU != 0 {
		goto hp
	}
	Fn3694(m, 42, 85048)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	E7 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = E8
	goto hm
hn:
	if i1 == 0 {
		goto c3
	}
	i6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = i6
	i7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = i7
	E3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = E4
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = E6
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i6
	Fn1764(m, b+5824, b+976, b+960, b+944)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	bD = b + 5824
	goto bb
hp:
	i4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = i4
	i5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = i5
	EX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	EY = *(*int64)(unsafe.Add(a, uint32(l2)))
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = EY
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = EX
	Fn1764(m, b+8176, b+864, b+848, b+832)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = E2
	bD = b + 5936
	goto bb
ho:
	HG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(aV, float64(-1)) == 0 {
		goto cv
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) == 0 {
		goto cv
	}
	bC = base.I32_trunc_sat_f64_u(aV)
hq:
	if 2147483646 < uint32(bC) {
		goto cw
	}
	if base.F64_ne(aV, base.F64_convert_i32_u(bC)) != 0 {
		goto cw
	}
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = dA
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dA
	Fn3771(m, base.I32_trunc_sat_f64_u(HG), bC, b+880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = dB
hr:
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = EW
	bD = b + 5936
	goto bb
cv:
	if base.F64_gt(aV, float64(0)) != 0 {
		goto hs
	}
	fV = 0
ht:
	bC = fV
	goto hq
hs:
	fV = -1
	goto ht
cw:
	i2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = i2
	i3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = i3
	EP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	EQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ES
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = EQ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = EP
	Fn1764(m, b+8176, b+928, b+912, b+896)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = EU
	goto hr
cU:
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(fZ))))
	q9 = 0
	ra = *(*int32)(unsafe.Add(a, _consts[63]))
	rb = *(*int32)(unsafe.Add(a, _consts[66]))
	rc = *(*int32)(unsafe.Add(a, uint32(ra+rb+bE*24)+8))
	kx = dK
	f0 = rc + 8
	bG = bE
	c1 = q8
	c2 = aC
	goto cV
N:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jd
	goto O
cX:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	if rh&4 == 0 {
		goto e
	}
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	if jc == 5 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = jc
	ri = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(ri)
	goto cZ
cY:
	if ak&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ak)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(ak)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ak))
	goto O
q:
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Fn
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c5 == 72 {
		goto hu
	}
	if c5 != 7 {
		goto hv
	}
	HI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if c2 != base.I32_trunc_sat_f64_u(HI) {
		goto j
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(f2)+6)))
	if bG != rn {
		goto j
	}
	ro = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	HJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if ro != base.I32_trunc_sat_f64_u(HJ) {
		goto j
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if rp != rq {
		goto j
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	if rr&1 != 0 {
		goto j
	}
	Fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Fp
	rs = m.G0
	l = rs - 48
	m.G0 = l
	f3 = *(*int32)(unsafe.Add(a, _consts[63]))
	HK = *(*float64)(unsafe.Add(a, uint32(b+688)))
	f4 = f3 + base.I32_trunc_sat_f64_u(HK)
	rt = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	c6 = f3 + rt
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(f4)+6)))
	if ru != 0 {
		goto hw
	}
	f5 = c6 + z*20
	kA = *(*float64)(unsafe.Add(a, uint32(f5)+8))
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(f5)+17)))
	if aG != 58 {
		goto hx
	}
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aG
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = kA
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = aG
	jf = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = jf
	*(*int64)(unsafe.Add(a, uint32(l))) = jf
	Fn3784(m, l+32, l)
	a = m.M
	Fq = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Fr
cx:
	m.G0 = l + 48
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	HM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	bN = Ft
	bT = HM
hy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = bT
	FV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = FY
	Fn3806(m, b+8176, b+608, 84000, 1674656)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	HP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = HP
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jj
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	F1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F3
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F0
	Fn2464(m, b+8176, b+592, b+576, b+560)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = bO
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = bO
	if 1 < uint64(bO+-1) {
		goto hz
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	kC = float64(0)
	if base.F64_gt(kB, kC)|base.F64_lt(kB, kC) == 1 {
		goto cy
	}
bc:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = dC
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = GA
	if 1 < uint64(dC+-1) {
		goto hA
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	kF = float64(0)
	if base.F64_gt(kE, kF)|base.F64_lt(kE, kF) == 1 {
		goto bd
	}
	goto e
c1:
	if je == 0 {
		goto e
	}
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Fl
	rm = Fn3680(m, b+752)
	a = m.M
	if rm == 0 {
		goto e
	}
	goto q
F:
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	HO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	bN = FU
	bT = HO
	goto hy
G:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = jh
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = FO
	if base.I32_wrap_i64(jh) != 0 {
		goto hB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = base.F64_convert_i32_u(f8)
	ji = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ji
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = FP
	Fn2157(m, b+8176, b+704, P)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = FR
hB:
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = FT
	goto F
be:
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jg
	goto G
j:
	FI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = FL
	Fn2471(m, b+8176, b+672, b+656)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = FN
	goto F
hv:
	if c5&-129 != 67 {
		goto j
	}
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if FB != 1 {
		goto j
	}
	FC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = FF
	Fn1679(m, b+8176, b+640, b+624)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = FH
	goto F
hu:
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if Fu != 1 {
		goto j
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if base.F64_gt(aW, float64(-1)) == 0 {
		goto cz
	}
	if base.F64_lt(aW, float64(4.294967296e+09)) == 0 {
		goto cz
	}
	P = base.I32_trunc_sat_f64_u(aW)
hC:
	if 2147483646 < uint32(P) {
		goto cA
	}
	if base.F64_ne(aW, base.F64_convert_i32_u(P)) != 0 {
		goto cA
	}
	HN = *(*float64)(unsafe.Add(a, uint32(l3)))
	f8 = base.I32_trunc_sat_f64_u(HN)
	c7 = f + f8
	rv = *(*int32)(unsafe.Add(a, uint32(c7)))
	if uint32(rv) <= uint32(P) {
		goto be
	}
	rw = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if uint32(rw) <= uint32(P) {
		goto be
	}
	rx = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	al = *(*int64)(unsafe.Add(a, uint32(f+rx+P<<3)))
	if al == 0 {
		goto be
	}
	if 18444492273895866367 < uint64(al) {
		goto hD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = al
	goto G
hw:
	f6 = z << 3
	Fs = int64(*(*uint8)(unsafe.Add(a, uint32(c6+z+f6&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Fs
	HL = *(*float64)(unsafe.Add(a, uint32(c6+f6+z&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = HL
	goto cx
hx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kA
	goto cx
cz:
	if base.F64_gt(aW, float64(0)) != 0 {
		goto hE
	}
	f7 = 0
hF:
	P = f7
	goto hC
hE:
	f7 = -1
	goto hF
cA:
	Fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Fy
	Fn2471(m, b+8176, b+736, b+720)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = FA
	goto F
hD:
	if al&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(al)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(al)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(al))
	goto G
cy:
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f9 != 72 {
		goto hG
	}
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if F6 != 1 {
		goto bf
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if base.F64_gt(aX, float64(-1)) == 0 {
		goto cB
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) == 0 {
		goto cB
	}
	Q = base.I32_trunc_sat_f64_u(aX)
hH:
	if 2147483646 < uint32(Q) {
		goto cC
	}
	if base.F64_ne(aX, base.F64_convert_i32_u(Q)) != 0 {
		goto cC
	}
	HQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	gb = base.I32_trunc_sat_f64_u(HQ)
	c8 = f + gb
	rF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if uint32(rF) <= uint32(Q) {
		goto bg
	}
	rG = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if uint32(rG) <= uint32(Q) {
		goto bg
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	am = *(*int64)(unsafe.Add(a, uint32(f+rH+Q<<3)))
	if am == 0 {
		goto bg
	}
	if 18444492273895866367 < uint64(am) {
		goto hI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = am
bh:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = jm
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Gq
	if base.I32_wrap_i64(jm) != 0 {
		goto hJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = base.F64_convert_i32_u(gb)
	jn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jn
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Gr
	Fn2157(m, b+8176, b+432, Q)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Gt
hJ:
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Gv
bi:
	kD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	if jo != 1 {
		goto hK
	}
	bH = base.B2i32(bN != 1) | base.F64_ne(kD, bT)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(bH)
	goto bc
hz:
	if bO == 0 {
		goto bc
	}
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = F5
	rE = Fn3680(m, b+544)
	a = m.M
	if rE == 0 {
		goto bc
	}
	goto cy
bg:
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jl
	goto bh
bf:
	Gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Gn
	Fn2471(m, b+8176, b+496, b+480)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Gp
	goto bi
hG:
	if f9&-129 != 67 {
		goto bf
	}
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if Gd != 1 {
		goto bf
	}
	Ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Gh
	Fn1679(m, b+8176, b+528, b+512)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Gj
	goto bi
cB:
	if base.F64_gt(aX, float64(0)) != 0 {
		goto hL
	}
	ga = 0
hM:
	Q = ga
	goto hH
hL:
	ga = -1
	goto hM
cC:
	F7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Ga
	Fn2471(m, b+8176, b+464, b+448)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Gb
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Gc
	goto bi
hI:
	if am&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(am)), float64(2.251799813685248e+15))
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(am)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(am))
	goto bh
hK:
	gc = base.I32_wrap_i64(bN)
	gd = base.I32_wrap_i64(jo)
	if gd&-129 != 67 {
		goto hN
	}
	if gc&-129 == 67 {
		Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = Gw
		Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = Gx
		Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = Gy
		Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = Gz
		rM = Fn3787(m, b+416, b+400)
		a = m.M
		bH = base.B2i32(rM == 0)
		goto bj
	}
hN:
	if gd != gc {
		bH = 1
		goto bj
	}
	bH = base.B2i32(base.I32_trunc_sat_f64_u(kD) != base.I32_trunc_sat_f64_u(bT))
	goto bj
bd:
	GD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = GD
	GE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = GF
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = GH
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = GI
	Fn470(m, b+8176, l1, b+368, b+352, b+336)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = base.F64_convert_i32_u(l1)
	rP = 2
	*(*uint8)(unsafe.Add(a, uint32(f1)+1472)) = uint8(rP)
	jp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f1)+1464)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = jp
	goto e
hA:
	if dC == 0 {
		goto e
	}
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = GC
	rN = Fn3680(m, b+384)
	a = m.M
	if rN == 0 {
		goto e
	}
	goto bd
	goto bd
}
func Fn2502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, l, F, G, H, I, J, n, o, K, L, N, O int32
	var P, Q, R, p, q, S, T, U, V, W, X, r, s, Y, Z, aa int32
	var h, ab, ac, ad, i, ae, af, ag, j, ah, ai, aj, t, ak, al, am int32
	var an, u, v, ao, ap, aq, ar, k, as, at, au, av int32
	var c, aw, ax, w, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var d, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, e, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, g, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var y, z, cc, A, B, cd, ce, cf, cg float64
	_, _, _, _ = ac, af, ai, at
	C = m.G0
	b = C - 3024
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+944)) < 131073 {
		goto e
	}
	Fn1427(m, b+944)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l + -11 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if l == 72 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	Fn3806(m, b+896, b+144, 497256, 1725352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if V == 6 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn2468(m, b+864, b+128, b+112, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
b:
	m.G0 = b + 3024
	return
a:
	return
f:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto b
c:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	Fn2206(m, b+928, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto b
d:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	Fn2122(m, b+928, b+432, b+416, b+400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	aj = 0
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(cf))+12))
	if ak == aj {
		goto o
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	Fn3806(m, b+912, b+832, 497256, 1722688)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if am == 6 {
		goto p
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	Fn2468(m, b+864, b+816, b+800, b+784, b+768)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bN
q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
r:
	ag = m.G0
	j = ag - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561850
	ah = *(*int32)(unsafe.Add(a, _consts[585]))
	ai = Fn3668(m, ah, 33561868, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561850
	ae = *(*int32)(unsafe.Add(a, _consts[585]))
	af = Fn3668(m, ae, 33561868, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561850
	ab = *(*int32)(unsafe.Add(a, _consts[585]))
	ac = Fn3668(m, ab, 33561868, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	Fn1927(m, b+848, b+624)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(x+-1) {
		goto u
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto i
	}
	goto d
j:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn1927(m, b+880, b+384)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(w+-1) {
		goto v
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+880))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	Fn3806(m, b+912, b+352, 497256, 1722544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if H == 6 {
		goto x
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn2468(m, b+864, b+336, b+320, b+304, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	goto f
v:
	if w == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	F = Fn3680(m, b+368)
	a = m.M
	if F == 0 {
		goto c
	}
	goto w
x:
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+912))
	n = base.I32_trunc_sat_f64_u(cc)
	o = *(*int32)(unsafe.Add(a, uint32(J+n)))
	if 2646 <= uint32(o) {
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	K = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[586])))
	m.T0[K].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(n)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto y
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	Fn3806(m, b+912, b+592, 497256, 1722616)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if P == 6 {
		goto z
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	Fn2468(m, b+864, b+576, b+560, b+544, b+528)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
A:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bd
	goto g
u:
	if x == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	N = Fn3680(m, b+608)
	a = m.M
	if N == 0 {
		goto d
	}
	goto i
z:
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+912))
	p = base.I32_trunc_sat_f64_u(cd)
	q = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if 2646 <= uint32(q) {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[586])))
	m.T0[S].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(p)|8589934592, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto A
m:
	X = *(*int32)(unsafe.Add(a, _consts[63]))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+896))
	r = base.I32_trunc_sat_f64_u(ce)
	s = *(*int32)(unsafe.Add(a, uint32(X+r)))
	if 2646 <= uint32(s) {
		goto r
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Y = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[586])))
	m.T0[Y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(r)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
B:
	ar = m.G0
	k = ar - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561850
	as = *(*int32)(unsafe.Add(a, _consts[585]))
	at = Fn3668(m, as, 33561868, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bT
	Fn1919(m, b+928, b+672, b+656, b+640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
p:
	cg = *(*float64)(unsafe.Add(a, uint32(b)+912))
	u = base.I32_trunc_sat_f64_u(cg)
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if 2646 <= uint32(v) {
		goto B
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[586])))
	m.T0[ao].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+864, base.I64_extend_i32_u(u)|8589934592, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
	goto h
}
