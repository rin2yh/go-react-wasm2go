package p22

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p21"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var lg, b, lh, li, lj, X, c, f, lk, ll, lm, dm, ln, lo, lp, lq int32
	var lr, ls, dn, lt, lu, lv, lw, lx, ly, lz, do, dp, lA, lB, dq, lC int32
	var lD, lE, lF, lG, dr, lH, lI, lJ, lK, lL, lM, ds, lN, lO, lP, dt int32
	var lQ, lR, lS, du, lT, lU, lV, lW, lX, dv, aW, dw, bn, lY, lZ, l5 int32
	var l6, l7, l8, bo, l9, dx, ma, mb, mc, md, me, mf, dy, dz, bU, bp int32
	var bV, mg, bW, dA, mh, mi, ab, ac, bX, mj, mk, ml, mm, mn, mo, mp int32
	var mq, mr, ms, mt, mu, bY, mv, mw, mx, my, mz, mA, q, dB, dC, mB int32
	var bZ, mC, dD, dE, dF, as, dG, b0, mD, mE, mF, mG, mH, mI, mJ, ad int32
	var i, mK, mL, mM, dH, mN, mO, dI, mP, mQ, mR, dJ, mS, mT, mU, dK int32
	var mV, mW, mX, dL, mY, mZ, m0, dM, m1, m2, m3, dN, m4, b1, m5, m6 int32
	var m7, m8, m9, na, nb, dO, nc, dP, nd, dQ, ne, nf, ng, nh, ni, nj int32
	var nk, nl, bq, nm, nn, no, np, b2, dR, at, dS, b3, nq, nr, ns, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, dT, aX, dU, br int32
	var nG, nH, nI, nJ, nK, nL, bs, nM, dV, nN, nO, nP, nQ, nR, nS, dW int32
	var dX, b4, bt, b5, nT, b6, dY, nU, nV, ae, af, b7, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, n5, n6, n7, b8, n8, n9, oa, ob, oc, od, r int32
	var dZ, d0, oe, b9, of, d1, d2, d3, au, d4, ca, og, oh, oi, oj, ok int32
	var ol, om, on, oo, d5, op, d6, oq, or, os, ot, d7, ou, d8, ov, d9 int32
	var ow, ox, oy, oz, ea, aY, eb, bu, oA, oB, oC, oD, oE, oF, bv, oG int32
	var ec, oH, oI, oJ, oK, oL, oM, ed, ee, cb, bw, cc, oN, cd, ef, oO int32
	var oP, ag, ah, ce, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1 int32
	var cf, o2, o3, o4, o5, o6, o7, s, eg, eh, o8, cg, o9, ei, ej, ek int32
	var av, el, ch, pa, pb, pc, pd, pe, pf, pg, em, ph, aZ, Y, pi, pj int32
	var pk, en, pl, pm, pn, eo, po, pp, pq, ep, pr, ps, pt, eq, pu, pv int32
	var pw, px, er, py, es, pz, et, pA, pB, pC, pD, pE, eu, a0, ev, bx int32
	var pF, pG, pH, pI, pJ, pK, by, pL, ew, pM, pN, pO, pP, pQ, pR, ex int32
	var ey, ci, bz, cj, pS, ck, ez, pT, pU, ai, aj, cl, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, p6, cm, p7, p8, p9, qa, qb, qc, t int32
	var eA, eB, qd, cn, qe, eC, eD, eE, aw, eF, co, qf, qg, qh, qi, qj int32
	var qk, ql, qm, qn, qo, qp, eG, qq, eH, qr, eI, qs, qt, cp, qu, qv int32
	var qw, cq, qx, eJ, qy, cr, qz, qA, qB, qC, eK, a1, eL, bA, qD, qE int32
	var qF, qG, qH, qI, bB, qJ, eM, qK, qL, qM, qN, qO, qP, eN, eO, cs int32
	var bC, ct, qQ, cu, eP, qR, qS, ak, al, cv, qT, qU, qV, qW, qX, qY int32
	var qZ, q0, q1, q2, q3, q4, cw, q5, q6, q7, q8, q9, ra, u, eQ, eR int32
	var rb, cx, rc, eS, eT, eU, ax, eV, eW, cy, rd, re, rf, rg, rh, ri int32
	var rj, rk, a2, Z, rl, rm, rn, eX, ro, rp, rq, eY, rr, rs, rt, eZ int32
	var ru, rv, rw, e0, rx, cz, ry, rz, rA, rB, rC, e1, rD, e2, rE, e3 int32
	var rF, rG, rH, e4, rI, e5, rJ, rK, rL, rM, rN, e6, rO, e7, rP, rQ int32
	var rR, rS, e8, a3, e9, bD, rT, rU, rV, rW, rX, rY, bE, rZ, fa, r0 int32
	var r1, r2, r3, r4, r5, fb, fc, cA, bF, cB, r6, cC, fd, r7, r8, am int32
	var an, cD, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, cE, sl int32
	var sm, sn, so, sp, sq, v, fe, ff, sr, cF, ss, fg, fh, fi, ay, fj int32
	var cG, st, su, sv, sw, sx, sy, sz, sA, sB, cH, sC, sD, sE, sF, sG int32
	var fk, sH, fl, sI, fm, sJ, sK, sL, fn, sM, sN, fo, sO, aa, fp, a4 int32
	var fq, bG, sP, sQ, sR, sS, sT, sU, bH, sV, fr, sW, sX, sY, sZ, s0 int32
	var s1, fs, ft, cI, bI, cJ, s2, cK, fu, ao, ap, cL, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, td, te, cM, tf, tg, th, ti, tj, w, fv int32
	var fw, tk, cN, tl, fx, fy, fz, az, fA, cO, tm, tn, to, tp, tq, tr int32
	var ts, fB, tt, fC, C, N, fD, a5, fE, bJ, tu, tv, tw, tx, ty, tz int32
	var bK, tA, tB, tC, tD, tE, tF, tG, fF, cP, bL, cQ, tH, fG, cR, tI int32
	var tJ, aq, ar, cS, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var cT, tW, tX, tY, tZ, t0, t1, x, fH, fI, t2, cU, t3, fJ, fK, fL int32
	var aA, fM, cV, t4, t5, t6, t7, t8, t9, ua, fN, ub, fO, uc, fP, ud int32
	var fQ int32
	var d, ue, uf, ug, uh, fR, fS, ui, uj, fT, fU, uk, ul, fV, fW, um int64
	var un, fX, fY, uo, up, fZ, f0, uq, ur, f1, f2, us, ut, f3, f4, uu int64
	var uv, f5, f6, uw, ux, f7, f8, uy, uz, f9, ga, uA, uB, gb, gc, uC int64
	var uD, gd, ge, uE, uF, gf, gg, uG, uH, gh, gi, uI, uJ, gj, gk, uK int64
	var uL, gl, gm, uM, uN, gn, gp, uO, uP, gq, gr, uQ, uR, gs, gt, uS int64
	var uT, gu, gv, uU, uV, gw, gx, uW, uX, gy, gz, uY, uZ, gA, gB, u0 int64
	var u1, aU, aB, u2, gC, gD, u3, u4, u5, u6, u7, u8, e, aC, gE, gF int64
	var u9, va, vb, vc, vd, ve, gG, vf, vg, vh, vi, vj, vk, vl, vm, cW int64
	var cX, vn, vo, vp, vq, cY, vr, vs, vt, vu, vv, a6, gH, vw, vx, vy int64
	var vz, vA, vB, aD, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int64
	var vO, vP, vQ, vR, vS, vT, vU, gI, gJ, vV, gK, vW, vX, vY, vZ, v0 int64
	var v1, v2, gL, gM, v3, v4, gN, v5, v6, gO, v7, v8, gP, v9, wa, gQ int64
	var wb, wc, gR, wd, we, gS, wf, wg, gT, wh, wi, gU, wj, wk, gV, gW int64
	var wl, wm, gX, gY, gZ, wn, wo, wp, wq, g0, wr, ws, g1, wt, wu, wv int64
	var ww, g2, g3, wx, wy, g4, g5, D, wz, wA, g6, wB, wC, g7, O, g8 int64
	var wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, g, wR int64
	var wS, wT, wU, g9, ha, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5 int64
	var w6, w7, w8, hb, hc, w9, xa, hd, he, xb, xc, hf, hg, xd, xe, hh int64
	var hi, xf, xg, hj, hk, xh, xi, hl, hm, xj, xk, xl, hn, ho, xm, xn int64
	var xo, xp, xq, xr, xs, xt, xu, aE, xv, xw, xx, xy, xz, xA, xB, xC int64
	var xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, hp, hq, xN, hr, xO, xP int64
	var xQ, xR, xS, xT, xU, xV, xW, xX, xY, hs, ht, xZ, x0, hu, hv, x1 int64
	var x2, hw, hx, x3, x4, hy, hz, x5, x6, hA, hB, x7, x8, hC, hD, x9 int64
	var ya, hE, hF, yb, yc, yd, ye, yf, yg, hG, yh, hH, yi, yj, yk, yl int64
	var ym, yn, y, aF, hI, hJ, yo, yp, yq, yr, ys, yt, hK, yu, yv, yw int64
	var yx, yy, yz, yA, yB, cZ, c0, yC, yD, yE, yF, c1, yG, yH, yI, yJ int64
	var yK, a7, hL, yL, yM, yN, yO, yP, yQ, aG, yR, yS, yT, yU, yV, yW int64
	var yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, hM, hN, za int64
	var hO, zb, zc, zd, ze, zf, zg, zh, a8, zi, zj, zk, zl, c2, zm, zn int64
	var zo, zp, zq, zr, zs, zt, hP, zu, c3, zv, zw, zx, zy, zz, zA, zB int64
	var P, hQ, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, E, hR int64
	var hS, zO, zP, hT, hU, zQ, zR, hV, hW, zS, zT, c4, bM, hX, zU, hY int64
	var zV, zW, zX, zY, zZ, z0, h, aH, hZ, h0, z1, z2, z3, z4, z5, z6 int64
	var h1, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, c5, c6, Af, Ag, Ah, Ai, c7 int64
	var Aj, Ak, Al, Am, An, a9, h2, Ao, Ap, Aq, Ar, As, At, aI, Au, Av int64
	var Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL int64
	var AM, h3, h4, AN, h5, AO, AP, AQ, AR, AS, AT, AU, ba, AV, h6, AW int64
	var AX, h7, AY, AZ, h8, A0, A1, h9, A2, A3, ia, A4, A5, ib, A6, A7 int64
	var ic, A8, A9, id, F, ie, ig, Ba, Bb, Q, ih, Bc, Bd, Be, Bf, Bg int64
	var Bh, Bi, Bj, Bk, Bl, Bm, Bn, j, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv int64
	var Bw, Bx, By, Bz, ii, ij, BA, BB, ik, il, BC, BD, im, in, BE, BF int64
	var c8, bN, io, BG, ip, BH, BI, BJ, BK, BL, BM, k, aJ, iq, ir, BN int64
	var BO, BP, BQ, BR, BS, is, BT, BU, BV, BW, BX, BY, BZ, B0, c9, da int64
	var B1, B2, B3, B4, db, B5, B6, B7, B8, B9, bb, it, Ca, Cb, Cc, Cd int64
	var Ce, Cf, aK, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs int64
	var Ct, Cu, Cv, Cw, Cx, Cy, iu, iv, Cz, iw, CA, CB, CC, CD, CE, CF int64
	var CG, dc, CH, CI, CJ, CK, CL, CM, CN, CO, CP, R, ix, CQ, CR, CS int64
	var CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, z, C6, C7 int64
	var C8, C9, Da, Db, Dc, Dd, De, Df, iy, Dg, Dh, Di, Dj, Dk, Dl, iz int64
	var iA, Dm, Dn, bO, iB, Do, Dp, Dq, Dr, Ds, iC, Dt, Du, iD, Dv, Dw int64
	var bP, iE, Dx, Dy, Dz, DA, DB, DC, DD, iF, iG, DE, DF, iH, iI, DG int64
	var DH, iJ, iK, iL, DI, iM, DJ, DK, DL, DM, l, aL, iN, iO, DN, DO int64
	var DP, DQ, DR, DS, iP, DT, DU, DV, DW, DX, DY, DZ, D0, iQ, iR, D1 int64
	var D2, D3, D4, iS, D5, D6, D7, D8, bc, iT, D9, Ea, Eb, Ec, iU, aM int64
	var iV, iW, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq int64
	var Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, dd, ED, iX, EE int64
	var EF, iY, iZ, EG, EH, i0, i1, EI, EJ, i2, i3, EK, EL, i4, i5, i6 int64
	var EM, EN, EO, EP, EQ, ER, i7, i8, ES, ET, i9, ja, G, EU, EV, S int64
	var jb, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, n, de, jc int64
	var E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, jd, T, je, jf, jg, Fg, Fh, Fi int64
	var Fj, Fk, Fl, Fm, Fn, Fo, Fp, jh, ji, Fq, Fr, Fs, Ft, Fu, Fv, Fw int64
	var Fx, Fy, Fz, U, jj, jk, jl, FA, FB, FC, FD, FE, FF, FG, FH, FI int64
	var FJ, jm, jn, FK, FL, jo, jp, FM, FN, jq, jr, FO, FP, js, FQ, jt int64
	var FR, FS, FT, FU, FV, FW, H, aN, ju, jv, FX, FY, FZ, F0, F1, F2 int64
	var jw, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, df int64
	var Gh, Gi, Gj, Gk, Gl, bd, jx, Gm, Gn, Go, Gp, Gq, Gr, aO, Gs, Gt int64
	var Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI, GJ int64
	var GK, jy, jz, GL, jA, GM, GN, GO, GP, GQ, GR, GS, dg, GT, GU, GV int64
	var GW, GX, jB, jC, GY, GZ, G1, G2, G3, G4, jD, jE, G5, G6, jF, jG int64
	var I, G7, G8, V, jH, G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj int64
	var Hk, K, jI, jJ, Hl, Hm, jK, jL, Hn, Ho, Hp, Hq, jM, Hr, Hs, jN int64
	var Ht, jO, Hu, Hv, Hw, Hx, Hy, Hz, aP, jP, jQ, HA, HB, HC, HD, HE int64
	var HF, jR, HG, HH, HI, HJ, dh, HK, HL, jS, jT, HM, HN, HO, HP, bQ int64
	var jU, HQ, HR, HS, HT, be, jV, HU, HV, HW, HX, HY, aQ, HZ, H0, H1 int64
	var H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id, Ie, If, Ig, jW int64
	var jX, Ih, jY, Ii, Ij, Ik, Il, Im, In, Io, jZ, Ip, bR, Iq, Ir, Is int64
	var It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, j0, IG, j1 int64
	var IH, II, IJ, IK, IL, IM, J, aR, j2, j3, IN, IO, IP, IQ, IR, IS int64
	var j4, IT, IU, IV, IW, IX, IY, IZ, I0, j5, j6, I1, I2, I3, I4, bS int64
	var j7, I5, I6, I7, I8, bf, j8, I9, Ja, Jb, Jc, Jd, Je, aS, Jf, Jg int64
	var Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, Jw int64
	var Jx, j9, ka, Jy, kb, Jz, JA, JB, JC, JD, JE, JF, di, JG, JH, JI int64
	var W, kc, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS, JT, JU, L, kd int64
	var JV, JW, JX, ke, kf, kg, kh, JY, JZ, J0, ki, J1, bg, J2, J3, J4 float64
	var J5, dj, aT, kj, J6, kk, J7, kl, J8, J9, km, kn, ko, kp, Ka, Kb float64
	var Kc, kq, Kd, bh, Ke, Kf, kr, ks, kt, ku, kv, Kg, Kh, kw, kx, ky float64
	var kz, Ki, Kj, Kk, kA, Kl, bi, Km, Kn, Ko, Kp, Kq, kB, kC, kD, kE float64
	var Kr, Ks, Kt, kF, Ku, bj, Kv, Kw, kG, kH, Kx, kI, kJ, Ky, kK, kL float64
	var Kz, KA, kM, kN, A, B, kO, kP, kQ, kR, KB, KC, KD, kS, KE, bk float64
	var KF, KG, KH, KI, o, p, bT, kT, kU, kV, kW, KJ, KK, kX, kY, kZ float64
	var k0, KL, KM, KN, k1, KO, bl, KP, KQ, KR, dk, k2, KS, KT, k3, k4 float64
	var aV, k5, k6, KU, KV, k7, KW, KX, KY, k8, dl, KZ, k9, la, lb, lc float64
	var ld, le, K0, K1, K2, lf, K3, bm, K4, K5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l5, mc, nI, nP, oC, oJ, ph, pH, pO, qF, qM, rV, r2, sR, sY, tw
	_ = tD
	lg = m.G0
	b = lg - 11904
	m.G0 = b
	if 33030144 <= uint32(b+9856) {
		goto aL
	}
	lh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(lh-(b+9856)) < 131073 {
		goto aL
	}
	Fn1427(m, b+9856)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
aL:
	d = 0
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
	ue = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uh
	Fn388(m, b+9552, l1, b+7296, b+7280)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	JV = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = c + base.I32_trunc_sat_f64_u(JV)
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	switch lk + -1 {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		goto bA
	case 4:
		goto bB
	case 5:
		goto bC
	case 6:
		goto bD
	case 7:
		goto bE
	default:
	}
b:
	Hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Hq
	Fn372(m, b+7440, b+832)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if 1 < uint64(jM+-1) {
		goto bF
	}
	dk = float64(0)
	fn = *(*int32)(unsafe.Add(a, _consts[41]))
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if base.F64_gt(k2, dk)|base.F64_lt(k2, dk) != 1 {
		N = fn
		dl = dk
		goto W
	}
	aa = fn
bG:
	jN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jN
	Ht = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ht
	fp = 0
	jO = jN & 4294967295
	if jO != 7 {
		bH = fp
		goto X
	}
	KS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	a4 = base.I32_trunc_sat_f64_u(KS)
	fq = aa + a4
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+6)))
	if bG == 0 {
		bH = a4
		goto X
	}
	Hu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Hv
	sP = Fn1796(m, b+800)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	if sP != 0 {
		bH = a4
		goto X
	}
	sR = 0
	sS = *(*int32)(unsafe.Add(a, _consts[41]))
	sT = *(*int32)(unsafe.Add(a, _consts[44]))
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(sS+sT+bG*24)+22)))
	if sU == 0 {
		goto bH
	}
	bH = a4
X:
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Hx
	Fn1594(m, b+9552, b+784)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Hz
	KT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	fr = base.I32_trunc_sat_f64_u(KT)
	sW = *(*int32)(unsafe.Add(a, uint32(aa+fr)))
	fs = fp
	ft = fr
	cI = bH
	bI = 65536
	cJ = sW
bI:
	s2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if cJ == 0 {
		goto c
	}
	cK = aa + ft
	fu = aa + cI
	ao = fs + aa + 9
	ap = 0
	cL = aa
bJ:
	if bI != 65536 {
		goto bK
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(s3) <= uint32(ap) {
		goto Y
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if uint32(s4) <= uint32(ap) {
		goto Y
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(cL+s5)))
	if aP == 0 {
		goto Y
	}
	if 18444492273895866367 < uint64(aP) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aP
Z:
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = HB
bM:
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(fu)+6)))
	if bI == s8 {
		goto y
	}
	if jO != 7 {
		goto bN
	}
	s9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if s9 == s2 {
		goto y
	}
bN:
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = HD
	HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = HF
	Fn1877(m, b+7424, b+768, b+752)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if 1 < uint64(jR+-1) {
		goto bO
	}
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	k4 = float64(0)
	if base.F64_gt(k3, k4)|base.F64_lt(k3, k4) == 1 {
		goto y
	}
n:
	fC = ap + 1
	if cJ != fC {
		ao = ao + 12
		ap = fC
		cL = cL + 8
		goto bJ
	}
c:
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kd
	*(*int64)(unsafe.Add(a, uint32(l0))) = kd
	m.G0 = b + 11904
	return
a:
	return
W:
	j0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j0
	IG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = IG
	fD = 0
	j1 = j0 & 4294967295
	if j1 != 7 {
		bK = fD
		goto aa
	}
	KZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	a5 = base.I32_trunc_sat_f64_u(KZ)
	fE = N + a5
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(fE)+6)))
	if bJ == 0 {
		bK = a5
		goto aa
	}
	IH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = II
	tu = Fn1796(m, b+416)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	if tu != 0 {
		bK = a5
		goto aa
	}
	tw = 0
	tx = *(*int32)(unsafe.Add(a, _consts[41]))
	ty = *(*int32)(unsafe.Add(a, _consts[44]))
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(tx+ty+bJ*24)+22)))
	if tz == 0 {
		goto bP
	}
	bK = a5
aa:
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = IK
	Fn1594(m, b+9552, b+400)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = IM
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	tB = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(k9))))
	fF = fD
	cP = bK
	bL = 65536
	cQ = tB
	la = k9
bQ:
	tH = *(*int32)(unsafe.Add(a, _consts[47]))
	if cQ == 0 {
		goto c
	}
	fG = N + cP
	cR = N + base.I32_trunc_sat_f64_u(la)
	tI = 0
	tJ = *(*int32)(unsafe.Add(a, _consts[50]))
	aq = fF + N + 9
	ar = tI
	cS = N
	J = 0
bR:
	if bL != 65536 {
		goto bS
	}
	tK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if uint32(tK) <= uint32(ar) {
		goto ab
	}
	tL = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if uint32(tL) <= uint32(ar) {
		goto ab
	}
	tM = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(cS+tM)))
	if aR == 0 {
		goto ab
	}
	if 18444492273895866367 < uint64(aR) {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aR
ac:
	IN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = IO
bU:
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(fG)+6)))
	if bL == tP {
		goto z
	}
	if j1 != 7 {
		goto bV
	}
	tQ = *(*int32)(unsafe.Add(a, _consts[47]))
	if tQ == tH {
		goto z
	}
bV:
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = IS
	Fn1877(m, b+7376, b+384, b+368)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 1 < uint64(j4+-1) {
		goto bW
	}
	lb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	lc = float64(0)
	if base.F64_gt(lb, lc)|base.F64_lt(lb, lc) == 1 {
		goto z
	}
	L = J
l:
	fQ = ar + 1
	if cQ != fQ {
		aq = aq + 12
		ar = fQ
		cS = cS + 8
		J = L
		goto bR
	}
	goto c
