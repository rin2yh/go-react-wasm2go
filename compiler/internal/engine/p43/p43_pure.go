package p43

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p42"
	"unsafe"
)

func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var oc, b, od, oe, of, og, oh, oi, es, c, ax, oj, ay, cb, ok, et int32
	var eu, ev, ol, om, on, oo, op, ew, az, oq, aA, cc, or, ex, ey, ez int32
	var os, ot, eA, eB, ou, ov, ow, ox, eC, eD, eE, eF, U, oy, aB, cd int32
	var oz, eG, eH, eI, eJ, oA, aC, e, oB, oC, oD, oE, oF, oG, oH, oI int32
	var oJ, oK, ce, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, eK, aD int32
	var oW, aE, cf, oX, eL, eM, eN, oY, eO, aF, oZ, aG, cg, o0, eP, eQ int32
	var eR, o1, eS, V, o2, aH, ch, o3, eT, eU, eV, eW, o4, eX, W, o5 int32
	var aI, ci, o6, eY, eZ, e0, e1, o7, o8, o9, e2, e3, e4, e5, aJ, pa int32
	var aK, cj, pb, e6, e7, e8, pc, pd, e9, X, pe, aL, ck, pf, fa, fb int32
	var fc, fd, pg, ph, pi, fe, ff, fg, fh, aM, pj, aN, cl, pk, fi, fj int32
	var fk, pl, pm, fl, Y, pn, aO, cm, po, fm, fn, fo, fp, pp, fq, aP int32
	var pq, aQ, cn, pr, fr, fs, ft, ps, fu, aR, pt, aS, co, pu, fv, fw int32
	var fx, pv, pw, px, cp, py, pz, fy, aT, pA, aU, cq, pB, fz, fA, fB int32
	var pC, pD, pE, pF, pG, fC, fD, fE, pH, fF, fG, fH, pI, fI, aV, pJ int32
	var aW, cr, pK, fJ, fK, fL, pL, pM, fM, pN, pO, pP, pQ, fN, fO, fP int32
	var pR, pS, pT, pU, fQ, fR, fS, pV, cs, pW, pX, ct, pY, cu, pZ, p0 int32
	var p1, p2, p3, fT, fU, aX, p4, aY, cv, p5, fV, fW, fX, p6, fY, p7 int32
	var p8, fZ, f0, f1, f2, aZ, p9, a0, cw, qa, f3, f4, f5, qb, f6, qc int32
	var qd, qe, qf, qg, qh, qi, qj, f7, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, f8, a1, qA, a2, cx, qB, f9, ga int32
	var gb, qC, qD, qE, gc, gd, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, ge, gf, gg, qS, qT, qU, gh, a3, qV, a4, cy, qW, gi int32
	var gj, gk, qX, qY, qZ, q0, q1, q2, q3, gl, q4, q5, q6, q7, cz, gm int32
	var a5, q8, a6, cA, q9, gn, gp, gq, ra, gr, cB, rb, rc, Z, rd, re int32
	var rf, rg, rh, gs, gt, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int32
	var rt, gu, ru, gv, gw, a7, rv, a8, cC, rw, gx, gy, gz, rx, ry, gA int32
	var aa, rz, a9, cD, rA, gB, gC, gD, gE, rB, rC, ba, cE, gF, rD, gG int32
	var u, q, gH, bb, rE, bc, cF, rF, gI, gJ, gK, rG, rH, gL, bd, rI int32
	var be, cG, rJ, gM, gN, gO, rK, rL, rM, gP, bf, rN, bg, cH, rO, gQ int32
	var gR, gS, rP, rQ, rR, gT, bh, rS, bi, cI, rT, gU, gV, gW, rU, rV int32
	var rW, rX, rY, gX, gY, gZ, rZ, g0, g1, g2, r0, g3, bj, r1, bk, cJ int32
	var r2, g4, g5, g6, r3, r4, g7, bl, r5, bm, cK, r6, g8, g9, ha, r7 int32
	var hb, ab, r8, bn, cL, r9, hc, hd, he, sa, sb, ac, ad, hf, bo, sc int32
	var bp, cM, sd, hg, hh, hi, se, sf, hj, bq, sg, br, cN, sh, hk, hl int32
	var hm, si, hn, sj, sk, sl, sm, sn, so, sp, sq, sr, ae, bs, ho, ss int32
	var st, su, sv, sw, sx, hp, bt, sy, bu, cO, sz, hq, hr, hs, sA, sB int32
	var ht, bv, sC, bw, cP, sD, hu, hv, hw, sE, sF, sG, sH, hx, bx, sI int32
	var by, cQ, sJ, hy, hz, hA, sK, sL, hB, bz, sM, bA, cR, sN, hC, hD int32
	var hE, sO, sP, hF, bB, sQ, bC, cS, sR, hG, hH, hI, sS, sT, hJ, bD int32
	var sU, bE, cT, sV, hK, hL, hM, sW, sX, sY, hN, af, sZ, bF, cU, s0 int32
	var hO, hP, hQ, hR, s1, s2, s3, s4, hS, bG, s5, bH, cV, s6, hT, hU int32
	var hV, s7, s8, s9, hW, bI, ta, bJ, cW, tb, hX, hY, hZ, tc, td, h0 int32
	var bK, te, bL, cX, tf, h1, h2, h3, tg, th, ti, h4, bM, tj, bN, cY int32
	var tk, h5, h6, h7, tl, tm, tn, to, h8, ag, tp, bO, cZ, tq, h9, ia int32
	var ib, ic, tr, ts, id, ah, tt, bP, c0, tu, ie, ig, ih, ii, tv, ij int32
	var ai, tw, bQ, c1, tx, ik, il, im, in, ty, io, aj, tz, bR, c2, tA int32
	var ip, iq, ir, is, tB, tC, tD, it, iu, iv, iw, ak, tE, bS, c3, tF int32
	var ix, iy, iz, iA, tG, iB, al, tH, bT, c4, tI, iC, iD, iE, iF, tJ int32
	var iG, bU, tK, bV, c5, tL, iH, iI, iJ, tM, tN, tO, tP int32
	var d, iK, tQ, tR, tS, tT, tU, tV, tW, tX, tY, iL, tZ, t0, iM, iN int64
	var t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, iO, iP, ud, ue int64
	var c6, uf, ug, uh, iQ, iR, ui, uj, iS, iT, uk, ul, iU, um, un, uo int64
	var iV, up, uq, ur, us, ut, uu, iW, uv, iX, iY, uw, ux, iZ, uy, v int64
	var uz, uA, i0, uB, uC, uD, uE, uF, uG, uH, uI, uJ, i1, i2, i3, i4 int64
	var w, uK, uL, uM, uN, uO, i5, i6, c7, uP, uQ, B, i7, i8, i9, uR int64
	var uS, uT, uU, ja, uV, uW, uX, jb, jc, uY, uZ, u0, u1, jd, je, u2 int64
	var u3, u4, u5, u6, u7, u8, u9, va, vb, jf, jg, vc, vd, ve, vf, j int64
	var vg, vh, vi, vj, jh, ji, vk, vl, vm, vn, c8, vo, vp, vq, vr, vs int64
	var vt, vu, jj, jk, vv, vw, vx, vy, jl, jm, vz, jn, vA, vB, vC, vD int64
	var vE, vF, vG, vH, vI, vJ, vK, vL, vM, am, bW, jo, jp, vN, vO, vP int64
	var vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, jq, v2, v3, v4 int64
	var v5, v6, v7, jr, js, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, an int64
	var wi, wj, wk, jt, wl, ju, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv int64
	var ww, wx, jv, jw, wy, wz, wA, wB, bX, jx, wC, wD, wE, wF, wG, wH int64
	var wI, wJ, wK, wL, bY, bZ, jy, wM, wN, wO, wP, wQ, wR, jz, wS, jA int64
	var wT, jB, jC, c9, wU, jD, wV, wW, wX, wY, wZ, w0, w1, w2, b0, jE int64
	var w3, w4, w5, w6, w7, w8, w9, xa, xb, k, jF, xc, xd, jG, jH, da int64
	var xe, xf, xg, jI, jJ, xh, xi, xj, xk, xl, xm, xn, xo, db, xp, xq int64
	var xr, dc, xs, xt, xu, jK, jL, xv, xw, xx, xy, xz, xA, xB, xC, dd int64
	var xD, xE, xF, xG, xH, de, xI, xJ, xK, df, xL, xM, xN, jM, dg, xO int64
	var xP, xQ, xR, xS, dh, xT, xU, xV, di, xW, xX, xY, jN, xZ, b1, jO int64
	var jP, x0, x1, x2, x3, x4, x5, jQ, x6, x7, jR, x8, jS, jT, jU, x9 int64
	var ya, yb, yc, dj, jV, jW, jX, yd, ye, yf, yg, yh, yi, yj, yk, yl int64
	var jY, dk, b2, jZ, j0, j1, ym, dl, j2, j3, j4, yn, dm, j5, j6, j7 int64
	var yo, dn, j8, j9, ka, yp, do, kb, kc, kd, yq, dp, yr, ys, yt, yu int64
	var yv, yw, yx, dq, yy, yz, yA, yB, h, ke, yC, yD, kf, yE, yF, yG int64
	var yH, b3, yI, yJ, yK, yL, yM, kg, yN, yO, yP, yQ, kh, ki, kj, kk int64
	var kl, km, kn, ko, kp, kq, yR, yS, kr, ks, yT, yU, kt, ku, yV, yW int64
	var kv, kw, yX, yY, kx, ky, yZ, y0, kz, kA, y1, y2, kB, y3, y4, kC int64
	var kD, y5, y6, y7, y8, y9, za, zb, zc, dr, zd, ze, zf, zg, zh, ao int64
	var kE, kF, kG, ds, dt, kH, zi, zj, zk, zl, zm, kI, b4, zn, zo, zp int64
	var zq, zr, zs, zt, zu, zv, kJ, zw, zx, kK, kL, du, dv, kM, zy, zz int64
	var zA, zB, zC, kN, kO, kP, zD, zE, zF, zG, zH, zI, zJ, kQ, b5, zK int64
	var zL, zM, zN, zO, zP, zQ, kR, zR, zS, kS, kT, kU, zT, zU, zV, zW int64
	var zX, zY, kV, zZ, z0, z1, z2, kW, kX, kY, kZ, z3, z4, z5, z6, k0 int64
	var k1, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, k2, Ah, dw, dx, b6 int64
	var Ai, Aj, k3, Ak, Al, k4, Am, An, dy, Ao, Ap, Aq, k5, Ar, As, At int64
	var Au, Av, Aw, dz, Ax, k6, Ay, Az, AA, AB, AC, AD, AE, AF, dA, AG int64
	var AH, AI, k7, AJ, dB, dC, b7, AK, AL, AM, AN, AO, AP, AQ, AR, k8 int64
	var dD, AS, AT, AU, AV, ap, k9, la, lb, dE, dF, lc, AW, AX, AY, AZ int64
	var A0, ld, b8, A1, A2, A3, A4, A5, A6, A7, A8, A9, le, Ba, Bb, lf int64
	var lg, dG, dH, lh, Bc, Bd, Be, Bf, Bg, li, lj, lk, ll, lm, Bh, Bi int64
	var Bj, Bk, Bl, ln, b9, Bm, Bn, Bo, Bp, Bq, Br, Bs, lo, Bt, Bu, lp int64
	var C, Bv, Bw, Bx, lq, By, Bz, BA, BB, BC, BD, lr, BE, BF, ls, BG int64
	var BH, BI, BJ, BK, BL, n, BM, BN, x, BO, BP, BQ, BR, BS, BT, dI int64
	var dJ, lt, lu, BU, BV, BW, BX, BY, BZ, lv, lw, B0, B1, B2, B3, B4 int64
	var B5, B6, B7, B8, lx, B9, Ca, Cb, Cc, Cd, Ce, ly, Cf, aq, lz, Cg int64
	var lA, lB, dK, Ch, lC, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, lD int64
	var Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, dL, CF, lE int64
	var CG, CH, CI, CJ, CK, F, o, r, CL, CM, CN, CO, CP, CQ, dM, dN int64
	var CR, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, lF, lG, C3, C4 int64
	var C5, C6, C7, C8, lH, C9, Da, lI, lJ, lK, lL, Db, Dc, Dd, De, Df int64
	var Dg, Dh, Di, Dj, Dk, lM, lN, lO, lP, Dl, Dm, Dn, Do, Dp, Dq, Dr int64
	var Ds, Dt, Du, Dv, Dw, Dx, Dy, lQ, Dz, DA, DB, DC, DD, DE, DF, DG int64
	var DH, DI, DJ, DK, DL, DM, DN, DO, DP, DQ, DR, dO, DS, DT, DU, lR int64
	var DV, DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5, D6, D7, lS, lT, D8 int64
	var D9, lU, lV, lW, lX, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek int64
	var El, Em, En, dP, dQ, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, lY int64
	var lZ, Ey, Ez, EA, EB, EC, ED, l7, l8, EE, EF, EG, EH, EI, EJ, EK int64
	var EL, dR, dS, l9, ma, EM, EN, EO, mb, EP, EQ, ER, ES, ET, EU, mc int64
	var EV, EW, EX, EY, EZ, E0, dT, E1, E2, E3, E4, E5, E6, E7, E8, E9 int64
	var Fa, Fb, Fc, Fd, Fe, dU, dV, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn int64
	var Fo, Fp, Fq, dW, dX, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB int64
	var FC, FD, FE, FF, FG, FH, FI, md, FJ, FK, FL, FM, FN, FO, FP, me int64
	var FQ, FR, FS, FT, FU, FV, FW, mf, FX, FY, FZ, F0, F1, F2, mg, mh int64
	var mi, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh int64
	var Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, mj int64
	var mk, ml, Gs, Gt, Gu, Gv, mm, mn, G, mo, dY, mp, Gw, Gx, i, Gy float64
	var Gz, GA, GB, s, GC, mq, GD, GE, GF, GG, GH, GI, GJ, GK, GL, H float64
	var mr, dZ, ms, mt, d0, mu, GM, GN, GO, GP, GQ, I, mv, d1, mw, mx float64
	var d2, d3, GR, GS, ca, GT, my, GU, GV, GW, GX, GY, GZ, mz, mA, mB float64
	var d4, d5, mC, mD, G1, G2, G3, G4, J, mE, d6, mF, K, mG, d7, mH float64
	var d8, mI, mJ, G5, l, G6, mK, mL, L, mM, d9, mN, mO, mP, mQ, mR float64
	var N, mS, ea, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 float64
	var m6, G7, m7, m8, G8, ar, as, at, au, G9, O, m9, eb, na, ec, ed float64
	var Ha, Hb, P, Hc, ee, g, nb, nc, nd, Hd, ne, nf, ng, ef, He, Hf float64
	var eg, nh, ni, Hg, Hh, Hi, nj, nk, Hj, Hk, Hl, nl, nm, Hm, Q, nn float64
	var eh, no, np, ei, av, ej, nq, Hn, Ho, Hp, Hq, Hr, ek, nr, f, el float64
	var ns, nt, nu, nv, Hs, Ht, nw, nx, ny, nz, nA, Hu, em, nB, nC, Hv float64
	var Hw, Hx, nD, nE, Hy, Hz, HA, nF, nG, HB, en, nH, nI, HC, HD, HE float64
	var HF, HG, nJ, p, nK, y, z, HH, HI, HJ, HK, HL, nL, nM, HM, HN float64
	var HO, aw, HP, R, nN, eo, nO, S, nP, ep, nQ, nR, nS, HQ, HR, HS float64
	var nT, HT, D, A, t, E, nU, HU, HV, HW, HX, nV, nW, nX, nY, nZ float64
	var n0, n1, HY, HZ, H0, n2, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia float64
	var n3, n4, Ib, Ic, n5, n6, Id, Ie, If, Ig, Ih, n7, Ii, Ij, Ik, Il float64
	var Im, In, Io, Ip, T, n8, eq, n9, oa, er, ob, Iq, Ir, Is float64
	_ = sj
	oc = m.G0
	b = oc - 8864
	m.G0 = b
	if 33030144 <= uint32(b+6736) {
		goto U
	}
	od = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(od-(b+6736)) < 131073 {
		goto U
	}
	Fn8678(m, b+6736)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
U:
	d = 0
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
	of = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if of != 0 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
b3:
	og = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if og != 0 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
b4:
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(iK+-1) {
		goto b5
	}
	mk = *(*float64)(unsafe.Add(a, uint32(l3)))
	ml = float64(0)
	if base.F64_gt(mk, ml)|base.F64_lt(mk, ml) == 1 {
		goto V
	}
g:
	mj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mj
	*(*int64)(unsafe.Add(a, uint32(l0))) = mj
	m.G0 = b + 8864
	return
a:
	return
b6:
	Fn10017(m, 42, 96824)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn10017(m, 42, 96824)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	oi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if oi == 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	es = 0
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	Gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	tS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if tS == 7 {
		goto b9
	}
	ax = es
ca:
	if ax == 0 {
		ay = es
		goto cb
	}
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(c+ax)+6)))
	ay = oj
cb:
	if ay == 0 {
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+ay<<2&28)+uint32(_consts[56])))
	if int32(uint32(cb)>>16) != ay {
		goto W
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c+ax)+12))
	et = c + ok
	eu = cb & 65535
	ev = eu << 3
	*(*int64)(unsafe.Add(a, uint32(et+ev+cb&65528)+8)) = 0
	ol = 1
	*(*uint8)(unsafe.Add(a, uint32(et+eu+ev&524224))) = uint8(ol)
cc:
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tY
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iL == 0 {
		goto X
	}
	if iL != 7 {
		goto cd
	}
	Gt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Gt) == 0 {
		goto X
	}
cd:
	tZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = t0
	Fn10157(m, b+8848, b+5400, 97528, 4009992)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iM
	t1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = t2
	Fn10157(m, b+6656, b+5384, 128032, 4010064)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t6
	Fn10157(m, b+6624, b+5368, 207456, 4010136)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = t8
	ew = 0
	Gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	t9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t9 == 7 {
		goto ce
	}
	az = ew
cf:
	if az == 0 {
		aA = ew
		goto cg
	}
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(c+az)+6)))
	aA = oq
cg:
	if aA == 0 {
		goto Y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+aA<<2&28)+uint32(_consts[65])))
	if int32(uint32(cc)>>16) != aA {
		goto Y
	}
	or = *(*int32)(unsafe.Add(a, uint32(c+az)+12))
	ex = c + or
	ey = cc & 65535
	ez = ey << 3
	ua = int64(*(*uint8)(unsafe.Add(a, uint32(ex+ey+ez&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ua
	Gv = *(*float64)(unsafe.Add(a, uint32(ex+ez+cc&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Gv
ch:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iO
	ud = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ue
	Fn10157(m, b+8848, b+5336, 451352, 4010280)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c6
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uf
	if 1 < uint64(c6+-1) {
		goto ci
	}
	eA = 1
	mm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	mn = float64(0)
	if base.F64_gt(mm, mn)|base.F64_lt(mm, mn) == eA {
		goto Z
	}
	aC = eA
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	e = c + l1
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	Gy = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = iW
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uv
	Fn10157(m, b+8848, b+5192, 449600, 4010424)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = iX
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ux
	Fn9900(m, b+6592, b+5176, b+5160)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iZ
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uy
	if base.I32_wrap_i64(iZ) != 0 {
		goto aa
	}
	Gz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(Gz) != 0 {
		goto aa
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = v
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	Fn8818(m, b+8848, b+232, b+216, b+200)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i0
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uB
	if i0&4294967167 != 67 {
		goto cj
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = uD
ck:
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = uJ
	Fn10157(m, b+8848, b+168, 80, 4010496)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i1
	Fn10157(m, b+8848, b+152, 368, 4010568)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i4
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i3
	Fn8818(m, b+6544, b+136, b+120, b+104)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if uK&4294967167 != 67 {
		goto cl
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = uM
cm:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i6
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 4691498055659159552
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4691498605414973440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = i5
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c7
	Fn10143(m, b+6512, 5, b+6160)
	a = m.M
	i7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = B
	i8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = B
	i9 = 4680773831558692864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uS
	Fn9123(m, b+6144, b+72, b+56, b+40, b+24)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = uU
	Fn10015(m, b+8)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	if iK == 0 {
		goto g
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = tR
	oh = Fn10003(m, b+5448)
	a = m.M
	if oh == 0 {
		goto g
	}
	goto V
ab:
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = C6
	sl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if sl != 6 {
		goto cn
	}
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = C8
	Fn8778(m, b+5528, b+1528)
	a = m.M
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if 1 < uint64(lH+-1) {
		goto co
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	nW = float64(0)
	if base.F64_gt(nV, nW)|base.F64_lt(nV, nW) == 1 {
		goto ac
	}
ad:
	sr = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	ae = Fn10049(m, sr, 72)
	a = m.M
	bs = c + ae
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ae + 16
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = ho
	Dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Dw
	Fn10109(m, ae, ho, b+1400)
	a = m.M
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Dy
	Fn10109(m, ae, 1, b+1384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs))) = 2
	lQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = lQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(ae)
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	DC = *(*int64)(unsafe.Add(a, uint32(l2)))
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = DD
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = DC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = DB
	Fn9302(m, b+8848, b+1368, b+1352, b+1336)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = DF
cp:
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = DH
cq:
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = DP
	Fn9876(m, b+8848, b+1320, b+1304, b+1288, b+1272)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	nX = float64(0)
	if base.F64_gt(A, nX)|base.F64_lt(A, nX) != 1 {
		goto j
	}
	DQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = DR
	Fn10157(m, b+8848, b+1256, 127208, 4014528)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dO
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = DS
	if 1 < uint64(dO+-1) {
		goto cr
	}
	nY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nZ = float64(0)
	if base.F64_gt(nY, nZ)|base.F64_lt(nY, nZ) == 1 {
		goto ae
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = D
	if ac == 0 {
		goto cs
	}
	n2 = float64(0)
	if base.F64_gt(D, n2)|base.F64_lt(D, n2) == 1 {
		goto af
	}
ag:
	mc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(mc+-1) {
		goto ct
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	n4 = float64(0)
	if base.F64_gt(n3, n4)|base.F64_lt(n3, n4) == 1 {
		goto ah
	}
k:
	Fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Fm
	h4 = 0
	Ig = *(*float64)(unsafe.Add(a, uint32(l2)))
	Fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Fn == 7 {
		goto cu
	}
	bM = h4
cv:
	if bM == 0 {
		bN = h4
		goto cw
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(c+bM)+6)))
	bN = tj
cw:
	if bN == 0 {
		goto ai
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+bN<<2&28)+uint32(_consts[105])))
	if int32(uint32(cY)>>16) != bN {
		goto ai
	}
	tk = *(*int32)(unsafe.Add(a, uint32(c+bM)+12))
	h5 = c + tk
	h6 = cY & 65535
	h7 = h6 << 3
	Fo = int64(*(*uint8)(unsafe.Add(a, uint32(h5+h6+h7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Fo
	Ih = *(*float64)(unsafe.Add(a, uint32(h5+h7+cY&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Ih
cx:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dW
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Fs
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dW
	Ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Fy
	Fn9933(m, b+8848, b+600, b+584, b+568, b+552, b+536)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	if 1 < uint64(o+-1) {
		goto cy
	}
	n7 = float64(0)
	if base.F64_gt(t, n7)|base.F64_lt(t, n7) == 1 {
		goto ak
	}
r:
	ts = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ts == 0 {
		goto b6
	}
	id = 0
	Ij = *(*float64)(unsafe.Add(a, uint32(l2)))
	FI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if FI == 7 {
		goto cz
	}
	ah = id
cA:
	if ah == 0 {
		bP = id
		goto cB
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah)+6)))
	bP = tt
cB:
	if bP == 0 {
		goto al
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+bP<<2&28)+uint32(_consts[106])))
	if int32(uint32(c0)>>16) != bP {
		goto al
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	tu = *(*int32)(unsafe.Add(a, uint32(c+ah)+12))
	ie = c + tu
	ig = c0 & 65535
	ih = 3
	ii = ig << (uint(ih) % 32)
	Ik = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(ie+ii+c0&65528)+8)) = Ik
	*(*uint8)(unsafe.Add(a, uint32(ie+ig+ii&524224))) = uint8(md)
	if uint32(base.I32_wrap_i64(md)) < uint32(ih) {
		goto am
	}
	Fn10056(m, ah)
	a = m.M
am:
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = FO
	ij = 0
	Il = *(*float64)(unsafe.Add(a, uint32(l2)))
	FP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if FP == 7 {
		goto cC
	}
	ai = ij
cD:
	if ai == 0 {
		bQ = ij
		goto cE
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	bQ = tw
cE:
	if bQ == 0 {
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+bQ<<2&28)+uint32(_consts[107])))
	if int32(uint32(c1)>>16) != bQ {
		goto an
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	tx = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	ik = c + tx
	il = c1 & 65535
	im = 3
	in = il << (uint(im) % 32)
	Im = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(ik+in+c1&65528)+8)) = Im
	*(*uint8)(unsafe.Add(a, uint32(ik+il+in&524224))) = uint8(me)
	if uint32(base.I32_wrap_i64(me)) < uint32(im) {
		goto ao
	}
	Fn10056(m, ai)
	a = m.M
ao:
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = FV
	if aC != 0 {
		goto cF
	}
	io = 0
	In = *(*float64)(unsafe.Add(a, uint32(l2)))
	FW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if FW == 7 {
		goto cG
	}
	aj = io
cH:
	if aj == 0 {
		bR = io
		goto cI
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj)+6)))
	bR = tz
cI:
	if bR == 0 {
		goto ap
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+bR<<2&28)+uint32(_consts[108])))
	if int32(uint32(c2)>>16) != bR {
		goto ap
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	tA = *(*int32)(unsafe.Add(a, uint32(c+aj)+12))
	ip = c + tA
	iq = c2 & 65535
	ir = 3
	is = iq << (uint(ir) % 32)
	Io = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(ip+is+c2&65528)+8)) = Io
	*(*uint8)(unsafe.Add(a, uint32(ip+iq+is&524224))) = uint8(mf)
	if uint32(base.I32_wrap_i64(mf)) < uint32(ir) {
		goto aq
	}
	Fn10056(m, aj)
	a = m.M
aq:
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F2
cF:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.I32_wrap_i64(mg) != 4 {
		goto cJ
	}
	mh = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = mh
	mi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = mi
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mi
	Fn9070(m, b+8848, 6, b+360, b+344)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = F5
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F6
	Ip = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	er = Ip
cK:
	ob = float64(0)
	if base.F64_gt(er, ob)|base.F64_lt(er, ob) != 1 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d4
	iw = 0
	Iq = *(*float64)(unsafe.Add(a, uint32(l2)))
	F9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if F9 == 7 {
		goto cM
	}
	ak = iw
cN:
	if ak == 0 {
		bS = iw
		goto cO
	}
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	bS = tE
cO:
	if bS == 0 {
		goto ar
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+bS<<2&28)+uint32(_consts[113])))
	if int32(uint32(c3)>>16) != bS {
		goto ar
	}
	tF = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	ix = c + tF
	iy = c3 & 65535
	iz = 3
	iA = iy << (uint(iz) % 32)
	*(*float64)(unsafe.Add(a, uint32(ix+iA+c3&65528)+8)) = d4
	*(*uint8)(unsafe.Add(a, uint32(ix+iy+iA&524224))) = uint8(bY)
	if uint32(base.I32_wrap_i64(bY)) < uint32(iz) {
		goto as
	}
	Fn10056(m, ak)
	a = m.M