g:
	N = C
	dl = float64(0)
	goto W
aM:
	jK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = jK
	jL = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = jK
	Hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Hn
	Ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Ho
	Fn50(m, b+9552, l1, b+5472, b+5456)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	C = c
	goto g
bX:
	jI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = jI
	jJ = 4673071752606121984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = jJ
	Hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Hl
	Hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = jI
	sJ = Fn3787(m, b+5504, b+5488)
	a = m.M
	if sJ == 0 {
		goto b
	}
	goto aM
h:
	js = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = js
	FQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = FQ
	e8 = 0
	jt = js & 4294967295
	if jt != 7 {
		bE = e8
		goto ad
	}
	KJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	a3 = base.I32_trunc_sat_f64_u(KJ)
	e9 = c + a3
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+6)))
	if bD == 0 {
		bE = a3
		goto ad
	}
	FR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = FS
	rT = Fn1796(m, b+2640)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT != 0 {
		bE = a3
		goto ad
	}
	rV = 0
	rW = *(*int32)(unsafe.Add(a, _consts[41]))
	rX = *(*int32)(unsafe.Add(a, _consts[44]))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(rW+rX+bD*24)+22)))
	if rY == 0 {
		goto bY
	}
	bE = a3
ad:
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = FT
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = FU
	Fn1594(m, b+9552, b+2624)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = FW
	KK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	fa = base.I32_trunc_sat_f64_u(KK)
	r0 = *(*int32)(unsafe.Add(a, uint32(c+fa)))
	fb = e8
	fc = fa
	cA = bE
	bF = 65536
	cB = r0
bZ:
	r6 = *(*int32)(unsafe.Add(a, _consts[47]))
	if cB == 0 {
		goto c
	}
	cC = c + fc
	fd = c + cA
	r7 = 0
	r8 = *(*int32)(unsafe.Add(a, _consts[50]))
	am = fb + c + 9
	an = r7
	H = 0
	cD = c
b0:
	if bF != 65536 {
		goto b1
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(r9) <= uint32(an) {
		goto ae
	}
	sa = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if uint32(sa) <= uint32(an) {
		goto ae
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(cD+sb)))
	if aN == 0 {
		goto ae
	}
	if 18444492273895866367 < uint64(aN) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aN
af:
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = FY
b3:
	se = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+6)))
	if bF == se {
		goto A
	}
	if jt != 7 {
		goto b4
	}
	sf = *(*int32)(unsafe.Add(a, _consts[47]))
	if sf == r6 {
		goto A
	}
b4:
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = F2
	Fn1877(m, b+7616, b+2608, b+2592)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if 1 < uint64(jw+-1) {
		goto b5
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	kY = float64(0)
	if base.F64_gt(kX, kY)|base.F64_lt(kX, kY) == 1 {
		goto A
	}
	K = H
m:
	fm = an + 1
	if cB != fm {
		am = am + 12
		an = fm
		H = K
		cD = cD + 8
		goto b0
	}
	goto c
ag:
	jo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = jo
	jp = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jo
	FM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = FN
	Fn50(m, b+9552, l1, b+2832, b+2816)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	jq = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = jq
	jr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jr
	FO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = FP
	Fn50(m, b+9552, l1, b+2800, b+2784)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto h
b6:
	jm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = jm
	jn = 4676898053070782464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = jn
	FK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = FL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = jm
	rQ = Fn3787(m, b+4624, b+4608)
	a = m.M
	if rQ == 0 {
		goto b
	}
	goto ag
b7:
	iF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = iF
	iG = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iF
	DE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = DF
	Fn50(m, b+9552, l1, b+2000, b+1984)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	iH = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = iH
	iI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iI
	DG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = DH
	Fn50(m, b+9552, l1, b+1968, b+1952)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	iJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iJ
	iK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iL
	DI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = DI
	eK = 0
	iM = iL & 4294967295
	if iM != 7 {
		bB = eK
		goto ah
	}
	Kz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	a1 = base.I32_trunc_sat_f64_u(Kz)
	eL = c + a1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(eL)+6)))
	if bA == 0 {
		bB = a1
		goto ah
	}
	DJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = DK
	qD = Fn1796(m, b+1936)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	if qD != 0 {
		bB = a1
		goto ah
	}
	qF = 0
	qG = *(*int32)(unsafe.Add(a, _consts[41]))
	qH = *(*int32)(unsafe.Add(a, _consts[44]))
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(qG+qH+bA*24)+22)))
	if qI == 0 {
		goto b8
	}
	bB = a1
ah:
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = DM
	Fn1594(m, b+9776, b+1920)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	KA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	eM = base.I32_trunc_sat_f64_u(KA)
	qK = *(*int32)(unsafe.Add(a, uint32(c+eM)))
	eN = eK
	eO = eM
	cs = bB
	bC = 65536
	ct = qK
b9:
	qQ = *(*int32)(unsafe.Add(a, _consts[47]))
	if ct != 0 {
		goto ca
	}
	kM = float64(0)
	de = 0
	bT = kM
	kT = kM
cb:
	jc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
	kU = float64(0)
	if base.F64_gt(bT, kU)|base.F64_lt(bT, kU) == 1 {
		goto cc
	}
	jh = de
cd:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(ji+-1) {
		goto ce
	}
	kV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	kW = float64(0)
	if base.F64_gt(kV, kW)|base.F64_lt(kV, kW) == 1 {
		goto aN
	}
	goto c
cf:
	ii = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ii
	ij = 4684393423837331456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ij
	BA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = BB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ii
	pC = Fn3787(m, b+5440, b+5424)
	a = m.M
	if pC == 0 {
		goto b6
	}
	ik = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ik
	il = 4684393423837331456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ik
	BC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = BD
	Fn38(m, b+9552, l1, b+5408, b+5392)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	im = 4684564947651264512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = im
	in = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = in
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = in
	BE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = BF
	Fn50(m, b+9552, l1, b+5376, b+5360)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c8
	bN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bN
	io = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = io
	BG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = BG
	eu = 0
	ip = io & 4294967295
	if ip != bN {
		by = eu
		goto ai
	}
	Kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	a0 = base.I32_trunc_sat_f64_u(Kp)
	ev = c + a0
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+6)))
	if bx == 0 {
		by = a0
		goto ai
	}
	BH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = BI
	pF = Fn1796(m, b+5344)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if pF != 0 {
		by = a0
		goto ai
	}
	pH = 0
	pI = *(*int32)(unsafe.Add(a, _consts[41]))
	pJ = *(*int32)(unsafe.Add(a, _consts[44]))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pI+pJ+bx*24)+22)))
	if pK == 0 {
		goto cg
	}
	by = a0
ai:
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = BK
	Fn1594(m, b+9552, b+5328)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = BM
	Kq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ew = base.I32_trunc_sat_f64_u(Kq)
	pM = *(*int32)(unsafe.Add(a, uint32(c+ew)))
	ex = eu
	ey = ew
	ci = by
	bz = 65536
	cj = pM
ch:
	pS = *(*int32)(unsafe.Add(a, _consts[47]))
	if cj == 0 {
		goto ci
	}
	ck = c + ey
	ez = c + ci
	pT = 0
	pU = *(*int32)(unsafe.Add(a, _consts[50]))
	ai = ex + c + 9
	aj = pT
	cl = c
	k = 0
cj:
	if bz != 65536 {
		goto ck
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(pV) <= uint32(aj) {
		goto aj
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if uint32(pW) <= uint32(aj) {
		goto aj
	}
	pX = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(cl+pX)))
	if aJ == 0 {
		goto aj
	}
	if 18444492273895866367 < uint64(aJ) {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aJ
ak:
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = BO
cm:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+6)))
	if bz == p0 {
		goto B
	}
	if ip != 7 {
		goto cn
	}
	p1 = *(*int32)(unsafe.Add(a, _consts[47]))
	if p1 == pS {
		goto B
	}
cn:
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = BS
	Fn1877(m, b+8256, b+5312, b+5296)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if 1 < uint64(is+-1) {
		goto co
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	kC = float64(0)
	if base.F64_gt(kB, kC)|base.F64_lt(kB, kC) == 1 {
		goto B
	}
	z = k
i:
	eI = aj + 1
	if cj != eI {
		ai = ai + 12
		aj = eI
		cl = cl + 8
		k = z
		goto cj
	}
ci:
	C6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = C9
	Fn42(m, b+9552, l1, b+4864, b+4848)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = De
	Df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Df
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(iy+-1) {
		goto cp
	}
	kG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	kH = float64(0)
	cp = base.F64_gt(kG, kH) | base.F64_lt(kG, kH)
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_s(cp)
	qu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if qu == 0 {
		goto cq
	}
	Di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Dl
	Fn1559(m, b+9760, b+4816, 121432, b+4800, 1265984, 1)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iz == 0 {
		goto aP
	}
	if iz != 7 {
		goto cr
	}
	Kx = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Kx) == 0 {
		goto aP
	}
cr:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(iA+-1) {
		goto cs
	}
	kI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	kJ = float64(0)
	cq = base.F64_gt(kI, kJ) | base.F64_lt(kI, kJ)
aQ:
	bO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bO
	iB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_s(cq)
	Do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = bO
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = bO
	Fn466(m, b+9792, l1, b+4768, b+4752, b+4736, b+4720)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto c
ct:
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = hR
	hS = 4684421186505932800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = hS
	zO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = zP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = hR
	ox = Fn3787(m, b+7168, b+7152)
	a = m.M
	if ox == 0 {
		goto b
	}
	hT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = hT
	hU = 4684421186505932800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = hT
	zQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = zR
	Fn38(m, b+9552, l1, b+7136, b+7120)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	hV = 4684564947651264512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = hV
	hW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = hW
	zS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = zT
	Fn50(m, b+9552, l1, b+7104, b+7088)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c4
	bM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bM
	hX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hX
	zU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zU
	ea = 0
	hY = hX & 4294967295
	if hY != bM {
		bv = ea
		goto al
	}
	Kg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	aY = base.I32_trunc_sat_f64_u(Kg)
	eb = c + aY
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+6)))
	if bu == 0 {
		bv = aY
		goto al
	}
	zV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = zW
	oA = Fn1796(m, b+7072)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA != 0 {
		bv = aY
		goto al
	}
	oC = 0
	oD = *(*int32)(unsafe.Add(a, _consts[41]))
	oE = *(*int32)(unsafe.Add(a, _consts[44]))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(oD+oE+bu*24)+22)))
	if oF == 0 {
		goto cu
	}
	bv = aY
al:
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = zY
	Fn1594(m, b+9552, b+7056)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = z0
	Kh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ec = base.I32_trunc_sat_f64_u(Kh)
	oH = *(*int32)(unsafe.Add(a, uint32(c+ec)))
	ed = ea
	ee = ec
	cb = bv
	bw = 65536
	cc = oH
cv:
	oN = *(*int32)(unsafe.Add(a, _consts[47]))
	if cc == 0 {
		goto cw
	}
	cd = c + ee
	ef = c + cb
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = ed + c + 9
	ah = oO
	ce = c
	h = 0
cx:
	if bw != 65536 {
		goto cy
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if uint32(oQ) <= uint32(ah) {
		goto am
	}
	oR = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if uint32(oR) <= uint32(ah) {
		goto am
	}
	oS = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(ce+oS)))
	if aH == 0 {
		goto am
	}
	if 18444492273895866367 < uint64(aH) {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aH
an:
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = z2
cA:
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+6)))
	if bw == oV {
		goto C
	}
	if hY != 7 {
		goto cB
	}
	oW = *(*int32)(unsafe.Add(a, _consts[47]))
	if oW == oN {
		goto C
	}
cB:
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = z6
	Fn1877(m, b+8112, b+7040, b+7024)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	if 1 < uint64(h1+-1) {
		goto cC
	}
	kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	kx = float64(0)
	if base.F64_gt(kw, kx)|base.F64_lt(kw, kx) == 1 {
		goto C
	}
	j = h
f:
	et = ah + 1
	if cc != et {
		ag = ag + 12
		ah = et
		ce = ce + 8
		h = j
		goto cx
	}
cw:
	Bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Br
	Fn43(m, b+9552, l1, b+6432, b+6416)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	Bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Bu
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = Bz
	Fn468(m, b+9552, l1, b+6400, b+6384, b+6368, b+6352)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto c
cD:
	hE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = hE
	hF = 4684996780843073536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = hF
	yb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = hE
	nE = Fn3787(m, b+6112, b+6096)
	a = m.M
	if nE == 0 {
		goto bX
	}
	yd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = yg
	Fn40(m, b+9552, l1, b+6080, b+6064)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hG
	yh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yh
	dT = 0
	hH = hG & 4294967295
	if hH != 7 {
		bs = dT
		goto ao
	}
	J8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	aX = base.I32_trunc_sat_f64_u(J8)
	dU = c + aX
	br = int32(*(*uint16)(unsafe.Add(a, uint32(dU)+6)))
	if br == 0 {
		bs = aX
		goto ao
	}
	yi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = yj
	nG = Fn1796(m, b+6048)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if nG != 0 {
		bs = aX
		goto ao
	}
	nI = 0
	nJ = *(*int32)(unsafe.Add(a, _consts[41]))
	nK = *(*int32)(unsafe.Add(a, _consts[44]))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(nJ+nK+br*24)+22)))
	if nL == 0 {
		goto cE
	}
	bs = aX
ao:
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = yl
	Fn1594(m, b+9552, b+6032)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yn
	J9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	dV = base.I32_trunc_sat_f64_u(J9)
	nN = *(*int32)(unsafe.Add(a, uint32(c+dV)))
	dW = dT
	dX = dV
	b4 = bs
	bt = 65536
	b5 = nN
cF:
	nT = *(*int32)(unsafe.Add(a, _consts[47]))
	if b5 == 0 {
		goto c
	}
	b6 = c + dX
	dY = c + b4
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = dW + c + 9
	af = nU
	b7 = c
	y = 0
cG:
	if bt != 65536 {
		goto cH
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(nW) <= uint32(af) {
		goto ap
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if uint32(nX) <= uint32(af) {
		goto ap
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	aF = *(*int64)(unsafe.Add(a, uint32(b7+nY)))
	if aF == 0 {
		goto ap
	}
	if 18444492273895866367 < uint64(aF) {
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aF
aq:
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yp
cJ:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+6)))
	if bt == n1 {
		goto D
	}
	if hH != 7 {
		goto cK
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if n2 == nT {
		goto D
	}
cK:
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = yt
	Fn1877(m, b+7888, b+6016, b+6000)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	if 1 < uint64(hK+-1) {
		goto cL
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	kn = float64(0)
	if base.F64_gt(km, kn)|base.F64_lt(km, kn) == 1 {
		goto D
	}
	E = y
k:
	d9 = af + 1
	if b5 != d9 {
		ae = ae + 12
		af = d9
		b7 = b7 + 8
		y = E
		goto cG
	}
	goto c
cM:
	hu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = hu
	hv = 4684997330598887424
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = hv
	x1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = hu
	nz = Fn3787(m, b+6272, b+6256)
	a = m.M
	if nz == 0 {
		goto b
	}
	hw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = hw
	hx = 4684546255953592320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = hw
	x3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = x4
	Fn50(m, b+9552, l1, b+6240, b+6224)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	hy = 4684549554488475648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = hy
	hz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = hz
	x5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = x6
	Fn50(m, b+9552, l1, b+6208, b+6192)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	hA = 4684548454976847872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = hA
	hB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = hB
	x7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = x8
	Fn50(m, b+9552, l1, b+6176, b+6160)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	hC = 4684552303267545088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = hC
	hD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = hD
	x9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = ya
	Fn50(m, b+9552, l1, b+6144, b+6128)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	C = c
	goto g
cN:
	hs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hs
	ht = 4684997880354701312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = ht
	xZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = x0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = hs
	ny = Fn3787(m, b+6304, b+6288)
	a = m.M
	if ny == 0 {
		goto b
	}
	goto aM
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	bq = c + l1
	dj = base.F64_convert_i32_u(l1)
	aT = float64(0)
cO:
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xl
	hn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hn
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+3680)))
	kj = *(*float64)(unsafe.Add(a, uint32(bq)+3672))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ho
	if ho != 72 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	nm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kj))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(nm)
cQ:
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if xq != 1 {
		goto cR
	}
	J6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_lt(aT, J6) != 0 {
		goto aS
	}
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dj
	N = c
	dl = dj
	goto W
cT:
	hl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = hl
	hm = 4684994581819817984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = hm
	xj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = xk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = hl
	nl = Fn3787(m, b+4464, b+4448)
	a = m.M
	if nl == 0 {
		goto b
	}
	goto aR
cU:
	hf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = hf
	hg = 4681727657895788544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = hg
	xd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = xe
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hf
	ni = Fn3787(m, b+3152, b+3136)
	a = m.M
	if ni == 0 {
		goto b
	}
	hh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = hh
	hi = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hh
	xf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = xg
	Fn50(m, b+9552, l1, b+3120, b+3104)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	hj = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = hj
	hk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hk
	xh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = xi
	Fn50(m, b+9552, l1, b+3088, b+3072)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	C = c
	goto g
cV:
	hd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = hd
	he = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = he
	xb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = xc
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hd
	nh = Fn3787(m, b+2864, b+2848)
	a = m.M
	if nh == 0 {
		goto b
	}
	goto ag
cW:
	hb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = hb
	hc = 4684992657674469376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = hc
	w9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = xa
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hb
	ng = Fn3787(m, b+2032, b+2016)
	a = m.M
	if ng != 0 {
		goto b7
	}
	goto b
cX:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = gw
	gx = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = gx
	uW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = uX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = gw
	lV = Fn3787(m, b+4240, b+4224)
	a = m.M
	if lV == 0 {
		goto cU
	}
	gy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = gy
	gz = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = gy
	uY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = uZ
	Fn38(m, b+9552, l1, b+4208, b+4192)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	gA = 4684564947651264512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = gA
	gB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = gB
	u0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = u1
	Fn50(m, b+9552, l1, b+4176, b+4160)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aU
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	u2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u2
	gC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gC
	dv = 0
	gD = gC & 4294967295
	if gD != aB {
		bo = dv
		goto ar
	}
	JW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	aW = base.I32_trunc_sat_f64_u(JW)
	dw = c + aW
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(dw)+6)))
	if bn == 0 {
		bo = aW
		goto ar
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = u4
	lY = Fn1796(m, b+4144)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY != 0 {
		bo = aW
		goto ar
	}
	l5 = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[41]))
	l7 = *(*int32)(unsafe.Add(a, _consts[44]))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+l7+bn*24)+22)))
	if l8 == 0 {
		goto cY
	}
	bo = aW
ar:
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = u6
	Fn1594(m, b+9552, b+4128)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u8
	JX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	dx = base.I32_trunc_sat_f64_u(JX)
	ma = *(*int32)(unsafe.Add(a, uint32(c+dx)))
	dy = dv
	dz = dx
	bU = bo
	bp = 65536
	bV = ma
cZ:
	mg = *(*int32)(unsafe.Add(a, _consts[47]))
	if bV == 0 {
		goto c0
	}
	bW = c + dz
	dA = c + bU
	mh = 0
	mi = *(*int32)(unsafe.Add(a, _consts[50]))
	ab = dy + c + 9
	ac = mh
	bX = c
	e = 0
c1:
	if bp != 65536 {
		goto c2
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(mj) <= uint32(ac) {
		goto as
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if uint32(mk) <= uint32(ac) {
		goto as
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(bX+ml)))
	if aC == 0 {
		goto as
	}
	if 18444492273895866367 < uint64(aC) {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aC
at:
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = va
c4:
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+6)))
	if bp == mo {
		goto E
	}
	if gD != 7 {
		goto c5
	}
	mp = *(*int32)(unsafe.Add(a, _consts[47]))
	if mp == mg {
		goto E
	}
c5:
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = ve
	Fn1877(m, b+8608, b+4112, b+4096)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	if 1 < uint64(gG+-1) {
		goto c6
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	kf = float64(0)
	if base.F64_gt(ke, kf)|base.F64_lt(ke, kf) == 1 {
		goto E
	}
	g = e
d:
	dQ = ac + 1
	if bV != dQ {
		ab = ab + 12
		ac = dQ
		bX = bX + 8
		e = g
		goto c1
	}
c0:
	wR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = wU
	Fn39(m, b+9552, l1, b+3312, b+3296)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	g9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = g9
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = ha
	wV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = w8
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ha
	Fn465(m, b+9552, l1, b+3280, b+3264, b+3248, b+3232, b+3216, b+3200, b+3184, b+3168)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto c
bD:
	if X != 195 {
		goto c7
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	du = lR
c8:
	if du != 100 {
		goto b
	}
	gs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = gs
	gt = 4684999529622142976
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = gt
	uS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = gs
	lT = Fn3787(m, b+7264, b+7248)
	a = m.M
	if lT == 0 {
		goto b
	}
	gu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = gu
	gv = 4684549554488475648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = gu
	uU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = uV
	Fn50(m, b+9552, l1, b+7232, b+7216)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	C = c
	goto g
bE:
	if X != 195 {
		goto c9
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	dt = lO
da:
	switch dt&65535 + -109 {
	case 0:
		goto db
	default:
		goto b
	case 7:
		goto ct
	}
bC:
	if X != 195 {
		goto dc
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ds = lL
dd:
	switch ds&65535 + -100 {
	case 0:
		goto cM
	default:
		goto b
	case 5:
		goto cN
	case 7:
		goto de
	case 11:
		goto cD
	case 15:
		goto cf
	}
bB:
	if X != 195 {
		goto df
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	dr = lF
dg:
	switch dr&65535 + -97 {
	case 0:
		goto dh
	default:
		goto b
	case 4:
		goto di
	case 8:
		goto cX
	case 15:
		goto dj
	case 19:
		goto dk
	case 21:
		goto cT
	}
by:
	if X != 195 {
		goto dl
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	dq = lA
dm:
	switch dq&65535 + -98 {
	case 0:
		goto dn
	default:
		goto b
	case 6:
		goto do
	case 10:
		goto dp
	}
bx:
	if X != 195 {
		goto dq
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	do = ly
dr:
	dp = do&65535 + -97
	if 15 < uint32(dp) {
		goto b
	}
	if int32(1)<<(uint(dp)%32)&32833 != 0 {
		C = c
		goto g
	}
	goto b
bA:
	if X != 195 {
		goto ds
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	dn = lr
dt:
	switch dn&65535 + -97 {
	case 0:
		goto du
	case 1:
		goto dv
	default:
		goto b
	case 11:
		goto cV
	case 12:
		goto dw
	case 15:
		goto dx
	case 18:
		goto dy
	}
bz:
	if X != 195 {
		goto dz
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	dm = ll
dA:
	switch dm&65535 + -99 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
		goto b
	case 6:
		goto cW
	case 16:
		goto dD
	case 20:
		goto dE
	}
dz:
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	dm = lm
	goto dA
dE:
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = fX
	fY = 4684992932552376320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = fY
	uo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = up
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fX
	lq = Fn3787(m, b+2704, b+2688)
	a = m.M
	if lq != 0 {
		goto h
	}
	goto b
dB:
	fV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = fV
	fW = 4684386551889657856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = fW
	um = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = um
	un = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = un
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fV
	lp = Fn3787(m, b+2672, b+2656)
	a = m.M
	if lp != 0 {
		goto h
	}
	goto b
dD:
	fT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = fT
	fU = 4684992382796562432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = fU
	uk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fT
	lo = Fn3787(m, b+896, b+880)
	a = m.M
	if lo != 0 {
		C = c
		goto g
	}
	goto b
dC:
	fR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = fR
	fS = 4684025637197840384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = fS
	ui = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fR
	ln = Fn3787(m, b+864, b+848)
	a = m.M
	if ln != 0 {
		C = c
		goto g
	}
	goto b
ds:
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	dn = ls
	goto dt
dw:
	f7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = f7
	f8 = 4684389025790820352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = f8
	uy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f7
	lx = Fn3787(m, b+2960, b+2944)
	a = m.M
	if lx != 0 {
		goto h
	}
	goto b
dv:
	f5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = f5
	f6 = 4684387376523378688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = f6
	uw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f5
	lw = Fn3787(m, b+2928, b+2912)
	a = m.M
	if lw != 0 {
		goto h
	}
	goto b
du:
	f3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = f3
	f4 = 4684993482308190208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = f4
	uu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f3
	lv = Fn3787(m, b+2896, b+2880)
	a = m.M
	if lv != 0 {
		goto h
	}
	goto b
dx:
	f1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = f1
	f2 = 4684993207430283264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = f2
	us = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f1
	lu = Fn3787(m, b+2768, b+2752)
	a = m.M
	if lu != 0 {
		C = c
		goto g
	}
	goto b
dy:
	fZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = fZ
	f0 = 4683108644500275200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = f0
	uq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fZ
	lt = Fn3787(m, b+2736, b+2720)
	a = m.M
	if lt != 0 {
		C = c
		goto g
	}
	goto b
dq:
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	do = lz
	goto dr
dl:
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	dq = lB
	goto dm
do:
	gd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = gd
	ge = 4684994306941911040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = ge
	uE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = uF
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gd
	lE = Fn3787(m, b+3056, b+3040)
	a = m.M
	if lE != 0 {
		goto h
	}
	goto b
dn:
	gb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = gb
	gc = 4684994032064004096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = gc
	uC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gb
	lD = Fn3787(m, b+3024, b+3008)
	a = m.M
	if lD != 0 {
		goto h
	}
	goto b
dp:
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = f9
	ga = 4684993757186097152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = ga
	uA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f9
	lC = Fn3787(m, b+2992, b+2976)
	a = m.M
	if lC != 0 {
		C = c
		goto g
	}
	goto b
df:
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	dr = lG
	goto dg
dk:
	gl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = gl
	gm = 4684081162535043072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = gm
	uM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = gl
	lK = Fn3787(m, b+4592, b+4576)
	a = m.M
	if lK != 0 {
		goto h
	}
	goto b
dj:
	gj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = gj
	gk = 4684996231087259648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = gk
	uK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = gj
	lJ = Fn3787(m, b+4560, b+4544)
	a = m.M
	if lJ != 0 {
		goto h
	}
	goto b
di:
	gh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = gh
	gi = 4684995681331445760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = gi
	uI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = gh
	lI = Fn3787(m, b+4528, b+4512)
	a = m.M
	if lI != 0 {
		goto ag
	}
	goto b
dh:
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = gf
	gg = 4684995131575631872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = gg
	uG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = gf
	lH = Fn3787(m, b+4496, b+4480)
	a = m.M
	if lH != 0 {
		goto aR
	}
	goto b
dc:
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ds = lM
	goto dd
de:
	gn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = gn
	gp = 4684998430110515200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = gp
	uO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = gn
	lN = Fn3787(m, b+6336, b+6320)
	a = m.M
	if lN != 0 {
		goto h
	}
	goto b
c9:
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	dt = lP
	goto da
db:
	gq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = gq
	gr = 4684998979866329088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = gr
	uQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = gq
	lQ = Fn3787(m, b+7200, b+7184)
	a = m.M
	if lQ != 0 {
		goto h
	}
	goto b
c7:
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	du = lS
	goto c8
cY:
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	mc = 0
	md = *(*int32)(unsafe.Add(a, _consts[41]))
	me = *(*int32)(unsafe.Add(a, _consts[44]))
	mf = *(*int32)(unsafe.Add(a, uint32(md+me+bn*24)+8))
	dy = mf + 8
	dz = 0
	bU = aW
	bp = bn
	bV = mb
	goto cZ
as:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gF
	goto at
c2:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ab+-1))))
	if mm&4 == 0 {
		g = e
		goto d
	}
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gE == 5 {
		g = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gE
	mn = *(*int32)(unsafe.Add(a, uint32(ab+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(mn)
	goto c4
c3:
	if aC&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto at
E:
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = vm
	Fn3806(m, b+9552, b+4064, 84000, 1681640)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = cW
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = vq
	Fn2464(m, b+9552, b+4048, b+4032, b+4016)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cY
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vr
	if 1 < uint64(cY+-1) {
		goto dF
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	kh = float64(0)
	if base.F64_gt(kg, kh)|base.F64_lt(kg, kh) == 1 {
		goto aT
	}
	g = e
	goto d
c6:
	if gG == 0 {
		g = e
		goto d
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = vg
	mr = Fn3680(m, b+4080)
	a = m.M
	if mr == 0 {
		g = e
		goto d
	}
	goto E
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bY == 72 {
		goto dG
	}
	if bY != 7 {
		goto dH
	}
	JY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if bU != base.I32_trunc_sat_f64_u(JY) {
		goto q
	}
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+6)))
	if bp != mv {
		goto q
	}
	mw = *(*int32)(unsafe.Add(a, uint32(ab+-5)))
	JZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if mw != base.I32_trunc_sat_f64_u(JZ) {
		goto q
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if mx != my {
		goto q
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ab+-1))))
	if mz&1 != 0 {
		goto q
	}
	vu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = vv
	mA = m.G0
	q = mA - 48
	m.G0 = q
	dB = *(*int32)(unsafe.Add(a, _consts[41]))
	J0 = *(*float64)(unsafe.Add(a, uint32(b+3936)))
	dC = dB + base.I32_trunc_sat_f64_u(J0)
	mB = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bZ = dB + mB
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(dC)+6)))
	if mC != 0 {
		goto dI
	}
	dD = bZ + ac*20
	ki = *(*float64)(unsafe.Add(a, uint32(dD)+8))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(dD)+17)))
	if a6 != 58 {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = a6
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = ki
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = a6
	gH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gH
	*(*int64)(unsafe.Add(a, uint32(q))) = gH
	Fn3784(m, q+32, q)
	a = m.M
	vw = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = vx
aU:
	m.G0 = q + 48
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = vA
dK:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if gL == 0 {
		g = e
		goto d
	}
	if gL != 7 {
		goto dL
	}
	J3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(J3) == 0 {
		g = e
		goto d
	}
dL:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ad|128 != 195 {
		goto e
	}
	J4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	i = c + base.I32_trunc_sat_f64_u(J4)
	mK = *(*int32)(unsafe.Add(a, uint32(i)))
	switch mK + -4 {
	case 0:
		goto dM
	case 1:
		goto dN
	default:
	case 3:
		goto dO
	case 4:
		goto dP
	case 8:
		goto dQ
	case 10:
		goto dR
	case 19:
		goto dS
	}
e:
	if e == 6 {
		goto dT
	}
	nb = 0
	dO = Fn3674(m, nb, 6)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, _consts[41]))
	dP = dO + nc
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(dP))) = mi + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(dO)
dT:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = O
	g8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = O
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = wE
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = O
	wF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = wO
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = O
	Fn1323(m, b+9552, b+3456, l1, b+3440, b+3424, b+3408, b+3392, b+3376, b+3360, b+3344, b+3328)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	g = 6
	goto d
dF:
	if cY == 0 {
		g = e
		goto d
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = vt
	mu = Fn3680(m, b+4000)
	a = m.M
	if mu == 0 {
		g = e
		goto d
	}
	goto aT
F:
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = v2
	goto dK
G:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gJ
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vV
	if base.I32_wrap_i64(gJ) != 0 {
		goto dU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = base.F64_convert_i32_u(dG)
	gK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = gK
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = vW
	Fn2157(m, b+9552, b+3952, as)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vY
dU:
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = v0
	goto F
au:
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gI
	goto G
q:
	vP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = vS
	Fn2471(m, b+9552, b+3920, b+3904)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = vU
	goto F
dH:
	if bY&-129 != 67 {
		goto q
	}
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if vI != 1 {
		goto q
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = vM
	Fn1679(m, b+9552, b+3888, b+3872)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = vO
	goto F
dG:
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if vB != 1 {
		goto q
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_gt(bg, float64(-1)) == 0 {
		goto aV
	}
	if base.F64_lt(bg, float64(4.294967296e+09)) == 0 {
		goto aV
	}
	as = base.I32_trunc_sat_f64_u(bg)
dV:
	if 2147483646 < uint32(as) {
		goto aW
	}
	if base.F64_ne(bg, base.F64_convert_i32_u(as)) != 0 {
		goto aW
	}
	J2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	dG = base.I32_trunc_sat_f64_u(J2)
	b0 = c + dG
	mD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(mD) <= uint32(as) {
		goto au
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(mE) <= uint32(as) {
		goto au
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(c+mF+as<<3)))
	if aD == 0 {
		goto au
	}
	if 18444492273895866367 < uint64(aD) {
		goto dW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aD
	goto G
dI:
	dE = ac << 3
	vy = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+ac+dE&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = vy
	J1 = *(*float64)(unsafe.Add(a, uint32(bZ+dE+ac&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = J1
	goto aU
dJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ki
	goto aU
aV:
	if base.F64_gt(bg, float64(0)) != 0 {
		goto dX
	}
	dF = 0
dY:
	as = dF
	goto dV
dX:
	dF = -1
	goto dY
aW:
	vC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = vF
	Fn2471(m, b+9552, b+3984, b+3968)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = vH
	goto F
dW:
	if aD&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aD))
	goto G
dZ:
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wQ
	g = e
	goto d
d0:
	g6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = g6
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = wC
	g7 = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = g6
	na = Fn3787(m, b+3488, b+3472)
	a = m.M
	if na != 0 {
		goto dZ
	}
	goto e
aX:
	g2 = 4685000354255863808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = g2
	g3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = g3
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = wy
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = g3
	Fn1710(m, b+9552, b+3760, b+3744)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g5
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = D
	Fn1509(m, b+8416, b+3728, b+3712, b+3696, b+3680)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = wA
	Fn3692(m, b+3664)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	wv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ww
	goto aX
d1:
	g0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = g0
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ws
	g1 = 4680685320872656896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g0
	m6 = Fn3787(m, b+3520, b+3504)
	a = m.M
	if m6 == 0 {
		goto e
	}
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wu
	g = e
	goto d
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 6 {
		goto av
	}
	J5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(b1 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(J5) == 0) != 0 {
		goto av
	}
	if b1|128 == 195 {
		goto av
	}
	gY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = gY
	gZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = gZ
	wn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	wo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = wn
	Fn1765(m, b+9552, b+3792, b+3776)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wq
	goto aX
dS:
	if ad != 195 {
		goto d2
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dN = m2
d3:
	if dN != 100 {
		goto e
	}
	gW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = gW
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = wm
	gX = 4683030029418889216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = gW
	m4 = Fn3787(m, b+3856, b+3840)
	a = m.M
	if m4 == 0 {
		goto e
	}
	goto aY
dP:
	if ad != 195 {
		goto d4
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dM = mZ
d5:
	if dM != 99 {
		goto e
	}
	gU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = gU
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = wk
	gV = 4680971193895878656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = gU
	m1 = Fn3787(m, b+3824, b+3808)
	a = m.M
	if m1 != 0 {
		goto aY
	}
	goto e
dQ:
	if ad != 195 {
		goto d6
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dL = mW
d7:
	if dL != 100 {
		goto e
	}
	gS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = gS
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = wg
	gT = 4681763392023691264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gS
	mY = Fn3787(m, b+3648, b+3632)
	a = m.M
	if mY == 0 {
		goto e
	}
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = wi
	g = e
	goto d
dN:
	if ad != 195 {
		goto d8
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dK = mT
d9:
	if dK != 118 {
		goto e
	}
	gQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = gQ
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = wc
	gR = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gQ
	mV = Fn3787(m, b+3616, b+3600)
	a = m.M
	if mV == 0 {
		goto e
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = we
	g = e
	goto d
dR:
	if ad != 195 {
		goto ea
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dJ = mQ
eb:
	if dJ != 100 {
		goto e
	}
	gO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = gO
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = v8
	gP = 4683033327953772544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = gO
	mS = Fn3787(m, b+3584, b+3568)
	a = m.M
	if mS == 0 {
		goto e
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wa
	g = e
	goto d
dO:
	if ad != 195 {
		goto ec
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dI = mN
ed:
	if dI != 99 {
		goto e
	}
	gM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = gM
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = v4
	gN = 4683015735767728128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = gM
	mP = Fn3787(m, b+3552, b+3536)
	a = m.M
	if mP == 0 {
		goto e
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = v6
	g = e
	goto d
dM:
	if ad != 195 {
		goto ee
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	dH = mL
ef:
	switch dH&65535 + -110 {
	case 0:
		goto d0
	default:
		goto e
	case 6:
		goto d1
	}
ee:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dH = mM
	goto ef
ec:
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dI = mO
	goto ed
ea:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dJ = mR
	goto eb
d8:
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dK = mU
	goto d9
d6:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dL = mX
	goto d7
d4:
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dM = m0
	goto d5
d2:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	dN = m3
	goto d3
cP:
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = xn
	Fn2465(m, b+9552, b+4432)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xp
	goto cQ
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dj
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+3680)))
	kk = *(*float64)(unsafe.Add(a, uint32(bq)+3672))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.I64_extend_i32_u(b2)
	if b2 != 72 {
		goto eg
	}
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto aZ
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto aZ
	}
	at = base.I32_trunc_sat_f64_u(aT)
eh:
	if 2147483646 < uint32(at) {
		goto a0
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(at)) != 0 {
		goto a0
	}
	dS = base.I32_trunc_sat_f64_u(kk)
	b3 = c + dS
	nq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if uint32(nq) <= uint32(at) {
		goto aw
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if uint32(nr) <= uint32(at) {
		goto aw
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aE = *(*int64)(unsafe.Add(a, uint32(c+ns+at<<3)))
	if aE == 0 {
		goto aw
	}
	if 18444492273895866367 < uint64(aE) {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aE
ax:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = hq
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = xN
	if base.I32_wrap_i64(hq) != 0 {
		goto ej
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = base.F64_convert_i32_u(dS)
	hr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = hr
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = xO
	Fn2157(m, b+9552, b+4288, at)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = xQ
ej:
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xS
ay:
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = xW
	Fn50(m, b+9552, l1, b+4272, b+4256)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = xY
	J7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	kl = base.F64_add(J7, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kl
	aT = kl
	goto cO
cR:
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = xu
	no = Fn3800(m, b+4416, b+4400)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no != -1 {
		goto cS
	}
	goto aS
aw:
	hp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hp
	goto ax
eg:
	if b2&127 != 67 {
		goto ek
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = xE
	Fn1679(m, b+9552, b+4352, b+4336)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xG
	goto ay
aZ:
	if base.F64_gt(aT, float64(0)) != 0 {
		goto el
	}
	dR = 0
em:
	at = dR
	goto eh
el:
	dR = -1
	goto em
a0:
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = xy
	Fn2471(m, b+9552, b+4320, b+4304)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xA
	goto ay
ei:
	if aE&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aE)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aE))
	goto ax
ek:
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = xK
	Fn2471(m, b+9552, b+4384, b+4368)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = xM
	goto ay
cE:
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	nP = 0
	nQ = *(*int32)(unsafe.Add(a, _consts[41]))
	nR = *(*int32)(unsafe.Add(a, _consts[44]))
	nS = *(*int32)(unsafe.Add(a, uint32(nQ+nR+br*24)+8))
	dW = nS + 8
	dX = 0
	b4 = aX
	bt = br
	b5 = nO
	goto cF
en:
	Fn3694(m, 42, 85048)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hJ
	goto aq
cH:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+-1))))
	if nZ&4 == 0 {
		E = y
		goto k
	}
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if hI == 5 {
		E = y
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hI
	n0 = *(*int32)(unsafe.Add(a, uint32(ae+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(n0)
	goto cJ
cI:
	if aF&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aF)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aF))
	goto aq
D:
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = yB
	Fn3806(m, b+9552, b+5968, 84000, 1682072)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = cZ
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = yF
	Fn2464(m, b+9552, b+5952, b+5936, b+5920)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c1
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = yG
	if 1 < uint64(c1+-1) {
		goto eo
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	kp = float64(0)
	if base.F64_gt(ko, kp)|base.F64_lt(ko, kp) == 1 {
		goto a1
	}
	E = y
	goto k
cL:
	if hK == 0 {
		E = y
		goto k
	}
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = yv
	n4 = Fn3680(m, b+5984)
	a = m.M
	if n4 == 0 {
		E = y
		goto k
	}
	goto D
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b8 == 72 {
		goto ep
	}
	if b8 != 7 {
		goto eq
	}
	Ka = *(*float64)(unsafe.Add(a, uint32(l4)))
	if b4 != base.I32_trunc_sat_f64_u(Ka) {
		goto r
	}
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+6)))
	if bt != n8 {
		goto r
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ae+-5)))
	Kb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if n9 != base.I32_trunc_sat_f64_u(Kb) {
		goto r
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if oa != ob {
		goto r
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(ae+-1))))
	if oc&1 != 0 {
		goto r
	}
	yJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = yK
	od = m.G0
	r = od - 48
	m.G0 = r
	dZ = *(*int32)(unsafe.Add(a, _consts[41]))
	Kc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[413])))
	d0 = dZ + base.I32_trunc_sat_f64_u(Kc)
	oe = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	b9 = dZ + oe
	of = int32(*(*uint16)(unsafe.Add(a, uint32(d0)+6)))
	if of != 0 {
		goto er
	}
	d1 = b9 + af*20
	kq = *(*float64)(unsafe.Add(a, uint32(d1)+8))
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(d1)+17)))
	if a7 != 58 {
		goto es
	}
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = a7
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = kq
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = a7
	hL = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = hL
	*(*int64)(unsafe.Add(a, uint32(r))) = hL
	Fn3784(m, r+32, r)
	a = m.M
	yL = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = yM
a2:
	m.G0 = r + 48
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = yP
et:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a8
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zi
	if a8 == 0 {
		E = y
		goto k
	}
	if a8 != 7 {
		goto eu
	}
	Kf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_trunc_sat_f64_u(Kf) == 0 {
		E = y
		goto k
	}
eu:
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = zk
	on = Fn3786(m, b+5760, 121784, 8)
	a = m.M
	if on == 0 {
		goto ev
	}
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = zl
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c2
	zm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = zn
	if 1 < uint64(c2+-1) {
		goto ew
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ks = float64(0)
	if base.F64_gt(kr, ks)|base.F64_lt(kr, ks) == 1 {
		goto a3
	}
az:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c3
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zv
	if 1 < uint64(c3+-1) {
		goto ex
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ku = float64(0)
	if base.F64_gt(kt, ku)|base.F64_lt(kt, ku) == 1 {
		goto a4
	}
aA:
	or = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if or == 0 {
		goto en
	}
	zy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = zB
	Fn1559(m, b+9600, b+5680, 121784, b+5664, 1267784, 1)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	E = y
	goto k
eo:
	if c1 == 0 {
		E = y
		goto k
	}
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = yI
	n7 = Fn3680(m, b+5904)
	a = m.M
	if n7 == 0 {
		E = y
		goto k
	}
	goto a1
H:
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = zh
	goto et
I:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hN
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = za
	if base.I32_wrap_i64(hN) != 0 {
		goto ey
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = base.F64_convert_i32_u(d4)
	hO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = hO
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = zb
	Fn2157(m, b+9552, b+5856, au)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zd
ey:
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = zf
	goto H
aB:
	hM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hM
	goto I
r:
	y4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = y7
	Fn2471(m, b+9552, b+5824, b+5808)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = y9
	goto H
eq:
	if b8&-129 != 67 {
		goto r
	}
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if yX != 1 {
		goto r
	}
	yY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = y1
	Fn1679(m, b+9552, b+5792, b+5776)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = y3
	goto H
ep:
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if yQ != 1 {
		goto r
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if base.F64_gt(bh, float64(-1)) == 0 {
		goto a5
	}
	if base.F64_lt(bh, float64(4.294967296e+09)) == 0 {
		goto a5
	}
	au = base.I32_trunc_sat_f64_u(bh)
ez:
	if 2147483646 < uint32(au) {
		goto a6
	}
	if base.F64_ne(bh, base.F64_convert_i32_u(au)) != 0 {
		goto a6
	}
	Ke = *(*float64)(unsafe.Add(a, uint32(l4)))
	d4 = base.I32_trunc_sat_f64_u(Ke)
	ca = c + d4
	og = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(og) <= uint32(au) {
		goto aB
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if uint32(oh) <= uint32(au) {
		goto aB
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(c+oi+au<<3)))
	if aG == 0 {
		goto aB
	}
	if 18444492273895866367 < uint64(aG) {
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	goto I
er:
	d2 = af << 3
	yN = int64(*(*uint8)(unsafe.Add(a, uint32(b9+af+d2&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = yN
	Kd = *(*float64)(unsafe.Add(a, uint32(b9+d2+af&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Kd
	goto a2
es:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kq
	goto a2
a5:
	if base.F64_gt(bh, float64(0)) != 0 {
		goto eB
	}
	d3 = 0
eC:
	au = d3
	goto ez
eB:
	d3 = -1
	goto eC
a6:
	yR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = yU
	Fn2471(m, b+9552, b+5888, b+5872)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = yW
	goto H
eA:
	if aG&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aG))
	goto I
ev:
	if y == 6 {
		goto eD
	}
	ot = 0
	d7 = Fn3674(m, ot, 6)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, _consts[41]))
	d8 = d7 + ou
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d8))) = nV + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(d7)
eD:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = P
	hQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = P
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = P
	zE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = zN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = P
	Fn1323(m, b+9552, b+5648, l1, b+5632, b+5616, b+5600, b+5584, b+5568, b+5552, b+5536, b+5520)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	E = 6
	goto k
a3:
	d5 = base.I32_wrap_i64(a8)
	if d5 != 33 {
		goto eE
	}
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = zr
	Fn1896(m, b+7856, b+5728)
	a = m.M
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = zt
	op = Fn3786(m, b+5712, 26696, 8)
	a = m.M
	d6 = base.B2i32(op == 0)
eF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(d6)
	hP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = hP
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = zu
	goto az
ew:
	if c2 == 0 {
		goto az
	}
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = zp
	oo = Fn3680(m, b+5744)
	a = m.M
	if oo == 0 {
		goto az
	}
	goto a3
eE:
	d6 = base.B2i32(d5 != 6)
	goto eF
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if base.I32_wrap_i64(a8) != 5 {
		goto eG
	}
	kv = float64(0)
eH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = kv
	goto aA
ex:
	if c3 == 0 {
		goto aA
	}
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = zx
	oq = Fn3680(m, b+5696)
	a = m.M
	if oq == 0 {
		goto aA
	}
	goto a4
eG:
	kv = float64(1)
	goto eH
cu:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	oJ = 0
	oK = *(*int32)(unsafe.Add(a, _consts[41]))
	oL = *(*int32)(unsafe.Add(a, _consts[44]))
	oM = *(*int32)(unsafe.Add(a, uint32(oK+oL+bu*24)+8))
	ed = oM + 8
	ee = 0
	cb = aY
	bw = bu
	cc = oI
	goto cv
am:
	h0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = h0
	goto an
cy:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-1))))
	if oT&4 == 0 {
		j = h
		goto f
	}
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hZ == 5 {
		j = h
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hZ
	oU = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(oU)
	goto cA
cz:
	if aH&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto an
C:
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = Ae
	Fn3806(m, b+9552, b+6992, 84000, 1682000)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = c5
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = Ai
	Fn2464(m, b+9552, b+6976, b+6960, b+6944)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c7
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Aj
	if 1 < uint64(c7+-1) {
		goto eI
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	kz = float64(0)
	if base.F64_gt(ky, kz)|base.F64_lt(ky, kz) == 1 {
		goto a7
	}
	j = h
	goto f
cC:
	if h1 == 0 {
		j = h
		goto f
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = z8
	oY = Fn3680(m, b+7008)
	a = m.M
	if oY == 0 {
		j = h
		goto f
	}
	goto C
a7:
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cf == 72 {
		goto eJ
	}
	if cf != 7 {
		goto eK
	}
	Ki = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cb != base.I32_trunc_sat_f64_u(Ki) {
		goto s
	}
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+6)))
	if bw != o2 {
		goto s
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	Kj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if o3 != base.I32_trunc_sat_f64_u(Kj) {
		goto s
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if o4 != o5 {
		goto s
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-1))))
	if o6&1 != 0 {
		goto s
	}
	Am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = An
	o7 = m.G0
	s = o7 - 48
	m.G0 = s
	eg = *(*int32)(unsafe.Add(a, _consts[41]))
	Kk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	eh = eg + base.I32_trunc_sat_f64_u(Kk)
	o8 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cg = eg + o8
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+6)))
	if o9 != 0 {
		goto eL
	}
	ei = cg + ah*20
	kA = *(*float64)(unsafe.Add(a, uint32(ei)+8))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(ei)+17)))
	if a9 != 58 {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = a9
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = kA
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = a9
	h2 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = h2
	*(*int64)(unsafe.Add(a, uint32(s))) = h2
	Fn3784(m, s+32, s)
	a = m.M
	Ao = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Ap
a8:
	m.G0 = s + 48
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = As
eN:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ba
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = AV
	if ba == 0 {
		j = h
		goto f
	}
	Kn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	em = base.I32_trunc_sat_f64_u(Kn)
	ph = base.B2i32(ba != 7)
	if ba != 7 {
		goto eO
	}
	if em == 0 {
		j = h
		goto f
	}
eO:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if aZ|128 != 195 {
		goto o
	}
	Ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	Y = c + base.I32_trunc_sat_f64_u(Ko)
	pi = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch pi + -5 {
	case 0:
		goto eP
	default:
	case 3:
		goto eQ
	case 7:
		goto eR
	case 18:
		goto eS
	}
o:
	if h == 6 {
		goto eT
	}
	px = 0
	er = Fn3674(m, px, 6)
	a = m.M
	py = *(*int32)(unsafe.Add(a, _consts[41]))
	es = er + py
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(es))) = oP + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(er)
eT:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = Q
	ih = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Q
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = Q
	Be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = Bi
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = Bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = Q
	Fn1323(m, b+9552, b+6576, l1, b+6560, b+6544, b+6528, b+6512, b+6496, b+6480, b+6464, b+6448)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	j = 6
	goto f