as:
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Gf
cL:
	if r == 0 {
		goto at
	}
	if r != 7 {
		goto cP
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto at
	}
cP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = E
	iB = 0
	Ir = *(*float64)(unsafe.Add(a, uint32(l2)))
	Gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Gg == 7 {
		goto cQ
	}
	al = iB
cR:
	if al == 0 {
		bT = iB
		goto cS
	}
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(c+al)+6)))
	bT = tH
cS:
	if bT == 0 {
		goto au
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+bT<<2&28)+uint32(_consts[116])))
	if int32(uint32(c4)>>16) != bT {
		goto au
	}
	tI = *(*int32)(unsafe.Add(a, uint32(c+al)+12))
	iC = c + tI
	iD = c4 & 65535
	iE = 3
	iF = iD << (uint(iE) % 32)
	*(*float64)(unsafe.Add(a, uint32(iC+iF+c4&65528)+8)) = E
	*(*uint8)(unsafe.Add(a, uint32(iC+iD+iF&524224))) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < uint32(iE) {
		goto av
	}
	Fn10056(m, al)
	a = m.M
av:
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Gm
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 0
	iG = 0
	Is = *(*float64)(unsafe.Add(a, uint32(l2)))
	Gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Gn == 7 {
		goto cT
	}
	bU = iG
cU:
	if bU == 0 {
		bV = iG
		goto cV
	}
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(c+bU)+6)))
	bV = tK
cV:
	if bV == 0 {
		goto aw
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+bV<<2&28)+uint32(_consts[119])))
	if int32(uint32(c5)>>16) != bV {
		goto aw
	}
	tL = *(*int32)(unsafe.Add(a, uint32(c+bU)+12))
	iH = c + tL
	iI = c5 & 65535
	iJ = iI << 3
	*(*int64)(unsafe.Add(a, uint32(iH+iJ+c5&65528)+8)) = 0
	tM = 1
	*(*uint8)(unsafe.Add(a, uint32(iH+iI+iJ&524224))) = uint8(tM)
	goto g
s:
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = C4
	goto ab
cW:
	Fn10017(m, 42, 96824)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	nU = float64(0)
	if base.F64_gt(A, nU)|base.F64_lt(A, nU) != 0 {
		goto cX
	}
	CL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CM
	hf = 0
	HU = *(*float64)(unsafe.Add(a, uint32(l2)))
	CN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if CN == 7 {
		goto cY
	}
	bo = hf
cZ:
	if bo == 0 {
		bp = hf
		goto c0
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(c+bo)+6)))
	bp = sc
c0:
	if bp == 0 {
		goto ax
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+bp<<2&28)+uint32(_consts[120])))
	if int32(uint32(cM)>>16) != bp {
		goto ax
	}
	sd = *(*int32)(unsafe.Add(a, uint32(c+bo)+12))
	hg = c + sd
	hh = cM & 65535
	hi = hh << 3
	CO = int64(*(*uint8)(unsafe.Add(a, uint32(hg+hh+hi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = CO
	HV = *(*float64)(unsafe.Add(a, uint32(hg+hi+cM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HV
c1:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dM
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = CS
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dM
	CT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = CW
	Fn9876(m, b+8848, b+1704, b+1688, b+1672, b+1656)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
cX:
	CX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CY
	hj = 0
	HW = *(*float64)(unsafe.Add(a, uint32(l2)))
	CZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if CZ == 7 {
		goto c2
	}
	bq = hj
c3:
	if bq == 0 {
		br = hj
		goto c4
	}
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(c+bq)+6)))
	br = sg
c4:
	if br == 0 {
		goto ay
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+br<<2&28)+uint32(_consts[121])))
	if int32(uint32(cN)>>16) != br {
		goto ay
	}
	sh = *(*int32)(unsafe.Add(a, uint32(c+bq)+12))
	hk = c + sh
	hl = cN & 65535
	hm = hl << 3
	C0 = int64(*(*uint8)(unsafe.Add(a, uint32(hk+hl+hm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = C0
	HX = *(*float64)(unsafe.Add(a, uint32(hk+hm+cN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HX
c5:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lF
	if j != 1 {
		goto c6
	}
	if base.F64_eq(s, float64(139)) != 0 {
		goto l
	}
	if base.F64_eq(s, float64(66)) != 0 {
		goto l
	}
	goto s
d:
	BO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = BP
	gH = 0
	HH = *(*float64)(unsafe.Add(a, uint32(l2)))
	BQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if BQ == 7 {
		goto c7
	}
	bb = gH
c8:
	if bb == 0 {
		bc = gH
		goto c9
	}
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(c+bb)+6)))
	bc = rE
c9:
	if bc == 0 {
		goto az
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+bc<<2&28)+uint32(_consts[122])))
	if int32(uint32(cF)>>16) != bc {
		goto az
	}
	rF = *(*int32)(unsafe.Add(a, uint32(c+bb)+12))
	gI = c + rF
	gJ = cF & 65535
	gK = gJ << 3
	BR = int64(*(*uint8)(unsafe.Add(a, uint32(gI+gJ+gK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = BR
	HI = *(*float64)(unsafe.Add(a, uint32(gI+gK+cF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HI
da:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dI
	lt = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = lt
	lu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dI
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = BV
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lt
	Fn9870(m, b+8848, b+2072, b+2056, b+2040)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if q != 0 {
		goto db
	}
	gL = 0
	HJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	BW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if BW == 7 {
		goto dc
	}
	bd = gL
dd:
	if bd == 0 {
		be = gL
		goto de
	}
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(c+bd)+6)))
	be = rI
de:
	if be == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+be<<2&28)+uint32(_consts[125])))
	if int32(uint32(cG)>>16) != be {
		goto aA
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c+bd)+12))
	gM = c + rJ
	gN = cG & 65535
	gO = gN << 3
	BX = int64(*(*uint8)(unsafe.Add(a, uint32(gM+gN+gO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = BX
	HK = *(*float64)(unsafe.Add(a, uint32(gM+gO+cG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HK
df:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lv
	B0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = B1
	Fn9881(m, b+8848, b+2008, b+1992)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
db:
	rM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if rM == 0 {
		goto cW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	gP = 0
	HL = *(*float64)(unsafe.Add(a, uint32(l2)))
	B2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B2 == 7 {
		goto dg
	}
	bf = gP
dh:
	if bf == 0 {
		bg = gP
		goto di
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(c+bf)+6)))
	bg = rN
di:
	if bg == 0 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+bg<<2&28)+uint32(_consts[126])))
	if int32(uint32(cH)>>16) != bg {
		goto aB
	}
	rO = *(*int32)(unsafe.Add(a, uint32(c+bf)+12))
	gQ = c + rO
	gR = cH & 65535
	gS = gR << 3
	*(*int64)(unsafe.Add(a, uint32(gQ+gS+cH&65528)+8)) = 0
	rP = 1
	*(*uint8)(unsafe.Add(a, uint32(gQ+gR+gS&524224))) = uint8(rP)
dj:
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B8
	lx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(lx+-1) {
		goto dk
	}
	nL = *(*float64)(unsafe.Add(a, uint32(l5)))
	nM = float64(0)
	if base.F64_gt(nL, nM)|base.F64_lt(nL, nM) != 1 {
		goto t
	}
	aq = k
	aw = l
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	lz = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	HP = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = HP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lz
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Cg
	Fn10157(m, b+8848, b+1912, 442360, 4013952)
	a = m.M
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lA
	Fn10157(m, b+8848, b+1896, 442392, 4014024)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dK
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ch
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_wrap_i64(lC) == 4 {
		goto dl
	}
	if dK&4294967295 != 4 {
		goto dm
	}
dl:
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Cl
	Fn9070(m, b+8848, 6, b+1848, b+1832)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Cn
dn:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if 1 < uint64(lD+-1) {
		goto do
	}
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nS = float64(0)
	if base.F64_gt(nR, nS)|base.F64_lt(nR, nS) == 1 {
		goto aD
	}
u:
	g7 = 0
	HR = *(*float64)(unsafe.Add(a, uint32(l2)))
	CB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if CB == 7 {
		goto dp
	}
	bl = g7
dq:
	if bl == 0 {
		bm = g7
		goto dr
	}
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bl)+6)))
	bm = r5
dr:
	if bm == 0 {
		goto aE
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+bm<<2&28)+uint32(_consts[127])))
	if int32(uint32(cK)>>16) != bm {
		goto aE
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(c+bl)+12))
	g8 = c + r6
	g9 = cK & 65535
	ha = g9 << 3
	CC = int64(*(*uint8)(unsafe.Add(a, uint32(g8+g9+ha&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = CC
	HS = *(*float64)(unsafe.Add(a, uint32(g8+ha+cK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HS
ds:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dL
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CF
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	lE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = lE
	hb = 0
	HT = *(*float64)(unsafe.Add(a, uint32(l2)))
	CG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if CG == lE {
		goto dt
	}
	ab = hb
du:
	if ab == 0 {
		bn = hb
		goto dv
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	bn = r8
dv:
	if bn == 0 {
		goto aF
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+bn<<2&28)+uint32(_consts[128])))
	if int32(uint32(cL)>>16) != bn {
		goto aF
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	hc = c + r9
	hd = cL & 65535
	he = hd << 3
	*(*int64)(unsafe.Add(a, uint32(hc+he+cL&65528)+8)) = 0
	sa = 7
	*(*uint8)(unsafe.Add(a, uint32(hc+hd+he&524224))) = uint8(sa)
	Fn10056(m, ab)
	a = m.M
	F = x
	D = y
	ac = u
	ad = q
	o = aq
	A = z
	r = dL
	t = aw
	E = nT
	goto h
aG:
	gG = 1
	x = 2
	y = float64(1)
	u = gG
	q = gG
	z = float64(0)
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	if 1 < uint64(h+-1) {
		goto dw
	}
	el = float64(0)
	if base.F64_gt(g, el)|base.F64_lt(g, el) != 1 {
		goto v
	}
	nJ = el
dx:
	n = 0
	p = nJ
e:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	if 1 < uint64(h+-1) {
		goto dy
	}
	ba = 1
	nK = float64(0)
	if base.F64_gt(g, nK)|base.F64_lt(g, nK) == ba {
		x = h
		y = g
		u = ba
		q = ba
		z = f
		goto d
	}
	F = h
	D = g
	ac = 1
	ad = ba
	o = k
	A = f
	r = n
	t = l
	E = p
	goto h
w:
	f8 = 0
	He = *(*float64)(unsafe.Add(a, uint32(l2)))
	y9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y9 == 7 {
		goto dz
	}
	a1 = f8
dA:
	if a1 == 0 {
		a2 = f8
		goto dB
	}
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(c+a1)+6)))
	a2 = qA
dB:
	if a2 == 0 {
		goto aH
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+a2<<2&28)+uint32(_consts[129])))
	if int32(uint32(cx)>>16) != a2 {
		goto aH
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c+a1)+12))
	f9 = c + qB
	ga = cx & 65535
	gb = ga << 3
	za = int64(*(*uint8)(unsafe.Add(a, uint32(f9+ga+gb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = za
	Hf = *(*float64)(unsafe.Add(a, uint32(f9+gb+cx&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Hf
dC:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dr
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zd
	if 1 < uint64(dr+-1) {
		goto dD
	}
	eg = float64(0)
	nh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_gt(nh, eg)|base.F64_lt(nh, eg) == 1 {
		goto aI
	}
	f = eg
	goto c
aJ:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = y8
	qz = Fn10003(m, b+3480)
	a = m.M
	if qz == 0 {
		goto w
	}
	f = float64(0)
	goto c
dE:
	if h == 0 {
		goto w
	}
	goto aJ
aK:
	ef = float64(0)
	if base.F64_gt(g, ef)|base.F64_lt(g, ef) == 1 {
		f = ef
		goto c
	}
	goto w
x:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(kf+-1) {
		goto dF
	}
	nc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	nd = float64(0)
	if base.F64_gt(nc, nd)|base.F64_lt(nc, nd) == 1 {
		goto aL
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
	if 1 < uint64(ke) {
		goto dE
	}
	goto aK
dG:
	Fn10017(m, 42, 96824)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn10017(m, 42, 96824)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96968)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn10017(m, 42, 96824)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ax = base.I32_trunc_sat_f64_u(Gs)
	goto ca
W:
	tT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = tW
	Fn9166(m, b+8848, b+5432, 445048, b+5416, 4009920, 1)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto cc
ce:
	az = base.I32_trunc_sat_f64_u(Gu)
	goto cf
Y:
	ub = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = uc
	Fn9162(m, b+8848, b+5352, 450824, 4010208)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	goto ch
Z:
	iQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = iQ
	iR = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = iR
	ui = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = iQ
	Fn9303(m, b+6576, b+5304, b+5288, 366778255)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.I32_wrap_i64(iS) != 4 {
		goto dI
	}
	iT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = iT
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ul
	iU = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = iT
	Fn9070(m, b+6560, 7, b+5256, b+5240)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
dJ:
	eF = 0
	Gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	uo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uo == 7 {
		goto dK
	}
	U = eF
dL:
	if U == 0 {
		aB = eF
		goto dM
	}
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	aB = oy
dM:
	if aB == 0 {
		goto aM
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+aB<<2&28)+uint32(_consts[148])))
	if int32(uint32(cd)>>16) != aB {
		goto aM
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	oz = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	eG = c + oz
	eH = cd & 65535
	eI = 3
	eJ = eH << (uint(eI) % 32)
	Gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(eG+eJ+cd&65528)+8)) = Gx
	*(*uint8)(unsafe.Add(a, uint32(eG+eH+eJ&524224))) = uint8(iV)
	if uint32(base.I32_wrap_i64(iV)) < uint32(eI) {
		goto aN
	}
	Fn10056(m, U)
	a = m.M
aN:
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uu
	aC = 0
	goto q
ci:
	eB = 1
	if c6 == 0 {
		aC = eB
		goto q
	}
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = uh
	ou = Fn10003(m, b+5320)
	a = m.M
	if ou == 0 {
		aC = eB
		goto q
	}
	goto Z
dI:
	if iS == 1 {
		eC = b + 6576
		goto dN
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = un
	Fn9067(m, b+8848, b+5272)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	eC = b + 8848
dN:
	G = *(*float64)(unsafe.Add(a, uint32(eC)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto dO
	}
	eE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_s(eE | 4)
	goto dJ
dO:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		eD = 0
		goto dQ
	}
	mo = float64(4.294967296e+09)
	dY = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), mo)), G)
	if base.F64_lt(dY, float64(0)) != 0 {
		goto dR
	}
	mp = dY
dS:
	eD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mp))
dQ:
	eE = eD
	goto dP
dR:
	mp = base.F64_add(dY, mo)
	goto dS
dK:
	U = base.I32_trunc_sat_f64_u(Gw)
	goto dL
aM:
	up = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = up
	uq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = us
	Fn9166(m, b+8848, b+5224, 450824, b+5208, 4010352, 1)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto aN
aa:
	ja = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ja
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ce = base.I32_wrap_i64(uV)
	if uint32(ce+-80) < 12 {
		goto m
	}
	if ce == 72 {
		goto m
	}
	if ce == 195 {
		goto m
	}
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = uX
	Fn9115(m, b+8848, b+5144)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = jb
	Fn10116(m, b+5128)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if oM != 0 {
		goto dT
	}
	GA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(GA) == 0 {
		goto m
	}
dT:
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = uZ
	Fn9207(m, b+8848, b+5112)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u1
dU:
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = u7
	oP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if oP != 0 {
		goto dV
	}
	GB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(GB) == 0 {
		goto dW
	}
dV:
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = u9
	Fn9207(m, b+8848, b+5064)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vb
dX:
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if oS != 0 {
		goto dY
	}
	GC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(GC) == 0 {
		goto dZ
	}
dY:
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = vh
	Fn9207(m, b+8848, b+5016)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vj
d0:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	mq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if vo != 0 {
		goto d1
	}
	GD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(GD) == 0 {
		goto d2
	}
d1:
	Fn10117(m)
	a = m.M
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = vq
	Fn9116(m, b+8848, b+4968)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
d2:
	eK = 0
	GE = *(*float64)(unsafe.Add(a, uint32(l2)))
	vr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if vr == 7 {
		goto d3
	}
	aD = eK
d4:
	if aD == 0 {
		aE = eK
		goto d5
	}
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(c+aD)+6)))
	aE = oW
d5:
	if aE == 0 {
		goto aO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+aE<<2&28)+uint32(_consts[169])))
	if int32(uint32(cf)>>16) != aE {
		goto aO
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c+aD)+12))
	eL = c + oX
	eM = cf & 65535
	eN = eM << 3
	vs = int64(*(*uint8)(unsafe.Add(a, uint32(eL+eM+eN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vs
	GF = *(*float64)(unsafe.Add(a, uint32(eL+eN+cf&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GF
d6:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jj
	eO = 0
	GG = *(*float64)(unsafe.Add(a, uint32(l2)))
	vv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if vv == 7 {
		goto d7
	}
	aF = eO
d8:
	if aF == 0 {
		aG = eO
		goto d9
	}
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+aF)+6)))
	aG = oZ
d9:
	if aG == 0 {
		goto aP
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+aG<<2&28)+uint32(_consts[170])))
	if int32(uint32(cg)>>16) != aG {
		goto aP
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c+aF)+12))
	eP = c + o0
	eQ = cg & 65535
	eR = eQ << 3
	vw = int64(*(*uint8)(unsafe.Add(a, uint32(eP+eQ+eR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vw
	GH = *(*float64)(unsafe.Add(a, uint32(eP+eR+cg&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GH
ea:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jl
	eS = 0
	GI = *(*float64)(unsafe.Add(a, uint32(l2)))
	vz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if vz == 7 {
		goto eb
	}
	V = eS
ec:
	if V == 0 {
		aH = eS
		goto ed
	}
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	aH = o2
ed:
	if aH == 0 {
		goto aQ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+aH<<2&28)+uint32(_consts[171])))
	if int32(uint32(ch)>>16) != aH {
		goto aQ
	}
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	eT = c + o3
	eU = ch & 65535
	eV = 3
	eW = eU << (uint(eV) % 32)
	GJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(eT+eW+ch&65528)+8)) = GJ
	*(*uint8)(unsafe.Add(a, uint32(eT+eU+eW&524224))) = uint8(jn)
	if uint32(base.I32_wrap_i64(jn)) < uint32(eV) {
		goto aR
	}
	Fn10056(m, V)
	a = m.M
aR:
	vE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = s
	eX = 0
	GK = *(*float64)(unsafe.Add(a, uint32(l2)))
	vG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if vG == 7 {
		goto ee
	}
	W = eX
ef:
	if W == 0 {
		aI = eX
		goto eg
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	aI = o5
eg:
	if aI == 0 {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+aI<<2&28)+uint32(_consts[172])))
	if int32(uint32(ci)>>16) != aI {
		goto aS
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	eY = c + o6
	eZ = ci & 65535
	e0 = 3
	e1 = eZ << (uint(e0) % 32)
	*(*float64)(unsafe.Add(a, uint32(eY+e1+ci&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(eY+eZ+e1&524224))) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(e0) {
		goto aT
	}
	Fn10056(m, W)
	a = m.M
aT:
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vM
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	bW = am & 4294967295
	if bW != 4 {
		goto eh
	}
	jo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jo
	jp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = jp
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = jp
	Fn9070(m, b+8848, 6, b+4840, b+4824)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vQ
	GL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	d0 = GL
ei:
	mu = float64(0)
	if base.F64_gt(d0, mu)|base.F64_lt(d0, mu) != 1 {
		goto ej
	}
	vT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vU
	e5 = 0
	GM = *(*float64)(unsafe.Add(a, uint32(l2)))
	vV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if vV == 7 {
		goto ek
	}
	aJ = e5
el:
	if aJ == 0 {
		aK = e5
		goto em
	}
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(c+aJ)+6)))
	aK = pa
em:
	if aK == 0 {
		goto aU
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+aK<<2&28)+uint32(_consts[179])))
	if int32(uint32(cj)>>16) != aK {
		goto aU
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c+aJ)+12))
	e6 = c + pb
	e7 = cj & 65535
	e8 = e7 << 3
	vW = int64(*(*uint8)(unsafe.Add(a, uint32(e6+e7+e8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vW
	GN = *(*float64)(unsafe.Add(a, uint32(e6+e8+cj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GN
en:
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = v0
	pd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if pd == 0 {
		goto dH
	}
	e9 = 0
	GO = *(*float64)(unsafe.Add(a, uint32(l2)))
	v1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v1 == 7 {
		goto eo
	}
	X = e9
ep:
	if X == 0 {
		aL = e9
		goto eq
	}
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	aL = pe
eq:
	if aL == 0 {
		goto aV
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+aL<<2&28)+uint32(_consts[180])))
	if int32(uint32(ck)>>16) != aL {
		goto aV
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	pf = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	fa = c + pf
	fb = ck & 65535
	fc = 3
	fd = fb << (uint(fc) % 32)
	GP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(fa+fd+ck&65528)+8)) = GP
	*(*uint8)(unsafe.Add(a, uint32(fa+fb+fd&524224))) = uint8(jq)
	if uint32(base.I32_wrap_i64(jq)) < uint32(fc) {
		goto aW
	}
	Fn10056(m, X)
	a = m.M
aW:
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v7
ej:
	if bW != 4 {
		goto er
	}
	jr = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = jr
	js = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = js
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = js
	Fn9070(m, b+8848, 6, b+4744, b+4728)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wb
	GQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	d2 = GQ
es:
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) == 1 {
		goto et
	}
	d4 = d3
	bY = 0
eu:
	bZ = 1
	jy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if uint64(bZ) < uint64(jy+-1) {
		goto ev
	}
	d5 = float64(0)
	mC = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_gt(mC, d5)|base.F64_lt(mC, d5) == 1 {
		goto aX
	}
	k = bZ
	l = d5
f:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if jF != 0 {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 0
aY:
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = da
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = xe
	if 1 < uint64(da+-1) {
		goto ex
	}
	mK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	mL = float64(0)
	if base.F64_gt(mK, mL)|base.F64_lt(mK, mL) == 1 {
		goto aZ
	}
y:
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = db
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xp
	if 1 < uint64(db+-1) {
		goto ey
	}
	mO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	mP = float64(0)
	if base.F64_gt(mO, mP)|base.F64_lt(mO, mP) != 1 {
		goto z
	}
a0:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = de
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xI
	if 1 < uint64(de+-1) {
		goto ez
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	mX = float64(0)
	if base.F64_gt(mW, mX)|base.F64_lt(mW, mX) != 1 {
		goto A
	}
a1:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dh
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xT
	if 1 < uint64(dh+-1) {
		goto eA
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	m4 = float64(0)
	if base.F64_gt(m3, m4)|base.F64_lt(m3, m4) != 1 {
		goto B
	}
a2:
	g = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
	ke = h + -1
	if 1 < uint64(ke) {
		goto eB
	}
	nb = float64(0)
	if base.F64_gt(g, nb)|base.F64_lt(g, nb) == 1 {
		goto aK
	}
	goto x
cj:
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = uF
	Fn9072(m, b+8848, b+184)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto ck
cl:
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uO
	Fn9072(m, b+8848, b+88)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto cm
m:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = jd
	je = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = je
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = je
	Fn9878(m, b+8848, b+5096, b+5080)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u5
	goto dU
dW:
	jf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = jf
	jg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = jg
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = vd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = jg
	Fn9878(m, b+8848, b+5048, b+5032)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vf
	goto dX
dZ:
	jh = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = jh
	ji = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = ji
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = ji
	Fn9878(m, b+8848, b+5000, b+4984)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vn
	goto d0
d3:
	aD = base.I32_trunc_sat_f64_u(GE)
	goto d4
aO:
	vt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = vu
	Fn9162(m, b+8848, b+4952, 450648, 4010640)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	goto d6
d7:
	aF = base.I32_trunc_sat_f64_u(GG)
	goto d8
aP:
	vx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = vy
	Fn9162(m, b+8848, b+4936, 450664, 4010712)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto ea
eb:
	V = base.I32_trunc_sat_f64_u(GI)
	goto ec
aQ:
	vA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = vD
	Fn9166(m, b+8848, b+4920, 450648, b+4904, 4010784, 1)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto aR
ee:
	W = base.I32_trunc_sat_f64_u(GK)
	goto ef
aS:
	vH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = vK
	Fn9166(m, b+8848, b+4888, 450664, b+4872, 4010856, 1)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	goto aT
eh:
	if am == 1 {
		e2 = b + 6608
		goto eC
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = vS
	Fn9067(m, b+8848, b+4856)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	e2 = b + 8848
eC:
	H = *(*float64)(unsafe.Add(a, uint32(e2)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto eD
	}
	e4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
eE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	mt = base.F64_convert_i32_u(e4 & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mt
	d0 = mt
	goto ei
eD:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		e3 = 0
		goto eF
	}
	mr = float64(4.294967296e+09)
	dZ = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), mr)), H)
	if base.F64_lt(dZ, float64(0)) != 0 {
		goto eG
	}
	ms = dZ
eH:
	e3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ms))
eF:
	e4 = e3
	goto eE
eG:
	ms = base.F64_add(dZ, mr)
	goto eH
ek:
	aJ = base.I32_trunc_sat_f64_u(GM)
	goto el
aU:
	vX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = vY
	Fn9162(m, b+8848, b+4808, 450872, 4010928)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto en
eo:
	X = base.I32_trunc_sat_f64_u(GO)
	goto ep
aV:
	v2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = v5
	Fn9166(m, b+8848, b+4792, 450912, b+4776, 4011000, 1)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto aW
er:
	if am == 1 {
		fe = b + 6608
		goto eI
	}
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = wd
	Fn9067(m, b+8848, b+4760)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	fe = b + 8848
eI:
	I = *(*float64)(unsafe.Add(a, uint32(fe)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto eJ
	}
	fg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
eK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	mx = base.F64_convert_i32_u(fg & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mx
	d2 = mx
	goto es
eJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		ff = 0
		goto eL
	}
	mv = float64(4.294967296e+09)
	d1 = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), mv)), I)
	if base.F64_lt(d1, float64(0)) != 0 {
		goto eM
	}
	mw = d1
eN:
	ff = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mw))
eL:
	fg = ff
	goto eK
eM:
	mw = base.F64_add(d1, mv)
	goto eN
et:
	fh = 0
	GR = *(*float64)(unsafe.Add(a, uint32(l2)))
	we = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if we == 7 {
		goto eO
	}
	aM = fh
eP:
	if aM == 0 {
		aN = fh
		goto eQ
	}
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(c+aM)+6)))
	aN = pj
eQ:
	if aN == 0 {
		goto a3
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+aN<<2&28)+uint32(_consts[227])))
	if int32(uint32(cl)>>16) != aN {
		goto a3
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c+aM)+12))
	fi = c + pk
	fj = cl & 65535
	fk = fj << 3
	wf = int64(*(*uint8)(unsafe.Add(a, uint32(fi+fj+fk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = wf
	GS = *(*float64)(unsafe.Add(a, uint32(fi+fk+cl&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GS
eR:
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wi
	ca = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	wj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wk
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.B2i32(jt == 0) == 0 {
		goto eS
	}
	my = float64(1)
eT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = my
	pm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if pm == 0 {
		goto dG
	}
	fl = 0
	GU = *(*float64)(unsafe.Add(a, uint32(l2)))
	wl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wl == 7 {
		goto eU
	}
	Y = fl
eV:
	if Y == 0 {
		aO = fl
		goto eW
	}
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	aO = pn
eW:
	if aO == 0 {
		goto a4
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+aO<<2&28)+uint32(_consts[228])))
	if int32(uint32(cm)>>16) != aO {
		goto a4
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	po = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	fm = c + po
	fn = cm & 65535
	fo = 3
	fp = fn << (uint(fo) % 32)
	GV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(fm+fp+cm&65528)+8)) = GV
	*(*uint8)(unsafe.Add(a, uint32(fm+fn+fp&524224))) = uint8(ju)
	if uint32(base.I32_wrap_i64(ju)) < uint32(fo) {
		goto a5
	}
	Fn10056(m, Y)
	a = m.M
a5:
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wt
	fq = 0
	GW = *(*float64)(unsafe.Add(a, uint32(l2)))
	wu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wu == 7 {
		goto eX
	}
	aP = fq
eY:
	if aP == 0 {
		aQ = fq
		goto eZ
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(c+aP)+6)))
	aQ = pq
eZ:
	if aQ == 0 {
		goto a6
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+aQ<<2&28)+uint32(_consts[229])))
	if int32(uint32(cn)>>16) != aQ {
		goto a6
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c+aP)+12))
	fr = c + pr
	fs = cn & 65535
	ft = fs << 3
	wv = int64(*(*uint8)(unsafe.Add(a, uint32(fr+fs+ft&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = wv
	GX = *(*float64)(unsafe.Add(a, uint32(fr+ft+cn&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GX
e0:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jv
	fu = 0
	GY = *(*float64)(unsafe.Add(a, uint32(l2)))
	wy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wy == 7 {
		goto e1
	}
	aR = fu
e2:
	if aR == 0 {
		aS = fu
		goto e3
	}
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(c+aR)+6)))
	aS = pt
e3:
	if aS == 0 {
		goto a7
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+aS<<2&28)+uint32(_consts[230])))
	if int32(uint32(co)>>16) != aS {
		goto a7
	}
	pu = *(*int32)(unsafe.Add(a, uint32(c+aR)+12))
	fv = c + pu
	fw = co & 65535
	fx = fw << 3
	wz = int64(*(*uint8)(unsafe.Add(a, uint32(fv+fw+fx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = wz
	GZ = *(*float64)(unsafe.Add(a, uint32(fv+fx+co&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = GZ
e4:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bX
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bX
	if 1 < uint64(bX+-1) {
		goto e5
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	mA = float64(0)
	if base.F64_gt(mz, mA)|base.F64_lt(mz, mA) == 1 {
		goto a8
	}
C:
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	wJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = wI
	Fn9870(m, b+8848, b+4600, b+4584, b+4568)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	d4 = ca
	bY = an
	goto eu
eO:
	aM = base.I32_trunc_sat_f64_u(GR)
	goto eP
a3:
	wg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = wh
	Fn9162(m, b+8848, b+4712, 450728, 4011072)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto eR
eS:
	GT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	my = base.F64_convert_i32_u(base.B2i32(jt == 7) & base.B2i32(base.I32_trunc_sat_f64_u(GT) == 0))
	goto eT
eU:
	Y = base.I32_trunc_sat_f64_u(GU)
	goto eV
a4:
	wm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = wp
	Fn9166(m, b+8848, b+4696, 450728, b+4680, 4011144, 1)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto a5
eX:
	aP = base.I32_trunc_sat_f64_u(GW)
	goto eY
a6:
	ww = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = wx
	Fn9162(m, b+8848, b+4664, 451088, 4011216)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	goto e0
e1:
	aR = base.I32_trunc_sat_f64_u(GY)
	goto e2
a7:
	wA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = wB
	Fn9162(m, b+8848, b+4648, 450728, 4011288)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto e4
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = an
	if 1 < uint64(an+-1) {
		goto e6
	}
	mB = float64(0)
	cp = base.F64_gt(ca, mB) | base.F64_lt(ca, mB) ^ 1
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(cp)
	goto C
e5:
	if bX == 0 {
		goto C
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = wD
	pw = Fn10003(m, b+4632)
	a = m.M
	if pw == 0 {
		goto C
	}
	goto a8
e6:
	if base.B2i32(an == 0) != 0 {
		cp = 1
		goto a9
	}
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = wF
	px = Fn10003(m, b+4616)
	a = m.M
	cp = base.B2i32(px == 0)
	goto a9
aX:
	fy = 0
	G1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	wO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wO == 7 {
		goto e7
	}
	aT = fy
e8:
	if aT == 0 {
		aU = fy
		goto e9
	}
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(c+aT)+6)))
	aU = pA
e9:
	if aU == 0 {
		goto ba
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+aU<<2&28)+uint32(_consts[251])))
	if int32(uint32(cq)>>16) != aU {
		goto ba
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c+aT)+12))
	fz = c + pB
	fA = cq & 65535
	fB = fA << 3
	wP = int64(*(*uint8)(unsafe.Add(a, uint32(fz+fA+fB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = wP
	G2 = *(*float64)(unsafe.Add(a, uint32(fz+fB+cq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = G2
fa:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jz
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	G3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = G3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = jA
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = wT
	G4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	Fn10157(m, b+8848, b+4520, 442360, 4011432)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = jB
	Fn10157(m, b+8848, b+4504, 442392, 4011504)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c9
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = wU
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_wrap_i64(jD) == 4 {
		goto fb
	}
	if c9&4294967295 != 4 {
		goto fc
	}
fb:
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = wY
	Fn9070(m, b+6544, 6, b+4456, b+4440)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
fd:
	b0 = 1
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if uint64(b0) < uint64(jE+-1) {
		goto fe
	}
	d8 = float64(0)
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.F64_gt(mI, d8)|base.F64_lt(mI, d8) == 1 {
		goto bb
	}
	k = b0
	l = d8
	goto f
ev:
	mD = float64(0)
	if jy == 0 {
		k = bZ
		l = mD
		goto f
	}
	wM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = wN
	pz = Fn10003(m, b+4552)
	a = m.M
	if pz == 0 {
		k = bZ
		l = mD
		goto f
	}
	goto aX
e7:
	aT = base.I32_trunc_sat_f64_u(G1)
	goto e8
ba:
	wQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = wR
	Fn9162(m, b+8848, b+4536, 444232, 4011360)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto fa
fc:
	if jD == 1 {
		fC = b + 6704
		goto ff
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = w0
	Fn9067(m, b+8848, b+4488)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	fC = b + 8848
ff:
	J = *(*float64)(unsafe.Add(a, uint32(fC)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto fg
	}
	fE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
fh:
	if c9 == 1 {
		fF = b + 6560
		goto fi
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = w2
	Fn9067(m, b+8784, b+4472)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	fF = b + 8784
fi:
	K = *(*float64)(unsafe.Add(a, uint32(fF)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto fj
	}
	fH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
fk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(fH & fE)
	goto fd
fg:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		fD = 0
		goto fl
	}
	mE = float64(4.294967296e+09)
	d6 = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), mE)), J)
	if base.F64_lt(d6, float64(0)) != 0 {
		goto fm
	}
	mF = d6
fn:
	fD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mF))
fl:
	fE = fD
	goto fh
fm:
	mF = base.F64_add(d6, mE)
	goto fn
fj:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		fG = 0
		goto fo
	}
	mG = float64(4.294967296e+09)
	d7 = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), mG)), K)
	if base.F64_lt(d7, float64(0)) != 0 {
		goto fp
	}
	mH = d7
fq:
	fG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mH))
fo:
	fH = fG
	goto fk
fp:
	mH = base.F64_add(d7, mG)
	goto fq
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	fI = 0
	G5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	w5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w5 == 7 {
		goto fr
	}
	aV = fI
fs:
	if aV == 0 {
		aW = fI
		goto ft
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+aV)+6)))
	aW = pJ
ft:
	if aW == 0 {
		goto bc
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+aW<<2&28)+uint32(_consts[268])))
	if int32(uint32(cr)>>16) != aW {
		goto bc
	}
	pK = *(*int32)(unsafe.Add(a, uint32(c+aV)+12))
	fJ = c + pK
	fK = cr & 65535
	fL = fK << 3
	*(*int64)(unsafe.Add(a, uint32(fJ+fL+cr&65528)+8)) = 0
	pL = 1
	*(*uint8)(unsafe.Add(a, uint32(fJ+fK+fL&524224))) = uint8(pL)
fu:
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = xb
	k = jz
	l = G4
	goto f
fe:
	mJ = float64(0)
	if jE == 0 {
		k = b0
		l = mJ
		goto f
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = w4
	pI = Fn10003(m, b+4424)
	a = m.M
	if pI == 0 {
		k = b0
		l = mJ
		goto f
	}
	goto bb
fr:
	aV = base.I32_trunc_sat_f64_u(G5)
	goto fs
bc:
	w6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = w9
	Fn9166(m, b+8848, b+4408, 444232, b+4392, 4011576, 1)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto fu
ew:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	G6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	fM = base.B2i32(jF != 7) | base.B2i32(base.I32_trunc_sat_f64_u(G6) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(fM)
	if fM != 1 {
		goto aY
	}
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = xd
	Fn10157(m, b+8848, b+4376, 244688, 4011648)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jG
	goto aY
aZ:
	if bW != 4 {
		goto fv
	}
	jI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = jI
	jJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = jJ
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = jJ
	Fn9070(m, b+8848, 6, b+4328, b+4312)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xk
fw:
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xo
	goto y
ex:
	if da == 0 {
		goto y
	}
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = xg
	pO = Fn10003(m, b+4360)
	a = m.M
	if pO == 0 {
		goto y
	}
	goto aZ
fv:
	if am == 1 {
		fN = b + 6608
		goto fx
	}
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = xm
	Fn9067(m, b+8848, b+4344)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	fN = b + 8848
fx:
	L = *(*float64)(unsafe.Add(a, uint32(fN)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto fy
	}
	fP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
fz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(fP & 1)
	goto fw
fy:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		fO = 0
		goto fA
	}
	mM = float64(4.294967296e+09)
	d9 = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), mM)), L)
	if base.F64_lt(d9, float64(0)) != 0 {
		goto fB
	}
	mN = d9
fC:
	fO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mN))
fA:
	fP = fO
	goto fz
fB:
	mN = base.F64_add(d9, mM)
	goto fC
z:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dc
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xs
	if 1 < uint64(dc+-1) {
		goto fD
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	mR = float64(0)
	if base.F64_gt(mQ, mR)|base.F64_lt(mQ, mR) == 1 {
		goto bd
	}
D:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dd
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xD
	if 1 < uint64(dd+-1) {
		goto fE
	}
	mU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	mV = float64(0)
	if base.F64_gt(mU, mV)|base.F64_lt(mU, mV) == 1 {
		goto be
	}
E:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xH
	goto a0
ey:
	if db == 0 {
		goto z
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = xr
	pR = Fn10003(m, b+4296)
	a = m.M
	if pR != 0 {
		goto a0
	}
	goto z
bd:
	if bW != 4 {
		goto fF
	}
	jK = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = jK
	jL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = jL
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = xw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = jL
	Fn9070(m, b+8848, 6, b+4248, b+4232)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xy
fG:
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xC
	goto D
fD:
	if dc == 0 {
		goto D
	}
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = xu
	pS = Fn10003(m, b+4280)
	a = m.M
	if pS == 0 {
		goto D
	}
	goto bd
fF:
	if am == 1 {
		fQ = b + 6608
		goto fH
	}
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = xA
	Fn9067(m, b+8848, b+4264)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	fQ = b + 8848
fH:
	N = *(*float64)(unsafe.Add(a, uint32(fQ)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto fI
	}
	fS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
fJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(fS & 16)
	goto fG
fI:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		fR = 0
		goto fK
	}
	mS = float64(4.294967296e+09)
	ea = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), mS)), N)
	if base.F64_lt(ea, float64(0)) != 0 {
		goto fL
	}
	mT = ea
fM:
	fR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mT))
fK:
	fS = fR
	goto fJ
fL:
	mT = base.F64_add(ea, mS)
	goto fM
be:
	if j != 1 {
		goto fN
	}
	cs = base.F64_eq(s, float64(71))
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(cs)
	goto E
fE:
	if dd == 0 {
		goto E
	}
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = xF
	pV = Fn10003(m, b+4216)
	a = m.M
	if pV == 0 {
		goto E
	}
	goto be
fN:
	if base.I32_wrap_i64(j) != 1 {
		cs = 0
		goto bf
	}
	cs = base.B2i32(base.I32_trunc_sat_f64_u(s) == 71)
	goto bf
A:
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = df
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = xL
	if 1 < uint64(df+-1) {
		goto fO
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	mZ = float64(0)
	if base.F64_gt(mY, mZ)|base.F64_lt(mY, mZ) == 1 {
		goto bg
	}
F:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dg
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xO
	if 1 < uint64(dg+-1) {
		goto fP
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	m2 = float64(0)
	if base.F64_gt(m1, m2)|base.F64_lt(m1, m2) == 1 {
		goto bh
	}
G:
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xS
	goto a1
ez:
	if de == 0 {
		goto A
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = xK
	pW = Fn10003(m, b+4200)
	a = m.M
	if pW != 0 {
		goto a1
	}
	goto A
bg:
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if jM != 1 {
		goto fQ
	}
	ct = base.F64_eq(m0, float64(65))
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(ct)
	goto F
fO:
	if df == 0 {
		goto F
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = xN
	pX = Fn10003(m, b+4184)
	a = m.M
	if pX == 0 {
		goto F
	}
	goto bg
fQ:
	if base.I32_wrap_i64(jM) != 1 {
		ct = 0
		goto bi
	}
	ct = base.B2i32(base.I32_trunc_sat_f64_u(m0) == 65)
	goto bi
bh:
	if j != 1 {
		goto fR
	}
	cu = base.F64_eq(s, float64(147))
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(cu)
	goto G
fP:
	if dg == 0 {
		goto G
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = xQ
	pY = Fn10003(m, b+4168)
	a = m.M
	if pY == 0 {
		goto G
	}
	goto bh
fR:
	if base.I32_wrap_i64(j) != 1 {
		cu = 0
		goto bj
	}
	cu = base.B2i32(base.I32_trunc_sat_f64_u(s) == 147)
	goto bj
B:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = di
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xW
	if 1 < uint64(di+-1) {
		goto fS
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	m6 = float64(0)
	if base.F64_gt(m5, m6)|base.F64_lt(m5, m6) == 1 {
		goto bk
	}
H:
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = yB
	goto a2
eA:
	if dh == 0 {
		goto B
	}
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = xV
	pZ = Fn10003(m, b+4152)
	a = m.M
	if pZ != 0 {
		goto a2
	}
	goto B
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = i
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	G7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = G7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = jN
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = xZ
	Fn10157(m, b+6512, b+4120, 449760, 4011720)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = b1
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = jP
	x0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = x5
	Fn9933(m, b+6416, b+4104, b+4088, b+4072, b+4056, b+4040)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if 1 < uint64(jQ+-1) {
		goto fT
	}
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	m8 = float64(0)
	if base.F64_gt(m7, m8)|base.F64_lt(m7, m8) != 1 {
		goto I
	}
bl:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = yz
	goto H
fS:
	if di == 0 {
		goto H
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = xY
	p0 = Fn10003(m, b+4136)
	a = m.M
	if p0 == 0 {
		goto H
	}
	goto bk
I:
	jR = 2
	if base.B2i32(c8 == 0) == 0 {
		goto fU
	}
	dq = jR
	ee = float64(0)
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ee
	goto bl
fT:
	if jQ == 0 {
		goto I
	}
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = x7
	p3 = Fn10003(m, b+4024)
	a = m.M
	if p3 != 0 {
		goto bl
	}
	goto I
fU:
	fT = 0
	fU = base.B2i32(c8 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(mq) != fT)
	if fU != 1 {
		dq = jR
		ee = base.F64_convert_i32_u(fU)
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = mq
	G8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	x8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x8 == 7 {
		goto fV
	}
	aX = 0
fW:
	if aX == 0 {
		aY = fT
		goto fX
	}
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aX)+6)))
	aY = p4
fX:
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if aY == 0 {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+aY<<2&28)+uint32(_consts[318])))
	if int32(uint32(cv)>>16) != aY {
		goto bn
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(c+aX)+12))
	fV = c + p5
	fW = cv & 65535
	fX = fW << 3
	x9 = int64(*(*uint8)(unsafe.Add(a, uint32(fV+fW+fX&524224))))
	fY = fV + fX + cv&65528 + 8
	dj = x9
fY:
	au = *(*float64)(unsafe.Add(a, uint32(fY)))
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.I32_wrap_i64(jV) != 4 {
		goto fZ
	}
	jW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = jW
	jX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = jX
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ye
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = jX
	Fn9070(m, b+8848, 6, b+3976, b+3960)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	G9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ec = G9
f0:
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) != 1 {
		dk = 0
		P = ed
		goto f1
	}
	f2 = 0
	Ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	yh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if yh == 7 {
		goto f2
	}
	aZ = f2
f3:
	if aZ == 0 {
		a0 = f2
		goto f4
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aZ)+6)))
	a0 = p9
f4:
	if a0 == 0 {
		goto bo
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+a0<<2&28)+uint32(_consts[321])))
	if int32(uint32(cw)>>16) != a0 {
		goto bo
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c+aZ)+12))
	f3 = c + qa
	f4 = cw & 65535
	f5 = f4 << 3
	yi = int64(*(*uint8)(unsafe.Add(a, uint32(f3+f4+f5&524224))))
	f6 = f3 + f5 + cw&65528 + 8
	jY = yi
f5:
	Hb = *(*float64)(unsafe.Add(a, uint32(f6)))
	dk = jY
	P = Hb
f1:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = b2
	jZ = jS + -1
	if 3 < uint64(jZ) {
		goto J
	}
	switch base.I32_wrap_i64(jZ) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto f6
	}
	j0 = base.I64_reinterpret_f64(ar)
	if 18444492273895866367 < uint64(j0) {
		goto f7
	}
	j1 = j0
f8:
	dl = j1
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = dl
	j2 = jT + -1
	if 3 < uint64(j2) {
		goto K
	}
	switch base.I32_wrap_i64(j2) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto f9
	}
	j3 = base.I64_reinterpret_f64(as)
	if 18444492273895866367 < uint64(j3) {
		goto ga
	}
	j4 = j3
gb:
	dm = j4
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = dm
	j5 = jU + -1
	if 3 < uint64(j5) {
		goto L
	}
	switch base.I32_wrap_i64(j5) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto gc
	}
	j6 = base.I64_reinterpret_f64(at)
	if 18444492273895866367 < uint64(j6) {
		goto gd
	}
	j7 = j6
ge:
	dn = j7
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = dn
	j8 = dj + -1
	if 3 < uint64(j8) {
		goto M
	}
	switch base.I32_wrap_i64(j8) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto gf
	}
	j9 = base.I64_reinterpret_f64(au)
	if 18444492273895866367 < uint64(j9) {
		goto gg
	}
	ka = j9
gh:
	do = ka
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = do
	kb = dk + -1
	if 3 < uint64(kb) {
		goto N
	}
	switch base.I32_wrap_i64(kb) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto gi
	}
	kc = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(kc) {
		goto gj
	}
	kd = kc
gk:
	dp = kd
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = dp
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = yw
	Fn9895(m, b+8848, b+3928, b+3912, b+3896, 5, b+5880)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	Hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	dq = yx
	ee = Hc
	goto bm
fV:
	aX = base.I32_trunc_sat_f64_u(G8)
	goto fW
bn:
	ya = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = yb
	Fn9162(m, b+8848, b+4008, 444232, 4011792)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	fY = b + 8848
	dj = yc
	goto fY
fZ:
	if jV == 1 {
		fZ = b + 6608
		goto gl
	}
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = yg
	Fn9067(m, b+8848, b+3992)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	fZ = b + 8848
gl:
	O = *(*float64)(unsafe.Add(a, uint32(fZ)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto gm
	}
	f1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
gn:
	ec = base.F64_convert_i32_u(f1 & 1)
	goto f0
gm:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		f0 = 0
		goto gp
	}
	m9 = float64(4.294967296e+09)
	eb = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), m9)), O)
	if base.F64_lt(eb, float64(0)) != 0 {
		goto gq
	}
	na = eb
gr:
	f0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(na))
gp:
	f1 = f0
	goto gn
gq:
	na = base.F64_add(eb, m9)
	goto gr
f2:
	aZ = base.I32_trunc_sat_f64_u(Ha)
	goto f3
bo:
	yj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = yk
	Fn9162(m, b+8848, b+3944, 450840, 4011864)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	f6 = b + 8848
	jY = yl
	goto f5
J:
	dl = jS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ar)) | -2251799813685248
	goto bp
f6:
	if base.F64_ge(ar, float64(0)) == 0 {
		goto gs
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		goto J
	}
gs:
	ym = Fn9997(m, ar)
	a = m.M
	dl = ym
	goto bp
f7:
	j1 = 9221120237041090560
	goto f8
K:
	dm = jT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(as)) | -2251799813685248
	goto bq
f9:
	if base.F64_ge(as, float64(0)) == 0 {
		goto gt
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		goto K
	}
gt:
	yn = Fn9997(m, as)
	a = m.M
	dm = yn
	goto bq
ga:
	j4 = 9221120237041090560
	goto gb
L:
	dn = jU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(at)) | -2251799813685248
	goto br
gc:
	if base.F64_ge(at, float64(0)) == 0 {
		goto gu
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		goto L
	}
gu:
	yo = Fn9997(m, at)
	a = m.M
	dn = yo
	goto br
gd:
	j7 = 9221120237041090560
	goto ge
M:
	do = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(au)) | -2251799813685248
	goto bs
gf:
	if base.F64_ge(au, float64(0)) == 0 {
		goto gv
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		goto M
	}
gv:
	yp = Fn9997(m, au)
	a = m.M
	do = yp
	goto bs
gg:
	ka = 9221120237041090560
	goto gh
N:
	dp = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto bt
gi:
	if base.F64_ge(P, float64(0)) == 0 {
		goto gw
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto N
	}
gw:
	yq = Fn9997(m, P)
	a = m.M
	dp = yq
	goto bt
gj:
	kd = 9221120237041090560
	goto gk
eB:
	if h == 0 {
		goto x
	}
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = yD
	qd = Fn10003(m, b+3880)
	a = m.M
	if qd == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
	goto aJ
aL:
	yG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = yH
	Fn10157(m, b+8848, b+3848, 127208, 4011936)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b3
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = yI
	if b3 == 0 {
		goto b
	}
	Hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	f7 = base.I32_trunc_sat_f64_u(Hd)
	if b3 != 7 {
		goto gx
	}
	if f7 == 0 {
		goto b
	}