eI:
	if c7 == 0 {
		j = h
		goto f
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = Al
	o1 = Fn3680(m, b+6928)
	a = m.M
	if o1 == 0 {
		j = h
		goto f
	}
	goto a7
J:
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = AU
	goto eN
K:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h4
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = AN
	if base.I32_wrap_i64(h4) != 0 {
		goto eU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = base.F64_convert_i32_u(el)
	h5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = h5
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = AO
	Fn2157(m, b+9552, b+6880, av)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = AQ
eU:
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = AS
	goto J
aC:
	h3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = h3
	goto K
s:
	AH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = AK
	Fn2471(m, b+9552, b+6848, b+6832)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = AM
	goto J
eK:
	if cf&-129 != 67 {
		goto s
	}
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if AA != 1 {
		goto s
	}
	AB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = AE
	Fn1679(m, b+9552, b+6816, b+6800)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = AG
	goto J
eJ:
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if At != 1 {
		goto s
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.F64_gt(bi, float64(-1)) == 0 {
		goto a9
	}
	if base.F64_lt(bi, float64(4.294967296e+09)) == 0 {
		goto a9
	}
	av = base.I32_trunc_sat_f64_u(bi)
eV:
	if 2147483646 < uint32(av) {
		goto ba
	}
	if base.F64_ne(bi, base.F64_convert_i32_u(av)) != 0 {
		goto ba
	}
	Km = *(*float64)(unsafe.Add(a, uint32(l4)))
	el = base.I32_trunc_sat_f64_u(Km)
	ch = c + el
	pa = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(pa) <= uint32(av) {
		goto aC
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if uint32(pb) <= uint32(av) {
		goto aC
	}
	pc = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(c+pc+av<<3)))
	if aI == 0 {
		goto aC
	}
	if 18444492273895866367 < uint64(aI) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aI
	goto K
eL:
	ej = ah << 3
	Aq = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ah+ej&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Aq
	Kl = *(*float64)(unsafe.Add(a, uint32(cg+ej+ah&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Kl
	goto a8
eM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kA
	goto a8
a9:
	if base.F64_gt(bi, float64(0)) != 0 {
		goto eX
	}
	ek = 0
eY:
	av = ek
	goto eV
eX:
	ek = -1
	goto eY
ba:
	Au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = Ax
	Fn2471(m, b+9552, b+6912, b+6896)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Az
	goto J
eW:
	if aI&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto K
eS:
	if aZ != 195 {
		goto eZ
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	eq = ps
e0:
	if eq != 100 {
		goto o
	}
	ic = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = ic
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = A9
	id = 4683030029418889216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = ic
	pu = Fn3787(m, b+6784, b+6768)
	a = m.M
	if pu == 0 {
		goto o
	}
	if ba != 7 {
		goto e1
	}
	if em == 0 {
		j = h
		goto f
	}
e1:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = F
	ie = 4685072922023297024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = ie
	ig = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = F
	Fn1509(m, b+8016, b+6752, b+6736, b+6720, b+6704)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = Bb
	Fn3692(m, b+6688)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	if aZ != 195 {
		goto e2
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	ep = pp
e3:
	if ep != 99 {
		goto o
	}
	ia = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = ia
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = A4
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = A5
	ib = 4680971193895878656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = ia
	pr = Fn3787(m, b+6672, b+6656)
	a = m.M
	if pr == 0 {
		goto o
	}
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = A7
	j = h
	goto f
eR:
	if aZ != 195 {
		goto e4
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	eo = pm
e5:
	if eo != 100 {
		goto o
	}
	h8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = h8
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = A1
	h9 = 4681763392023691264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = h8
	po = Fn3787(m, b+6640, b+6624)
	a = m.M
	if po == 0 {
		goto o
	}
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = A3
	j = h
	goto f
eP:
	if aZ != 195 {
		goto e6
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	en = pj
e7:
	if en != 118 {
		goto o
	}
	h6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = h6
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = AX
	h7 = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = h6
	pl = Fn3787(m, b+6608, b+6592)
	a = m.M
	if pl == 0 {
		goto o
	}
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = AZ
	j = h
	goto f
e6:
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	en = pk
	goto e7
e4:
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	eo = pn
	goto e5
e2:
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	ep = pq
	goto e3
eZ:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	eq = pt
	goto e0
cg:
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	pO = 0
	pP = *(*int32)(unsafe.Add(a, _consts[41]))
	pQ = *(*int32)(unsafe.Add(a, _consts[44]))
	pR = *(*int32)(unsafe.Add(a, uint32(pP+pQ+bx*24)+8))
	ex = pR + 8
	ey = 0
	ci = a0
	bz = bx
	cj = pN
	goto ch
aj:
	ir = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ir
	goto ak
ck:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if pY&4 == 0 {
		z = k
		goto i
	}
	iq = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if iq == 5 {
		z = k
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iq
	pZ = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(pZ)
	goto cm
cl:
	if aJ&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	goto ak
B:
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = B0
	Fn3806(m, b+9552, b+5264, 84000, 1681928)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = c9
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = B4
	Fn2464(m, b+9552, b+5248, b+5232, b+5216)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = B5
	if 1 < uint64(db+-1) {
		goto e8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	kE = float64(0)
	if base.F64_gt(kD, kE)|base.F64_lt(kD, kE) == 1 {
		goto bb
	}
	z = k
	goto i
co:
	if is == 0 {
		z = k
		goto i
	}
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = BU
	p3 = Fn3680(m, b+5280)
	a = m.M
	if p3 == 0 {
		z = k
		goto i
	}
	goto B
bb:
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cm == 72 {
		goto e9
	}
	if cm != 7 {
		goto fa
	}
	Kr = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ci != base.I32_trunc_sat_f64_u(Kr) {
		goto t
	}
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+6)))
	if bz != p7 {
		goto t
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	Ks = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if p8 != base.I32_trunc_sat_f64_u(Ks) {
		goto t
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if p9 != qa {
		goto t
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if qb&1 != 0 {
		goto t
	}
	B8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = B9
	qc = m.G0
	t = qc - 48
	m.G0 = t
	eA = *(*int32)(unsafe.Add(a, _consts[41]))
	Kt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	eB = eA + base.I32_trunc_sat_f64_u(Kt)
	qd = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cn = eA + qd
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(eB)+6)))
	if qe != 0 {
		goto fb
	}
	eC = cn + aj*20
	kF = *(*float64)(unsafe.Add(a, uint32(eC)+8))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(eC)+17)))
	if bb != 58 {
		goto fc
	}
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bb
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = kF
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = bb
	it = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = it
	*(*int64)(unsafe.Add(a, uint32(t))) = it
	Fn3784(m, t+32, t)
	a = m.M
	Ca = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Cb
bc:
	m.G0 = t + 48
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ce
fd:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dc
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = CH
	if dc == 0 {
		z = k
		goto i
	}
	if dc != 7 {
		goto fe
	}
	Kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.I32_trunc_sat_f64_u(Kw) == 0 {
		z = k
		goto i
	}
fe:
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = CJ
	qm = Fn3786(m, b+5056, 3152, 5)
	a = m.M
	if qm != 0 {
		goto ff
	}
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = CL
	qn = Fn3786(m, b+5040, 102256, 12)
	a = m.M
	if qn != 0 {
		goto fg
	}
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = CN
	qo = Fn3786(m, b+5024, 121432, 8)
	a = m.M
	if qo == 0 {
		goto fh
	}
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = CP
fh:
	if k == 6 {
		goto fi
	}
	qp = 0
	eG = Fn3674(m, qp, 6)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, _consts[41]))
	eH = eG + qq
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(eH))) = pU + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(eG)
fi:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = R
	ix = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = R
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = CR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = R
	CS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = C1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = R
	Fn1323(m, b+9552, b+5008, l1, b+4992, b+4976, b+4960, b+4944, b+4928, b+4912, b+4896, b+4880)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	z = 6
	goto i
e8:
	if db == 0 {
		z = k
		goto i
	}
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = B7
	p6 = Fn3680(m, b+5200)
	a = m.M
	if p6 == 0 {
		z = k
		goto i
	}
	goto bb
L:
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = CG
	goto fd
M:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iv
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Cz
	if base.I32_wrap_i64(iv) != 0 {
		goto fj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = base.F64_convert_i32_u(eF)
	iw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = iw
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = CA
	Fn2157(m, b+9552, b+5152, aw)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = CC
fj:
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = CE
	goto L
aD:
	iu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = iu
	goto M
t:
	Ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = Cw
	Fn2471(m, b+9552, b+5120, b+5104)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Cy
	goto L
fa:
	if cm&-129 != 67 {
		goto t
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if Cm != 1 {
		goto t
	}
	Cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = Cq
	Fn1679(m, b+9552, b+5088, b+5072)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Cs
	goto L
e9:
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if Cf != 1 {
		goto t
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_gt(bj, float64(-1)) == 0 {
		goto bd
	}
	if base.F64_lt(bj, float64(4.294967296e+09)) == 0 {
		goto bd
	}
	aw = base.I32_trunc_sat_f64_u(bj)
fk:
	if 2147483646 < uint32(aw) {
		goto be
	}
	if base.F64_ne(bj, base.F64_convert_i32_u(aw)) != 0 {
		goto be
	}
	Kv = *(*float64)(unsafe.Add(a, uint32(l4)))
	eF = base.I32_trunc_sat_f64_u(Kv)
	co = c + eF
	qf = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(qf) <= uint32(aw) {
		goto aD
	}
	qg = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if uint32(qg) <= uint32(aw) {
		goto aD
	}
	qh = *(*int32)(unsafe.Add(a, uint32(co)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c+qh+aw<<3)))
	if aK == 0 {
		goto aD
	}
	if 18444492273895866367 < uint64(aK) {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aK
	goto M
fb:
	eD = aj << 3
	Cc = int64(*(*uint8)(unsafe.Add(a, uint32(cn+aj+eD&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Cc
	Ku = *(*float64)(unsafe.Add(a, uint32(cn+eD+aj&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Ku
	goto bc
fc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kF
	goto bc
bd:
	if base.F64_gt(bj, float64(0)) != 0 {
		goto fm
	}
	eE = 0
fn:
	aw = eE
	goto fk
fm:
	eE = -1
	goto fn
be:
	Cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Cj
	Fn2471(m, b+9552, b+5184, b+5168)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Cl
	goto L
fl:
	if aK&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto M
fg:
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = C5
	z = k
	goto i
ff:
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = C3
	z = k
	goto i
cp:
	if base.B2i32(iy == 0) != 0 {
		cp = 0
		goto aO
	}
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = Dh
	qt = Fn3680(m, b+4832)
	a = m.M
	cp = qt
	goto aO
cq:
	Fn3694(m, 42, 85048)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if iC != 0 {
		goto fo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 0
	goto c
cs:
	if base.B2i32(iA == 0) != 0 {
		cq = 0
		goto aQ
	}
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = Dn
	qw = Fn3680(m, b+4784)
	a = m.M
	cq = qw
	goto aQ
fo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	Ky = *(*float64)(unsafe.Add(a, uint32(l4)))
	eJ = base.B2i32(iC != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Ky) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(eJ)
	if eJ != 1 {
		goto c
	}
	Dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Du
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(iD+-1) {
		goto fp
	}
	kK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	kL = float64(0)
	cr = base.F64_gt(kK, kL) | base.F64_lt(kK, kL)
bf:
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_s(cr)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = bP
	iE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = iE
	Dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = Dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = Dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = Dx
	DA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	DB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = DB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = DA
	Fn466(m, b+9552, l1, b+4688, b+4672, b+4656, b+4640)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = DD
	goto c
fp:
	if base.B2i32(iD == 0) != 0 {
		cr = 0
		goto bf
	}
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = Dw
	qy = Fn3680(m, b+4704)
	a = m.M
	cr = qy
	goto bf
b8:
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	qM = 0
	qN = *(*int32)(unsafe.Add(a, _consts[41]))
	qO = *(*int32)(unsafe.Add(a, _consts[44]))
	qP = *(*int32)(unsafe.Add(a, uint32(qN+qO+bA*24)+8))
	eN = qP + 8
	eO = 0
	cs = a1
	bC = bA
	ct = qL
	goto b9
ca:
	cu = c + eO
	eP = c + cs
	qR = 0
	qS = *(*int32)(unsafe.Add(a, _consts[50]))
	kN = float64(0)
	ak = eN + c + 9
	al = qR
	cv = c
	l = 0
	A = kN
	B = kN
fq:
	if bC != 65536 {
		goto fr
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(qT) <= uint32(al) {
		goto aE
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if uint32(qU) <= uint32(al) {
		goto aE
	}
	qV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(cv+qV)))
	if aL == 0 {
		goto aE
	}
	if 18444492273895866367 < uint64(aL) {
		goto fs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aL
aF:
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = DO
ft:
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(eP)+6)))
	if bC == qY {
		goto N
	}
	if iM != 7 {
		goto fu
	}
	qZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if qZ == qQ {
		goto N
	}
fu:
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = DS
	Fn1877(m, b+9008, b+1904, b+1888)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	if 1 < uint64(iP+-1) {
		goto fv
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	kP = float64(0)
	if base.F64_gt(kO, kP)|base.F64_lt(kO, kP) == 1 {
		goto N
	}
	n = l
	o = A
	p = B
j:
	e3 = al + 1
	if ct != e3 {
		ak = ak + 12
		al = e3
		cv = cv + 8
		l = n
		A = o
		B = p
		goto fq
	}
	de = n
	bT = o
	kT = p
	goto cb
aE:
	iO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = iO
	goto aF
fr:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(ak+-1))))
	if qW&4 == 0 {
		n = l
		o = A
		p = B
		goto j
	}
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if iN == 5 {
		n = l
		o = A
		p = B
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iN
	qX = *(*int32)(unsafe.Add(a, uint32(ak+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(qX)
	goto ft
fs:
	if aL&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto aF
N:
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = DX
	DY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = D0
	Fn3806(m, b+9696, b+1856, 84000, 1681568)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iQ
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = D3
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D4
	Fn2464(m, b+9744, b+1840, b+1824, b+1808)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if 1 < uint64(iS+-1) {
		goto fw
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	kR = float64(0)
	if base.F64_gt(kQ, kR)|base.F64_lt(kQ, kR) == 1 {
		goto bg
	}
	n = l
	o = A
	p = B
	goto j
fv:
	if iP == 0 {
		n = l
		o = A
		p = B
		goto j
	}
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = DU
	q1 = Fn3680(m, b+1872)
	a = m.M
	if q1 == 0 {
		n = l
		o = A
		p = B
		goto j
	}
	goto N
bg:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cw == 72 {
		goto fx
	}
	if cw != 7 {
		goto fy
	}
	KB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cs != base.I32_trunc_sat_f64_u(KB) {
		goto u
	}
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(eP)+6)))
	if bC != q5 {
		goto u
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(ak+-5)))
	KC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if q6 != base.I32_trunc_sat_f64_u(KC) {
		goto u
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if q7 != q8 {
		goto u
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+-1))))
	if q9&1 != 0 {
		goto u
	}
	D7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = D7
	D8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = D8
	ra = m.G0
	u = ra - 48
	m.G0 = u
	eQ = *(*int32)(unsafe.Add(a, _consts[41]))
	KD = *(*float64)(unsafe.Add(a, uint32(b+1728)))
	eR = eQ + base.I32_trunc_sat_f64_u(KD)
	rb = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cx = eQ + rb
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(eR)+6)))
	if rc != 0 {
		goto fz
	}
	eS = cx + al*20
	kS = *(*float64)(unsafe.Add(a, uint32(eS)+8))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(eS)+17)))
	if bc != 58 {
		goto fA
	}
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bc
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = kS
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = bc
	iT = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = iT
	*(*int64)(unsafe.Add(a, uint32(u))) = iT
	Fn3784(m, u+32, u)
	a = m.M
	D9 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ea
bh:
	m.G0 = u + 48
fB:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ED
	if dd == 0 {
		n = l
		o = A
		p = B
		goto j
	}
	if dd != 7 {
		goto fC
	}
	KG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(KG) == 0 {
		n = l
		o = A
		p = B
		goto j
	}
fC:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if a2|128 != 195 {
		goto p
	}
	KH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	Z = c + base.I32_trunc_sat_f64_u(KH)
	rl = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch rl + -3 {
	case 0:
		goto fD
	default:
	case 3:
		goto fE
	case 5:
		goto fF
	case 20:
		goto fG
	}
p:
	if l == 6 {
		goto fH
	}
	rC = 0
	e1 = Fn3674(m, rC, 6)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, _consts[41]))
	e2 = e1 + rD
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e2))) = qS + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(e1)
fH:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = S
	jb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = S
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = EX
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	EY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E4
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = E7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	Fn1323(m, b+9552, b+1376, l1, b+1360, b+1344, b+1328, b+1312, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	n = 6
	o = A
	p = B
	goto j
fw:
	if iS == 0 {
		n = l
		o = A
		p = B
		goto j
	}
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = D6
	q4 = Fn3680(m, b+1792)
	a = m.M
	if q4 == 0 {
		n = l
		o = A
		p = B
		goto j
	}
	goto bg
O:
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = EC
	goto fB
u:
	Ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Ey
	Fn2471(m, b+9552, b+1712, b+1696)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = EA
	goto O
fy:
	if cw&-129 != 67 {
		goto u
	}
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Eo != 1 {
		goto u
	}
	Ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Es
	Fn1679(m, b+9552, b+1680, b+1664)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Eu
	goto O
fx:
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Ec != 1 {
		goto u
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_gt(bk, float64(-1)) == 0 {
		goto bi
	}
	if base.F64_lt(bk, float64(4.294967296e+09)) == 0 {
		goto bi
	}
	ax = base.I32_trunc_sat_f64_u(bk)
fI:
	if 2147483646 < uint32(ax) {
		goto bj
	}
	if base.F64_ne(bk, base.F64_convert_i32_u(ax)) != 0 {
		goto bj
	}
	KF = *(*float64)(unsafe.Add(a, uint32(l4)))
	eV = base.I32_trunc_sat_f64_u(KF)
	eW = *(*int32)(unsafe.Add(a, _consts[41]))
	cy = eW + eV
	rd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(rd) <= uint32(ax) {
		goto fJ
	}
	re = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if uint32(ax) < uint32(re) {
		goto fK
	}
fJ:
	iU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iU
P:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if rg != 0 {
		goto fL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = base.F64_convert_i32_u(eV)
	iW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iW
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Ed
	Fn2157(m, b+9552, b+1744, ax)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ef
fL:
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Eh
	goto O
fz:
	eT = al << 3
	Eb = int64(*(*uint8)(unsafe.Add(a, uint32(cx+al+eT&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Eb
	KE = *(*float64)(unsafe.Add(a, uint32(cx+eT+al&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = KE
	goto bh
fA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kS
	goto bh
bi:
	if base.F64_gt(bk, float64(0)) != 0 {
		goto fM
	}
	eU = 0
fN:
	ax = eU
	goto fI
fM:
	eU = -1
	goto fN
bj:
	Ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = El
	Fn2471(m, b+9552, b+1776, b+1760)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Em
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = En
	goto O
fK:
	rf = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(eW+rf+ax<<3)))
	if aM == 0 {
		iV = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iV
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iV
		goto P
	}
	if !(18444492273895866367 < uint64(aM)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aM
		goto P
	}
	if aM&4398046511104 != 0 {
		Fn3675(m, b+9680, aM)
		a = m.M
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto P
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz < 6 {
		goto aG
	}
	KI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(cz == 7)&base.B2i32(base.I32_trunc_sat_f64_u(KI) == 0) != 0 {
		goto aG
	}
	if cz|128 == 195 {
		goto aG
	}
	i5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = i5
	i6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = i6
	EM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	EN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = EN
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = EM
	Fn1765(m, b+9552, b+1584, b+1568)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = EP
fO:
	i7 = 4685000354255863808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = i7
	i8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = i8
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ET
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i8
	Fn1710(m, b+9552, b+1552, b+1536)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ja
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = G
	Fn1509(m, b+8880, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = EV
	Fn3692(m, b+1456)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	if a2 != 195 {
		goto fP
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	e0 = rv
fQ:
	if e0 != 100 {
		goto p
	}
	i3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = i3
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = EL
	i4 = 4683030029418889216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
	rx = Fn3787(m, b+1648, b+1632)
	a = m.M
	if rx == 0 {
		goto p
	}
	goto bk
fF:
	if a2 != 195 {
		goto fR
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	eZ = rs
fS:
	if eZ != 99 {
		goto p
	}
	i1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = i1
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = EJ
	i2 = 4680971193895878656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i1
	ru = Fn3787(m, b+1616, b+1600)
	a = m.M
	if ru != 0 {
		goto bk
	}
	goto p
fE:
	if a2 != 195 {
		goto fT
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	eY = rp
fU:
	if eY != 115 {
		goto p
	}
	iZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = iZ
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = EH
	i0 = 4683113042546786304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iZ
	rr = Fn3787(m, b+1440, b+1424)
	a = m.M
	if rr == 0 {
		goto p
	}
	n = l
	o = float64(1)
	p = B
	goto j
fD:
	if a2 != 195 {
		goto fV
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	eX = rm
fW:
	if eX != 115 {
		goto p
	}
	iX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = iX
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = EF
	iY = 4683110293767716864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iX
	ro = Fn3787(m, b+1408, b+1392)
	a = m.M
	if ro == 0 {
		goto p
	}
	n = l
	o = A
	p = float64(1)
	goto j
fV:
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	eX = rn
	goto fW
fT:
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	eY = rq
	goto fU
fR:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	eZ = rt
	goto fS
fP:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	e0 = rw
	goto fQ
aG:
	EQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ER
	goto fO
cc:
	E8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Fd
	Fn3806(m, b+9552, b+1232, 121896, 1261520)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Ff
	jd = 6
	if de == jd {
		goto fX
	}
	rG = 0
	rH = *(*int32)(unsafe.Add(a, _consts[50]))
	e4 = Fn3674(m, rG, 6)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, _consts[41]))
	e5 = e4 + rI
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e5))) = rH + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(e4)
fX:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = T
	je = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = je
	jf = 4683113042546786304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = jf
	jg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Fh
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	Fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Fl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jf
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Fo
	Fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Fp
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	Fn1323(m, b+9552, b+1216, l1, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	jh = jd
	goto cd
aN:
	Fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Fu
	Fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Fx
	Fn3806(m, b+9552, b+1056, 121856, 1261592)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Fz
	if jh == 6 {
		goto fY
	}
	rM = 0
	rN = *(*int32)(unsafe.Add(a, _consts[50]))
	e6 = Fn3674(m, rM, 6)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, _consts[41]))
	e7 = e6 + rO
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e7))) = rN + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(e6)
fY:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = U
	jj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = jj
	jk = 4683110293767716864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = jk
	jl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = FB
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	FC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = FF
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jk
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = FJ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	Fn1323(m, b+9552, b+1040, l1, b+1024, b+1008, b+992, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto c
ce:
	if ji == 0 {
		goto c
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Fr
	rK = Fn3680(m, b+1072)
	a = m.M
	if rK == 0 {
		goto c
	}
	goto aN
bY:
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	r2 = 0
	r3 = *(*int32)(unsafe.Add(a, _consts[41]))
	r4 = *(*int32)(unsafe.Add(a, _consts[44]))
	r5 = *(*int32)(unsafe.Add(a, uint32(r3+r4+bD*24)+8))
	fb = r5 + 8
	fc = 0
	cA = a3
	bF = bD
	cB = r1
	goto bZ
ae:
	jv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jv
	goto af
b1:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(am+-1))))
	if sc&4 == 0 {
		K = H
		goto m
	}
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ju == 5 {
		K = H
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ju
	sd = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(sd)
	goto b3
b2:
	if aN&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto af
A:
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = F5
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = F6
	F7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Ga
	Fn3806(m, b+9568, b+2560, 84000, 1682144)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Gb
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Gd
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Gg
	Fn2464(m, b+9552, b+2544, b+2528, b+2512)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = df
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Gh
	if 1 < uint64(df+-1) {
		goto fZ
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	k0 = float64(0)
	if base.F64_gt(kZ, k0)|base.F64_lt(kZ, k0) == 1 {
		goto bl
	}
	K = H
	goto m
b5:
	if jw == 0 {
		K = H
		goto m
	}
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = F4
	sh = Fn3680(m, b+2576)
	a = m.M
	if sh == 0 {
		K = H
		goto m
	}
	goto A
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cE == 72 {
		goto f0
	}
	if cE != 7 {
		goto f1
	}
	KL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cA != base.I32_trunc_sat_f64_u(KL) {
		goto v
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+6)))
	if bF != sl {
		goto v
	}
	sm = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	KM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if sm != base.I32_trunc_sat_f64_u(KM) {
		goto v
	}
	sn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if sn != so {
		goto v
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(am+-1))))
	if sp&1 != 0 {
		goto v
	}
	Gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Gl
	sq = m.G0
	v = sq - 48
	m.G0 = v
	fe = *(*int32)(unsafe.Add(a, _consts[41]))
	KN = *(*float64)(unsafe.Add(a, uint32(b+2432)))
	ff = fe + base.I32_trunc_sat_f64_u(KN)
	sr = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cF = fe + sr
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(ff)+6)))
	if ss != 0 {
		goto f2
	}
	fg = cF + an*20
	k1 = *(*float64)(unsafe.Add(a, uint32(fg)+8))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(fg)+17)))
	if bd != 58 {
		goto f3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bd
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = k1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = bd
	jx = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = jx
	*(*int64)(unsafe.Add(a, uint32(v))) = jx
	Fn3784(m, v+32, v)
	a = m.M
	Gm = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Gn
bm:
	m.G0 = v + 48
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Gq
f4:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dg
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = GT
	if dg == 0 {
		K = H
		goto m
	}
	if dg != 7 {
		goto f5
	}
	KQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_trunc_sat_f64_u(KQ) == 0 {
		K = H
		goto m
	}
f5:
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = GU
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = GV
	sA = Fn3786(m, b+2352, 90728, 8)
	a = m.M
	if sA != 0 {
		goto f6
	}
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = GX
	sB = Fn3786(m, b+2336, 120688, 23)
	a = m.M
	if sB == 0 {
		goto f7
	}
f6:
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cH < 6 {
		goto aH
	}
	KR = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(cH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(KR) == 0) != 0 {
		goto aH
	}
	if cH|128 == 195 {
		goto aH
	}
	jB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = jB
	jC = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = jC
	GY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	GZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = GZ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = GY
	Fn1765(m, b+9552, b+2320, b+2304)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = G2
f8:
	jD = 4685000354255863808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = jD
	jE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = jE
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = G5
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = G6
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jE
	Fn1710(m, b+9552, b+2288, b+2272)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jG
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = I
	Fn1509(m, b+7552, b+2256, b+2240, b+2224, b+2208)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = G8
	Fn3692(m, b+2192)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	if df == 0 {
		K = H
		goto m
	}
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Gj
	sk = Fn3680(m, b+2496)
	a = m.M
	if sk == 0 {
		K = H
		goto m
	}
	goto bl
Q:
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = GR
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = GS
	goto f4
R:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jz
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = GL
	if base.I32_wrap_i64(jz) != 0 {
		goto f9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = base.F64_convert_i32_u(fj)
	jA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jA
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = GM
	Fn2157(m, b+9552, b+2448, ay)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = GN
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = GO
f9:
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = GQ
	goto Q
aI:
	jy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jy
	goto R
v:
	GF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = GF
	GG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = GH
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = GI
	Fn2471(m, b+9552, b+2416, b+2400)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = GK
	goto Q
f1:
	if cE&-129 != 67 {
		goto v
	}
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if Gy != 1 {
		goto v
	}
	Gz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Gz
	GA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = GC
	Fn1679(m, b+9552, b+2384, b+2368)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = GD
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = GE
	goto Q
f0:
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if Gr != 1 {
		goto v
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.F64_gt(bl, float64(-1)) == 0 {
		goto bn
	}
	if base.F64_lt(bl, float64(4.294967296e+09)) == 0 {
		goto bn
	}
	ay = base.I32_trunc_sat_f64_u(bl)
ga:
	if 2147483646 < uint32(ay) {
		goto bo
	}
	if base.F64_ne(bl, base.F64_convert_i32_u(ay)) != 0 {
		goto bo
	}
	KP = *(*float64)(unsafe.Add(a, uint32(l4)))
	fj = base.I32_trunc_sat_f64_u(KP)
	cG = c + fj
	st = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(st) <= uint32(ay) {
		goto aI
	}
	su = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if uint32(su) <= uint32(ay) {
		goto aI
	}
	sv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(c+sv+ay<<3)))
	if aO == 0 {
		goto aI
	}
	if 18444492273895866367 < uint64(aO) {
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aO
	goto R
f2:
	fh = an << 3
	Go = int64(*(*uint8)(unsafe.Add(a, uint32(cF+an+fh&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Go
	KO = *(*float64)(unsafe.Add(a, uint32(cF+fh+an&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = KO
	goto bm
f3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = k1
	goto bm
bn:
	if base.F64_gt(bl, float64(0)) != 0 {
		goto gc
	}
	fi = 0
gd:
	ay = fi
	goto ga
gc:
	fi = -1
	goto gd
bo:
	Gs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Gv
	Fn2471(m, b+9552, b+2480, b+2464)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Gx
	goto Q
gb:
	if aO&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto R
f7:
	if H == 6 {
		goto ge
	}
	sG = 0
	fk = Fn3674(m, sG, 6)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, _consts[41]))
	fl = fk + sH
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(fl))) = r8 + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(fk)
ge:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = V
	jH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = V
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Ha
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = V
	Hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Hd
	He = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Hf
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Hh
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Hj
	Hk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Hk
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = V
	Fn1323(m, b+9552, b+2176, l1, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080, b+2064, b+2048)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	K = 6
	goto m
aH:
	G3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = G4
	goto f8
bF:
	if jM == 0 {
		sM = *(*int32)(unsafe.Add(a, _consts[41]))
		C = sM
		goto g
	}
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Hs
	sN = 0
	fo = *(*int32)(unsafe.Add(a, _consts[41]))
	sO = Fn3680(m, b+816)
	a = m.M
	if sO == sN {
		C = fo
		goto g
	}
	aa = fo
	goto bG
bH:
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	sY = 0
	sZ = *(*int32)(unsafe.Add(a, _consts[41]))
	s0 = *(*int32)(unsafe.Add(a, _consts[44]))
	s1 = *(*int32)(unsafe.Add(a, uint32(sZ+s0+bG*24)+8))
	fs = s1 + 8
	ft = 0
	cI = a4
	bI = bG
	cJ = sX
	goto bI
Y:
	jQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jQ
	goto Z
bK:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
	if s6&4 == 0 {
		goto n
	}
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if jP == 5 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jP
	s7 = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(s7)
	goto bM
bL:
	if aP&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto Z
y:
	HI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = HI
	HJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = HJ
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	HK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = HL
	Fn3806(m, b+9552, b+720, 84000, 1682216)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jS
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = HM
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = HO
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = HP
	Fn2464(m, b+9552, b+704, b+688, b+672)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bQ
	if 1 < uint64(bQ+-1) {
		goto gf
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	k6 = float64(0)
	if base.F64_gt(k5, k6)|base.F64_lt(k5, k6) == 1 {
		goto bp
	}
	goto n
bO:
	if jR == 0 {
		goto n
	}
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = HH
	tb = Fn3680(m, b+736)
	a = m.M
	if tb == 0 {
		goto n
	}
	goto y
bp:
	cM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cM == 72 {
		goto gg
	}
	if cM != 7 {
		goto gh
	}
	KU = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cI != base.I32_trunc_sat_f64_u(KU) {
		goto w
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(fu)+6)))
	if bI != tf {
		goto w
	}
	tg = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	if tg != base.I32_trunc_sat_f64_u(aV) {
		goto w
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if base.I32_wrap_i64(dh) != th {
		goto w
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
	if ti&1 != 0 {
		goto w
	}
	HS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = HT
	tj = m.G0
	w = tj - 48
	m.G0 = w
	fv = *(*int32)(unsafe.Add(a, _consts[41]))
	KV = *(*float64)(unsafe.Add(a, uint32(b+592)))
	fw = fv + base.I32_trunc_sat_f64_u(KV)
	tk = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cN = fv + tk
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(fw)+6)))
	if tl != 0 {
		goto gi
	}
	fx = cN + ap*20
	k7 = *(*float64)(unsafe.Add(a, uint32(fx)+8))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(fx)+17)))
	if be != 58 {
		goto gj
	}
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = be
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = k7
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = be
	jV = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = jV
	*(*int64)(unsafe.Add(a, uint32(w))) = jV
	Fn3784(m, w+32, w)
	a = m.M
	HU = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = HV