gx:
	if base.I32_wrap_i64(b3) != 72 {
		goto gy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	qk = *(*int32)(unsafe.Add(a, uint32(c+f7)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(qk)
gz:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(kg+-1) {
		goto gA
	}
	ne = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nf = float64(0)
	if base.F64_gt(ne, nf)|base.F64_lt(ne, nf) == 1 {
		goto bu
	}
	goto b
dF:
	if kf == 0 {
		goto b
	}
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = yF
	qi = Fn10003(m, b+3864)
	a = m.M
	if qi == 0 {
		goto b
	}
	goto aL
gy:
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = yK
	Fn9872(m, b+8848, b+3832)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = yM
	goto gz
bu:
	yP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = yQ
	Fn10157(m, b+8848, b+3800, 127208, 4012008)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ki
	kj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = kj
	kk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kh
	Fn9878(m, b+8848, b+3784, b+3768)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kl
	Fn10157(m, b+8848, b+3752, 97528, 4012080)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kn
	qq = Fn10129(m, b+3736, 134200, 12)
	a = m.M
	if qq == 0 {
		goto b
	}
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if kp != 1 {
		goto gB
	}
	if base.F64_ne(ng, float64(65)) != 0 {
		goto O
	}
	goto b
gA:
	if kg == 0 {
		goto b
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = yO
	qm = Fn10003(m, b+3816)
	a = m.M
	if qm == 0 {
		goto b
	}
	goto bu
O:
	kq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = kq
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = yS
	kr = 4642753818981826560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = kq
	qr = Fn10154(m, b+3720, b+3704)
	a = m.M
	if qr != 0 {
		goto b
	}
	ks = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = ks
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = yU
	kt = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ks
	qs = Fn10154(m, b+3688, b+3672)
	a = m.M
	if qs != 0 {
		goto b
	}
	ku = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = ku
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = yW
	kv = 4639235381772943360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ku
	qt = Fn10154(m, b+3656, b+3640)
	a = m.M
	if qt != 0 {
		goto b
	}
	kw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = kw
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = yY
	kx = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kw
	qu = Fn10154(m, b+3624, b+3608)
	a = m.M
	if qu != 0 {
		goto bv
	}
	ky = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = ky
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = y0
	kz = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ky
	qv = Fn10154(m, b+3592, b+3576)
	a = m.M
	if qv != 0 {
		goto bv
	}
	kA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = kA
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = y2
	kB = 4637581716284768256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kA
	qw = Fn10154(m, b+3560, b+3544)
	a = m.M
	if qw == 0 {
		goto aG
	}
bv:
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = y4
	Fn10157(m, b+8848, b+3528, 129200, 4012152)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = kC
	y5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = y6
	qy = Fn10154(m, b+3512, b+3496)
	a = m.M
	if qy != 0 {
		goto aG
	}
	goto b
gB:
	if base.I32_wrap_i64(kp) != 1 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(ng) == 65 {
		goto b
	}
	goto O
dz:
	a1 = base.I32_trunc_sat_f64_u(He)
	goto dA
aH:
	zb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = zc
	Fn9162(m, b+8848, b+3464, 444976, 4012224)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto dC
aI:
	zg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = zh
	Fn10157(m, b+8848, b+3432, 127208, 4012296)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ao
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kE
	if ao == 0 {
		goto i
	}
	Hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	gc = base.I32_trunc_sat_f64_u(Hg)
	if ao != 7 {
		goto gC
	}
	if gc == 0 {
		goto i
	}
gC:
	gd = base.I32_wrap_i64(ao)
	if gd == 81 {
		goto gD
	}
	if gd != 72 {
		goto gE
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c+gc)+12))
	if qF == 0 {
		goto gF
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kF
	Fn10157(m, b+8848, b+3272, 266656, 4012368)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dt
	kH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hh = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kH
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = zk
	Fn9870(m, b+8848, b+3256, b+3240, b+3224)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zm
gG:
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = zt
bw:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if 1 < uint64(kR+-1) {
		goto gH
	}
	nl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	nm = float64(0)
	if base.F64_gt(nl, nm)|base.F64_lt(nl, nm) != 1 {
		goto i
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	k2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	Hr = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = k2
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Ah
	Fn10157(m, b+8848, b+2888, 449720, 4013088)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dx
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dw
	Ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Aj
	Fn9870(m, b+5672, b+2872, b+2856, b+2840)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	if 1 < uint64(k3+-1) {
		goto gI
	}
	ek = float64(0)
	gl = 1
	nr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	if base.F64_gt(nr, ek)|base.F64_lt(nr, ek) != gl {
		goto bx
	}
	x = 2
	y = float64(1)
	u = gl
	q = 0
	z = ek
	goto d
dD:
	ni = float64(0)
	if dr == 0 {
		f = ni
		goto c
	}
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = zf
	qD = Fn10003(m, b+3448)
	a = m.M
	if qD == 0 {
		f = ni
		goto c
	}
	goto aI
i:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.I32_wrap_i64(kS) != 4 {
		goto gJ
	}
	kT = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = kT
	kU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = kU
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = zU
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kU
	Fn9070(m, b+8848, 6, b+3064, b+3048)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = zW
	Hm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ei = Hm
gK:
	av = float64(0)
	if base.F64_gt(ei, av)|base.F64_lt(ei, av) != 1 {
		f = av
		goto c
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if 1 < uint64(kV+-1) {
		goto gL
	}
	ej = float64(0)
	nq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_gt(nq, ej)|base.F64_lt(nq, ej) != 1 {
		f = ej
		goto c
	}
gM:
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = z2
	Fn10157(m, b+8848, b+3016, 128016, 4012800)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kW
	Fn10157(m, b+8848, b+3000, 222232, 4012872)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kY
	gh = 0
	Hn = *(*float64)(unsafe.Add(a, uint32(l2)))
	z3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z3 == 7 {
		goto gN
	}
	a3 = gh
gO:
	if a3 == 0 {
		a4 = gh
		goto gP
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(c+a3)+6)))
	a4 = qV
gP:
	if a4 == 0 {
		goto by
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+a4<<2&28)+uint32(_consts[351])))
	if int32(uint32(cy)>>16) != a4 {
		goto by
	}
	qW = *(*int32)(unsafe.Add(a, uint32(c+a3)+12))
	gi = c + qW
	gj = cy & 65535
	gk = gj << 3
	z4 = int64(*(*uint8)(unsafe.Add(a, uint32(gi+gj+gk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = z4
	Ho = *(*float64)(unsafe.Add(a, uint32(gi+gk+cy&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Ho
gQ:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = k0
	Fn10157(m, b+6528, b+2968, 442192, 4013016)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Aa
	Fn9881(m, b+5688, b+2952, b+2936)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if Ab != 1 {
		goto bz
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	if Ac != 1 {
		goto bz
	}
	Hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	Hq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	if base.F64_gt(Hp, Hq) == 0 {
		f = float64(0)
		goto c
	}
	goto P
bA:
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = zQ
	goto bw
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i
	kQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hl = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kQ
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = b5
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = zL
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b5
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = zM
	Fn9629(m, b+8848, b+3320, b+3304, b+3288)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zO
	goto bA
gE:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kN
	Fn10157(m, b+6352, b+3160, 266656, 6226656)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	Hk = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Hk
	kP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = kP
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = zG
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kP
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = zH
	Fn9870(m, b+8848, b+3144, b+3128, b+3112)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = zJ
	goto bw
gD:
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = zv
	Fn8778(m, b+5736, b+3416)
	a = m.M
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	if 1 < uint64(kJ+-1) {
		goto gR
	}
	nj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	nk = float64(0)
	if base.F64_gt(nj, nk)|base.F64_lt(nj, nk) == 1 {
		goto bB
	}
	goto Q
gF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i
	kI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hi = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kI
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = b4
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = zo
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = b4
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = zp
	Fn9195(m, b+8848, b+3208, b+3192, b+3176)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zr
	goto gG
bB:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = kK
	Fn10157(m, b+8848, b+3384, 266656, 4012728)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dv
	kM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hj = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kM
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = zA
	Fn9870(m, b+8848, b+3368, b+3352, b+3336)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zC
	goto bA
gR:
	if kJ == 0 {
		goto Q
	}
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = zx
	qJ = Fn10003(m, b+3400)
	a = m.M
	if qJ == 0 {
		goto Q
	}
	goto bB
gH:
	if kR == 0 {
		goto i
	}
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = zS
	qP = Fn10003(m, b+3096)
	a = m.M
	if qP != 0 {
		goto P
	}
	goto i
gJ:
	if kS == 1 {
		ge = b + 6608
		goto gS
	}
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = zY
	Fn9067(m, b+8848, b+3080)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	ge = b + 8848
gS:
	Q = *(*float64)(unsafe.Add(a, uint32(ge)))
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) == 0 {
		goto gT
	}
	gg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
gU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	np = base.F64_convert_i32_u(gg & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = np
	ei = np
	goto gK
gT:
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		gf = 0
		goto gV
	}
	nn = float64(4.294967296e+09)
	eh = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), nn)), Q)
	if base.F64_lt(eh, float64(0)) != 0 {
		goto gW
	}
	no = eh
gX:
	gf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(no))
gV:
	gg = gf
	goto gU
gW:
	no = base.F64_add(eh, nn)
	goto gX
gL:
	if kV == 0 {
		f = av
		goto c
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = z0
	qS = Fn10003(m, b+3032)
	a = m.M
	if qS == 0 {
		f = av
		goto c
	}
	goto gM
gN:
	a3 = base.I32_trunc_sat_f64_u(Hn)
	goto gO
by:
	z5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = z6
	Fn9162(m, b+8848, b+2984, 441472, 4012944)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	goto gQ
bz:
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Ag
	q0 = Fn10149(m, b+2920, b+2904)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	if q0 != 1 {
		f = float64(0)
		goto c
	}
	goto P
gY:
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Al
	q4 = Fn10003(m, b+2824)
	a = m.M
	if q4 == 0 {
		f = float64(1)
		goto c
	}
	x = 2
	y = float64(1)
	u = 1
	q = 0
	z = float64(0)
	goto d
bx:
	f = float64(1)
	goto c
gI:
	if base.B2i32(k3 == 0) == 0 {
		goto gY
	}
	goto bx
v:
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dy
	Ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ao
	if 1 < uint64(dy+-1) {
		goto gZ
	}
	ns = *(*float64)(unsafe.Add(a, uint32(l4)))
	nt = float64(0)
	if base.F64_gt(ns, nt)|base.F64_lt(ns, nt) != 1 {
		goto R
	}
bC:
	k8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(k8+-1) {
		goto g0
	}
	em = float64(0)
	nB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(nB, em)|base.F64_lt(nB, em) != 1 {
		nJ = em
		goto dx
	}
g1:
	AU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = AV
	Fn10157(m, b+8848, b+2568, 127232, 4013304)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ap
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = k9
	if ap == 0 {
		goto n
	}
	Hv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	gs = base.I32_trunc_sat_f64_u(Hv)
	if ap != 7 {
		goto g2
	}
	if gs == 0 {
		goto n
	}
g2:
	gt = base.I32_wrap_i64(ap)
	if gt == 81 {
		goto g3
	}
	if gt != 72 {
		goto g4
	}
	ri = *(*int32)(unsafe.Add(a, uint32(c+gs)+12))
	if ri == 0 {
		goto g5
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = la
	Fn10157(m, b+8848, b+2408, 266656, 4013376)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dF
	lc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hw = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lc
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = AY
	Fn9870(m, b+8848, b+2392, b+2376, b+2360)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = A0
g6:
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = A7
bD:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if 1 < uint64(lo+-1) {
		goto g7
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	nG = float64(0)
	if base.F64_gt(nF, nG)|base.F64_lt(nF, nG) == 1 {
		goto bE
	}
n:
	gw = 0
	HC = *(*float64)(unsafe.Add(a, uint32(l2)))
	BA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if BA == 7 {
		goto g8
	}
	a7 = gw
g9:
	if a7 == 0 {
		a8 = gw
		goto ha
	}
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(c+a7)+6)))
	a8 = rv
ha:
	if a8 == 0 {
		goto bF
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+a8<<2&28)+uint32(_consts[360])))
	if int32(uint32(cC)>>16) != a8 {
		goto bF
	}
	rw = *(*int32)(unsafe.Add(a, uint32(c+a7)+12))
	gx = c + rw
	gy = cC & 65535
	gz = gy << 3
	BB = int64(*(*uint8)(unsafe.Add(a, uint32(gx+gy+gz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = BB
	HD = *(*float64)(unsafe.Add(a, uint32(gx+gz+cC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HD
hb:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lr
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = BE
	ry = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ry == 0 {
		goto hc
	}
	gA = 0
	HE = *(*float64)(unsafe.Add(a, uint32(l2)))
	BF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if BF == 7 {
		goto hd
	}
	aa = gA
he:
	if aa == 0 {
		a9 = gA
		goto hf
	}
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	a9 = rz
hf:
	HF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if a9 == 0 {
		goto bG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+a9<<2&28)+uint32(_consts[361])))
	if int32(uint32(cD)>>16) != a9 {
		goto bG
	}
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	rA = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	gB = c + rA
	gC = cD & 65535
	gD = 3
	gE = gC << (uint(gD) % 32)
	HG = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(gB+gE+cD&65528)+8)) = HG
	*(*uint8)(unsafe.Add(a, uint32(gB+gC+gE&524224))) = uint8(ls)
	if uint32(base.I32_wrap_i64(ls)) < uint32(gD) {
		goto bH
	}
	Fn10056(m, aa)
	a = m.M
bH:
	BK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = BL
	n = lr
	p = HF
	goto e
dw:
	k4 = 0
	if h == k4 {
		goto v
	}
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = An
	q5 = Fn10003(m, b+2808)
	a = m.M
	if q5 == 0 {
		goto v
	}
	n = k4
	p = float64(0)
	goto e
R:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if 1 < uint64(k5+-1) {
		goto hg
	}
	nu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	nv = float64(0)
	cz = base.F64_gt(nu, nv) | base.F64_lt(nu, nv)
hh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_s(cz)
	if cz == 0 {
		goto hi
	}
	gm = 0
	Hs = *(*float64)(unsafe.Add(a, uint32(l2)))
	At = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if At == 7 {
		goto hj
	}
	a5 = gm
hk:
	if a5 == 0 {
		a6 = gm
		goto hl
	}
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+a5)+6)))
	a6 = q8
hl:
	if a6 == 0 {
		goto bI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+a6<<2&28)+uint32(_consts[362])))
	if int32(uint32(cA)>>16) != a6 {
		goto bI
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c+a5)+12))
	gn = c + q9
	gp = cA & 65535
	gq = gp << 3
	Au = int64(*(*uint8)(unsafe.Add(a, uint32(gn+gp+gq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Au
	Ht = *(*float64)(unsafe.Add(a, uint32(gn+gq+cA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Ht
hm:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dz
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ax
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if dz != 1 {
		goto hn
	}
	Z = base.B2i32(k6 == 1) & base.F64_eq(nx, nw)
o:
	ny = base.F64_convert_i32_s(Z)
ho:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ny
hi:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dA
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = AG
	if 1 < uint64(dA+-1) {
		goto hp
	}
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	nA = float64(0)
	if base.F64_gt(nz, nA)|base.F64_lt(nz, nA) == 1 {
		goto bJ
	}
S:
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = AR
	goto bC
gZ:
	if dy == 0 {
		goto R
	}
	Ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Aq
	q6 = Fn10003(m, b+2792)
	a = m.M
	if q6 != 0 {
		goto bC
	}
	goto R
hg:
	if base.B2i32(k5 == 0) != 0 {
		ny = float64(0)
		goto ho
	}
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = As
	q7 = Fn10003(m, b+2776)
	a = m.M
	cz = q7
	goto hh
hj:
	a5 = base.I32_trunc_sat_f64_u(Hs)
	goto hk
bI:
	Av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Aw
	Fn9162(m, b+8848, b+2760, 444168, 4013160)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto hm
hn:
	gr = base.I32_wrap_i64(k6)
	cB = base.I32_wrap_i64(dz)
	if cB&-129 != 67 {
		goto hq
	}
	if gr&-129 == 67 {
		Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Ay
		Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Az
		AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+2696)) = AA
		AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+2704)) = AB
		rb = Fn10130(m, b+2712, b+2696)
		a = m.M
		Z = rb
		goto o
	}
hq:
	if cB != gr {
		Z = 0
		goto o
	}
	if cB == 4 {
		AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		*(*int64)(unsafe.Add(a, uint32(b)+2752)) = AC
		AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		*(*int64)(unsafe.Add(a, uint32(b)+2744)) = AD
		AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+2728)) = AE
		AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+2736)) = AF
		rc = Fn10146(m, b+2744, b+2728)
		a = m.M
		Z = base.B2i32(rc == 0)
		goto o
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(nx) == base.I32_trunc_sat_f64_u(nw))
	goto o
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i
	k7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	Hu = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k7
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = AJ
	Fn10157(m, b+8848, b+2664, 449744, 4013232)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dB
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dB
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = AN
	Fn9876(m, b+8848, b+2648, b+2632, b+2616, b+2600)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = AP
	goto S
hp:
	if dA == 0 {
		goto S
	}
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = AI
	rd = Fn10003(m, b+2680)
	a = m.M
	if rd == 0 {
		goto S
	}
	goto bJ
g0:
	nC = float64(0)
	dD = 0
	if k8 == dD {
		n = dD
		p = nC
		goto e
	}
	AS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = AT
	rg = Fn10003(m, b+2584)
	a = m.M
	if rg == 0 {
		n = dD
		p = nC
		goto e
	}
	goto g1
bK:
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Bs
	goto bD
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	HA = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = HA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ln
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = b9
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Bn
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b9
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Bo
	Fn9629(m, b+8848, b+2456, b+2440, b+2424)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Bq
	goto bK
g4:
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = li
	Fn10157(m, b+8848, b+2296, 266656, 6226728)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ll
	Hz = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Hz
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lk
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Bi
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lm
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Bj
	Fn9870(m, b+8848, b+2280, b+2264, b+2248)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Bl
	goto bD
g3:
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = A9
	Fn8778(m, b+5608, b+2552)
	a = m.M
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	if 1 < uint64(le+-1) {
		goto hr
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	nE = float64(0)
	if base.F64_gt(nD, nE)|base.F64_lt(nD, nE) == 1 {
		goto bL
	}
	goto T
g5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hx = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ld
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = b8
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = A2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b8
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = A3
	Fn9195(m, b+8848, b+2344, b+2328, b+2312)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = A5
	goto g6
bL:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = lf
	Fn10157(m, b+8848, b+2520, 266656, 4013448)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dH
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	Hy = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lh
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Be
	Fn9870(m, b+8848, b+2504, b+2488, b+2472)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Bg
	goto bK
hr:
	if le == 0 {
		goto T
	}
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Bb
	rm = Fn10003(m, b+2536)
	a = m.M
	if rm == 0 {
		goto T
	}
	goto bL
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	HB = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = HB
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = C
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Bx
	Fn9870(m, b+5576, b+2216, b+2200, b+2184)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	if 1 < uint64(lq+-1) {
		goto hs
	}
	en = float64(0)
	gu = 1
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	if base.F64_gt(nH, en)|base.F64_lt(nH, en) != gu {
		n = C
		p = en
		goto e
	}
	x = 2
	y = float64(1)
	u = 1
	q = gu
	z = f
	goto d
g7:
	if lo == 0 {
		goto n
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Bu
	rs = Fn10003(m, b+2232)
	a = m.M
	if rs == 0 {
		goto n
	}
	goto bE
hs:
	nI = float64(0)
	if lq == 0 {
		n = C
		p = nI
		goto e
	}
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Bz
	ru = Fn10003(m, b+2168)
	a = m.M
	if ru == 0 {
		n = C
		p = nI
		goto e
	}
	gv = 1
	x = 2
	y = float64(1)
	u = gv
	q = gv
	z = f
	goto d
g8:
	a7 = base.I32_trunc_sat_f64_u(HC)
	goto g9
bF:
	BC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = BD
	Fn9162(m, b+8848, b+2152, 444168, 4013520)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	goto hb
hc:
	Fn10017(m, 42, 96824)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	aa = base.I32_trunc_sat_f64_u(HE)
	goto he
bG:
	BG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = BJ
	Fn9166(m, b+8848, b+2136, 444168, b+2120, 4013592, 1)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	goto bH
dy:
	if h == 0 {
		F = 0
		D = g
		ac = 0
		ad = 1
		o = k
		A = f
		r = n
		t = l
		E = p
		goto h
	}
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = BN
	cE = 0
	gF = 1
	rD = Fn10003(m, b+2104)
	a = m.M
	if rD == cE {
		F = h
		D = g
		ac = cE
		ad = gF
		o = k
		A = f
		r = n
		t = l
		E = p
		goto h
	}
	x = h
	y = g
	u = cE
	q = gF
	z = f
	goto d
c7:
	bb = base.I32_trunc_sat_f64_u(HH)
	goto c8
az:
	BS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = BT
	Fn9162(m, b+8848, b+2088, 444056, 4013664)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	goto da
dc:
	bd = base.I32_trunc_sat_f64_u(HJ)
	goto dd
aA:
	BY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = BZ
	Fn9162(m, b+8848, b+2024, 444304, 4013736)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	goto df
dg:
	bf = base.I32_trunc_sat_f64_u(HL)
	goto dh
aB:
	B3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = B6
	Fn9166(m, b+8848, b+1976, 445048, b+1960, 4013808, 1)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	goto dj
t:
	gT = 0
	HM = *(*float64)(unsafe.Add(a, uint32(l2)))
	Cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Cb == 7 {
		goto ht
	}
	bh = gT
hu:
	if bh == 0 {
		bi = gT
		goto hv
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(c+bh)+6)))
	bi = rS
hv:
	if bi == 0 {
		goto bM
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+bi<<2&28)+uint32(_consts[375])))
	if int32(uint32(cI)>>16) != bi {
		goto bM
	}
	rT = *(*int32)(unsafe.Add(a, uint32(c+bh)+12))
	gU = c + rT
	gV = cI & 65535
	gW = gV << 3
	Cc = int64(*(*uint8)(unsafe.Add(a, uint32(gU+gV+gW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Cc
	HN = *(*float64)(unsafe.Add(a, uint32(gU+gW+cI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = HN
hw:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ly
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cf
	HO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aq = ly
	aw = HO
	goto aC
dk:
	if lx == 0 {
		goto t
	}
	B9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Ca
	rR = Fn10003(m, b+1944)
	a = m.M
	if rR != 0 {
		aq = k
		aw = l
		goto aC
	}
	goto t
ht:
	bh = base.I32_trunc_sat_f64_u(HM)
	goto hu
bM:
	Cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Ce
	Fn9162(m, b+8848, b+1928, 444232, 4013880)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	goto hw
dm:
	if lC == 1 {
		gX = b + 6704
		goto hx
	}
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Cp
	Fn9067(m, b+8848, b+1880)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	gX = b + 8848
hx:
	R = *(*float64)(unsafe.Add(a, uint32(gX)))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto hy
	}
	gZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
hz:
	if dK == 1 {
		g0 = b + 6560
		goto hA
	}
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Cr
	Fn9067(m, b+8784, b+1864)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	g0 = b + 8784
hA:
	S = *(*float64)(unsafe.Add(a, uint32(g0)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto hB
	}
	g2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
hC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_s(g2 & gZ)
	goto dn
hy:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		gY = 0
		goto hD
	}
	nN = float64(4.294967296e+09)
	eo = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), nN)), R)
	if base.F64_lt(eo, float64(0)) != 0 {
		goto hE
	}
	nO = eo
hF:
	gY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nO))
hD:
	gZ = gY
	goto hz
hE:
	nO = base.F64_add(eo, nN)
	goto hF
hB:
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		g1 = 0
		goto hG
	}
	nP = float64(4.294967296e+09)
	ep = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), nP)), S)
	if base.F64_lt(ep, float64(0)) != 0 {
		goto hH
	}
	nQ = ep
hI:
	g1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nQ))
hG:
	g2 = g1
	goto hC
hH:
	nQ = base.F64_add(ep, nP)
	goto hI
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	g3 = 0
	HQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	Cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Cu == 7 {
		goto hJ
	}
	bj = g3
hK:
	if bj == 0 {
		bk = g3
		goto hL
	}
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bj)+6)))
	bk = r1
hL:
	if bk == 0 {
		goto bN
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+bk<<2&28)+uint32(_consts[376])))
	if int32(uint32(cJ)>>16) != bk {
		goto bN
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c+bj)+12))
	g4 = c + r2
	g5 = cJ & 65535
	g6 = g5 << 3
	*(*int64)(unsafe.Add(a, uint32(g4+g6+cJ&65528)+8)) = 0
	r3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g4+g5+g6&524224))) = uint8(r3)
hM:
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = CA
	goto u
do:
	if lD == 0 {
		goto u
	}
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Ct
	r0 = Fn10003(m, b+1816)
	a = m.M
	if r0 == 0 {
		goto u
	}
	goto aD
hJ:
	bj = base.I32_trunc_sat_f64_u(HQ)
	goto hK
bN:
	Cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Cy
	Fn9166(m, b+8848, b+1800, 444232, b+1784, 4014096, 1)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	goto hM
dp:
	bl = base.I32_trunc_sat_f64_u(HR)
	goto dq
aE:
	CD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = CE
	Fn9162(m, b+8848, b+1768, 444168, 4014168)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto ds
dt:
	ab = base.I32_trunc_sat_f64_u(HT)
	goto du
aF:
	CH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = CK
	Fn9166(m, b+8848, b+1752, 444168, b+1736, 4014240, 1)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	F = x
	D = y
	ac = u
	ad = q
	o = aq
	A = z
	r = dL
	t = aw
	E = nT
	goto h
cY:
	bo = base.I32_trunc_sat_f64_u(HU)
	goto cZ
ax:
	CP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = CQ
	Fn9162(m, b+8848, b+1720, 451424, 4014312)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	goto c1
c2:
	bq = base.I32_trunc_sat_f64_u(HW)
	goto c3
ay:
	C1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C2
	Fn9162(m, b+8848, b+1640, 442080, 4014384)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	goto c5
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 0
	goto ab
c6:
	hn = base.I32_trunc_sat_f64_u(s)
	sj = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto hN
	}
	if hn == 139 {
		goto l
	}
hN:
	if base.I32_wrap_i64(j) != 1 {
		goto s
	}
	if hn != 66 {
		goto s
	}
	goto l