bq:
	m.G0 = w + 48
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = HX
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = HY
gk:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jZ
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Ip
	if base.I32_wrap_i64(jZ) == 0 {
		goto gl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4607182418800017408
gm:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = bR
	Iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Is
	It = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = IF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	Fn54(m, b+9680, l1, b+512, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	goto n
gf:
	if bQ == 0 {
		goto n
	}
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = HR
	te = Fn3680(m, b+656)
	a = m.M
	if te == 0 {
		goto n
	}
	goto bp
S:
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = In
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Io
	goto gk
T:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jX
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ih
	if base.I32_wrap_i64(jX) != 0 {
		goto gn
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = base.F64_convert_i32_u(fA)
	jY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jY
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Ii
	Fn2157(m, b+9552, b+608, az)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ik
gn:
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Im
	goto S
aJ:
	jW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jW
	goto T
w:
	Ib = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Ie
	Fn2471(m, b+9552, b+576, b+560)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ig
	goto S
gh:
	if cM&-129 != 67 {
		goto w
	}
	if dh != 1 {
		goto w
	}
	H5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H8
	Fn1679(m, b+9552, b+544, b+528)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ia
	goto S
gg:
	if dh != 1 {
		goto w
	}
	if base.F64_gt(aV, float64(-1)) == 0 {
		goto br
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) == 0 {
		goto br
	}
	az = base.I32_trunc_sat_f64_u(aV)
gp:
	if 2147483646 < uint32(az) {
		goto bs
	}
	if base.F64_ne(aV, base.F64_convert_i32_u(az)) != 0 {
		goto bs
	}
	KX = *(*float64)(unsafe.Add(a, uint32(l4)))
	fA = base.I32_trunc_sat_f64_u(KX)
	cO = aa + fA
	tm = *(*int32)(unsafe.Add(a, uint32(cO)))
	if uint32(tm) <= uint32(az) {
		goto aJ
	}
	tn = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if uint32(tn) <= uint32(az) {
		goto aJ
	}
	to = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(aa+to+az<<3)))
	if aQ == 0 {
		goto aJ
	}
	if 18444492273895866367 < uint64(aQ) {
		goto gq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aQ
	goto T
gi:
	fy = ap << 3
	HW = int64(*(*uint8)(unsafe.Add(a, uint32(cN+ap+fy&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = HW
	KW = *(*float64)(unsafe.Add(a, uint32(cN+fy+ap&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = KW
	goto bq
gj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = k7
	goto bq
br:
	if base.F64_gt(aV, float64(0)) != 0 {
		goto gr
	}
	fz = 0
gs:
	az = fz
	goto gp
gr:
	fz = -1
	goto gs
bs:
	HZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = HZ
	H0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H2
	Fn2471(m, b+9552, b+640, b+624)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H4
	goto S
gq:
	if aQ&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aQ)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto T
gl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	KY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	fB = base.I32_trunc_sat_f64_u(KY)
	if fB != 0 {
		goto gt
	}
	k8 = float64(0)
gu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = k8
	if fB == 0 {
		goto n
	}
	goto gm
gt:
	k8 = float64(1)
	goto gu
bP:
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	tD = 0
	tE = *(*int32)(unsafe.Add(a, _consts[41]))
	tF = *(*int32)(unsafe.Add(a, _consts[44]))
	tG = *(*int32)(unsafe.Add(a, uint32(tE+tF+bJ*24)+8))
	fF = tG + 8
	cP = a5
	bL = bJ
	cQ = tC
	la = dl
	goto bQ
ab:
	j3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j3
	goto ac
bS:
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	if tN&4 == 0 {
		L = J
		goto l
	}
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if j2 == 5 {
		L = J
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j2
	tO = *(*int32)(unsafe.Add(a, uint32(aq+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(tO)
	goto bU
bT:
	if aR&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto ac
z:
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I0
	Fn3806(m, b+9552, b+336, 84000, 1682360)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j5
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I2
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I4
	Fn2464(m, b+9552, b+320, b+304, b+288)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bS
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bS
	if 1 < uint64(bS+-1) {
		goto gv
	}
	ld = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	le = float64(0)
	if base.F64_gt(ld, le)|base.F64_lt(ld, le) == 1 {
		goto bt
	}
	L = J
	goto l
bW:
	if j4 == 0 {
		L = J
		goto l
	}
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = IU
	tS = Fn3680(m, b+352)
	a = m.M
	if tS == 0 {
		L = J
		goto l
	}
	goto z
bt:
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cT == 72 {
		goto gw
	}
	if cT != 7 {
		goto gx
	}
	K0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cP != base.I32_trunc_sat_f64_u(K0) {
		goto x
	}
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(fG)+6)))
	if bL != tW {
		goto x
	}
	tX = *(*int32)(unsafe.Add(a, uint32(aq+-5)))
	K1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if tX != base.I32_trunc_sat_f64_u(K1) {
		goto x
	}
	tY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if tY != tZ {
		goto x
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	if t0&1 != 0 {
		goto x
	}
	I7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I8
	t1 = m.G0
	x = t1 - 48
	m.G0 = x
	fH = *(*int32)(unsafe.Add(a, _consts[41]))
	K2 = *(*float64)(unsafe.Add(a, uint32(b+208)))
	fI = fH + base.I32_trunc_sat_f64_u(K2)
	t2 = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	cU = fH + t2
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(fI)+6)))
	if t3 != 0 {
		goto gy
	}
	fJ = cU + ar*20
	lf = *(*float64)(unsafe.Add(a, uint32(fJ)+8))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(fJ)+17)))
	if bf != 58 {
		goto gz
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bf
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = lf
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bf
	j8 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = j8
	*(*int64)(unsafe.Add(a, uint32(x))) = j8
	Fn3784(m, x+32, x)
	a = m.M
	I9 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Ja
bu:
	m.G0 = x + 48
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Jd
gA:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = di
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = JG
	if di != 0 {
		goto gB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 0
	L = J
	goto l
gv:
	if bS == 0 {
		L = J
		goto l
	}
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I6
	tV = Fn3680(m, b+272)
	a = m.M
	if tV == 0 {
		L = J
		goto l
	}
	goto bt
U:
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JF
	goto gA
V:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ka
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Jy
	if base.I32_wrap_i64(ka) != 0 {
		goto gC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = base.F64_convert_i32_u(fM)
	kb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kb
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Jz
	Fn2157(m, b+9552, b+224, aA)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	JA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = JB
gC:
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = JD
	goto U
aK:
	j9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j9
	goto V
x:
	Js = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Jt
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Jv
	Fn2471(m, b+9552, b+192, b+176)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	Jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Jx
	goto U
gx:
	if cT&-129 != 67 {
		goto x
	}
	Jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if Jl != 1 {
		goto x
	}
	Jm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Jn
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Jp
	Fn1679(m, b+9552, b+160, b+144)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Jr
	goto U
gw:
	Je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if Je != 1 {
		goto x
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.F64_gt(bm, float64(-1)) == 0 {
		goto bv
	}
	if base.F64_lt(bm, float64(4.294967296e+09)) == 0 {
		goto bv
	}
	aA = base.I32_trunc_sat_f64_u(bm)
gD:
	if 2147483646 < uint32(aA) {
		goto bw
	}
	if base.F64_ne(bm, base.F64_convert_i32_u(aA)) != 0 {
		goto bw
	}
	K4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	fM = base.I32_trunc_sat_f64_u(K4)
	cV = N + fM
	t4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if uint32(t4) <= uint32(aA) {
		goto aK
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if uint32(t5) <= uint32(aA) {
		goto aK
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(N+t6+aA<<3)))
	if aS == 0 {
		goto aK
	}
	if 18444492273895866367 < uint64(aS) {
		goto gE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aS
	goto V
gy:
	fK = ar << 3
	Jb = int64(*(*uint8)(unsafe.Add(a, uint32(cU+ar+fK&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Jb
	K3 = *(*float64)(unsafe.Add(a, uint32(cU+fK+ar&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K3
	goto bu
gz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lf
	goto bu
bv:
	if base.F64_gt(bm, float64(0)) != 0 {
		goto gF
	}
	fL = 0
gG:
	aA = fL
	goto gD
gF:
	fL = -1
	goto gG
bw:
	Jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Jg
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ji
	Fn2471(m, b+9552, b+256, b+240)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Jk
	goto U
gE:
	if aS&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aS)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto V
gB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	K5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	fN = base.B2i32(di != 7) | base.B2i32(base.I32_trunc_sat_f64_u(K5) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(fN)
	if fN != 1 {
		L = J
		goto l
	}
	if J == 6 {
		goto gH
	}
	ub = 0
	fO = Fn3674(m, ub, 6)
	a = m.M
	uc = *(*int32)(unsafe.Add(a, _consts[41]))
	fP = fO + uc
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(fP))) = tJ + 942
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(fO)
gH:
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = JI
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = W
	kc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	JJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = JK
	JL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = JM
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = JS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kc
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn1323(m, b+9552, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = JT
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = JU
	L = 6
	goto l
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, hF, cZ, eB, ag, j, bX, G, b, hG, eC, c, d, e, f, H int32
	var I, ai, bY, bZ, b0, b1, b2, b3, b4, eD, hH, hI, hJ, D, z, c0 int32
	var N, O, P, Q, R, hK, hL, hM, hN, hO, hP, eE, aT, eF, hQ, hR int32
	var hS, ah, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, eG, eH, h8, h9, eI, c1, c2, bm, eJ, ia, ib, eK, ic, eL, id int32
	var eM, eN, X, A, Y, Z, aa, S, B, ab, eO, ie, ig, ih, ii, aj int32
	var ak, eP, eQ, eR, eS, ij, eT, eU, ik, eV, eW, il, ay, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, eX, eY int32
	var iD, eZ, e0, iE, az, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, e1, iX, iY, iZ, i0, i1, i2, al, e2 int32
	var c3, c4, e3, e4, ao, c5, ar, c6, e5, i3, i4, e6, e7, b5, b6, aw int32
	var c7, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj int32
	var jk, e8, e9, b7, b8, aI, c8, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, aU, bn, bo, bp, bq int32
	var br, bs, bt, jF, fa, aV, fb, jG, jH, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, jI, aW, aX int32
	var aY, aZ, a0, a1, a2, aA, aJ, a3, fc, bE, jJ, fd, jK, jL, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, q, r, s, h, l, n, g, i int32
	var k, o, fe, a4, ff, jM, jN, jO, jP, fg, jQ, fh, dj, fi, x, cj int32
	var fj, fk, fl, af, y, ax, ck, jR, jS, dk, cl, cm, an, jT, jU, jV int32
	var jW, jX, jY, dl, aK, a5, jZ, j0, j1, fm, j2, j3, j4, j5, a6, j6 int32
	var fn, j7, fo, j8, cn, C, j9, ka, kb, kc, kd, fp, dm, fq, a7, ke int32
	var kf, kg, ad, kh, ki, kj, kk, kl, km, kn, fr, ko, fs, kp, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, ft, dn, fu, at, fv, kz, kA, kB, kC int32
	var fw, kD, fx, kE, kF, aL, aM, do, fy, fz, fA, kG, kH, fB, fC, dp int32
	var fD, fE, kI, dq, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX int32
	var fF, J, T, ae, kY, kZ, k0, k1, k2, k3, k4, k5, k6, fG, k7, k8 int64
	var fH, fI, k9, la, lb, lc, fJ, ld, le, lf, lg, lh, fK, li, lj, lk int64
	var ll, fL, lm, ln, co, lo, lp, lq, lr, ls, fM, fN, dr, lt, lu, lv int64
	var fO, fP, lw, lx, fQ, fR, ds, ly, lz, lA, lB, fS, fT, lC, lD, dt int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, bF, lP, lQ, lR, lS int64
	var lT, du, E, F, lU, lV, lW, lX, lY, lZ, l5, dv, dw, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, aN, dx, f2, dy, f3, dz, cp, dA, cq, dB, f4 int64
	var dC, l6, l7, l8, l9, ma, mb, mc, md, me, cr, f5, dD, mf, mg, mh int64
	var mi, mj, cs, ct, mk, ml, mm, mn, mo, mp, mq, mr, ms, cu, f6, dE int64
	var mt, mu, mv, mw, cv, mx, my, mz, mA, mB, mC, mD, f7, mE, mF, mG int64
	var dF, f8, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU int64
	var mV, mW, cw, bG, f9, mX, ga, gb, gc, dG, dH, aq, dI, bH, dJ, dK int64
	var dL, dM, dN, dO, dP, mY, mZ, m0, m1, m2, m3, m4, m5, cx, dQ, cy int64
	var m6, m7, m8, m9, cz, dR, cA, na, nb, cB, nc, nd, bI, bJ, dS, gd int64
	var ge, gf, gg, ne, nf, ng, nh, ni, nj, nk, gh, nl, nm, nn, no, cC int64
	var bK, bL, a8, cD, cE, gi, np, nq, a9, ba, nr, ns, gj, gk, nt, nu int64
	var nv, nw, dT, dU, dV, t, u, nx, ny, nz, nA, nB, nC, nD, nE, gl int64
	var nF, nG, nH, gm, gn, nI, nJ, gp, dW, aO, aB, au, gq, nK, nL, nM int64
	var nN, dX, gr, gs, gt, bb, aP, aQ, gu, nO, nP, nQ, nR, nS, nT, nU int64
	var nV, nW, nX, nY, nZ, n0, n1, aR, n2, dY, gv, n3, n4, dZ, n5, n6 int64
	var n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om int64
	var cF, gw, gx, gy, aC, on, oo, op, oq, cG, cH, cI, or, os, ap, as int64
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, d0 int64
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, gz, gA int64
	var oW, oX, gB, oY, oZ, o0, gC, d1, aD, o1, o2, o3, o4, d2, d3, o5 int64
	var o6, o7, o8, o9, pa, pb, pc, pd, pe, gD, gE, pf, pg, ph, pi, pj int64
	var pk, pl, d4, pm, pn, po, pp, pq, pr, ps, pt, d5, pu, pv, pw, aE int64
	var px, py, pz, pA, pB, pC, cJ, pD, pE, pF, pG, bc, bd, be, pH, pI int64
	var pJ, gF int64
	var d6, K, U, cK, pK, L, gG, gH, gI, pL, gJ, pM, pN, pO, pP, gK float64
	var gL, gM, gN, pQ, gO, gP, gQ, gR, pR, pS, bM, pT, d7, V, W, ac float64
	var d8, gS, gT, gU, gV, gW, gX, gY, d9, ea, gZ, eb, g0, ec, g1, ed float64
	var aF, ee, g2, g3, g4, pU, aG, g5, cL, pV, cM, g6, g7, g8, pW, aH float64
	var g9, cN, pX, pY, pZ, p0, cO, bN, ha, hb, hc, p1, bO, ef, av, eg float64
	var eh, ei, cP, ej, cQ, ek, el, em, hd, bP, cR, he, en, cS, hf, bQ float64
	var cT, hg, eo, cU, cV, p2, bR, bS, bT, hh, hi, p3, ep, bU, bV, bW float64
	var bf, hj, cW, cX, cY, hk, bg, bh, bi, hl, eq, er, es, et, v, w float64
	var p, hm, p4, p5, bj, hn, eu, ho, p6, p7, ev, hp, ew, hq, hr, p8 float64
	var hs, aS, p9, ht, qa, hu, qb, ex, qc, hv, qd, bk, hw, ey, hx, hy float64
	var hz, qe, qf, qg, qh, qi, qj, bl, hA, ez, hB, hC, hD, hE, eA, qk float64
	var ql, qm float64
	_, _, _, _, _, _, _, _ = h7, h9, ia, ih, ij, i4, jD, jT
	am = 0
	fF = 0
	d6 = float64(0)
	hF = m.G0
	cZ = hF - 5440
	m.G0 = cZ
	eB = l0
	ag = l1
	j = l2
	bX = l3
	G = l4
	b = cZ
	hG = base.B2i32(33030144 <= uint32(cZ+3216))
	eC = -1
	c = am
	d = am
	e = am
	f = am
	H = am
	I = am
	J = fF
	K = d6
	T = fF
	U = d6
	ai = am
	bY = am
	bZ = am
	b0 = am
	b1 = am
	b2 = am
	b3 = am
	cK = d6
	b4 = am
	eD = am
ah:
	if eC == 1 {
		E = J
		V = K
		F = T
		W = U
		X = ai
		A = bY
		Y = bZ
		Z = b0
		aa = b1
		S = b2
		B = b3
		ac = cK
		ab = b4
		eO = eD
		goto x
	}
	if hG != 0 {
		goto y
	}
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hH-(b+3216)) < 131073 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = b4
	Fn1427(m, b+3216)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
y:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = b4
	kY = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kZ
	Fn3806(m, b+2992, b+1768, 96992, 1478672)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	pK = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = k0
	*(*float64)(unsafe.Add(a, uint32(j))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	L = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = L
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	z = D + ag
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[233]))))
	gG = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[275])))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = gG
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[67]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = base.I64_extend_i32_u(c0)
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[276]))) = uint8(c0)
	N = j + 8
	O = z + 7680
	P = z + 7672
	Q = b + 3192
	R = b + 3208
	if uint32(c0) < 3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	Fn3723(m, ag)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	k1 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k2
	Fn910(m, b+2976, ag, b+1752)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(j))) = k4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	k5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k6
	Fn1306(m, b+5272, b+1736)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	if 1 < uint64(fG+-1) {
		goto aj
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	gI = float64(0)
	if base.F64_gt(gH, gI)|base.F64_lt(gH, gI) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 0
	q = H
	r = I
	t = J
	v = K
	u = T
	w = U
	s = ai
	h = Q
	l = O
	n = P
	g = z
	i = D
	k = R
	p = L
	o = N
ak:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	fe = 2
	Fn1511(m, b+2400, fe)
	a = m.M
	nB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nC
	hm = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	a4 = i + base.I32_trunc_sat_f64_u(hm)
	p4 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(a4)+24)) = p4
	nD = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint8)(unsafe.Add(a, uint32(a4)+16)) = uint8(nD)
	p5 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(a4)+32)) = p5
	nE = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(a4)+17)) = uint8(nE)
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[733])))
	if ff != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	jM = Fn3774(m, 206408)
	a = m.M
	gl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gl
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(jM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gl
	Fn2020(m, b+2368, b+888, 1080656, b+872)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
am:
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[234]))) = hm
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[232]))) = uint8(gm)
	if uint32(base.I32_wrap_i64(gm)) < 3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	Fn3723(m, ag)
	a = m.M
an:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	jO = 2
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(jO)
	gn = *(*int64)(unsafe.Add(a, uint32(G)+8))
	jP = base.B2i32(gn == 1)
	if gn == 1 {
		fh = G
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	fg = b + 2352
	nI = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nJ
	Fn1523(m, fg, b+856)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fh = fg
ao:
	bj = *(*float64)(unsafe.Add(a, uint32(fh)))
	if base.F64_lt(base.F64_abs(bj), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	fi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
	x = f
aq:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	p6 = *(*float64)(unsafe.Add(a, uint32(G)))
	cj = jP & base.F64_eq(p6, base.F64_convert_i32_u(fi&335544064))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(cj)
	p7 = *(*float64)(unsafe.Add(a, uint32(bX)))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = p7
	gp = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[379]))) = uint8(gp)
	if uint32(base.I32_wrap_i64(gp)) < 3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	Fn3723(m, ag)
	a = m.M
ar:
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 1
	if cj != 0 {
		goto as
	}
	ev = float64(1024)
at:
	*(*float64)(unsafe.Add(a, uint32(bX))) = ev
	hp = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[379]))))
	if fj != 7 {
		goto au
	}
	if base.I32_trunc_sat_f64_u(hp) == 0 {
		fy = c
		fz = d
		fA = e
		goto av
	}
au:
	fk = *(*int32)(unsafe.Add(a, _consts[50]))
	fl = fk + 788
	dW = 0
	af = c
	y = d
	ax = e
	ew = hp
	aO = dW
	ck = fj
	aB = dW
	au = dW
B:
	*(*int64)(unsafe.Add(a, uint32(k))) = 37
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ck) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = ew
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = p
	gq = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if 1 < uint64(gq+-1) {
		goto aw
	}
	hq = *(*float64)(unsafe.Add(a, uint32(G)))
	hr = float64(0)
	if base.F64_gt(hq, hr)|base.F64_lt(hq, hr) == 1 {
		goto C
	}
	C = ax
	ap = aO
	as = aB
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	ot = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ou
	Fn3806(m, b+2160, b+568, 147936, 1487384)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ow
	ka = *(*int32)(unsafe.Add(a, uint32(k)))
	if ka != 7 {
		ad = af
		goto j
	}
	qd = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(qd) != 0 {
		ad = af
		goto j
	}
	if ck&255 != 9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	ox = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = oy
	Fn1996(m, b+2144, b+536)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oA
ay:
	oF = *(*int64)(unsafe.Add(a, uint32(h)))
	if oF != 1 {
		goto az
	}
	fp = b + 3184
aA:
	bk = *(*float64)(unsafe.Add(a, uint32(fp)))
	if base.F64_lt(base.F64_abs(bk), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	fq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
	a7 = af
aC:
	if fq&2 == 0 {
		ad = a7
		goto j
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d0
	oI = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oI
	if 1 < uint64(d0+-1) {
		goto aD
	}
	hy = *(*float64)(unsafe.Add(a, uint32(G)))
	hz = float64(0)
	if base.F64_gt(hy, hz)|base.F64_lt(hy, hz) == 1 {
		goto D
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oN = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = oO
	Fn600(m, b+2096, ag, b+472)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	aL = a7
	aM = y
	bc = ap
	bd = as
	be = au
f:
	eA = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[379]))))
	if do != 7 {
		af = aL
		y = aM
		ax = C
		ew = eA
		aO = bc
		ck = do
		aB = bd
		au = be
		goto B
	}
	if base.I32_trunc_sat_f64_u(eA) != 0 {
		af = aL
		y = aM
		ax = C
		ew = eA
		aO = bc
		ck = do
		aB = bd
		au = be
		goto B
	}
	fy = aL
	fz = aM
	fA = C
av:
	kG = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[709]))) = uint8(kG)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[711]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	Fn3723(m, ag)
	a = m.M
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = gF
	*(*int64)(unsafe.Add(a, uint32(eB))) = gF
	m.G0 = b + 5440
	return
a:
	kH = int32(m.ExcTag)
	pH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if kH == 0 {
		goto aE
	}
	m.ExcPending = 1
aF:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = et
	q = c9
	r = da
	t = dT
	v = eq
	u = dU
	w = er
	s = db
	h = dc
	l = dd
	n = de
	g = df
	i = dg
	k = dh
	p = es
	o = di
	goto ak
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = a3
	fc = 2
	Fn1511(m, b+2448, fc)
	a = m.M
	nr = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ns
	hl = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	bE = aA + base.I32_trunc_sat_f64_u(hl)
	jJ = 257
	*(*uint16)(unsafe.Add(a, uint32(bE)+16)) = uint16(jJ)
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(bE)+32)) = gj
	*(*int64)(unsafe.Add(a, uint32(bE)+24)) = gj
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[734])))
	if fd != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = a3
	jK = Fn3774(m, 206376)
	a = m.M
	gk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gk
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(jK)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = a3
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gk
	Fn2020(m, b+2416, b+920, 1080584, b+904)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
aH:
	nw = *(*int64)(unsafe.Add(a, uint32(aJ)))
	c9 = aW
	da = aX
	dT = a9
	eq = bg
	dU = ba
	er = bh
	db = aY
	dc = aZ
	dd = a0
	de = a1
	df = a2
	dg = aA
	dh = aJ
	es = bi
	di = a3
	et = hl
	dV = nw
	goto l
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ci
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nq
	jI = Fn3680(m, b+936)
	a = m.M
	if jI != 0 {
		c9 = b9
		da = ca
		dT = cD
		eq = cW
		dU = cE
		er = cX
		db = cb
		dc = cc
		dd = cd
		de = ce
		df = cf
		dg = cg
		dh = ch
		es = cY
		di = ci
		et = hk
		dV = gi
		goto l
	}
	aW = b9
	aX = ca
	a9 = cD
	bg = cW
	ba = cE
	bh = cX
	aY = cb
	aZ = cc
	a0 = cd
	a1 = ce
	a2 = cf
	aA = cg
	aJ = ch
	bi = cY
	a3 = ci
	goto m
F:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = a8
	if 1 < uint64(a8+-1) {
		goto aI
	}
	hj = float64(0)
	if base.F64_gt(bf, hj)|base.F64_lt(bf, hj) != 1 {
		aW = bu
		aX = bv
		a9 = bK
		bg = bU
		ba = bL
		bh = bV
		aY = bw
		aZ = bx
		a0 = by
		a1 = bz
		a2 = bA
		aA = bB
		aJ = bC
		bi = bW
		a3 = bD
		goto m
	}
	c9 = bu
	da = bv
	dT = bK
	eq = bU
	dU = bL
	er = bV
	db = bw
	dc = bx
	dd = by
	de = bz
	df = bA
	dg = bB
	dh = bC
	es = bW
	di = bD
	et = bf
	dV = a8
	goto l
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = el
	hh = float64(0)
	ge = 7
	if bH != 1 {
		goto aJ
	}
	if base.F64_eq(bO, float64(-1)) != 0 {
		ep = hh
		cC = ge
		goto G
	}
aJ:
	gf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gf
	gg = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gg
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nf
	jF = Fn3804(m, b+1000, b+984)
	a = m.M
	if jF != 0 {
		ep = hh
		cC = ge
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = bO
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	fa = 2
	Fn1511(m, b+2496, fa)
	a = m.M
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nj
	hi = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	aV = S + base.I32_trunc_sat_f64_u(hi)
	*(*uint8)(unsafe.Add(a, uint32(aV)+16)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(aV)+24)) = bO
	p3 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(aV)+32)) = p3
	nk = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*uint8)(unsafe.Add(a, uint32(aV)+17)) = uint8(nk)
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(fa)
	fb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[735])))
	if fb != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	jG = Fn3774(m, 206344)
	a = m.M
	gh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(jG)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gh
	Fn2020(m, b+2464, b+968, 1080512, b+952)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
aL:
	no = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	ep = hi
	cC = no
G:
	*(*int64)(unsafe.Add(a, uint32(X))) = cC
	bu = ao
	bv = ar
	bK = E
	bU = V
	bL = F
	bV = W
	bw = X
	bx = A
	by = Y
	bz = Z
	bA = aa
	bB = S
	bC = B
	bW = ac
	bD = ab
	bf = ep
	a8 = cC
	goto F
c:
	dS = 7
	*(*int64)(unsafe.Add(a, uint32(aU))) = dS
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = gd
	b9 = H
	ca = I
	cD = bI
	cW = bR
	cE = bJ
	cX = bS
	cb = aU
	cc = bn
	cd = bo
	ce = bp
	cf = bq
	cg = br
	ch = bs
	cY = bT
	ci = bt
	hk = float64(0)
	gi = dS
	goto E
x:
	if eO != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lV
	Fn3806(m, b+2704, b+1352, 96928, 1479536)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lX
	Fn3806(m, b+2688, b+1336, 96928, 1479608)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[736]))
	*(*int32)(unsafe.Add(a, _consts[736])) = ii + -1
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = l5
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = -4616189618054758400
	dw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dw
	d8 = float64(0)
	gS = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aj = H
	ak = I
	gT = gS
	fU = dw
	fV = 7
	fW = dv
	gU = float64(-1)
	gV = d8
	fX = E
	fY = F
	fZ = dw
	gW = gS
	gX = d8
	gY = d8
aN:
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ea = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	eP = base.I32_wrap_i64(f0)
	eQ = -129
	eR = 67
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	eS = base.I32_wrap_i64(f1)
	eb = gT
	dx = fU
	dy = fV
	dz = fW
	ec = gU
	ed = gV
	dA = fX
	dB = fY
	dC = fZ
	ee = gW
	gZ = eb
	aN = dx
	f2 = dy
	f3 = dz
	g0 = ec
	g1 = ed
	cp = dA
	cq = dB
	f4 = dC
	aF = ee
aO:
	ij = base.B2i32(aN != 1)
	if aN != 1 {
		goto aP
	}
	eT = base.B2i32(f1 != 1) | base.F64_ne(aF, ea)
	if eT == 0 {
		goto o
	}
	aG = base.F64_convert_i32_u(eT)
d:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aG
	g5 = float64(0)
	if base.F64_gt(aG, g5)|base.F64_lt(aG, g5) != 0 {
		cs = f3
		cM = g0
		ct = cq
		goto H
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if cr&-129 != 67 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	ay = base.I32_trunc_sat_f64_u(cL)
	im = *(*int32)(unsafe.Add(a, _consts[737]))
	if im != ay {
		goto aR
	}
	in = 0
	*(*int32)(unsafe.Add(a, _consts[738])) = in
aR:
	io = *(*int32)(unsafe.Add(a, _consts[739]))
	if io != ay {
		goto aS
	}
	ip = 0
	*(*int32)(unsafe.Add(a, _consts[740])) = ip
aS:
	iq = *(*int32)(unsafe.Add(a, _consts[741]))
	if iq != ay {
		goto aT
	}
	ir = 0
	*(*int32)(unsafe.Add(a, _consts[742])) = ir
aT:
	is = *(*int32)(unsafe.Add(a, _consts[743]))
	if is != ay {
		goto aU
	}
	it = 0
	*(*int32)(unsafe.Add(a, _consts[744])) = it
aU:
	iu = *(*int32)(unsafe.Add(a, _consts[745]))
	if iu != ay {
		goto aV
	}
	iv = 0
	*(*int32)(unsafe.Add(a, _consts[746])) = iv
aV:
	iw = *(*int32)(unsafe.Add(a, _consts[747]))
	if iw != ay {
		goto aW
	}
	ix = 0
	*(*int32)(unsafe.Add(a, _consts[748])) = ix
aW:
	iy = *(*int32)(unsafe.Add(a, _consts[749]))
	if iy != ay {
		goto aX
	}
	iz = 0
	*(*int32)(unsafe.Add(a, _consts[750])) = iz
aX:
	iA = *(*int32)(unsafe.Add(a, _consts[751]))
	if iA != ay {
		goto aY
	}
	iB = 0
	*(*int32)(unsafe.Add(a, _consts[752])) = iB
aY:
	*(*int64)(unsafe.Add(a, uint32(A))) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = cL
	dD = cq
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mi
	Fn1974(m, b+2656, b+1272, b+1256)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	pV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cs = mj
	cM = pV
	ct = dD
H:
	if aN != 1 {
		goto aZ
	}
	eX = base.B2i32(f0 != 1) | base.F64_ne(aF, d9)
	if eX == 0 {
		goto p
	}
	aH = base.F64_convert_i32_u(eX)
e:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aH
	g9 = float64(0)
	if base.F64_gt(aH, g9)|base.F64_lt(aH, g9) != 0 {
		cv = cp
		goto J
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if cu&-129 != 67 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	az = base.I32_trunc_sat_f64_u(cN)
	iF = *(*int32)(unsafe.Add(a, _consts[737]))
	if iF != az {
		goto a1
	}
	iG = 0
	*(*int32)(unsafe.Add(a, _consts[738])) = iG
a1:
	iH = *(*int32)(unsafe.Add(a, _consts[739]))
	if iH != az {
		goto a2
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[740])) = iI
a2:
	iJ = *(*int32)(unsafe.Add(a, _consts[741]))
	if iJ != az {
		goto a3
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[742])) = iK
a3:
	iL = *(*int32)(unsafe.Add(a, _consts[743]))
	if iL != az {
		goto a4
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[744])) = iM
a4:
	iN = *(*int32)(unsafe.Add(a, _consts[745]))
	if iN != az {
		goto a5
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[746])) = iO
a5:
	iP = *(*int32)(unsafe.Add(a, _consts[747]))
	if iP != az {
		goto a6
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[748])) = iQ
a6:
	iR = *(*int32)(unsafe.Add(a, _consts[749]))
	if iR != az {
		goto a7
	}
	iS = 0
	*(*int32)(unsafe.Add(a, _consts[750])) = iS
a7:
	iT = *(*int32)(unsafe.Add(a, _consts[751]))
	if iT != az {
		goto a8
	}
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[752])) = iU
a8:
	*(*int64)(unsafe.Add(a, uint32(A))) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = cN
	dE = cp
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mw
	Fn1974(m, b+3056, b+1192, b+1176)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	cv = dE
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = my
	Fn3806(m, b+2624, b+1160, 96928, 1479824)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	pX = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	e1 = base.B2i32(mz == 1) & base.F64_eq(pX, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(e1)
	if e1 != 1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mB
	Fn3806(m, b+2608, b+1144, 150840, 1479896)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mD
	iY = *(*int32)(unsafe.Add(a, uint32(A)))
	if iY != 72 {
		goto ba
	}
	f7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f7
	pY = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	iZ = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(pY))))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(iZ)
	dF = f7
bb:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if f8&4294967167 != 67 {
		goto bc
	}
	if dF&4294967167 != 67 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mK
	Fn3780(m, b+2592, b+1080, b+1064)
	a = m.M
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mM
L:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mU
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mW
	Fn3806(m, b+2560, b+1048, 150808, 1479968)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if base.I32_wrap_i64(cw) != 7 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(cO) != 0 {
		goto M
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	f9 = bG & -129
	bN = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	al = base.I32_trunc_sat_f64_u(bN)
	ha = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	hb = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	hc = *(*float64)(unsafe.Add(a, uint32(j)))
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	p1 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	e2 = base.I32_wrap_i64(ga)
	c3 = -129
	c4 = 67
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	e3 = base.I32_wrap_i64(gb)
	gc = *(*int64)(unsafe.Add(a, uint32(j)+8))
	e4 = base.I32_wrap_i64(gc)
	c5 = aj
	c6 = ak
	dH = aN
	dI = f2
	dJ = cs
	ef = cM
	eg = g1
	dL = cv
	dN = ct
	ei = aF
	ej = gX
	ek = gY
	em = p1
	dP = mX
	ao = c5
	ar = c6
	dG = dH
	aq = dI
	bH = dJ
	bO = ef
	av = eg
	dK = dL
	dM = dN
	eh = ei
	cP = ej
	cQ = ek
	el = em
	dO = dP
bd:
	if dG != 1 {
		goto be
	}
	if gc != 1 {
		goto g
	}
	if base.F64_eq(eh, hc) != 0 {
		goto n
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aq
	i4 = base.B2i32(aq != 1)
	if aq != 1 {
		goto bf
	}
	b5 = base.B2i32(gb == 1) & base.F64_eq(av, hb)
	b6 = ar
N:
	if b5 != 0 {
		goto bg
	}
	aw = b6
	bP = base.F64_convert_i32_u(b5)
	cx = dM
	cR = cP
O:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = bP
	he = float64(0)
	c7 = base.F64_gt(bP, he) | base.F64_lt(bP, he)
	if c7 != 0 {
		goto bh
	}
	en = bO
bi:
	if c7 != 0 {
		goto bj
	}
	dQ = bH
bk:
	if c7 == 0 {
		cy = dQ
		cS = en
		goto P
	}
	if f9 != 67 {
		cy = dQ
		cS = en
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	i5 = *(*int32)(unsafe.Add(a, _consts[737]))
	if i5 != al {
		goto bl
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, _consts[738])) = i6
bl:
	i7 = *(*int32)(unsafe.Add(a, _consts[739]))
	if i7 != al {
		goto bm
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[740])) = i8
bm:
	i9 = *(*int32)(unsafe.Add(a, _consts[741]))
	if i9 != al {
		goto bn
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[742])) = ja
bn:
	jb = *(*int32)(unsafe.Add(a, _consts[743]))
	if jb != al {
		goto bo
	}
	jc = 0
	*(*int32)(unsafe.Add(a, _consts[744])) = jc
bo:
	jd = *(*int32)(unsafe.Add(a, _consts[745]))
	if jd != al {
		goto bp
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[746])) = je
bp:
	jf = *(*int32)(unsafe.Add(a, _consts[747]))
	if jf != al {
		goto bq
	}
	jg = 0
	*(*int32)(unsafe.Add(a, _consts[748])) = jg
bq:
	jh = *(*int32)(unsafe.Add(a, _consts[749]))
	if jh != al {
		goto br
	}
	ji = 0
	*(*int32)(unsafe.Add(a, _consts[750])) = ji
br:
	jj = *(*int32)(unsafe.Add(a, _consts[751]))
	if jj != al {
		goto bs
	}
	jk = 0
	*(*int32)(unsafe.Add(a, _consts[752])) = jk
bs:
	cy = bG
	cS = bN
P:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aq
	if aq != 1 {
		goto bt
	}
	b7 = base.B2i32(ga == 1) & base.F64_eq(av, ha)
	b8 = ao
Q:
	if b7 != 0 {
		goto bu
	}
	aI = b8
	bQ = base.F64_convert_i32_u(b7)
	cz = dK
	cT = cQ
R:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = bQ
	hg = float64(0)
	c8 = base.F64_gt(bQ, hg) | base.F64_lt(bQ, hg)
	if c8 != 0 {
		goto bv
	}
	eo = el
bw:
	if c8 != 0 {
		goto bx
	}
	dR = dO
by:
	if c8 == 0 {
		cU = eo
		cA = dR
		goto S
	}
	if f9 != 67 {
		cU = eo
		cA = dR
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	jl = *(*int32)(unsafe.Add(a, _consts[737]))
	if jl != al {
		goto bz
	}
	jm = 0
	*(*int32)(unsafe.Add(a, _consts[738])) = jm
bz:
	jn = *(*int32)(unsafe.Add(a, _consts[739]))
	if jn != al {
		goto bA
	}
	jo = 0
	*(*int32)(unsafe.Add(a, _consts[740])) = jo
bA:
	jp = *(*int32)(unsafe.Add(a, _consts[741]))
	if jp != al {
		goto bB
	}
	jq = 0
	*(*int32)(unsafe.Add(a, _consts[742])) = jq
bB:
	jr = *(*int32)(unsafe.Add(a, _consts[743]))
	if jr != al {
		goto bC
	}
	js = 0
	*(*int32)(unsafe.Add(a, _consts[744])) = js
bC:
	jt = *(*int32)(unsafe.Add(a, _consts[745]))
	if jt != al {
		goto bD
	}
	ju = 0
	*(*int32)(unsafe.Add(a, _consts[746])) = ju
bD:
	jv = *(*int32)(unsafe.Add(a, _consts[747]))
	if jv != al {
		goto bE
	}
	jw = 0
	*(*int32)(unsafe.Add(a, _consts[748])) = jw
bE:
	jx = *(*int32)(unsafe.Add(a, _consts[749]))
	if jx != al {
		goto bF
	}
	jy = 0
	*(*int32)(unsafe.Add(a, _consts[750])) = jy
bF:
	jz = *(*int32)(unsafe.Add(a, _consts[751]))
	if jz != al {
		goto bG
	}
	jA = 0
	*(*int32)(unsafe.Add(a, _consts[752])) = jA
bG:
	cU = bN
	cA = bG
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	na = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nb
	Fn3806(m, b+2544, b+24, 161648, 1480040)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if base.I32_wrap_i64(cB) != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(cV) != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nc
	Fn3806(m, b+2528, b+8, 149176, 1480112)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	p2 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	c5 = aI
	c6 = aw
	dH = aq
	dI = nd
	dJ = cy
	ef = cS
	eg = p2
	dL = cz
	dN = cx
	ei = av
	ej = cR
	ek = cT
	em = cU
	dP = cA
	ao = c5
	ar = c6
	dG = dH
	aq = dI
	bH = dJ
	bO = ef
	av = eg
	dK = dL
	dM = dN
	eh = ei
	cP = ej
	cQ = ek
	el = em
	dO = dP
	goto bd
z:
	fH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fH
	fI = 4684649060290789376
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	k9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fH
	Fn1878(m, b+2960, b+1704, b+1688)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	pL = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.F64_eq(pL, float64(0)) != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = lc
	Fn3806(m, b+2928, b+1416, 157424, 1478744)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fJ
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	ld = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = le
	Fn3806(m, b+3184, b+1400, 157448, 1478816)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	eE = 2
	Fn1511(m, b+3136, eE)
	a = m.M
	pM = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aT = D + base.I32_trunc_sat_f64_u(pM)
	*(*uint8)(unsafe.Add(a, uint32(aT)+16)) = uint8(fJ)
	*(*float64)(unsafe.Add(a, uint32(aT)+24)) = gJ
	pN = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(aT)+32)) = pN
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(aT)+17)) = uint8(lh)
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[753])))
	if eF != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	hQ = Fn3774(m, 206312)
	a = m.M
	fK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fK
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(hQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	li = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fK
	Fn2020(m, b+2896, b+1384, 1080440, b+1368)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
bJ:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ll
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fL
	pO = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bu = H
	bv = I
	bK = J
	bU = K
	bL = T
	bV = U
	bw = ai
	bx = Q
	by = O
	bz = P
	bA = z
	bB = D
	bC = R
	bW = L
	bD = N
	bf = pO
	a8 = fL
	goto F
aj:
	if fG == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k8
	hM = Fn3680(m, b+1720)
	a = m.M
	if hM == 0 {
		goto A
	}
	goto z
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lm = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ln
	Fn3806(m, b+2880, b+1672, 156784, 1478888)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	pP = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = pP
	co = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = co
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lo
	ah = b + 3176
	if 1 < uint64(co+-1) {
		goto bK
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	gL = float64(0)
	if base.F64_gt(gK, gL)|base.F64_lt(gK, gL) == 1 {
		goto U
	}
r:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dr
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lt
	if 1 < uint64(dr+-1) {
		goto bL
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gN = float64(0)
	if base.F64_gt(gM, gN)|base.F64_lt(gM, gN) != 1 {
		goto s
	}
V:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fR
	Fn3806(m, b+2816, b+1592, 157496, 1479032)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ds
	pQ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = pQ
	if 1 < uint64(ds+-1) {
		goto bM
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gP = float64(0)
	if base.F64_gt(gO, gP)|base.F64_lt(gO, gP) == 1 {
		goto W
	}
t:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dt
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lE
	if 1 < uint64(dt+-1) {
		goto bN
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	gR = float64(0)
	if base.F64_gt(gQ, gR)|base.F64_lt(gQ, gR) == 1 {
		goto X
	}
	bI = J
	bR = K
	bJ = T
	bS = U
	aU = ah
	bn = Q
	bo = O
	bp = P
	bq = z
	br = D
	bs = R
	bT = L
	bt = N
	goto c
bI:
	*(*uint16)(unsafe.Add(a, uint32(aT)+6)) = uint16(eF)
	goto bJ
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ls
	Fn3806(m, b+2864, b+1640, 156808, 1478960)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fM
	goto r
bK:
	if co == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lq
	hT = Fn3680(m, b+1656)
	a = m.M
	if hT == 0 {
		goto r
	}
	goto U
s:
	fO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fO
	fP = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fP
	Fn1978(m, b+2848, b+1608, -199021106)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lx
	goto V
bL:
	if dr == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lv
	hV = Fn3680(m, b+1624)
	a = m.M
	if hV != 0 {
		goto V
	}
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lB
	Fn3806(m, b+2800, b+1560, 157496, 1479104)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fT
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lD
	Fn2475(m, b+3200, b+1544, b+1528)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto t
bM:
	if ds == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lz
	hY = Fn3680(m, b+1576)
	a = m.M
	if hY == 0 {
		goto t
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lI
	Fn3806(m, b+2784, b+1496, 172904, 1479176)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if lJ != 1 {
		goto bO
	}
	pR = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_eq(pR, float64(0)) != 0 {
		bI = J
		bR = K
		bJ = T
		bS = U
		aU = ah
		bn = Q
		bo = O
		bp = P
		bq = z
		br = D
		bs = R
		bT = L
		bt = N
		goto c
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lL
	Fn3806(m, b+2768, b+1480, 157512, 1479248)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lM
	pS = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = pS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lO
	Fn3806(m, b+2752, b+1464, 157528, 1479320)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bF
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lQ
	Fn3806(m, b+2736, b+1448, 157544, 1479392)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lR
	pT = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = pT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lT
	Fn3806(m, b+2720, b+1432, 157560, 1479464)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = 0
	eG = *(*int32)(unsafe.Add(a, _consts[736]))
	eH = eG + 1
	*(*int32)(unsafe.Add(a, _consts[736])) = eH
	du = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = du
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = d7
	h8 = *(*int32)(unsafe.Add(a, _consts[754]))
	if eG < h8 {
		eL = eH
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = du
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	h9 = 0
	eI = *(*int32)(unsafe.Add(a, _consts[736]))
	c1 = *(*int32)(unsafe.Add(a, _consts[754]))
	if eI <= c1 {
		eJ = c1
		goto bP
	}
	c2 = c1
bQ:
	if c2 != 0 {
		goto bR
	}
	bm = 8
bS:
	if bm < eI {
		c2 = bm
		goto bQ
	}
	*(*int32)(unsafe.Add(a, _consts[754])) = bm
	eJ = bm
bP:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, _consts[755]))
	eK = Fn1423(m, ib, eJ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[755])) = eK
	if eK != 0 {
		goto bT
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if dt == 0 {
		bI = J
		bR = K
		bJ = T
		bS = U
		aU = ah
		bn = Q
		bo = O
		bp = P
		bq = z
		br = D
		bs = R
		bT = L
		bt = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = N
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lG
	h1 = Fn3680(m, b+1512)
	a = m.M
	if h1 == 0 {
		bI = J
		bR = K
		bJ = T
		bS = U
		aU = ah
		bn = Q
		bo = O
		bp = P
		bq = z
		br = D
		bs = R
		bT = L
		bt = N
		goto c
	}
	goto X
Y:
	id = *(*int32)(unsafe.Add(a, _consts[755]))
	eM = id + eL*164 + -164
	eN = b + 1788
	if eN == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	E = du
	V = d7
	F = bF
	W = bM
	X = ah
	A = Q
	Y = O
	Z = P
	aa = z
	S = D
	B = R
	ac = L
	ab = N
	eO = 0
	goto x
bT:
	ic = *(*int32)(unsafe.Add(a, _consts[736]))
	eL = ic
	goto Y
bR:
	bm = c2 << 1
	goto bS
bU:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[736]))
	*(*int32)(unsafe.Add(a, _consts[736])) = jE + -1
	bI = E
	bR = V
	bJ = F
	bS = W
	aU = X
	bn = A
	bo = Y
	bp = Z
	bq = aa
	br = S
	bs = B
	bT = ac
	bt = ab
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	eW = base.B2i32(cq != 1) | base.F64_ne(W, float64(0))
	g4 = base.F64_convert_i32_u(eW)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = g4
	if eW != 1 {
		aG = g4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mb
	Fn3806(m, b+2672, b+1288, 96928, 1479680)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = md
	me = *(*int64)(unsafe.Add(a, uint32(A)))
	pU = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	aG = base.F64_convert_i32_u(base.B2i32(me != 1) | base.F64_ne(pU, float64(3)))
	goto d
aP:
	eU = base.I32_wrap_i64(aN)
	if eU&-129 != 67 {
		goto bV
	}
	if eS&eQ == eR {
		goto bW
	}
bV:
	if eU != eS {
		aG = float64(1)
		goto d
	}
	ik = base.B2i32(base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(ea))
	if ik == 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(ea) {
		goto bX
	}
	g2 = float64(0)
bY:
	aG = g2
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = l9
	eV = Fn3787(m, b+1320, b+1304)
	a = m.M
	if eV != 0 {
		goto o
	}
	if eV != 0 {
		goto bZ
	}
	g3 = float64(1)
b0:
	aG = g3
	goto d
bX:
	g2 = float64(1)
	goto bY
bZ:
	g3 = float64(0)
	goto b0
aQ:
	*(*int64)(unsafe.Add(a, uint32(A))) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = cL
	if cr != 1 {
		dD = F
		goto I
	}
	if F != 1 {
		dD = F
		goto I
	}
	f5 = 1
	cs = f5
	cM = base.F64_add(cL, W)
	ct = f5
	goto H
p:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	e0 = base.B2i32(cp != 1) | base.F64_ne(V, float64(0))
	g8 = base.F64_convert_i32_u(e0)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = g8
	if e0 != 1 {
		aH = g8
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mp
	Fn3806(m, b+2640, b+1208, 96928, 1479752)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(A)))
	pW = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	aH = base.F64_convert_i32_u(base.B2i32(ms != 1) | base.F64_ne(pW, float64(3)))
	goto e
aZ:
	eY = base.I32_wrap_i64(aN)
	if eY&-129 != 67 {
		goto b1
	}
	if eP&eQ == eR {
		goto b2
	}
b1:
	if eY != eP {
		aH = float64(1)
		goto e
	}
	iD = base.B2i32(base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(d9))
	if iD == 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(d9) {
		goto b3
	}
	g6 = float64(0)
b4:
	aH = g6
	goto e
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mn
	eZ = Fn3787(m, b+1240, b+1224)
	a = m.M
	if eZ != 0 {
		goto p
	}
	if eZ != 0 {
		goto b5
	}
	g7 = float64(1)
b6:
	aH = g7
	goto e
b3:
	g6 = float64(1)
	goto b4
b5:
	g7 = float64(0)
	goto b6
a0:
	*(*int64)(unsafe.Add(a, uint32(A))) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = cN
	if cu != 1 {
		dE = E
		goto K
	}
	if E != 1 {
		dE = E
		goto K
	}
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = f6
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(cN, V)
	cv = f6
	goto J
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mF
	Fn2465(m, b+3152, b+1128)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	dF = mG
	goto bb
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mQ
	Fn1593(m, b+2576, b+1112, b+1096)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mS
	goto L
bc:
	if f8 != 1 {
		goto q
	}
	if dF != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	pZ = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	p0 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(pZ, p0)
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cO
	eb = cO
	dx = cw
	dy = f4
	dz = cs
	ec = cM
	ed = gZ
	dA = cv
	dB = ct
	dC = cw
	ee = cO
	gZ = eb
	aN = dx
	f2 = dy
	f3 = dz
	g0 = ec
	g1 = ed
	cp = dA
	cq = dB
	f4 = dC
	aF = ee
	goto aO
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cV
	aj = aI
	ak = aw
	gT = cV
	fU = cB
	fV = aq
	fW = cy
	gU = cS
	gV = av
	fX = cz
	fY = cx
	fZ = cB
	gW = cV
	gX = cR
	gY = cT
	goto aN
be:
	e5 = base.I32_wrap_i64(dG)
	if e5&-129 != 67 {
		goto b8
	}
	if e4&c3 == c4 {
		goto b9
	}
b8:
	if e5 != e4 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(eh) != base.I32_trunc_sat_f64_u(hc) {
		goto g
	}
	goto n
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = m1
	i3 = Fn3787(m, b+1032, b+1016)
	a = m.M
	if i3 != 0 {
		goto n
	}
	goto g
bf:
	e6 = base.I32_wrap_i64(aq)
	if e6&-129 != 67 {
		goto ca
	}
	if e3&c3 == c4 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = ar
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
		m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = m2
		m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = m3
		m4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = m4
		m5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = m5
		e7 = Fn3787(m, b+88, b+72)
		a = m.M
		b5 = e7
		b6 = e7
		goto N
	}
ca:
	if e6 != e3 {
		aw = ar
		bP = float64(0)
		cx = dM
		cR = cP
		goto O
	}
	b5 = base.B2i32(base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(hb))
	b6 = ar
	goto N
bg:
	hd = base.F64_add(cP, float64(1))
	aw = b6
	bP = base.F64_convert_i32_u(base.B2i32(F == 1) & base.F64_eq(hd, W))
	cx = F
	cR = hd
	goto O
bh:
	en = bN
	goto bi
bj:
	dQ = bG
	goto bk
bt:
	e8 = base.I32_wrap_i64(aq)
	if e8&-129 != 67 {
		goto cb
	}
	if e2&c3 == c4 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = E
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = V
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = W
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = X
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = B
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ac
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ab
		m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = m6
		m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = m7
		m8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = m8
		m9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = m9
		e9 = Fn3787(m, b+56, b+40)
		a = m.M
		b7 = e9
		b8 = e9
		goto Q
	}
cb:
	if e8 != e2 {
		aI = ao
		bQ = float64(0)
		cz = dK
		cT = cQ
		goto R
	}
	b7 = base.B2i32(base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(ha))
	b8 = ao
	goto Q
bu:
	hf = base.F64_add(cQ, float64(1))
	aI = b8
	bQ = base.F64_convert_i32_u(base.B2i32(E == 1) & base.F64_eq(hf, V))
	cz = E
	cT = hf
	goto R
bv:
	eo = bN
	goto bw
bx:
	dR = bG
	goto by
T:
	goto b7
aK:
	*(*uint16)(unsafe.Add(a, uint32(aV)+6)) = uint16(fb)
	goto aL
aI:
	if a8 == 0 {
		aW = bu
		aX = bv
		a9 = bK
		bg = bU
		ba = bL
		bh = bV
		aY = bw
		aZ = bx
		a0 = by
		a1 = bz
		a2 = bA
		aA = bB
		aJ = bC
		bi = bW
		a3 = bD
		goto m
	}
	b9 = bu
	ca = bv
	cD = bK
	cW = bU
	cE = bL
	cX = bV
	cb = bw
	cc = bx
	cd = by
	ce = bz
	cf = bA
	cg = bB
	ch = bC
	cY = bW
	ci = bD
	hk = bf
	gi = a8
	goto E
aG:
	*(*uint16)(unsafe.Add(a, uint32(bE)+6)) = uint16(fd)
	goto aH
al:
	*(*uint16)(unsafe.Add(a, uint32(a4)+6)) = uint16(ff)
	goto am
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(bj)&9223372036854775807 {
		dj = 0
		goto cc
	}
	hn = float64(4.294967296e+09)
	eu = base.F64_copysign(base.F64_sub(bj, base.F64_mul(base.F64_trunc(base.F64_mul(bj, float64(2.3283064365386963e-10))), hn)), bj)
	if base.F64_lt(eu, float64(0)) != 0 {
		goto cd
	}
	ho = eu
ce:
	dj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ho))
cc:
	fi = dj
	x = dj
	goto aq
cd:
	ho = base.F64_add(eu, hn)
	goto ce
as:
	ev = float64(9270)
	goto at
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	nM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nN
	Fn3806(m, b+2336, b+824, 148912, 1480184)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dX
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dX
	p8 = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	dk = base.I32_trunc_sat_f64_u(p8)
	gs = dX & 4294967295
	if gs != 7 {
		goto cf
	}
	if dk == 0 {
		C = ax
		ap = aO
		as = aB
		goto b
	}
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 0
	cl = i + dk
	gt = *(*int64)(unsafe.Add(a, uint32(G)+8))
	hs = *(*float64)(unsafe.Add(a, uint32(G)))
	cm = base.I32_wrap_i64(gs)
	an = ax
	aS = float64(0)
	bb = aB
	aP = aO
	aQ = aB
cg:
	gu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gu
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = gu
	jT = base.B2i32(cm != 72)
	if cm != 72 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	jU = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(jU)
ci:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if nT != 1 {
		goto cj
	}
	p9 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.F64_lt(aS, p9) == 0 {
		C = an
		ap = aP
		as = aQ
		goto b
	}
ck:
	nY = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nZ
	if 1 < uint64(gt+-1) {
		goto cl
	}
	ht = float64(0)
	if base.F64_gt(hs, ht)|base.F64_lt(hs, ht) == 1 {
		goto Z
	}
	cn = an
	cG = bb
	cH = aP
	cI = aQ
u:
	or = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = os
	qc = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	hv = base.F64_add(qc, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = hv
	an = cn
	aS = hv
	bb = cG
	aP = cH
	aQ = cI
	goto cg
aw:
	if gq == 0 {
		C = ax
		ap = aO
		as = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	nK = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nL
	jR = Fn3680(m, b+840)
	a = m.M
	if jR == 0 {
		C = ax
		ap = aO
		as = aB
		goto b
	}
	goto C
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nQ
	Fn2465(m, b+2320, b+808)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = nS
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nX
	jW = Fn3800(m, b+792, b+776)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != -1 {
		C = an
		ap = aP
		as = aQ
		goto b
	}
	goto ck
Z:
	if cm != 72 {
		goto cm
	}
	if base.F64_gt(aS, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	aK = base.I32_trunc_sat_f64_u(aS)
	a5 = an
cn:
	if 2147483646 < uint32(aK) {
		goto ab
	}
	if base.F64_ne(aS, base.F64_convert_i32_u(aK)) != 0 {
		goto ab
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(jZ) <= uint32(aK) {
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if uint32(j0) <= uint32(aK) {
		goto h
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(i+j1+aK<<3)))
	if aR == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(aR) {
		goto co
	}
	ex = base.F64_reinterpret_i64(aR)
	dZ = 1
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dZ
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ex
	a6 = a5
v:
	if base.I32_wrap_i64(bb) == 6 {
		gw = bb
		gx = aP
		gy = aQ
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	j6 = 0
	fn = Fn3674(m, j6, 6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, _consts[41]))
	fo = fn + j7
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(fo))) = fl
	cF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(fn)
	gw = cF
	gx = cF
	gy = cF
cp:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	on = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	op = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oq
	Fn594(m, b+2176, b+632, ag, b+616, b+600, b+584)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	cn = a6
	cG = gw
	cH = gx
	cI = gy
	goto u
cl:
	if gt == 0 {
		cn = an
		cG = bb
		cH = aP
		cI = aQ
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	n0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n1
	jY = Fn3680(m, b+760)
	a = m.M
	if jY == 0 {
		cn = an
		cG = bb
		cH = aP
		cI = aQ
		goto u
	}
	goto Z
cm:
	if cm&-129 != 67 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oe
	Fn1679(m, b+2240, b+712, b+696)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = og
	a6 = an
	goto v
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	if base.F64_gt(aS, float64(0)) != 0 {
		goto cr
	}
	dl = 0
cs:
	aK = dl
	a5 = dl
	goto cn
cr:
	dl = -1
	goto cs
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n8
	Fn2471(m, b+2256, b+680, b+664)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oa
	a6 = a5
	goto v
h:
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gv
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gv
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n3
	Fn2157(m, b+2288, b+648, aK)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	qb = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	ex = qb
	dZ = n4
	goto ac
co:
	if aR&4398046511104 == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	fm = b + 2304
	*(*int64)(unsafe.Add(a, uint32(fm)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(fm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	qa = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	hu = qa
	dY = n2
cu:
	if base.I32_wrap_i64(dY) != 0 {
		ex = hu
		dZ = dY
		goto ac
	}
	goto h
ct:
	hu = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	dY = int64(uint64(aR)>>43) & 255
	goto cu
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ok
	Fn2471(m, b+2224, b+744, b+728)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = om
	a6 = an
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oP = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = oQ
	Fn3806(m, b+2080, b+456, 86328, 1491056)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(h)))
	if oT != 1 {
		goto i
	}
	qe = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.F64_ne(qe, float64(22)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oU = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oV
	Fn3806(m, b+2064, b+440, 147936, 1491128)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oW = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oX
	Fn3806(m, b+2048, b+424, 149152, 1491200)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gB
	oY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oY
	if base.I32_wrap_i64(gB) != 7 {
		goto cv
	}
	qf = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.I32_trunc_sat_f64_u(qf) == 0 {
		goto cw
	}
cv:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if kk != 7 {
		goto cx
	}
	qg = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(qg) == 0 {
		d2 = ap
		d3 = as
		goto ad
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o0
	Fn3806(m, b+2032, b+408, 149152, 1491272)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	qh = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.B2i32(km == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qh) == 0)&cj != 1 {
		d2 = ap
		d3 = as
		goto ad
	}
	if base.I32_wrap_i64(ap) == 6 {
		d1 = ap
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	kn = 0
	fr = Fn3674(m, kn, 6)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, _consts[41]))
	fs = fr + ko
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(fs))) = fl
	gC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gC
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(fr)
	d1 = gC
cy:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o4
	Fn594(m, b+1984, b+392, ag, b+376, b+360, b+344)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	d2 = d1
	d3 = d1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	o5 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o6
	Fn600(m, b+1968, ag, b+328)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	aL = ad
	aM = y
	bc = d2
	bd = d3
	be = au
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = oC
	Fn3806(m, b+2128, b+552, 48512, 1487456)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oE
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = oH
	Fn1523(m, b+2112, b+520)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fp = b + 2112
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(bk)&9223372036854775807 {
		dm = 0
		goto cz
	}
	hw = float64(4.294967296e+09)
	ey = base.F64_copysign(base.F64_sub(bk, base.F64_mul(base.F64_trunc(base.F64_mul(bk, float64(2.3283064365386963e-10))), hw)), bk)
	if base.F64_lt(ey, float64(0)) != 0 {
		goto cA
	}
	hx = ey
cB:
	dm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hx))
cz:
	fq = dm
	a7 = dm
	goto aC
cA:
	hx = base.F64_add(ey, hw)
	goto cB
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oL = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = oM
	Fn1308(m, b+3184, ag, b+488)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto k
aD:
	if d0 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	oJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oK
	ke = Fn3680(m, b+504)
	a = m.M
	if ke == 0 {
		goto k
	}
	goto D
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pd = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pe
	Fn3806(m, b+1904, b+264, 146088, 1491416)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pf = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pg
	Fn3806(m, b+1888, b+248, 148856, 1491488)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(h)))
	if pj != 1 {
		goto cC
	}
	ft = b + 3184