cn:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lM
	Fn10157(m, b+8848, b+1624, 207472, 6226800)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lP
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Dm
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lO
	Dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Ds
	Fn9933(m, b+8848, b+1608, b+1592, b+1576, b+1560, b+1544)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Du
	goto cq
ac:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lI
	Fn10157(m, b+6432, b+1496, 207472, 4014456)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lL
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Dc
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lL
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lK
	Dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Di
	Fn9933(m, b+8848, b+1480, b+1464, b+1448, b+1432, b+1416)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Dk
	goto cp
co:
	if lH == 0 {
		goto ad
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Da
	sm = Fn10003(m, b+1512)
	a = m.M
	if sm == 0 {
		goto ad
	}
	goto ac
hO:
	Fn10017(m, 42, 96824)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hP:
	Fn10017(m, 42, 96824)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	lR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(lR+-1) {
		goto hQ
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	n1 = float64(0)
	if base.F64_gt(n0, n1)|base.F64_lt(n0, n1) == 1 {
		goto bO
	}
p:
	D2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = D3
	ht = 0
	HZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	D4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D4 == 7 {
		goto hR
	}
	bv = ht
hS:
	if bv == 0 {
		bw = ht
		goto hT
	}
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv)+6)))
	bw = sC
hT:
	if bw == 0 {
		goto bP
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+bw<<2&28)+uint32(_consts[377])))
	if int32(uint32(cP)>>16) != bw {
		goto bP
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c+bv)+12))
	hu = c + sD
	hv = cP & 65535
	hw = hv << 3
	D5 = int64(*(*uint8)(unsafe.Add(a, uint32(hu+hv+hw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = D5
	H0 = *(*float64)(unsafe.Add(a, uint32(hu+hw+cP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = H0
hU:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lS
	D8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = D9
	Fn10157(m, b+8848, b+1160, 127208, 4014744)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lV
	lW = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = lW
	lX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lX
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Ed
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lV
	Ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Ef
	Fn9933(m, b+8848, b+1144, b+1128, b+1112, b+1096, b+1080)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto j
cr:
	if dO == 0 {
		goto j
	}
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = DU
	sv = Fn10003(m, b+1240)
	a = m.M
	if sv == 0 {
		goto j
	}
	goto ae
bO:
	sx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sx == 0 {
		goto hP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 4607182418800017408
	hp = 0
	HY = *(*float64)(unsafe.Add(a, uint32(l2)))
	DX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if DX == 7 {
		goto hV
	}
	bt = hp
hW:
	if bt == 0 {
		bu = hp
		goto hX
	}
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(c+bt)+6)))
	bu = sy
hX:
	if bu == 0 {
		goto bQ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+bu<<2&28)+uint32(_consts[380])))
	if int32(uint32(cO)>>16) != bu {
		goto bQ
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c+bt)+12))
	hq = c + sz
	hr = cO & 65535
	hs = hr << 3
	*(*int64)(unsafe.Add(a, uint32(hq+hs+cO&65528)+8)) = 4607182418800017408
	sA = 2
	*(*uint8)(unsafe.Add(a, uint32(hq+hr+hs&524224))) = uint8(sA)
	goto p
hQ:
	if lR == 0 {
		goto p
	}
	DV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = DW
	sw = Fn10003(m, b+1224)
	a = m.M
	if sw == 0 {
		goto p
	}
	goto bO
hV:
	bt = base.I32_trunc_sat_f64_u(HY)
	goto hW
bQ:
	DY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = D1
	Fn9166(m, b+8848, b+1208, 444976, b+1192, 4014600, 1)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto p
hR:
	bv = base.I32_trunc_sat_f64_u(HZ)
	goto hS
bP:
	D6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D7
	Fn9162(m, b+8848, b+1176, 451456, 4014672)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	goto hU
af:
	Ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ej
	hx = 0
	H1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	Ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Ek == 7 {
		goto hY
	}
	bx = hx
hZ:
	if bx == 0 {
		by = hx
		goto h0
	}
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(c+bx)+6)))
	by = sI
h0:
	if by == 0 {
		goto bR
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+by<<2&28)+uint32(_consts[381])))
	if int32(uint32(cQ)>>16) != by {
		goto bR
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c+bx)+12))
	hy = c + sJ
	hz = cQ & 65535
	hA = hz << 3
	El = int64(*(*uint8)(unsafe.Add(a, uint32(hy+hz+hA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = El
	H2 = *(*float64)(unsafe.Add(a, uint32(hy+hA+cQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = H2
h1:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dP
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Ep
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dP
	Eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Et
	Fn9876(m, b+8848, b+1032, b+1016, b+1000, b+984)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	if ad != 0 {
		goto h2
	}
	hB = 0
	H3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	Eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Eu == 7 {
		goto h3
	}
	bz = hB
h4:
	if bz == 0 {
		bA = hB
		goto h5
	}
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(c+bz)+6)))
	bA = sM
h5:
	if bA == 0 {
		goto bS
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+bA<<2&28)+uint32(_consts[382])))
	if int32(uint32(cR)>>16) != bA {
		goto bS
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c+bz)+12))
	hC = c + sN
	hD = cR & 65535
	hE = hD << 3
	Ev = int64(*(*uint8)(unsafe.Add(a, uint32(hC+hD+hE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Ev
	H4 = *(*float64)(unsafe.Add(a, uint32(hC+hE+cR&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = H4
h6:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lY
	Ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Ez
	Fn9881(m, b+8848, b+952, b+936)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	hF = 0
	H5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	EA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if EA == 7 {
		goto h7
	}
	bB = hF
h8:
	if bB == 0 {
		bC = hF
		goto h9
	}
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+bB)+6)))
	bC = sQ
h9:
	if bC == 0 {
		goto bT
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+bC<<2&28)+uint32(_consts[383])))
	if int32(uint32(cS)>>16) != bC {
		goto bT
	}
	sR = *(*int32)(unsafe.Add(a, uint32(c+bB)+12))
	hG = c + sR
	hH = cS & 65535
	hI = hH << 3
	EB = int64(*(*uint8)(unsafe.Add(a, uint32(hG+hH+hI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = EB
	H6 = *(*float64)(unsafe.Add(a, uint32(hG+hI+cS&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = H6
ia:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l7
	EE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = EF
	Fn9881(m, b+8848, b+904, b+888)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
h2:
	EG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = EH
	hJ = 0
	H7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	EI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if EI == 7 {
		goto ib
	}
	bD = hJ
ic:
	if bD == 0 {
		bE = hJ
		goto id
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(c+bD)+6)))
	bE = sU
id:
	if bE == 0 {
		goto bU
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+bE<<2&28)+uint32(_consts[384])))
	if int32(uint32(cT)>>16) != bE {
		goto bU
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c+bD)+12))
	hK = c + sV
	hL = cT & 65535
	hM = hL << 3
	EJ = int64(*(*uint8)(unsafe.Add(a, uint32(hK+hL+hM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = EJ
	H8 = *(*float64)(unsafe.Add(a, uint32(hK+hM+cT&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = H8
ie:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dR
	l9 = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = l9
	ma = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dR
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = EN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l9
	Fn9870(m, b+8848, b+856, b+840, b+824)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sY == 0 {
		goto hO
	}
	hN = 0
	H9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	EO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if EO == 7 {
		goto ig
	}
	af = hN
ih:
	if af == 0 {
		bF = hN
		goto ii
	}
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+af)+6)))
	bF = sZ
ii:
	if bF == 0 {
		goto bV
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+bF<<2&28)+uint32(_consts[387])))
	if int32(uint32(cU)>>16) != bF {
		goto bV
	}
	mb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	s0 = *(*int32)(unsafe.Add(a, uint32(c+af)+12))
	hO = c + s0
	hP = cU & 65535
	hQ = 3
	hR = hP << (uint(hQ) % 32)
	Ia = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(hO+hR+cU&65528)+8)) = Ia
	*(*uint8)(unsafe.Add(a, uint32(hO+hP+hR&524224))) = uint8(mb)
	if uint32(base.I32_wrap_i64(mb)) < uint32(hQ) {
		goto bW
	}
	Fn10056(m, af)
	a = m.M
bW:
	ET = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = EU
	goto aj
cs:
	if F == 0 {
		goto ag
	}
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Eh
	sH = Fn10003(m, b+1064)
	a = m.M
	if sH == 0 {
		goto ag
	}
	goto af
hY:
	bx = base.I32_trunc_sat_f64_u(H1)
	goto hZ
bR:
	Em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = En
	Fn9162(m, b+8848, b+1048, 451480, 4014816)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	goto h1
h3:
	bz = base.I32_trunc_sat_f64_u(H3)
	goto h4
bS:
	Ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Ex
	Fn9162(m, b+8848, b+968, 444320, 4014888)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	goto h6
h7:
	bB = base.I32_trunc_sat_f64_u(H5)
	goto h8
bT:
	EC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ED
	Fn9162(m, b+8848, b+920, 444216, 4014960)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	goto ia
ib:
	bD = base.I32_trunc_sat_f64_u(H7)
	goto ic
bU:
	EK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = EL
	Fn9162(m, b+8848, b+872, 444056, 4015032)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	goto ie
ig:
	af = base.I32_trunc_sat_f64_u(H9)
	goto ih
bV:
	EP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ES
	Fn9166(m, b+8848, b+808, 444976, b+792, 4015104, 1)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto bW
ah:
	hS = 0
	Ib = *(*float64)(unsafe.Add(a, uint32(l2)))
	EX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if EX == 7 {
		goto ij
	}
	bG = hS
ik:
	if bG == 0 {
		bH = hS
		goto il
	}
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bG)+6)))
	bH = s5
il:
	if bH == 0 {
		goto bX
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+bH<<2&28)+uint32(_consts[388])))
	if int32(uint32(cV)>>16) != bH {
		goto bX
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(c+bG)+12))
	hT = c + s6
	hU = cV & 65535
	hV = hU << 3
	EY = int64(*(*uint8)(unsafe.Add(a, uint32(hT+hU+hV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = EY
	Ic = *(*float64)(unsafe.Add(a, uint32(hT+hV+cV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Ic
im:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dT
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = E1
	if 1 < uint64(dT+-1) {
		goto in
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	n6 = float64(0)
	if base.F64_gt(n5, n6)|base.F64_lt(n5, n6) == 1 {
		goto k
	}
bY:
	s9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s9 == 0 {
		goto io
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 4607182418800017408
	hW = 0
	Id = *(*float64)(unsafe.Add(a, uint32(l2)))
	E4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E4 == 7 {
		goto ip
	}
	bI = hW
iq:
	if bI == 0 {
		bJ = hW
		goto ir
	}
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(c+bI)+6)))
	bJ = ta
ir:
	if bJ == 0 {
		goto bZ
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+bJ<<2&28)+uint32(_consts[389])))
	if int32(uint32(cW)>>16) != bJ {
		goto bZ
	}
	tb = *(*int32)(unsafe.Add(a, uint32(c+bI)+12))
	hX = c + tb
	hY = cW & 65535
	hZ = hY << 3
	*(*int64)(unsafe.Add(a, uint32(hX+hZ+cW&65528)+8)) = 4607182418800017408
	tc = 2
	*(*uint8)(unsafe.Add(a, uint32(hX+hY+hZ&524224))) = uint8(tc)
is:
	E9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Fa
	h0 = 0
	Ie = *(*float64)(unsafe.Add(a, uint32(l2)))
	Fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Fb == 7 {
		goto it
	}
	bK = h0
iu:
	if bK == 0 {
		bL = h0
		goto iv
	}
	te = int32(*(*uint16)(unsafe.Add(a, uint32(c+bK)+6)))
	bL = te
iv:
	if bL == 0 {
		goto b0
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+bL<<2&28)+uint32(_consts[390])))
	if int32(uint32(cX)>>16) != bL {
		goto b0
	}
	tf = *(*int32)(unsafe.Add(a, uint32(c+bK)+12))
	h1 = c + tf
	h2 = cX & 65535
	h3 = h2 << 3
	Fc = int64(*(*uint8)(unsafe.Add(a, uint32(h1+h2+h3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Fc
	If = *(*float64)(unsafe.Add(a, uint32(h1+h3+cX&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = If
iw:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dU
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Fg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	Fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Fk
	Fn9876(m, b+8848, b+680, b+664, b+648, b+632)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	goto aj
ct:
	if mc == 0 {
		goto k
	}
	EV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = EW
	s4 = Fn10003(m, b+776)
	a = m.M
	if s4 == 0 {
		goto k
	}
	goto ah
ij:
	bG = base.I32_trunc_sat_f64_u(Ib)
	goto ik
bX:
	EZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E0
	Fn9162(m, b+8848, b+760, 444976, 4015176)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	goto im
in:
	if dT == 0 {
		goto bY
	}
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E3
	s8 = Fn10003(m, b+744)
	a = m.M
	if s8 != 0 {
		goto k
	}
	goto bY
io:
	Fn10017(m, 42, 96824)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ip:
	bI = base.I32_trunc_sat_f64_u(Id)
	goto iq
bZ:
	E5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E8
	Fn9166(m, b+8848, b+728, 444976, b+712, 4015248, 1)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto is
it:
	bK = base.I32_trunc_sat_f64_u(Ie)
	goto iu
b0:
	Fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Fe
	Fn9162(m, b+8848, b+696, 451480, 4015320)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	goto iw
cu:
	bM = base.I32_trunc_sat_f64_u(Ig)
	goto cv
ai:
	Fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Fq
	Fn9162(m, b+8848, b+616, 451480, 4015392)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	goto cx
ak:
	to = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if to == 0 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = t
	h8 = 0
	Ii = *(*float64)(unsafe.Add(a, uint32(l2)))
	FB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if FB == 7 {
		goto ix
	}
	ag = h8
iy:
	if ag == 0 {
		bO = h8
		goto iz
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	bO = tp
iz:
	if bO == 0 {
		goto b1
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+bO<<2&28)+uint32(_consts[391])))
	if int32(uint32(cZ)>>16) != bO {
		goto b1
	}
	tq = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	h9 = c + tq
	ia = cZ & 65535
	ib = 3
	ic = ia << (uint(ib) % 32)
	*(*float64)(unsafe.Add(a, uint32(h9+ic+cZ&65528)+8)) = t
	*(*uint8)(unsafe.Add(a, uint32(h9+ia+ic&524224))) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < uint32(ib) {
		goto b2
	}
	Fn10056(m, ag)
	a = m.M
b2:
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = FH
	goto r
cy:
	if o == 0 {
		goto r
	}
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = FA
	tn = Fn10003(m, b+520)
	a = m.M
	if tn == 0 {
		goto r
	}
	goto ak
ix:
	ag = base.I32_trunc_sat_f64_u(Ii)
	goto iy
b1:
	FC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = FF
	Fn9166(m, b+8848, b+504, 444232, b+488, 4015464, 1)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	goto b2
cz:
	ah = base.I32_trunc_sat_f64_u(Ij)
	goto cA
al:
	FJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = FL
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = FM
	Fn9166(m, b+8848, b+472, 450648, b+456, 4015536, 1)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	goto am
cC:
	ai = base.I32_trunc_sat_f64_u(Il)
	goto cD
an:
	FQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = FT
	Fn9166(m, b+8848, b+440, 450664, b+424, 4015608, 1)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	goto ao
cG:
	aj = base.I32_trunc_sat_f64_u(In)
	goto cH
ap:
	FX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F0
	Fn9166(m, b+8848, b+408, 450824, b+392, 4015680, 1)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	goto aq
cJ:
	if mg == 1 {
		it = b + 6608
		goto iA
	}
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F8
	Fn9067(m, b+8848, b+376)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	it = b + 8848
iA:
	T = *(*float64)(unsafe.Add(a, uint32(it)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto iB
	}
	iv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
iC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	oa = base.F64_convert_i32_u(iv & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = oa
	er = oa
	goto cK
iB:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		iu = 0
		goto iD
	}
	n8 = float64(4.294967296e+09)
	eq = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), n8)), T)
	if base.F64_lt(eq, float64(0)) != 0 {
		goto iE
	}
	n9 = eq
iF:
	iu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n9))
iD:
	iv = iu
	goto iC
iE:
	n9 = base.F64_add(eq, n8)
	goto iF
cM:
	ak = base.I32_trunc_sat_f64_u(Iq)
	goto cN
ar:
	Ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Gb
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Gd
	Fn9166(m, b+8848, b+328, 450728, b+312, 4015752, 1)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	goto as
cQ:
	al = base.I32_trunc_sat_f64_u(Ir)
	goto cR
au:
	Gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Gh
	Gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Gj
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Gk
	Fn9166(m, b+8848, b+296, 444168, b+280, 4015824, 1)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	goto av
cT:
	bU = base.I32_trunc_sat_f64_u(Is)
	goto cU
aw:
	Go = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Gr
	Fn9166(m, b+8848, b+264, 445048, b+248, 4015896, 1)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ic, a, id, ie, ig, ih, ii, ij, d, a4, al, f, a5, ik, il, im int32
	var am, in, io, ip, iq, ir, is, it, a6, an, g, a7, iu, iv, iw, ao int32
	var ix, iy, iz, a8, iA, iB, iC, iD, iE, e, iF, iG, a9, ap, h, iH int32
	var ba, iI, iJ, iK, aq, iL, iM, iN, bb, iO, iP, iQ, V, W, X, iR int32
	var bc, iS, iT, bd, ar, iU, iV, iW, iX, iY, iZ, be, i0, i1, i2, bf int32
	var as, i, bg, i3, i4, i5, i6, at, i7, i8, i9, ja, ac, jb, jc, Y int32
	var j, jd, je, jf, bh, bi, jg, jh, ji, jj, jk, bj, jl, jm, jn, jo int32
	var jp, jq, jr, bk, js, jt, ju, jv, jw, bl, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, ad, jO, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, jX, jY, au, jZ, bm, o, bn, bo, j0, j1, bp int32
	var k, j2, j3, bq, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, av, kj, br, p, kk, kl, bs, km, kn, bt, z, bu, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bv, aw, kB, bw int32
	var q, bx, by, kC, kD, bz, l, kE, kF, bA, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, bB, ax, kU, bC, r, bD, bE, kV int32
	var kW, bF, n, kX, kY, bG, kZ, k0, k1, bH, k2, k3, k4, k5, ay, bI int32
	var A, k6, k7, bJ, k8, k9, bK, B, bL, la, lb, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, bM, az, lu int32
	var bN, s, lv, lw, bO, lx, ly, bP, t, lz, lA, bQ, lB, lC, lD, lE int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, l3, l4, l5, aA, l6, l7, l8, aB, l9, ma, bR int32
	var u, mb, mc, bS, md, me, bT, v, mf, mg, bU, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var aC, mC, mD, mE, aD, mF, mG, bV, w, mH, mI, bW, mJ, mK, bX, x int32
	var mL, mM, bY, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, Z, N, m2, m3, m4, m5, m6, m7, bZ, O, m8, b0, m9, na int32
	var nb, nc, nd, b1, P, ne, b2, nf, ng, nh, ni, Q, nj, nk, nl, nm int32
	var nn, no, np, nq, nr, ns, b3, R, nt, b4, nu, nv, nw, nx, ny, b5 int32
	var S, nz, b6, nA, nB, nC int32
	var c, b7, b8, b9, nD, nE, ca, cb, nF, cc, nG, nH, nI, nJ, C, nK int64
	var nL, nM, nN, D, cd, ce, nO, nP, nQ, nR, nS, nT, nU, aE, cf, cg int64
	var ch, nV, nW, ci, cj, E, nX, nY, nZ, n0, F, ck, cl, n1, n2, n3 int64
	var n4, n5, n6, n7, cm, cn, co, cp, n8, n9, oa, ob, oc, G, od, oe int64
	var of, og, H, cq, cr, oh, oi, oj, ok, ol, cs, ct, cu, om, cv, on int64
	var oo, op, cw, aF, aG, cx, oq, or, cy, cz, aH, cA, os, ot, ou, ov int64
	var ow, ae, I, aI, cB, cC, ox, oy, oz, oA, cD, cE, oB, oC, oD, oE int64
	var cF, cG, oF, cH, oG, oH, oI, oJ, oK, aJ, oL, cI, cJ, oM, oN, oO int64
	var oP, aK, cK, cL, cM, oQ, oR, cN, cO, cP, J, oS, aL, cQ, oT, oU int64
	var aM, oV, oW, aN, K, cR, cS, oX, oY, L, oZ, o0, cT, o1, cU, cV int64
	var o2, o3, cW, o4, o5, cX, cY, cZ, o6, o7, o8, o9, pa, c0, c1, pb int64
	var pc, c2, pd, pe, aO, aP, c3, c4, c5, c6, c7, pf, pg, ph, c8, c9 int64
	var pi, pj, da, pk, pl, aQ, aR, aS, pm, T, db, dc, pn, po, dd, pp int64
	var pq, de, df, dg, dh, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int64
	var pC, pD, pE, di, dj, dk, dl, pF, pG, pH, pI, dm, dn, do, dp, dq int64
	var dr, pJ, pK, pL, pM, pN, pO, ds, dt, pP, aT, pQ, pR, pS, pT, pU int64
	var pV, du, dv, dw, dx, af, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5 int64
	var p6, p7, aU, aV, dy, dz, dA, p8, dB, p9, dC, dD, qa, qb, qc, qd int64
	var qe, qf, qg, qh, qi, qj, qk, ql, qm, dE, qn, qo, qp, qq, qr, dF int64
	var dG, qs, qt, aW, qu, qv, dH, dI, qw, qx, qy, dJ, qz, qA, qB, qC int64
	var qD, qE, dK, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR int64
	var dL, qS, qT, dM, dN, dO, dP, qU, qV, qW, qX, dQ, dR, dS, dT, qY int64
	var qZ, q0, q1, q2, q3, q4, q5, dU, dV, dW, dX, q6, q7, q8, q9, ra int64
	var rb, dY, rc, dZ, d0, rd, re, d1, d2, rf, rg, d3, d4, rh, ri, rj int64
	var d5, rk, rl, rm, rn, ro, d6, d7, rp, rq, rr, rs, rt, ru, rv, rw int64
	var rx, ry, rz, rA, rB, d8, rC, rD, d9, ea, eb, ec, rE, rF, rG, rH int64
	var ed, ee, ef, eg, rI, rJ, rK, rL, rM, rN, eh, rO, ei, ej, rP, rQ int64
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, ek, r2, r3, r4, r5 int64
	var r6, el, em, r7, r8, aX, r9, sa, sb, sc, en, eo, sd, se, sf, ep int64
	var sg, sh, si, sj, sk, sl, sm, sn, eq, so, sp, sq, sr, ss, st, su int64
	var sv, sw, sx, sy, er, es, sz, sA, sB, sC, sD, sE, et, eu, ev, ew int64
	var sF, sG, sH, sI, ex, sJ, ey, ez, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, sW, eA, sX, sY, sZ, s0, s1, eB, eC, s2, s3, aY int64
	var s4, s5, s6, s7, eD, eE, s8, eF, s9, ta, tb, tc, td, te, eG, tf int64
	var tg, th, ti, tj, tk, tl, tm, tn, to, tp, ag, tq, tr, ts, tt, tu int64
	var eH, tv, eI, eJ, tw, tx, eK, eL, ty, tz, tA, tB, tC, tD, tE, eM int64
	var eN, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT int64
	var tU, tV, eO, tW, tX, eP, tY, tZ, eQ, eR, t0, t1, eS, t2, t3, eT int64
	var eU, eV, eW, t4, t5, t6, t7, eX, eY, eZ, e0, t8, t9, ua, ub, uc int64
	var ud, ue, uf, e1, e2, e3, e4, ug, uh, ui, uj, uk, ul, e5, um, un int64
	var e6, e7, e8, uo, up, e9, uq, ur, us, ut, uu, fa, fb, fc, uv, uw int64
	var ux, uy, fd, fe, uz, uA, uB, ff, uC, uD, uE, uF, uG, uH, uI, uJ int64
	var fg, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, fh, fi, uV, uW int64
	var uX, uY, uZ, u0, fj, fk, fl, fm, fn, fo, u1, u2, u3, u4, fp, fq int64
	var u5, fr, fs, u6, u7, ft, u8, u9, fu, fv, fw, fx, va, vb, vc, vd int64
	var fy, fz, ve, vf, fA, fB, vg, vh, vi, vj, vk, vl, fC, fD, vm, vn int64
	var vo, vp, fE, fF, vq, vr, vs, vt, vu, vv, fG, fH, fI, fJ, fK, fL int64
	var vw, vx, vy, vz, fM, vA, vB, vC, vD, fN, fO, fP, vE, vF, vG, vH int64
	var vI, fQ, fR, fS, vJ, vK, vL, vM, vN, vO, fT, fU, vP, fV, vQ, vR int64
	var vS, vT, vU, vV, fW, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int64
	var v7, v8, fX, v9, wa, fY, fZ, f0, f1, wb, wc, wd, we, f2, f3, f4 int64
	var f5, f6, f7, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, f8, f9, ga int64
	var gb, gc, gd, wp, wq, wr, ws, wt, wu, ge, gf, wv, ww, wx, wy, wz int64
	var wA, wB, wC, gg, gh, gi, gj, wD, wE, wF, wG, gk, wH, wI, wJ, wK int64
	var gl, gm, gn, wL, wM, wN, wO, wP, gp, gq, gr, wQ, wR, wS, wT, wU int64
	var wV, wW, wX, wY, gs, wZ, w0, w1, w2, w3, w4, gt, w5, w6, w7, w8 int64
	var w9, xa, xb, xc, xd, xe, xf, xg, xh, gu, xi, xj, gv, gw, gx, gy int64
	var xk, xl, xm, xn, xo, xp, gz, gA, gB, gC, xq, xr, xs, xt, xu, xv int64
	var xw, xx, xy, xz, xA, xB, gD, gE, gF, gG, xC, xD, xE, xF, xG, xH int64
	var xI, xJ, xK, xL, gH, gI, xM, gJ, xN, xO, xP, aZ, aa, gK, gL, gM int64
	var xQ, xR, xS, gN, xT, xU, gO, gP, gQ, gR, xV, xW, xX, xY, gS, gT int64
	var xZ, x0, x1, gU, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd int64
	var ye, gV, gW, gX, gY, yf, yg, gZ, yh, yi, yj, yk, yl, ym, yn, yo int64
	var yp, g0, g1, yq, g2, yr, a0, a1, g3, g4, ys, yt, yu, yv, yw, g5 int64
	var g6, g7, g8, yx, yy, g9, yz, yA, ha, hb, hc, hd, yB, yC, yD, yE int64
	var yF, yG, he, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT int64
	var yU, yV, hf, hg, yW, hh, yX, yY, yZ, y0, y1, y2, y3, y4, y5 int64
	var y6, y7, hi, hj, y8, y9, za, hk, hl, zb, zc, y, zd, hm, hn, ze float64
	var zf, zg, zh, zi, ho, zj, zk, hp, zl, a2, a3, zm, hq, hr, U, zn float64
	var hs, zo, ht, hu, zp, hv, hw, ab, ah, zq, zr, hx, ai, hy, zs, zt float64
	var hz, zu, zv, hA, hB, zw, zx, hC, zy, zz, hD, zA, hE, hF, zB, hG float64
	var aj, hH, zC, zD, hI, zE, zF, zG, hJ, ak, hK, zH, zI, hL, zJ, zK float64
	var hM, hN, zL, zM, zN, hO, zO, hP, hQ, zP, hR, zQ, hS, hT, zR, zS float64
	var hU, zT, zU, zV, zW, hV, hW, hX, hY, zX, zY, hZ, zZ, z0, h0, h1 float64
	var h2, h3, z1, z2, h4, z3, z4, h5, h6, z5, h7, z6, h8, h9, z7, z8 float64
	var z9, Aa, Ab, ia, ib, Ac, Ad, Ae, Af, Ag float64
	ic = m.G0
	a = ic - 10192
	m.G0 = a
	if 33030144 <= uint32(a+8144) {
		goto J
	}
	id = *(*int32)(unsafe.Add(b, _consts[52]))
	if uint32(id-(a+8144)) < 131073 {
		goto J
	}
	Fn8678(m, a+8144)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
J:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = c
	b7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[488]))) = b7
	b8 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[489]))) = b8
	b9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[490]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[491]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[492]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[493]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = c
	Fn9121(m, a+8128, a+5864, a+5848, a+5832)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = nE
	Fn10157(m, a+8112, a+5816, 135176, 4957368)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = cb
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = nF
	cc = cb & 4294967295
	if cc == 72 {
		goto ao
	}
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = nH
	Fn9115(m, a+8080, a+5800)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = nJ
	Fn10116(m, a+5784)
	b = m.M
ao:
	ij = 0
	d = *(*int32)(unsafe.Add(b, _consts[55]))
	y6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	a4 = base.I32_trunc_sat_f64_u(y6)
	al = d + a4
	f = ij
e:
	if cc != 72 {
		goto ap
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(al)))
	if a5 <= f {
		goto f
	}
	if uint32(a5) <= uint32(f) {
		goto g
	}
	ik = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(ik) <= uint32(f) {
		goto g
	}
	il = *(*int32)(unsafe.Add(b, uint32(al)+4))
	C = *(*int64)(unsafe.Add(b, uint32(d+il+f<<3)))
	if C == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(C) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = C
h:
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = g1
	yq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = yq
	if base.I32_wrap_i64(g1) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[496]))) = base.F64_convert_i32_u(a4)
	g2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[497]))) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g2
	yr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = yr
	Fn9424(m, a+8032, a+392, f)
	b = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
ar:
	Q = f + 1
i:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a0
	Fn10157(m, a+7312, a+376, 139696, 4957440)
	b = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g3
	nk = Fn10129(m, a+360, 102208, 10)
	b = m.M
	if nk == 0 {
		goto as
	}
	ys = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = ys
	yt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = yt
at:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g6
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g5
	Fn10157(m, a+7312, a+328, 183536, 4957584)
	b = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g7
	Fn10157(m, a+8000, a+312, 368, 4957656)
	b = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	if no != 7 {
		goto au
	}
	Ab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	if base.I32_trunc_sat_f64_u(Ab) == 0 {
		f = Q
		goto e
	}
au:
	yx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = yx
	yy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = yy
	Fn8778(m, a+7264, a+296)
	b = m.M
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498])))
	if 1 < uint64(g9+-1) {
		goto av
	}
	ia = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[499])))
	ib = float64(0)
	if base.F64_gt(ia, ib)|base.F64_lt(ia, ib) == 1 {
		goto K
	}
L:
	yS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = yS
	yT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = yT
	Fn10157(m, a+7984, a+104, 183536, 4957872)
	b = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	yU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = yU
	yV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = yV
	Fn10157(m, a+7312, a+88, 593888, 4957944)
	b = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = hf
	Af = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	yW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	b5 = 2
	Fn9120(m, a+7936, b5)
	b = m.M
	Ag = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	S = d + base.I32_trunc_sat_f64_u(Ag)
	nz = 195
	*(*uint8)(unsafe.Add(b, uint32(S)+16)) = uint8(nz)
	*(*uint8)(unsafe.Add(b, uint32(S)+17)) = uint8(yW)
	*(*float64)(unsafe.Add(b, uint32(S)+32)) = Af
	*(*int64)(unsafe.Add(b, uint32(S)+24)) = 4693358291894403072
	*(*uint16)(unsafe.Add(b, uint32(S))) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[500])))
	if b6 != 0 {
		goto aw
	}
	nA = Fn10115(m, 662248)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[501]))) = base.F64_convert_i32_u(nA)
	hh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[502]))) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hh
	yX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = yX
	yY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = yY
	yZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = yZ
	Fn9394(m, a+7312, a+72, 2418936, a+56)
	b = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
ax:
	y0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y0
	y1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y1
	y2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y2
	y3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y3
	y4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y4
	y5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y5
	Fn8759(m, a+7312, a+40, a+24, a+8)
	b = m.M
	nC = m.ExcPending
	if nC == 0 {
		f = Q
		goto e
	}
a:
	return
g:
	g0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = g0
	goto h
f:
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	if nQ != 0 {
		goto ay
	}
	y8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	if base.I32_trunc_sat_f64_u(y8) == 0 {
		goto az
	}
ay:
	Fn10117(m)
	b = m.M
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = nS
	Fn9116(m, a+7312, a+5736)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
az:
	nT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = nU
	Fn10157(m, a+7312, a+5720, 263232, 4958016)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = aE
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = cf
	cg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = cf
	ch = aE & 4294967295
	if ch == 72 {
		goto aA
	}
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = nW
	Fn9115(m, a+7312, a+5704)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = ci
	Fn10116(m, a+5688)
	b = m.M
aA:
	y9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	a6 = base.I32_trunc_sat_f64_u(y9)
	an = d + a6
	g = 0
j:
	if ch != 72 {
		goto aB
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(an)))
	if a7 <= g {
		goto k
	}
	if uint32(a7) <= uint32(g) {
		goto l
	}
	iu = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(iu) <= uint32(g) {
		goto l
	}
	iv = *(*int32)(unsafe.Add(b, uint32(an)+4))
	E = *(*int64)(unsafe.Add(b, uint32(d+iv+g<<3)))
	if E == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(E) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = E
m:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = gI
	xM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = xM
	if base.I32_wrap_i64(gI) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[503]))) = base.F64_convert_i32_u(a6)
	gJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[504]))) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gJ
	xN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = xN
	Fn9424(m, a+7312, a+744, g)
	b = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	xO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = xO
	xP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = xP
aD:
	Z = a + 8032
	N = g + 1
n:
	aZ = *(*int64)(unsafe.Add(b, uint32(Z)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = aZ
	aa = *(*int64)(unsafe.Add(b, uint32(Z)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aa
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	Fn10157(m, a+7312, a+728, 183536, 4958088)
	b = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gK
	Fn10157(m, a+7312, a+712, 368, 4958160)
	b = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = gM
	xQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = xQ
	if base.I32_wrap_i64(gM) != 7 {
		goto aE
	}
	z6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	if base.I32_trunc_sat_f64_u(z6) == 0 {
		g = N
		goto j
	}
aE:
	xR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = xR
	xS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = xS
	Fn8778(m, a+7168, a+696)
	b = m.M
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505])))
	if 1 < uint64(gN+-1) {
		goto aF
	}
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[506])))
	h9 = float64(0)
	if base.F64_gt(h8, h9)|base.F64_lt(h8, h9) == 1 {
		goto M
	}
N:
	yd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = yd
	ye = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ye
	Fn10157(m, a+7312, a+504, 183536, 4958376)
	b = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gV
	Fn10157(m, a+7312, a+488, 593888, 4958448)
	b = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = gX
	b1 = 2
	Fn9120(m, a+7312, b1)
	b = m.M
	yf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = yf
	yg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = yg
	z9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	P = d + base.I32_trunc_sat_f64_u(z9)
	ne = 195
	*(*uint8)(unsafe.Add(b, uint32(P)+16)) = uint8(ne)
	*(*uint8)(unsafe.Add(b, uint32(P)+17)) = uint8(aa)
	*(*float64)(unsafe.Add(b, uint32(P)+32)) = h7
	*(*int64)(unsafe.Add(b, uint32(P)+24)) = 4693358291894403072
	*(*uint16)(unsafe.Add(b, uint32(P))) = uint16(b1)
	b2 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[507])))
	if b2 != 0 {
		goto aG
	}
	nf = Fn10115(m, 662312)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[508]))) = base.F64_convert_i32_u(nf)
	gZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[509]))) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gZ
	yh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = yh
	yi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = yi
	yj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = yj
	Fn9394(m, a+7312, a+472, 2419080, a+456)
	b = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
aH:
	yk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = yk
	yl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = yl
	ym = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ym
	yn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = yn
	yo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = yo
	yp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = yp
	Fn8759(m, a+7312, a+440, a+424, a+408)
	b = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	g = N
	goto j
ap:
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = nL
	Fn9207(m, a+7312, a+5768)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = nN
	y7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	am = d + base.I32_trunc_sat_f64_u(y7)
	in = *(*int32)(unsafe.Add(b, uint32(am)))
	if uint32(in) < 3 {
		goto o
	}
	io = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if uint32(io) <= 2 {
		goto o
	}
	ip = *(*int32)(unsafe.Add(b, uint32(am)+4))
	D = *(*int64)(unsafe.Add(b, uint32(d+ip)+16))
	if D == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(D) {
		goto aI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = D
p:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510])))
	if 1 < uint64(ce+-1) {
		goto aJ
	}
	hi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[511])))
	hj = float64(0)
	if base.F64_gt(hi, hj)|base.F64_lt(hi, hj) != 1 {
		Q = f
		goto i
	}
	goto f
aq:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto h
o:
	cd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = cd
	goto p
aI:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[511]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto p
aJ:
	if ce == 0 {
		Q = f
		goto i
	}
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = nP
	iq = Fn10003(m, a+5752)
	b = m.M
	if iq == 0 {
		Q = f
		goto i
	}
	goto f
l:
	gH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = gH
	goto m
k:
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	if n3 != 0 {
		goto aK
	}
	zb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	if base.I32_trunc_sat_f64_u(zb) == 0 {
		goto aL
	}
aK:
	Fn10117(m)
	b = m.M
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = n5
	Fn9116(m, a+7312, a+5640)
	b = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
aL:
	n6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = n7
	Fn10157(m, a+7312, a+5624, 127048, 4958520)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = cm
	Fn10157(m, a+8096, a+5608, 622128, 4958592)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	co = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400]))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = cp
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = n8
	if base.I32_wrap_i64(cp) == 72 {
		goto aM
	}
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = oa
	Fn9115(m, a+8064, a+5592)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = oc
	Fn10116(m, a+5576)
	b = m.M
aM:
	e = d + l1
	iF = 0
	iG = *(*int32)(unsafe.Add(b, _consts[512]))
	zc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	a9 = base.I32_trunc_sat_f64_u(zc)
	ap = d + a9
	y = base.F64_convert_i32_u(l1)
	h = iF
O:
	iH = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	if iH != 72 {
		goto aN
	}
	ba = *(*int32)(unsafe.Add(b, uint32(ap)))
	if ba <= h {
		goto q
	}
	if uint32(ba) <= uint32(h) {
		goto r
	}
	iI = *(*int32)(unsafe.Add(b, uint32(ap)+8))
	if uint32(iI) <= uint32(h) {
		goto r
	}
	iJ = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+iJ+h<<3)))
	if G == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(G) {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = G
s:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cu
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = om
	if base.I32_wrap_i64(cu) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[513]))) = base.F64_convert_i32_u(a9)
	cv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[514]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = cv
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = on
	Fn9424(m, a+7312, a+5512, h)
	b = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = op
aP:
	V = a + 8000
	W = h + 1
t:
	cw = *(*int64)(unsafe.Add(b, uint32(V)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = cw
	aF = *(*int64)(unsafe.Add(b, uint32(V)+8))
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = aF
	X = base.I32_wrap_i64(aF)
	if uint32(X+-80) < 12 {
		aI = aG
		goto P
	}
	zf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	cx = 0
	if X == 72 {
		ae = cx
		goto u
	}
	if X == 195 {
		ae = cx
		goto u
	}
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = or
	Fn9115(m, a+7312, a+5496)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = cy
	Fn10116(m, a+5480)
	b = m.M
	zg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	bc = base.I32_trunc_sat_f64_u(zg)
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	cA = aH & 4294967295
	if cA != 0 {
		goto aQ
	}
	if bc == 0 {
		ae = aH
		goto u
	}
aQ:
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ot
	Fn8912(m, a+7312, a+5448)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = ov
	Fn9207(m, a+7312, a+5432)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	zh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	cI = ow
	be = base.B2i32(cA == 0) | base.B2i32(bc != 0)
	ho = zh
	cJ = aH
aR:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = cI
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = ho
	if cJ != 0 {
		goto aS
	}
	if be == 0 {
		goto aT
	}
aS:
	Fn10117(m)
	b = m.M
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = oN
	Fn9116(m, a+7312, a+5352)
	b = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
aT:
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = oP
	Fn10157(m, a+7312, a+5336, 622176, 4958664)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = aK
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = cK
	cL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = cK
	cM = aK & 4294967295
	if cM == 72 {
		goto aU
	}
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = oR
	Fn9115(m, a+7312, a+5320)
	b = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = cN
	Fn10116(m, a+5304)
	b = m.M
aU:
	zj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	bf = base.I32_trunc_sat_f64_u(zj)
	as = d + bf
	cP = cM
	i = 0
aV:
	if base.I32_wrap_i64(cP) != 72 {
		goto aW
	}
	bg = *(*int32)(unsafe.Add(b, uint32(as)))
	if bg <= i {
		goto v
	}
	if uint32(bg) <= uint32(i) {
		goto c
	}
	i3 = *(*int32)(unsafe.Add(b, uint32(as)+8))
	if uint32(i3) <= uint32(i) {
		goto c
	}
	i4 = *(*int32)(unsafe.Add(b, uint32(as)+4))
	J = *(*int64)(unsafe.Add(b, uint32(d+i4+i<<3)))
	if J == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(J) {
		goto aX
	}
	aM = 1
	a2 = base.F64_reinterpret_i64(J)
Q:
	L = aM
	ac = i + 1
	U = a2
w:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = L
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = L
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = U
	if L == 0 {
		goto R
	}
	if L != 7 {
		goto aY
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto R
	}
aY:
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = o0
	Fn10157(m, a+7312, a+5224, 3152, 4958736)
	b = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	zn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = zn
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = cT
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = o1
	Fn10157(m, a+7312, a+5208, 139696, 4958808)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = cU
	hs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[427]))) = hs
	Y = base.I32_wrap_i64(cU)
	if Y|128 != 195 {
		goto b
	}
	j = d + base.I32_trunc_sat_f64_u(hs)
	jd = *(*int32)(unsafe.Add(b, uint32(j)))
	switch jd + -10 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	default:
	}
b:
	xI = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))))
	cP = xI
	i = ac
	goto aV
aB:
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = nY
	Fn9207(m, a+7312, a+5672)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = n0
	za = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	ao = d + base.I32_trunc_sat_f64_u(za)
	ix = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(ix) < 3 {
		goto x
	}
	iy = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(iy) <= 2 {
		goto x
	}
	iz = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+iz)+16))
	if F == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(F) {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = F
y:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515])))
	if 1 < uint64(cl+-1) {
		goto a4
	}
	hk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[516])))
	hl = float64(0)
	if base.F64_gt(hk, hl)|base.F64_lt(hk, hl) != 1 {
		Z = a + 7936
		N = g
		goto n
	}
	goto k
aC:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
x:
	ck = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = ck
	goto y
a3:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[516]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto y
a4:
	a8 = a + 7936
	if cl == 0 {
		Z = a8
		N = g
		goto n
	}
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = n2
	iA = Fn10003(m, a+5656)
	b = m.M
	if iA == 0 {
		Z = a8
		N = g
		goto n
	}
	goto k
r:
	ct = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = ct
	goto s
q:
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	if oj != 0 {
		goto a5
	}
	ze = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	if base.I32_trunc_sat_f64_u(ze) == 0 {
		goto a6
	}
a5:
	Fn10117(m)
	b = m.M
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = ol
	Fn9116(m, a+7312, a+5528)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
a6:
	cs = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cs
	*(*int64)(unsafe.Add(b, uint32(l0))) = cs
	m.G0 = a + 10192
	return
aN:
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = oe
	Fn9207(m, a+7312, a+5560)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = og
	zd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[401])))
	aq = d + base.I32_trunc_sat_f64_u(zd)
	iL = *(*int32)(unsafe.Add(b, uint32(aq)))
	if uint32(iL) < 3 {
		goto z
	}
	iM = *(*int32)(unsafe.Add(b, uint32(aq)+8))
	if uint32(iM) <= 2 {
		goto z
	}
	iN = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+iN)+16))
	if H == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(H) {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = H
A:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517])))
	if 1 < uint64(cr+-1) {
		goto a8
	}
	hm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[518])))
	hn = float64(0)
	if base.F64_gt(hm, hn)|base.F64_lt(hm, hn) != 1 {
		V = a + 7936
		W = h
		goto t
	}
	goto q
aO:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto s
z:
	cq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = cq
	goto A
a7:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[518]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto A
a8:
	bb = a + 7936
	if cr == 0 {
		V = bb
		W = h
		goto t
	}
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = oi
	iO = Fn10003(m, a+5544)
	b = m.M
	if iO == 0 {
		V = bb
		W = h
		goto t
	}
	goto q
B:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410])))
	zi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[411])))
	cI = oL
	be = 0
	ho = zi
	cJ = aJ
	goto aR
d:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = cG
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = oF
	if base.I32_wrap_i64(cG) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[519]))) = base.F64_convert_i32_u(bd)
	cH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[520]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = cH
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = oG
	Fn9424(m, a+7312, a+5464, 1)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = oI
a9:
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = oK
	aJ = ae
	goto B
C:
	cF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = cF
	goto d
P:
	if X&-129 != 67 {
		goto ba
	}
	cB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[521]))) = cB
	cC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[522]))) = cC
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = oy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = cC
	Fn9060(m, a+7312, a+5384, a+5368)
	b = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = oA
	aJ = aI
	goto B
u:
	if X != 72 {
		aI = ae
		goto P
	}
	bd = base.I32_trunc_sat_f64_u(zf)
	ar = d + bd
	iU = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(iU) < 2 {
		goto C
	}
	iV = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if uint32(iV) <= 1 {
		goto C
	}
	iW = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+iW)+8))
	if I == 0 {
		goto C
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = I
		goto d
	}
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto d
ba:
	cD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[523]))) = cD
	cE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[524]))) = cE
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = oC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = cE
	Fn9878(m, a+7312, a+5416, a+5400)
	b = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = oE
	aJ = aI
	goto B
v:
	xJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414])))
	if xJ != 0 {
		goto bb
	}
	z5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	if base.I32_trunc_sat_f64_u(z5) == 0 {
		h = W
		goto O
	}
bb:
	Fn10117(m)
	b = m.M
	xK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = xK
	xL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = xL
	Fn9116(m, a+7312, a+5256)
	b = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	h = W
	goto O
aW:
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = oW
	Fn9207(m, a+7312, a+5288)
	b = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	zm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	at = d + base.I32_trunc_sat_f64_u(zm)
	i7 = *(*int32)(unsafe.Add(b, uint32(at)))
	if uint32(i7) < 3 {
		goto D
	}
	i8 = *(*int32)(unsafe.Add(b, uint32(at)+8))
	if uint32(i8) <= 2 {
		goto D
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(at)+4))
	K = *(*int64)(unsafe.Add(b, uint32(d+i9)+16))
	if K == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(K) {
		goto bc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = K
E:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525])))
	if 1 < uint64(cS+-1) {
		goto bd
	}
	hq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[526])))
	hr = float64(0)
	if base.F64_gt(hq, hr)|base.F64_lt(hq, hr) != 1 {
		L = aN
		ac = i
		U = a3
		goto w
	}
	goto v
c:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[527]))) = base.F64_convert_i32_u(bf)
	cQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[528]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = cQ
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = oT
	Fn9424(m, a+7312, a+5240, i)
	b = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	zl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	aM = oU
	a2 = zl
	goto Q
aX:
	if J&4398046511104 == 0 {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	zk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	aL = oS
	hp = zk
bf:
	if base.I32_wrap_i64(aL) != 0 {
		aM = aL
		a2 = hp
		goto Q
	}
	goto c
be:
	aL = int64(uint64(J)>>43) & 255
	hp = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto bf
D:
	cR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = cR
	goto E
bc:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[526]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto E
bd:
	if cS == 0 {
		L = aN
		ac = i
		U = a3
		goto w
	}
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = oY
	ja = Fn10003(m, a+5272)
	b = m.M
	if ja != 0 {
		goto v
	}
	L = aN
	ac = i
	U = a3
	goto w
S:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	if 1 < uint64(gk+-1) {
		goto bg
	}
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	h3 = float64(0)
	aC = base.F64_gt(h2, h3) | base.F64_lt(h2, h3) ^ 1
T:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = base.F64_convert_i32_u(aC)
	wJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = wJ
	wK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = wK
	Fn10157(m, a+7312, a+1240, 594416, 4959456)
	b = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gl
	Fn1976(m, a+7312, l1, a+1224)
	b = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = gn
	wL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = wL
	if gn&4294967167 != 67 {
		goto bh
	}
	wM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = wM
	wN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = wN
bi:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[529]))) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[530]))) = gp
	gr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[531]))) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[532]))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[533]))) = gr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[534]))) = 4693937253485903872
	Fn10143(m, a+7312, 3, a+6848)
	b = m.M
	wQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = wQ
	wR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = wR
	aD = Fn10106(m, 0, 2)
	b = m.M
	wS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = wS
	wT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = wT
	Fn10157(m, a+7680, a+1192, 594416, 4959528)
	b = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	wU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = wU
	wV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = wV
	Fn10157(m, a+7664, a+1176, 128032, 4959600)
	b = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	wW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = wW
	wX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = wX
	bV = 3
	Fn9120(m, a+7632, bV)
	b = m.M
	z1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	w = d + base.I32_trunc_sat_f64_u(z1)
	mH = 195
	*(*uint8)(unsafe.Add(b, uint32(w)+16)) = uint8(mH)
	*(*int64)(unsafe.Add(b, uint32(w)+24)) = 4688354277037441024
	z2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*float64)(unsafe.Add(b, uint32(w)+32)) = z2
	wY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*uint8)(unsafe.Add(b, uint32(w)+17)) = uint8(wY)
	mI = 7
	*(*uint8)(unsafe.Add(b, uint32(w)+18)) = uint8(mI)
	*(*int64)(unsafe.Add(b, uint32(w)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(bV)
	bW = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[535])))
	if bW != 0 {
		goto bj
	}
	mJ = Fn10115(m, 662432)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[536]))) = base.F64_convert_i32_u(mJ)
	gs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[537]))) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gs
	wZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = wZ
	w0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = w0
	w1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = w1
	Fn9394(m, a+7312, a+1160, 2419152, a+1144)
	b = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
bk:
	w2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = w2
	w3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = w3
	Fn10112(m, aD, 0, a+1128)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aD))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = 72
	h4 = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = h4
	bX = 3
	Fn9120(m, a+7600, bX)
	b = m.M
	z3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	x = d + base.I32_trunc_sat_f64_u(z3)
	mL = 195
	*(*uint8)(unsafe.Add(b, uint32(x)+16)) = uint8(mL)
	*(*int64)(unsafe.Add(b, uint32(x)+24)) = 4693936703730089984
	z4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*float64)(unsafe.Add(b, uint32(x)+32)) = z4
	w4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*uint8)(unsafe.Add(b, uint32(x)+17)) = uint8(w4)
	mM = 72
	*(*uint8)(unsafe.Add(b, uint32(x)+18)) = uint8(mM)
	*(*float64)(unsafe.Add(b, uint32(x)+40)) = h4
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(bX)
	bY = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[538])))
	if bY != 0 {
		goto bl
	}
	mN = Fn10115(m, 662472)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[539]))) = base.F64_convert_i32_u(mN)
	gt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[540]))) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gt
	w5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = w5
	w6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = w6
	w7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = w7
	Fn9394(m, a+7312, a+1112, 2419224, a+1096)
	b = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
bm:
	w8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = w8
	w9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = w9
	xa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = xa
	xb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = xb
	xc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = xc
	xd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = xd
	xe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = xe
	xf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = xf
	Fn9876(m, a+7312, a+1080, a+1064, a+1048, a+1032)
	b = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	xg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = xg
	xh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = xh
	Fn8778(m, a+6800, a+1016)
	b = m.M
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541])))
	if 1 < uint64(gu+-1) {
		goto bn
	}
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	h6 = float64(0)
	if base.F64_gt(h5, h6)|base.F64_lt(h5, h6) == 1 {
		goto U
	}