cD:
	bl = *(*float64)(unsafe.Add(a, uint32(ft)))
	if base.F64_lt(base.F64_abs(bl), float64(9.223372036854776e+18)) == 0 {
		goto cE
	}
	fu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
	at = y
cF:
	if fu&base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ev)) == 0 {
		goto ae
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3176)))
	if d4 != 7 {
		goto cG
	}
	if base.I32_trunc_sat_f64_u(hC) == 0 {
		goto ae
	}
cG:
	fv = base.I32_wrap_i64(d4)
	if fv != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	Fn3694(m, 42, 85048)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if kr != 7 {
		goto cI
	}
	qi = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(qi) == 0 {
		goto i
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o8
	Fn3806(m, b+1952, b+312, 149152, 1491344)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if kt != 7 {
		goto cJ
	}
	qj = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(qj) == 0 {
		goto i
	}
cJ:
	if cj == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	o9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pa
	Fn1308(m, b+1936, ag, b+296)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pb = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pc
	Fn600(m, b+1920, ag, b+280)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	aL = ad
	aM = y
	bc = ap
	bd = as
	be = au
	goto f
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pl
	Fn1523(m, b+1872, b+232)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ft = b + 1872
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(bl)&9223372036854775807 {
		dn = 0
		goto cL
	}
	hA = float64(4.294967296e+09)
	ez = base.F64_copysign(base.F64_sub(bl, base.F64_mul(base.F64_trunc(base.F64_mul(bl, float64(2.3283064365386963e-10))), hA)), bl)
	if base.F64_lt(ez, float64(0)) != 0 {
		goto cM
	}
	hB = ez
cN:
	dn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hB))
cL:
	fu = dn
	at = dn
	goto cF
cM:
	hB = base.F64_add(ez, hA)
	goto cN
ae:
	d5 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d5
	pu = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pu
	if 1 < uint64(d5+-1) {
		goto cO
	}
	hD = *(*float64)(unsafe.Add(a, uint32(G)))
	hE = float64(0)
	if base.F64_gt(hD, hE)|base.F64_lt(hD, hE) == 1 {
		goto af
	}
	cJ = au
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pD = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pE
	Fn600(m, b+1792, ag, b+104)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = pG
	aL = ad
	aM = at
	bc = ap
	bd = as
	be = cJ
	goto f
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pp
	Fn1559(m, b+1856, b+216, 5712, b+200, 1491560, 1)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pr
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[379]))) = uint8(d4)
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = hC
	if uint32(fv) < 3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	Fn3723(m, ag)
	a = m.M
cP:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = pt
	aL = ad
	aM = at
	bc = ap
	bd = as
	be = au
	goto f
af:
	if au == 6 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	kC = 0
	fw = Fn3674(m, kC, 6)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, _consts[41]))
	fx = fw + kD
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(fx))) = fk + 789
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(fw)
cQ:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	px = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = py
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	pz = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pA
	Fn595(m, b+1840, b+168, ag, b+152, b+136, b+120)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pC
	cJ = 6
	goto w
cO:
	if d5 == 0 {
		cJ = au
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = o
	pv = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = pw
	kB = Fn3680(m, b+184)
	a = m.M
	if kB == 0 {
		cJ = au
		goto w
	}
	goto af
aE:
	fB = int32(pH)
	m.G0 = b
	fC = *(*int32)(unsafe.Add(a, uint32(fB+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = b + 1788
	fE = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if fE == 0 {
		goto ag
	}
	if fD == 0 {
		goto ag
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dp)))
	if kI == fD {
		goto cR
	}
	dq = 0
cS:
	if dq != 0 {
		kJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
		qk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
		kK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
		kL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
		kM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
		kN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
		kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[729])))
		kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
		kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[728])))
		ql = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
		pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
		qm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
		pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
		kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[727])))
		kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
		kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[726])))
		kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
		kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[725])))
		kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
		eC = dq
		c = kV
		d = kW
		e = kU
		f = kT
		H = kS
		I = kR
		J = pJ
		K = qm
		T = pI
		U = ql
		ai = kQ
		bY = kP
		bZ = kO
		b0 = kN
		b1 = kM
		b2 = kL
		b3 = kK
		cK = qk
		b4 = kJ
		eD = fC
		goto ah
	}
	Fn21(m, dp, fC)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	dq = fE
	goto cS
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, bE, b float64
	var an, o, w, x, f, ao, ap, p, h, q, i, aq, j, c, r, y int32
	var z, ar, A, as, B, at, au, av, aw, ax, C, D, ay, E, az, aA int32
	var aB, F, G, aC, H, aD, aE, aF, aG, aH, aI, s, g, I, J, aJ int32
	var K, aK, L, aL, aM, aN, aO, aP, N, O, aQ, P, aR, aS, aT, Q int32
	var R, aU, S, aV, aW, aX, aY, aZ, a0, a1, t, a2, k, l, a3, n int32
	var d, u, T, U, a4, V, a5, W, a6, a7, a8, a9, ba, X, Y, bb int32
	var Z, bc, bd, be, aa, ab, bf, ac, bg, bh, bi, bj, bk, bl, v, ad int32
	var ae, bm, af, bn, ag, bo, bp, bq, br, bs, ah, bt, ai, aj, bu, bv int32
	var bw, ak, al, bx, am, by, bz, bA, bB, bC, bD int32
	e = float64(0)
	an = l2 + -1
	if an < 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bE)
	x = *(*int32)(unsafe.Add(a, uint32(o+w)))
	f = o + 23340
	ao = 2147483647
	if uint32(w) < uint32(ao) {
		goto g
	}
	ap = ao
h:
	p = o + ap
	h = an
i:
	q = h + -1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<1)+4)))
	if h != 0 {
		goto j
	}
	j = q
	c = i
c:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = r
	y = r
	z = r
	ar = r
k:
	A = y + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(f+y))))
	B = int32(int64(as&127<<(uint(z)%32)) | int64(ar))
	if as < 0 {
		y = A
		z = z + 7
		ar = B
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = A
	if B < 1 {
		goto e
	}
	at = 0
	au = A
	av = at
	aw = at
l:
	ax = 0
	C = au
	D = ax
	ay = ax
m:
	E = C + 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	aA = int32(int64(az&127<<(uint(D)%32)) | int64(ay))
	if az < 0 {
		C = E
		D = D + 7
		ay = aA
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = E
	F = E
	G = aB
	aC = aB
n:
	H = F + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	aE = int32(int64(aD&127<<(uint(G)%32)) | int64(aC))
	if aD < 0 {
		F = H
		G = G + 7
		aC = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = H
	aF = aA + aw
	if c < aF {
		goto e
	}
	aG = aE + aF
	if c <= aG {
		goto o
	}
	aH = 1
	aI = av + aH
	if aI != B {
		au = H
		av = aI
		aw = aG + aH
		goto l
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = s
	g = o + 22980
	I = s
	J = s
	aJ = s
p:
	K = I + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	L = int32(int64(aK&127<<(uint(J)%32)) | int64(aJ))
	if aK < 0 {
		I = K
		J = J + 7
		aJ = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = K
	if L < 1 {
		b = e
		goto a
	}
	aL = 0
	aM = K
	aN = aL
	aO = aL
q:
	aP = 0
	N = aM
	O = aP
	aQ = aP
r:
	P = N + 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+N))))
	aS = int32(int64(aR&127<<(uint(O)%32)) | int64(aQ))
	if aR < 0 {
		N = P
		O = O + 7
		aQ = aS
		goto r
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = P
	Q = P
	R = aT
	aU = aT
s:
	S = Q + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	aW = int32(int64(aV&127<<(uint(R)%32)) | int64(aU))
	if aV < 0 {
		Q = S
		R = R + 7
		aU = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = S
	aX = aS + aO
	if c < aX {
		b = e
		goto a
	}
	aY = aW + aX
	if c <= aY {
		goto t
	}
	aZ = 1
	a0 = aN + aZ
	if a0 != L {
		aM = S
		aN = a0
		aO = aY + aZ
		goto q
	}
	b = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
g:
	ap = w
	goto h
u:
	b = e
	goto a
j:
	if i&64512 != 56320 {
		j = q
		c = i
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+q<<1)+4)))
	if aq&64512 != 55296 {
		j = q
		c = i
		goto c
	}
	j = h + -2
	c = i + aq<<10 + -56613888
	goto c
o:
	if 0 <= j {
		h = j
		goto i
	}
	goto u
t:
	a1 = l2 + 1
	if x <= a1 {
		goto b
	}
	t = a1
v:
	a2 = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(p+t<<(uint(a2)%32))+4)))
	l = t + a2
	if l < x {
		goto w
	}
	n = l
	d = k
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = u
	T = u
	U = u
	a4 = u
x:
	V = T + 1
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	W = int32(int64(a5&127<<(uint(U)%32)) | int64(a4))
	if a5 < 0 {
		T = V
		U = U + 7
		a4 = W
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = V
	if W < 1 {
		goto f
	}
	a6 = 0
	a7 = V
	a8 = a6
	a9 = a6
y:
	ba = 0
	X = a7
	Y = ba
	bb = ba
z:
	Z = X + 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+X))))
	bd = int32(int64(bc&127<<(uint(Y)%32)) | int64(bb))
	if bc < 0 {
		X = Z
		Y = Y + 7
		bb = bd
		goto z
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = Z
	aa = Z
	ab = be
	bf = be
A:
	ac = aa + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+aa))))
	bh = int32(int64(bg&127<<(uint(ab)%32)) | int64(bf))
	if bg < 0 {
		aa = ac
		ab = ab + 7
		bf = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = ac
	bi = bd + a9
	if d < bi {
		goto f
	}
	bj = bh + bi
	if d <= bj {
		goto B
	}
	bk = 1
	bl = a8 + bk
	if bl != W {
		a7 = ac
		a8 = bl
		a9 = bj + bk
		goto y
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = v
	ad = v
	ae = v
	bm = v
C:
	af = ad + 1
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+ad))))
	ag = int32(int64(bn&127<<(uint(ae)%32)) | int64(bm))
	if bn < 0 {
		ad = af
		ae = ae + 7
		bm = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = af
	if ag < 1 {
		goto b
	}
	bo = 0
	bp = af
	bq = bo
	br = bo
D:
	bs = 0
	ah = bp
	bt = bs
	ai = bs
E:
	aj = ah + 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g+ah))))
	bv = int32(int64(bu&127<<(uint(ai)%32)) | int64(bt))
	if bu < 0 {
		ah = aj
		bt = bv
		ai = ai + 7
		goto E
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = aj
	ak = aj
	al = bw
	bx = bw
F:
	am = ak + 1
	by = int32(*(*int8)(unsafe.Add(a, uint32(g+ak))))
	bz = int32(int64(by&127<<(uint(al)%32)) | int64(bx))
	if by < 0 {
		ak = am
		al = al + 7
		bx = bz
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[756])) = am
	bA = bv + br
	if d < bA {
		goto b
	}
	bB = bz + bA
	if d <= bB {
		b = e
		goto a
	}
	bC = 1
	bD = bq + bC
	if bD != ag {
		bp = am
		bq = bD
		br = bB + bC
		goto D
	}
b:
	b = float64(1)
	goto a
w:
	if k&64512 != 55296 {
		n = l
		d = k
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+l<<1)+4)))
	if a3&64512 != 56320 {
		n = l
		d = k
		goto d
	}
	n = t + 2
	d = k<<10 + a3 + -56613888
	goto d
B:
	if n < x {
		t = n
		goto v
	}
	goto b
	goto b
}
func Fn2453(m *base.Module, l0 int32) {
	return
}