V:
	xy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = xy
	xz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = xz
	Fn10157(m, a+7824, a+840, 594416, 4959888)
	b = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	xA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = xA
	xB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = xB
	Fn10157(m, a+7312, a+824, 183536, 4959960)
	b = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gD
	Fn10157(m, a+7312, a+808, 593888, 4960032)
	b = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = gG
	xC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = xC
	xD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = xD
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gF
	xE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = xE
	xF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = xF
	Fn8759(m, a+7312, a+792, a+776, a+760)
	b = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	xG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = xG
	xH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = xH
	goto b
F:
	wz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = wz
	wA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = wA
	Fn10157(m, a+7760, a+1336, 594416, 4959240)
	b = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	wB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = wB
	wC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = wC
	Fn10157(m, a+7312, a+1320, 183536, 4959312)
	b = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gg
	Fn10157(m, a+7312, a+1304, 593888, 4959384)
	b = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = gj
	wD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = wD
	wE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = wE
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gi
	Fn8758(m, a+7312, a+1288, a+1272)
	b = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	wF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = wF
	wG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = wG
	goto S
W:
	fp = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))))
	lL = base.B2i32(fp != 0)
	if fp != 0 {
		goto X
	}
	zV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	if base.I32_trunc_sat_f64_u(zV) != 0 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = y
	fq = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zW = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = zW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = fq
	u5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = u5
	Fn10157(m, a+7312, a+2856, 487464, 4960824)
	b = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = fr
	u6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = u6
	u7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = u7
	Fn8778(m, a+6736, a+2840)
	b = m.M
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	if 1 < uint64(ft+-1) {
		goto bo
	}
	hV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[544])))
	hW = float64(0)
	if base.F64_gt(hV, hW)|base.F64_lt(hV, hW) == 1 {
		goto Y
	}
Z:
	vu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = vu
	vv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = vv
	Fn10157(m, a+7312, a+2680, 594416, 4961112)
	b = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fG
	Fn10157(m, a+7312, a+2664, 183536, 4961184)
	b = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fI
	Fn10157(m, a+7312, a+2648, 593888, 4961256)
	b = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = fL
	vw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = vw
	vx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = vx
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fK
	Fn8758(m, a+7312, a+2632, a+2616)
	b = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	vy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = vy
	vz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = vz
bp:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	if 1 < uint64(fM+-1) {
		goto bq
	}
	hX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	hY = float64(0)
	aA = base.F64_gt(hX, hY) | base.F64_lt(hX, hY) ^ 1
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = base.F64_convert_i32_u(aA)
	vC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = vC
	vD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = vD
	Fn10157(m, a+7312, a+2584, 594416, 4961328)
	b = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fN
	Fn1976(m, a+7312, l1, a+2568)
	b = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = fP
	vE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = vE
	if fP&4294967167 != 67 {
		goto br
	}
	vF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = vF
	vG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = vG
bs:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = fQ
	fS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 4693937253485903872
	Fn10143(m, a+7312, 3, a+6672)
	b = m.M
	vJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = vJ
	vK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = vK
	aB = Fn10106(m, 0, 2)
	b = m.M
	vL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = vL
	vM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = vM
	Fn10157(m, a+7616, a+2536, 594416, 4961400)
	b = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	vN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = vN
	vO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = vO
	Fn10157(m, a+7312, a+2520, 128032, 4961472)
	b = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = fT
	bR = 3
	Fn9120(m, a+7552, bR)
	b = m.M
	zX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	u = d + base.I32_trunc_sat_f64_u(zX)
	mb = 195
	*(*uint8)(unsafe.Add(b, uint32(u)+16)) = uint8(mb)
	*(*int64)(unsafe.Add(b, uint32(u)+24)) = 4688354277037441024
	zY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*float64)(unsafe.Add(b, uint32(u)+32)) = zY
	vP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*uint8)(unsafe.Add(b, uint32(u)+17)) = uint8(vP)
	mc = 7
	*(*uint8)(unsafe.Add(b, uint32(u)+18)) = uint8(mc)
	*(*int64)(unsafe.Add(b, uint32(u)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(bR)
	bS = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[545])))
	if bS != 0 {
		goto bt
	}
	md = Fn10115(m, 662512)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = base.F64_convert_i32_u(md)
	fV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fV
	vQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = vQ
	vR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = vR
	vS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = vS
	Fn9394(m, a+7312, a+2504, 2419296, a+2488)
	b = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
bu:
	vT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = vT
	vU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = vU
	Fn10112(m, aB, 0, a+2472)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aB))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = 72
	hZ = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = hZ
	bT = 3
	Fn9120(m, a+7520, bT)
	b = m.M
	zZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	v = d + base.I32_trunc_sat_f64_u(zZ)
	mf = 195
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(mf)
	*(*int64)(unsafe.Add(b, uint32(v)+24)) = 4693936703730089984
	z0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*float64)(unsafe.Add(b, uint32(v)+32)) = z0
	vV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*uint8)(unsafe.Add(b, uint32(v)+17)) = uint8(vV)
	mg = 72
	*(*uint8)(unsafe.Add(b, uint32(v)+18)) = uint8(mg)
	*(*float64)(unsafe.Add(b, uint32(v)+40)) = hZ
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(bT)
	bU = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[546])))
	if bU != 0 {
		goto bv
	}
	mh = Fn10115(m, 662552)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = base.F64_convert_i32_u(mh)
	fW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fW
	vW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = vW
	vX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = vX
	vY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = vY
	Fn9394(m, a+7312, a+2456, 2419368, a+2440)
	b = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
bw:
	vZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = vZ
	v0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = v0
	v1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = v1
	v2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = v2
	v3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = v3
	v4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = v4
	v5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = v5
	v6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = v6
	Fn9876(m, a+7312, a+2424, a+2408, a+2392, a+2376)
	b = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = v7
	v8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = v8
	Fn8778(m, a+6624, a+2360)
	b = m.M
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	if 1 < uint64(fX+-1) {
		goto bx
	}
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	h1 = float64(0)
	if base.F64_gt(h0, h1)|base.F64_lt(h0, h1) == 1 {
		goto ab
	}
ac:
	wn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = wn
	wo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = wo
	Fn10157(m, a+7312, a+2184, 594416, 4961760)
	b = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = f8
	Fn10157(m, a+7312, a+2168, 183536, 4961832)
	b = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ga
	Fn10157(m, a+7312, a+2152, 593888, 4961904)
	b = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = gd
	wp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = wp
	wq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = wq
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gc
	wr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = wr
	ws = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ws
	Fn8759(m, a+7312, a+2136, a+2120, a+2104)
	b = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	wt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = wt
	wu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = wu
by:
	mu = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	if mu == 0 {
		goto bz
	}
	ge = 4693357261102252032
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ge
	gf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = gf
	wv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = wv
	ww = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ww
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gf
	Fn9166(m, a+7312, a+2088, 139696, a+2072, 4961976, 1)
	b = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	wx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = wx
	wy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = wy
	goto b
G:
	uZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = uZ
	u0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = u0
	Fn10157(m, a+7312, a+3000, 594416, 4960608)
	b = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = fj
	Fn10157(m, a+7312, a+2984, 183536, 4960680)
	b = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = fl
	Fn10157(m, a+7312, a+2968, 593888, 4960752)
	b = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = fo
	u1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = u1
	u2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = u2
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fn
	Fn8757(m, a+7312, a+2952, a+2936)
	b = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = u3
	u4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = u4
	goto W
ad:
	tY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = tY
	tZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = tZ
	Fn10157(m, a+7312, a+2024, 594632, 4963920)
	b = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485]))) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484]))) = eQ
	t0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = t0
	t1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = t1
	Fn8778(m, a+5992, a+2008)
	b = m.M
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	if 1 < uint64(eS+-1) {
		goto bA
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	hQ = float64(0)
	if base.F64_gt(hP, hQ)|base.F64_lt(hP, hQ) == 1 {
		goto ae
	}
af:
	ue = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ue
	uf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = uf
	Fn10157(m, a+7312, a+1864, 183536, 4964136)
	b = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = e1
	Fn10157(m, a+7312, a+1848, 593888, 4964208)
	b = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = e4
	ug = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ug
	uh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = uh
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = e3
	Fn8757(m, a+7312, a+1832, a+1816)
	b = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	ui = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = ui
	uj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = uj
bB:
	uk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = 37
	ul = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = y
	e5 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zP = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = zP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486]))) = uk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487]))) = ul
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = e5
	um = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = um
	Fn10157(m, a+7312, a+1800, 487464, 4964280)
	b = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	un = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = un
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = e6
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = e8
	hR = float64(1)
	zQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	if base.I32_trunc_sat_f64_u(zQ) != 0 {
		goto bC
	}
	hS = float64(0)
bD:
	if base.I32_wrap_i64(e8) != 0 {
		goto bE
	}
	hT = hS
bF:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = hT
	uo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = uo
	up = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = up
	Fn1976(m, a+7312, l1, a+1784)
	b = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = e9
	uq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = uq
	if e9&4294967167 != 67 {
		goto bG
	}
	ur = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = ur
	us = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = us
bH:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = fa
	fc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = 4693945705981542400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = 0
	bM = a + 7312
	Fn10143(m, bM, 3, a+5928)
	b = m.M
	uv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = uv
	uw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = uw
	az = Fn10106(m, 0, 2)
	b = m.M
	ux = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ux
	uy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = uy
	Fn10157(m, bM, a+1752, 128032, 4964352)
	b = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = fd
	bN = 3
	Fn9120(m, a+7312, bN)
	b = m.M
	uz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = uz
	uA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = uA
	zR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	s = d + base.I32_trunc_sat_f64_u(zR)
	lv = 195
	*(*uint8)(unsafe.Add(b, uint32(s)+16)) = uint8(lv)
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = 4688354277037441024
	zS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*float64)(unsafe.Add(b, uint32(s)+32)) = zS
	uB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*uint8)(unsafe.Add(b, uint32(s)+17)) = uint8(uB)
	lw = 7
	*(*uint8)(unsafe.Add(b, uint32(s)+18)) = uint8(lw)
	*(*int64)(unsafe.Add(b, uint32(s)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(s))) = uint16(bN)
	bO = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[547])))
	if bO != 0 {
		goto bI
	}
	lx = Fn10115(m, 663416)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = base.F64_convert_i32_u(lx)
	ff = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ff
	uC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = uC
	uD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = uD
	uE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = uE
	Fn9394(m, a+7312, a+1736, 2420160, a+1720)
	b = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
bJ:
	uF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = uF
	uG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = uG
	Fn10112(m, az, 0, a+1704)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+az))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = 72
	hU = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = hU
	bP = 3
	Fn9120(m, a+7312, bP)
	b = m.M
	uH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = uH
	uI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = uI
	zT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	t = d + base.I32_trunc_sat_f64_u(zT)
	lz = 195
	*(*uint8)(unsafe.Add(b, uint32(t)+16)) = uint8(lz)
	*(*int64)(unsafe.Add(b, uint32(t)+24)) = 4693945293664681984
	zU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*float64)(unsafe.Add(b, uint32(t)+32)) = zU
	uJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*uint8)(unsafe.Add(b, uint32(t)+17)) = uint8(uJ)
	lA = 72
	*(*uint8)(unsafe.Add(b, uint32(t)+18)) = uint8(lA)
	*(*float64)(unsafe.Add(b, uint32(t)+40)) = hU
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(bP)
	bQ = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[548])))
	if bQ != 0 {
		goto bK
	}
	lB = Fn10115(m, 663456)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = base.F64_convert_i32_u(lB)
	fg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fg
	uK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = uK
	uL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = uL
	uM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = uM
	Fn9394(m, a+7312, a+1688, 2420232, a+1672)
	b = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
bL:
	uN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = uN
	uO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = uO
	uP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = uP
	uQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = uQ
	uR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = uR
	uS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = uS
	uT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = uT
	uU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = uU
	Fn9876(m, a+7312, a+1656, a+1640, a+1624, a+1608)
	b = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[486])))
	if lE == 0 {
		goto bM
	}
	fh = 4693358291894403072
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = fh
	fi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = fi
	uV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = uV
	uW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = uW
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fi
	Fn9166(m, a+7312, a+1592, 139696, a+1576, 4964424, 1)
	b = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = uX
	uY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = uY
	goto b
bN:
	eO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[549]))) = eO
	tW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = tW
	tX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = tX
	eP = 4693483086464155648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[550]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eO
	lh = Fn10130(m, a+2056, a+2040)
	b = m.M
	if lh == 0 {
		goto b
	}
	goto ad
R:
	Fn10017(m, 42, 96968)
	b = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = aT
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = pQ
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = pV
	Fn9927(m, a+7312, 2, iG+7355, a+5096, l1, a+5080, a+5064, 1, a+6504)
	b = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = du
	Fn9115(m, a+7312, a+5048)
	b = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = dw
	Fn10116(m, a+5032)
	b = m.M
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = af
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = pX
	jM = Fn9956(m, a+5016, a+5000, 0)
	b = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if jM == 0 {
		goto bO
	}
	hN = float64(0)
bP:
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	if ts != 0 {
		goto bQ
	}
	zL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	if base.I32_trunc_sat_f64_u(zL) == 0 {
		goto bR
	}
bQ:
	Fn10117(m)
	b = m.M
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = tu
	Fn9116(m, a+7312, a+3464)
	b = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
bR:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = y
	eH = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zM = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = zM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = eH
	tv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = tv
	Fn10157(m, a+7312, a+3448, 487464, 4963776)
	b = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = eI
	ay = Fn10106(m, 0, 2)
	b = m.M
	bI = 3
	Fn9120(m, a+7312, bI)
	b = m.M
	tw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = tw
	tx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = tx
	zN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	A = d + base.I32_trunc_sat_f64_u(zN)
	k6 = 195
	*(*uint8)(unsafe.Add(b, uint32(A)+16)) = uint8(k6)
	k7 = 1799
	*(*uint16)(unsafe.Add(b, uint32(A)+17)) = uint16(k7)
	*(*int64)(unsafe.Add(b, uint32(A)+24)) = 4688354277037441024
	eK = 0
	*(*int64)(unsafe.Add(b, uint32(A)+32)) = eK
	*(*int64)(unsafe.Add(b, uint32(A)+40)) = eK
	*(*uint16)(unsafe.Add(b, uint32(A))) = uint16(bI)
	bJ = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[551])))
	if bJ != 0 {
		goto bS
	}
	k8 = Fn10115(m, 663256)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = base.F64_convert_i32_u(k8)
	eL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = eL
	ty = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ty
	tz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = tz
	tA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = tA
	Fn9394(m, a+7312, a+3432, 2420016, a+3416)
	b = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
bT:
	tB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = tB
	tC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = tC
	Fn10112(m, ay, 0, a+3400)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ay))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = 72
	hO = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = hO
	bK = 4
	Fn9120(m, a+7312, bK)
	b = m.M
	tD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = tD
	tE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = tE
	zO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	B = d + base.I32_trunc_sat_f64_u(zO)
	*(*int32)(unsafe.Add(b, uint32(B)+16)) = 122161091
	eM = 0
	*(*int64)(unsafe.Add(b, uint32(B)+32)) = eM
	*(*int64)(unsafe.Add(b, uint32(B)+24)) = 4693944194153054208
	*(*float64)(unsafe.Add(b, uint32(B)+40)) = hO
	*(*int64)(unsafe.Add(b, uint32(B)+48)) = eM
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(bK)
	bL = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[552])))
	if bL != 0 {
		goto bU
	}
	la = Fn10115(m, 663296)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = base.F64_convert_i32_u(la)
	eN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = eN
	tF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = tF
	tG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = tG
	tH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = tH
	Fn9394(m, a+7312, a+3384, 2420088, a+3368)
	b = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
bV:
	tI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = tI
	tJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = tJ
	tK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = tK
	tL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = tL
	tM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = tM
	tN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = tN
	tO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = tO
	tP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = tP
	Fn9876(m, a+7312, a+3352, a+3336, a+3320, a+3304)
	b = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	if ld == 0 {
		goto bW
	}
	tQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = tQ
	tR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = tR
	tS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = tS
	tT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = tT
	Fn9166(m, a+7312, a+3288, 139696, a+3272, 4963848, 1)
	b = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = tU
	tV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = tV
	goto b
I:
	aT = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto H
bX:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto I
	}
bY:
	pP = Fn9997(m, ab)
	b = m.M
	aT = pP
	goto H
bZ:
	ds = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(ds) {
		goto b0
	}
	dt = ds
b1:
	aT = dt
	goto H
ag:
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = dj
	dk = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = dk
	dl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[554]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = dl
	Fn9303(m, a+7312, a+3128, a+3112, -1892672149)
	b = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = pI
	Fn10157(m, a+7312, a+3096, 594416, 4960392)
	b = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = dm
	Fn10157(m, a+7312, a+3080, 183536, 4960464)
	b = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = do
	Fn10157(m, a+7312, a+3064, 593888, 4960536)
	b = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = dr
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = pM
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = dq
	Fn9870(m, a+7312, a+3048, a+3032, a+3016)
	b = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = pO
	goto W
b2:
	if c8 == 0 {
		goto G
	}
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = pE
	jE = Fn10003(m, a+3144)
	b = m.M
	if jE == 0 {
		goto G
	}
	goto ag
ah:
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = df
	dg = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[557]))) = dg
	dh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[558]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dh
	Fn9303(m, a+7744, a+1464, a+1448, -1535856657)
	b = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ps
	Fn10157(m, a+7728, a+1432, 594416, 4959024)
	b = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = pu
	Fn10157(m, a+7712, a+1416, 183536, 4959096)
	b = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = pw
	Fn10157(m, a+7696, a+1400, 593888, 4959168)
	b = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = pC
	Fn9870(m, a+7776, a+1384, a+1368, a+1352)
	b = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto S
b3:
	if c0 == 0 {
		goto F
	}
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = pq
	jy = Fn10003(m, a+1480)
	b = m.M
	if jy == 0 {
		goto F
	}
	goto ah
a2:
	if Y != 195 {
		goto b4
	}
	jv = int32(*(*uint8)(unsafe.Add(b, uint32(j)+4)))
	bl = jv
b5:
	if bl != 80 {
		goto b
	}
	dc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[561]))) = dc
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = po
	dd = 4693483842378399744
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[562]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dc
	jx = Fn10130(m, a+5192, a+5176)
	b = m.M
	if jx != 0 {
		goto ad
	}
	goto b
a0:
	if Y != 195 {
		goto b6
	}
	jq = int32(*(*uint8)(unsafe.Add(b, uint32(j)+4)))
	bk = jq
b7:
	if bk != 68 {
		goto b
	}
	c9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[563]))) = c9
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = pj
	da = 4693421032776663040
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[564]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = c9
	js = Fn10130(m, a+5160, a+5144)
	b = m.M
	if js == 0 {
		goto b
	}
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = pl
	Fn10157(m, a+7312, a+5128, 594632, 4962192)
	b = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = aQ
	Fn10157(m, a+7312, a+5112, 137896, 4962264)
	b = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = aS
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = pm
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = T
	ab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	db = aS + -1
	if 3 < uint64(db) {
		goto I
	}
	switch base.I32_wrap_i64(db) {
	default:
		goto bZ
	case 1, 2:
		goto I
	case 3:
		goto bX
	}
aZ:
	if Y != 195 {
		goto b8
	}
	jj = int32(*(*uint8)(unsafe.Add(b, uint32(j)+4)))
	bj = jj
b9:
	if bj != 83 {
		goto b
	}
	c1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[565]))) = c1
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = pc
	c2 = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[566]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c1
	jl = Fn10130(m, a+3256, a+3240)
	b = m.M
	if jl == 0 {
		goto b
	}
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = pe
	Fn10157(m, a+7312, a+3224, 594632, 4960104)
	b = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aO
	Fn10157(m, a+7312, a+3208, 594416, 4960176)
	b = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = c3
	Fn10157(m, a+7312, a+3192, 183536, 4960248)
	b = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c5
	Fn10157(m, a+7312, a+3176, 368, 4960320)
	b = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = c7
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = pf
	if base.I32_wrap_i64(c7) != 7 {
		goto ca
	}
	zp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	if base.I32_trunc_sat_f64_u(zp) == 0 {
		goto b
	}
ca:
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ph
	Fn8778(m, a+6768, a+3160)
	b = m.M
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[555])))
	if 1 < uint64(c8+-1) {
		goto b2
	}
	hv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[556])))
	hw = float64(0)
	if base.F64_gt(hv, hw)|base.F64_lt(hv, hw) == 1 {
		goto ag
	}
	goto G
a1:
	if Y != 195 {
		goto cb
	}
	je = int32(*(*uint8)(unsafe.Add(b, uint32(j)+4)))
	bh = je
cc:
	bi = bh & 65535
	if bi == 80 {
		goto bN
	}
	if bi != 68 {
		goto b
	}
	cV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[567]))) = cV
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = o3
	cW = 4693547751491764224
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[568]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cV
	jg = Fn10130(m, a+1560, a+1544)
	b = m.M
	if jg == 0 {
		goto b
	}
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = o5
	Fn10157(m, a+7312, a+1528, 594632, 4958880)
	b = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = y
	cZ = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zo = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = zo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cZ
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = o6
	Fn10157(m, a+7808, a+1512, 487464, 4958952)
	b = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = pa
	Fn8778(m, a+6912, a+1496)
	b = m.M
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[559])))
	if 1 < uint64(c0+-1) {
		goto b3
	}
	ht = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[560])))
	hu = float64(0)
	if base.F64_gt(ht, hu)|base.F64_lt(ht, hu) == 1 {
		goto ah
	}
	goto F
cb:
	jf = int32(*(*uint16)(unsafe.Add(b, uint32(j)+4)))
	bh = jf
	goto cc
b8:
	jk = int32(*(*uint16)(unsafe.Add(b, uint32(j)+4)))
	bj = jk
	goto b9
b6:
	jr = int32(*(*uint16)(unsafe.Add(b, uint32(j)+4)))
	bk = jr
	goto b7
b4:
	jw = int32(*(*uint16)(unsafe.Add(b, uint32(j)+4)))
	bl = jw
	goto b5
b0:
	dt = 9221120237041090560
	goto b1
bO:
	ad = 1
	ah = float64(0)
cd:
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = pZ
	Fn9957(m, a+7312, a+4984)
	b = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = p3
	jP = Fn9958(m, a+4968)
	b = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP == 0 {
		goto ce
	}
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = p5
	Fn9477(m, a+7312, a+4952)
	b = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = p7
ce:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474]))) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = aU
	Fn10157(m, a+7312, a+4936, 183536, 4962336)
	b = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = dy
	Fn10157(m, a+7312, a+4920, 368, 4962408)
	b = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = dA
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = p8
	if base.I32_wrap_i64(dA) != 7 {
		goto ai
	}
	zq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	if base.I32_trunc_sat_f64_u(zq) != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = y
	dB = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zr = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = zr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = dB
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = p9
	Fn10157(m, a+7312, a+3736, 487464, 4962480)
	b = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = dC
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto cf
	}
	hx = float64(1)
cg:
	if ad&1 != 0 {
		goto ch
	}
	ai = float64(0)
ci:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = ai
	hy = float64(0)
	if base.F64_gt(ai, hy)|base.F64_lt(ai, hy) != 0 {
		goto cj
	}
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = qb
	jV = Fn10129(m, a+3720, 594888, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = base.F64_convert_i32_s(jV)
cj:
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = qd
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	if qe&4294967167 != 67 {
		goto ck
	}
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = qg
cl:
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = qm
	Fn1976(m, a+7312, l1, a+3688)
	b = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = dE
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = qn
	if dE&4294967167 != 67 {
		goto cm
	}
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = qo
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = qp
cn:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = dG
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = qt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = dF
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4693939246350729216
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = 4693939452509159424
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = 4693939589948112896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aW
	Fn10143(m, a+7568, 5, a+6408)
	b = m.M
	au = Fn10106(m, 0, 2)
	b = m.M
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = qu
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = qv
	Fn10157(m, a+7312, a+3656, 128032, 4962552)
	b = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = dH
	bm = 3
	Fn9120(m, a+7312, bm)
	b = m.M
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = qw
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = qx
	zs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	o = d + base.I32_trunc_sat_f64_u(zs)
	bn = 195
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(bn)
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4688354277037441024
	zt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*float64)(unsafe.Add(b, uint32(o)+32)) = zt
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*uint8)(unsafe.Add(b, uint32(o)+17)) = uint8(qy)
	*(*uint8)(unsafe.Add(b, uint32(o)+18)) = uint8(bn)
	*(*int64)(unsafe.Add(b, uint32(o)+40)) = 4693938834033868800
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(bm)
	bo = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[569])))
	if bo != 0 {
		goto co
	}
	j0 = Fn10115(m, 662696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(j0)
	dJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = dJ
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = qA
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = qB
	Fn9394(m, a+7312, a+3640, 2419440, a+3624)
	b = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
cp:
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = qD
	Fn10112(m, au, 0, a+3608)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+au))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = 72
	hz = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = hz
	bp = 4
	Fn9120(m, a+7440, bp)
	b = m.M
	zu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	k = d + base.I32_trunc_sat_f64_u(zu)
	j2 = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(j2)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4693938834033868800
	zv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = zv
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(qE)
	j3 = 1864
	*(*uint16)(unsafe.Add(b, uint32(k)+18)) = uint16(j3)
	*(*float64)(unsafe.Add(b, uint32(k)+40)) = hz
	*(*int64)(unsafe.Add(b, uint32(k)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[570])))
	if bq != 0 {
		goto cq
	}
	j4 = Fn10115(m, 662736)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = base.F64_convert_i32_u(j4)
	dK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = dK
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = qH
	Fn9394(m, a+7312, a+3592, 2419512, a+3576)
	b = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
cr:
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = qJ
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = qK
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = qP
	Fn9876(m, a+7312, a+3560, a+3544, a+3528, a+3512)
	b = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
cs:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = 4693357261102252032
	hM = float64(594888)
ct:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ag
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = tq
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = tr
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ag
	bH = 0
	k2 = Fn9956(m, a+3496, a+3480, bH)
	b = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if k2 == 0 {
		ad = bH
		ah = hM
		goto cd
	}
	hN = float64(1)
	goto bP
ai:
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = qQ
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = qR
	Fn8778(m, a+6360, a+4904)
	b = m.M
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	if 1 < uint64(dL+-1) {
		goto cu
	}
	hA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	hB = float64(0)
	if base.F64_gt(hA, hB)|base.F64_lt(hA, hB) == 1 {
		goto aj
	}
ak:
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = q5
	Fn10157(m, a+7312, a+4760, 183536, 4962768)
	b = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = dU
	Fn10157(m, a+7312, a+4744, 593888, 4962840)
	b = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = dX
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = q6
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = q7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = dW
	Fn8757(m, a+7312, a+4728, a+4712)
	b = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = q8
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = q9
cv:
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480]))) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481]))) = rb
	kf = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	if kf != 0 {
		goto al
	}
	zw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	if base.I32_trunc_sat_f64_u(zw) != 0 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = y
	dY = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zx = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = zx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = dY
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = rc
	Fn10157(m, a+7312, a+4424, 487464, 4962912)
	b = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = dZ
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = rd
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = re
	Fn10157(m, a+7312, a+4408, 139696, 4962984)
	b = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = d1
	ki = Fn10129(m, a+4392, 3152, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = 2
	if ki != 0 {
		goto cw
	}
	hC = float64(1)
cx:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = hC
	av = Fn10106(m, 0, 2)
	b = m.M
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = rg
	Fn10157(m, a+7312, a+4376, 128032, 4963056)
	b = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = d3
	br = 3
	Fn9120(m, a+7312, br)
	b = m.M
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = ri
	zy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	p = d + base.I32_trunc_sat_f64_u(zy)
	kk = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(kk)
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4688354277037441024
	zz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*float64)(unsafe.Add(b, uint32(p)+32)) = zz
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*uint8)(unsafe.Add(b, uint32(p)+17)) = uint8(rj)
	kl = 7
	*(*uint8)(unsafe.Add(b, uint32(p)+18)) = uint8(kl)
	*(*int64)(unsafe.Add(b, uint32(p)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(br)
	bs = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[571])))
	if bs != 0 {
		goto cy
	}
	km = Fn10115(m, 662904)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = base.F64_convert_i32_u(km)
	d5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = d5
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = rm
	Fn9394(m, a+7312, a+4360, 2419584, a+4344)
	b = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
cz:
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = ro
	Fn10112(m, av, 0, a+4328)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+av))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = 72
	hD = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = hD
	bt = 4
	Fn9120(m, a+7536, bt)
	b = m.M
	zA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	z = d + base.I32_trunc_sat_f64_u(zA)
	*(*int32)(unsafe.Add(b, uint32(z)+16)) = 122161091
	d6 = 0
	*(*int64)(unsafe.Add(b, uint32(z)+32)) = d6
	*(*int64)(unsafe.Add(b, uint32(z)+24)) = 4693940483301310464
	*(*float64)(unsafe.Add(b, uint32(z)+40)) = hD
	*(*int64)(unsafe.Add(b, uint32(z)+48)) = d6
	*(*uint16)(unsafe.Add(b, uint32(z))) = uint16(bt)
	bu = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[572])))
	if bu != 0 {
		goto cA
	}
	ko = Fn10115(m, 662944)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(ko)
	d7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = d7
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = rr
	Fn9394(m, a+7312, a+4312, 2419656, a+4296)
	b = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
cB:
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = ry
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = rz
	Fn9876(m, a+7312, a+4280, a+4264, a+4248, a+4232)
	b = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = rB
	Fn8778(m, a+6296, a+4216)
	b = m.M
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	if 1 < uint64(d8+-1) {
		goto cC
	}
	hE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	hF = float64(0)
	if base.F64_gt(hE, hF)|base.F64_lt(hE, hF) == 1 {
		goto am
	}
an:
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = sD
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = sE
	Fn10157(m, a+7312, a+4056, 183536, 4963272)
	b = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = et
	Fn10157(m, a+7312, a+4040, 593888, 4963344)
	b = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = ew
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = sF
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = sG
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ev
	sH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = sI
	Fn8759(m, a+7312, a+4024, a+4008, a+3992)
	b = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
cD:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = y
	ex = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zG = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = zG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ex
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = sJ
	Fn10157(m, a+7312, a+3976, 487464, 4963416)
	b = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = ey
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto cE
	}
	hJ = float64(1)
cF:
	if ad&1 != 0 {
		goto cG
	}
	ak = float64(0)
cH:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = ak
	hK = float64(0)
	if base.F64_gt(ak, hK)|base.F64_lt(ak, hK) != 0 {
		goto cI
	}
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = sL
	kQ = Fn10129(m, a+3960, 594888, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = base.F64_convert_i32_s(kQ)
cI:
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = sN
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	if sO&4294967167 != 67 {
		goto cJ
	}
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = sP
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = sQ
cK:
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = sT
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = sV
	sW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = sW
	Fn1976(m, a+7312, l1, a+3928)
	b = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = eA
	sX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = sX
	if eA&4294967167 != 67 {
		goto cL
	}
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = sY
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = sZ
cM:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = eC
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = s2
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = s3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = eB
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = 4693942270007705600
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = 4693939452509159424
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = 4693939589948112896
	bB = a + 7312
	Fn10143(m, bB, 5, a+6200)
	b = m.M
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = s5
	ax = Fn10106(m, 0, 2)
	b = m.M
	s6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = s6
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = s7
	Fn10157(m, bB, a+3896, 128032, 4963488)
	b = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = eD
	bC = 3
	Fn9120(m, a+7456, bC)
	b = m.M
	zH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	r = d + base.I32_trunc_sat_f64_u(zH)
	bD = 195
	*(*uint8)(unsafe.Add(b, uint32(r)+16)) = uint8(bD)
	*(*int64)(unsafe.Add(b, uint32(r)+24)) = 4688354277037441024
	zI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*float64)(unsafe.Add(b, uint32(r)+32)) = zI
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*uint8)(unsafe.Add(b, uint32(r)+17)) = uint8(s8)
	*(*uint8)(unsafe.Add(b, uint32(r)+18)) = uint8(bD)
	*(*int64)(unsafe.Add(b, uint32(r)+40)) = 4693938834033868800
	*(*uint16)(unsafe.Add(b, uint32(r))) = uint16(bC)
	bE = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[573])))
	if bE != 0 {
		goto cN
	}
	kV = Fn10115(m, 663016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = base.F64_convert_i32_u(kV)
	eF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = eF
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = s9
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = ta
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = tb
	Fn9394(m, a+7312, a+3880, 2419728, a+3864)
	b = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
cO:
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = td
	Fn10112(m, ax, 0, a+3848)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ax))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = 72
	hL = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = hL
	bF = 4
	Fn9120(m, a+7408, bF)
	b = m.M
	zJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[483])))
	n = d + base.I32_trunc_sat_f64_u(zJ)
	kX = 195
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(kX)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4693938834033868800
	zK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*float64)(unsafe.Add(b, uint32(n)+32)) = zK
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*uint8)(unsafe.Add(b, uint32(n)+17)) = uint8(te)
	kY = 1864
	*(*uint16)(unsafe.Add(b, uint32(n)+18)) = uint16(kY)
	*(*float64)(unsafe.Add(b, uint32(n)+40)) = hL
	*(*int64)(unsafe.Add(b, uint32(n)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[574])))
	if bG != 0 {
		goto cP
	}
	kZ = Fn10115(m, 663056)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = base.F64_convert_i32_u(kZ)
	eG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = eG
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = tf
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = tg
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = th
	Fn9394(m, a+7312, a+3832, 2419800, a+3816)
	b = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
cQ:
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = tk
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = tm
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = to
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = tp
	Fn9876(m, a+7312, a+3800, a+3784, a+3768, a+3752)
	b = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto cs
cf:
	hx = float64(0)
	goto cg
ch:
	ai = hx
	goto ci
ck:
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = qi
	Fn9072(m, a+7312, a+3704)
	b = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto cl
cm:
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = qq
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = qr
	Fn9072(m, a+7312, a+3672)
	b = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto cn
co:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(bo)
	goto cp
cq:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(bq)
	goto cr
aj:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = dN
	dO = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = dO
	dP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dP
	Fn9303(m, a+7312, a+4872, a+4856, -1892672149)
	b = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = qX
	Fn10157(m, a+7312, a+4840, 183536, 4962624)
	b = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = dQ
	Fn10157(m, a+7312, a+4824, 593888, 4962696)
	b = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = dT
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = q1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = dS
	Fn9870(m, a+7312, a+4808, a+4792, a+4776)
	b = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = q2
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = q3
	goto cv
cu:
	if dL == 0 {
		goto ak
	}
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = qS
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = qT
	j7 = Fn10003(m, a+4888)
	b = m.M
	if j7 == 0 {
		goto ak
	}
	goto aj
al:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = y
	eh = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	zB = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = zB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = eh
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = rO
	Fn10157(m, a+7312, a+4696, 487464, 4963560)
	b = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = ei
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto cR
	}
	hG = float64(1)
cS:
	if ad&1 != 0 {
		goto cT
	}
	aj = float64(0)
cU:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = aj
	hH = float64(0)
	if base.F64_gt(aj, hH)|base.F64_lt(aj, hH) != 0 {
		goto cV
	}
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = rQ
	kx = Fn10129(m, a+4680, 593944, 8)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = base.F64_convert_i32_s(kx)
cV:
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = rS
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	if rT&4294967167 != 67 {
		goto cW
	}
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = rU
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = rV
cX:
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456]))) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457]))) = rZ
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = r1
	Fn1976(m, a+7312, l1, a+4648)
	b = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458]))) = ek
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459]))) = r2
	if ek&4294967167 != 67 {
		goto cY
	}
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494]))) = r3
	r4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495]))) = r4
cZ:
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[462]))) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[463]))) = em
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = r8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = el
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = 4693942270007705600
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = 4693939452509159424
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = 4693943232080379904
	bv = a + 7312
	Fn10143(m, bv, 5, a+6088)
	b = m.M
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464]))) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[465]))) = sa
	aw = Fn10106(m, 0, 2)
	b = m.M
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = sc
	Fn10157(m, bv, a+4616, 128032, 4963632)
	b = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[466]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[467]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[469]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468]))) = en
	bw = 3
	Fn9120(m, a+7312, bw)
	b = m.M
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477]))) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476]))) = se
	zC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	q = d + base.I32_trunc_sat_f64_u(zC)
	bx = 195
	*(*uint8)(unsafe.Add(b, uint32(q)+16)) = uint8(bx)
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = 4688354277037441024
	zD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[469])))
	*(*float64)(unsafe.Add(b, uint32(q)+32)) = zD
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[468])))
	*(*uint8)(unsafe.Add(b, uint32(q)+17)) = uint8(sf)
	*(*uint8)(unsafe.Add(b, uint32(q)+18)) = uint8(bx)
	*(*int64)(unsafe.Add(b, uint32(q)+40)) = 4693938834033868800
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(bw)
	by = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[575])))
	if by != 0 {
		goto c0
	}
	kC = Fn10115(m, 663128)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = base.F64_convert_i32_u(kC)
	ep = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = ep
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = sg
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = sh
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = si
	Fn9394(m, a+7312, a+4600, 2419872, a+4584)
	b = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
c1:
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = sj
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = sk
	Fn10112(m, aw, 0, a+4568)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aw))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[478]))) = 72
	hI = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[479]))) = hI
	bz = 4
	Fn9120(m, a+7312, bz)
	b = m.M
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483]))) = sl
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482]))) = sm
	zE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[483])))
	l = d + base.I32_trunc_sat_f64_u(zE)
	kE = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(kE)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4693938834033868800
	zF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[465])))
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = zF
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[464])))
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(sn)
	kF = 1864
	*(*uint16)(unsafe.Add(b, uint32(l)+18)) = uint16(kF)
	*(*float64)(unsafe.Add(b, uint32(l)+40)) = hI
	*(*int64)(unsafe.Add(b, uint32(l)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[576])))
	if bA != 0 {
		goto c2
	}
	kG = Fn10115(m, 663168)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = base.F64_convert_i32_u(kG)
	eq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = eq
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = so
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = sp
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = sq
	Fn9394(m, a+7312, a+4552, 2419944, a+4536)
	b = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
c3:
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = sr
	ss = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = ss
	st = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = st
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = su
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = sv
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = sx
	sy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = sy
	Fn9876(m, a+7312, a+4520, a+4504, a+4488, a+4472)
	b = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473]))) = 4693349152203997184
	kJ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	if kJ == 0 {
		goto c4
	}
	er = 4693358291894403072
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = er
	es = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = es
	sz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = sz
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = sA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = es
	Fn9166(m, a+7312, a+4456, 139696, a+4440, 4963704, 1)
	b = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = sB
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = sC
	hM = float64(593944)
	goto ct
cw:
	hC = float64(0)
	goto cx
cy:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(bs)
	goto cz
cA:
	*(*uint16)(unsafe.Add(b, uint32(z)+6)) = uint16(bu)
	goto cB
am:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = ea
	eb = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = eb
	ec = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = ec
	Fn9303(m, a+7312, a+4184, a+4168, 1512546099)
	b = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = rE
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = rG
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = rH
	Fn10157(m, a+7312, a+4152, 183536, 4963128)
	b = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = ed
	Fn10157(m, a+7312, a+4136, 593888, 4963200)
	b = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453]))) = eg
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = rI
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = rK
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = rL
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = ef
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = rM
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = rN
	Fn9876(m, a+7312, a+4120, a+4104, a+4088, a+4072)
	b = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto cD
cC:
	if d8 == 0 {
		goto an
	}
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = rD
	kr = Fn10003(m, a+4200)
	b = m.M
	if kr == 0 {
		goto an
	}
	goto am
cR:
	hG = float64(0)
	goto cS
cT:
	aj = hG
	goto cU
cW:
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = rX
	Fn9072(m, a+7312, a+4664)
	b = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto cX
cY:
	r5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = r5
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = r6
	Fn9072(m, a+7312, a+4632)
	b = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto cZ
c0:
	*(*uint16)(unsafe.Add(b, uint32(q)+6)) = uint16(by)
	goto c1
c2:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(bA)
	goto c3
c4:
	Fn10017(m, 42, 96824)
	b = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	hJ = float64(0)
	goto cF
cG:
	ak = hJ
	goto cH
cJ:
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = sS
	Fn9072(m, a+7312, a+3944)
	b = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto cK
cL:
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = s0
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = s1
	Fn9072(m, a+7312, a+3912)
	b = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto cM
cN:
	*(*uint16)(unsafe.Add(b, uint32(r)+6)) = uint16(bE)
	goto cO
cP:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(bG)
	goto cQ
bS:
	*(*uint16)(unsafe.Add(b, uint32(A)+6)) = uint16(bJ)
	goto bT
bU:
	*(*uint16)(unsafe.Add(b, uint32(B)+6)) = uint16(bL)
	goto bV
bW:
	Fn10017(m, 42, 96824)
	b = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = eU
	eV = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = eV
	eW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eW
	Fn9303(m, a+7312, a+1976, a+1960, -1892672149)
	b = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = t4
	t5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = t5
	t6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = t6
	t7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = t7
	Fn10157(m, a+7312, a+1944, 183536, 4963992)
	b = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eX
	Fn10157(m, a+7312, a+1928, 593888, 4964064)
	b = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = e0
	t8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = t8
	t9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = t9
	ua = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ua
	ub = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ub
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eZ
	Fn9870(m, a+7312, a+1912, a+1896, a+1880)
	b = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	uc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = uc
	ud = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = ud
	goto bB
bA:
	if eS == 0 {
		goto af
	}
	t2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = t2
	t3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = t3
	lj = Fn10003(m, a+1992)
	b = m.M
	if lj == 0 {
		goto af
	}
	goto ae
bC:
	hS = hR
	goto bD
bE:
	hT = hR
	goto bF
bG:
	ut = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ut
	uu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = uu
	Fn9072(m, a+7312, a+1768)
	b = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	goto bH
bI:
	*(*uint16)(unsafe.Add(b, uint32(s)+6)) = uint16(bO)
	goto bJ
bK:
	*(*uint16)(unsafe.Add(b, uint32(t)+6)) = uint16(bQ)
	goto bL
bM:
	Fn10017(m, 42, 96824)
	b = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if lL == 0 {
		goto c5
	}
	fC = 4693358291894403072
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = fC
	fD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fD
	vm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = vm
	vn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = vn
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = fC
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = fD
	Fn9166(m, a+7312, a+2920, 139696, a+2904, 4962048, 1)
	b = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	vo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = vo
	vp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = vp
	lU = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	if lU == 0 {
		goto c6
	}
	fE = 4693349152203997184
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = fE
	fF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = fF
	vq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = vq
	vr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = vr
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = fF
	Fn9166(m, a+7312, a+2888, 139696, a+2872, 4962120, 1)
	b = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	vs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = vs
	vt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = vt
	goto b
Y:
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = fv
	fw = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = fw
	fx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[0]))) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fx
	Fn9303(m, a+7312, a+2808, a+2792, -1535856657)
	b = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	va = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = va
	vb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449]))) = vb
	vc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = vc
	vd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = vd
	Fn10157(m, a+7312, a+2776, 594416, 4960896)
	b = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fy
	Fn10157(m, a+7648, a+2760, 183536, 4960968)
	b = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	ve = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ve
	vf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = vf
	Fn10157(m, a+7312, a+2744, 593888, 4961040)
	b = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[454]))) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[455]))) = fB
	vg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = vg
	vh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = vh
	vi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = vi
	vj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = vj
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = fA
	Fn9870(m, a+7312, a+2728, a+2712, a+2696)
	b = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	vk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = vk
	vl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = vl
	goto bp
bo:
	if ft == 0 {
		goto Z
	}
	u8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = u8
	u9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = u9
	lN = Fn10003(m, a+2824)
	b = m.M
	if lN == 0 {
		goto Z
	}
	goto Y
c6:
	Fn10017(m, 42, 96824)
	b = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn10017(m, 42, 96824)
	b = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if base.B2i32(fM == 0) != 0 {
		aA = 1
		goto aa
	}
	vA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = vA
	vB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = vB
	l5 = Fn10003(m, a+2600)
	b = m.M
	aA = base.B2i32(l5 == 0)
	goto aa
br:
	vH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = vH
	vI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = vI
	Fn9072(m, a+7312, a+2552)
	b = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto bs
bt:
	*(*uint16)(unsafe.Add(b, uint32(u)+6)) = uint16(bS)
	goto bu
bv:
	*(*uint16)(unsafe.Add(b, uint32(v)+6)) = uint16(bU)
	goto bw
ab:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = fZ
	f0 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = f0
	f1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = f1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = f1
	Fn9303(m, a+7312, a+2328, a+2312, 1512546099)
	b = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	wb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = wb
	wc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = wc
	wd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = wd
	we = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = we
	Fn10157(m, a+7312, a+2296, 594416, 4961544)
	b = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = f2
	Fn10157(m, a+7312, a+2280, 183536, 4961616)
	b = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = f4
	Fn10157(m, a+7312, a+2264, 593888, 4961688)
	b = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = f7
	wf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = wf
	wg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = wg
	wh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = wh
	wi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = wi
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f6
	wj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = wj
	wk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = wk
	Fn9876(m, a+7312, a+2248, a+2232, a+2216, a+2200)
	b = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	wl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = wl
	wm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = wm
	goto by
bx:
	if fX == 0 {
		goto ac
	}
	v9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = v9
	wa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = wa
	mk = Fn10003(m, a+2344)
	b = m.M
	if mk == 0 {
		goto ac
	}
	goto ab
bz:
	Fn10017(m, 42, 96824)
	b = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if base.B2i32(gk == 0) != 0 {
		aC = 1
		goto T
	}
	wH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = wH
	wI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = wI
	mB = Fn10003(m, a+1256)
	b = m.M
	aC = base.B2i32(mB == 0)
	goto T
bh:
	wO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = wO
	wP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = wP
	Fn9072(m, a+7312, a+1208)
	b = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto bi
bj:
	*(*uint16)(unsafe.Add(b, uint32(w)+6)) = uint16(bW)
	goto bk
bl:
	*(*uint16)(unsafe.Add(b, uint32(x)+6)) = uint16(bY)
	goto bm
U:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = gw
	gx = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[577]))) = gx
	gy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[578]))) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gy
	Fn9303(m, a+7312, a+984, a+968, 1512546099)
	b = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	xk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = xk
	xl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = xl
	xm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = xm
	xn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = xn
	Fn10157(m, a+7792, a+952, 594416, 4959672)
	b = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = xo
	xp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = xp
	Fn10157(m, a+7312, a+936, 183536, 4959744)
	b = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gz
	Fn10157(m, a+7312, a+920, 593888, 4959816)
	b = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = gC
	xq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = xq
	xr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = xr
	xs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = xs
	xt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = xt
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gB
	xu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = xu
	xv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = xv
	Fn9876(m, a+7312, a+904, a+888, a+872, a+856)
	b = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	xw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = xw
	xx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = xx
	goto b
bn:
	if gu == 0 {
		goto V
	}
	xi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = xi
	xj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = xj
	mQ = Fn10003(m, a+1000)
	b = m.M
	if mQ == 0 {
		goto V
	}
	goto U
M:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = gP
	gQ = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[579]))) = gQ
	gR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[580]))) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gR
	Fn9303(m, a+7312, a+664, a+648, 1512546099)
	b = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	xV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = xV
	xW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = xW
	xX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = xX
	xY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = xY
	Fn10157(m, a+7312, a+632, 183536, 4958232)
	b = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gS
	Fn10157(m, a+7312, a+616, 593888, 4958304)
	b = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	xZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = xZ
	z7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = z7
	bZ = 2
	Fn9120(m, a+7312, bZ)
	b = m.M
	x0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = x0
	x1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = x1
	z8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	O = d + base.I32_trunc_sat_f64_u(z8)
	m8 = 195
	*(*uint8)(unsafe.Add(b, uint32(O)+16)) = uint8(m8)
	*(*uint8)(unsafe.Add(b, uint32(O)+17)) = uint8(aa)
	*(*float64)(unsafe.Add(b, uint32(O)+32)) = h7
	*(*int64)(unsafe.Add(b, uint32(O)+24)) = 4693358291894403072
	*(*uint16)(unsafe.Add(b, uint32(O))) = uint16(bZ)
	b0 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[581])))
	if b0 != 0 {
		goto c7
	}
	m9 = Fn10115(m, 662280)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[582]))) = base.F64_convert_i32_u(m9)
	gU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[583]))) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gU
	x2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x2
	x3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = x3
	x4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x4
	Fn9394(m, a+7312, a+600, 2419008, a+584)
	b = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
c8:
	x5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = x5
	x6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x6
	x7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x7
	x8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x8
	x9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x9
	ya = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ya
	yb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = yb
	yc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = yc
	Fn9876(m, a+7312, a+568, a+552, a+536, a+520)
	b = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	g = N
	goto j
aF:
	if gN == 0 {
		goto N
	}
	xT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = xT
	xU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = xU
	m4 = Fn10003(m, a+680)
	b = m.M
	if m4 == 0 {
		goto N
	}
	goto M
c7:
	*(*uint16)(unsafe.Add(b, uint32(O)+6)) = uint16(b0)
	goto c8
aG:
	*(*uint16)(unsafe.Add(b, uint32(P)+6)) = uint16(b2)
	goto aH
as:
	yu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = yu
	yv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = yv
	Fn10157(m, a+7312, a+344, 594416, 4957512)
	b = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	yw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = yw
	Aa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = Aa
	goto at
K:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = hb
	hc = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[584]))) = hc
	hd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[585]))) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = hd
	Fn9303(m, a+7968, a+264, a+248, 1512546099)
	b = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	yB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = yB
	yC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = yC
	Fn10157(m, a+7952, a+232, 183536, 4957728)
	b = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	yD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = yD
	yE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = yE
	Fn10157(m, a+7312, a+216, 593888, 4957800)
	b = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	yF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = yF
	Ac = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[495])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = Ac
	Ad = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[407])))
	yG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406])))
	b3 = 2
	Fn9120(m, a+7920, b3)
	b = m.M
	Ae = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	R = d + base.I32_trunc_sat_f64_u(Ae)
	nt = 195
	*(*uint8)(unsafe.Add(b, uint32(R)+16)) = uint8(nt)
	*(*uint8)(unsafe.Add(b, uint32(R)+17)) = uint8(yG)
	*(*float64)(unsafe.Add(b, uint32(R)+32)) = Ad
	*(*int64)(unsafe.Add(b, uint32(R)+24)) = 4693358291894403072
	*(*uint16)(unsafe.Add(b, uint32(R))) = uint16(b3)
	b4 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[586])))
	if b4 != 0 {
		goto c9
	}
	nu = Fn10115(m, 662216)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[587]))) = base.F64_convert_i32_u(nu)
	he = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[588]))) = he
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = he
	yH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = yH
	yI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = yI
	yJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[587])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = yJ
	Fn9394(m, a+7312, a+200, 2418864, a+184)
	b = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
da:
	yK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = yK
	yL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = yL
	yM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = yM
	yN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = yN
	yO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = yO
	yP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = yP
	yQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = yQ
	yR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = yR
	Fn9876(m, a+7312, a+168, a+152, a+136, a+120)
	b = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	f = Q
	goto e
av:
	if g9 == 0 {
		goto L
	}
	yz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = yz
	yA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = yA
	np = Fn10003(m, a+280)
	b = m.M
	if np == 0 {
		goto L
	}
	goto K
c9:
	*(*uint16)(unsafe.Add(b, uint32(R)+6)) = uint16(b4)
	goto da
aw:
	*(*uint16)(unsafe.Add(b, uint32(S)+6)) = uint16(b6)
	goto ax
}
func Fn9130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c int32
	var b float64
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c+-40) < 9 {
		b = float64(1)
	} else {
		b = float64(0)
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
}
