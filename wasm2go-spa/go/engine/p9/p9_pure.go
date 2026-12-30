package p9

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p8"
	"unsafe"
)

func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, pO, dQ, pP, dR, dS, pQ, pR, aj, dT, pS, g, pT, pU, pV, pW int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int64
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs int64
	var qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI int64
	var qJ, qK, qL, dU, dV, qM, qN, qO, dW, qP, qQ, qR, qS, qT, dX, dY int64
	var qU, qV, qW, dZ, qX, qY, qZ, q0, q1, d0, d1, q2, q3, q4, d2, q5 int64
	var q6, q7, q8, q9, d3, d4, ra, rb, rc, d5, rd, re, rf, rg, rh, ri int64
	var rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO int64
	var rP, d6, rQ, rR, d7, d8, b0, d9, rS, ea, eb, ec, b1, ed, rT, rU int64
	var rV, rW, rX, o, rY, b2, ee, rZ, r0, ef, eg, r1, eh, r2, ei, r3 int64
	var b3, ej, ek, r4, r5, r6, r7, r8, r9, el, sa, sb, em, sc, en, aB int64
	var sd, eo, ep, eq, se, b4, aC, er, es, sf, sg, ak, b5, b6, sh, si int64
	var sj, b7, sk, sl, sm, b8, sn, so, sp, sq, sr, ss, st, b9, et, eu int64
	var su, sv, sw, sx, sy, ev, ew, ex, ey, sz, sA, sB, sC, sD, sE, ez int64
	var sF, sG, sH, sI, sJ, eA, eB, ca, C, eC, sK, sL, sM, sN, aD, aE int64
	var aF, eD, eE, sO, eF, D, eG, eH, eI, eJ, sP, sQ, sR, sS, sT, sU int64
	var sV, sW, eK, eL, eM, sX, cb, eN, eO, sY, cc, eP, eQ, eR, eS, sZ int64
	var cd, eT, eU, eV, eW, s0, ce, eX, eY, s1, s2, s3, s4, eZ, e0, e1 int64
	var e2, s5, s6, s7, s8, s9, ta, tb, tc, e3, td, te, tf, tg, th, ti int64
	var tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, e4, tu, tv, tw, tx int64
	var ty, e5, tz, tA, tB, tC, tD, e6, tE, tF, e7, tG, e8, tH, tI, tJ int64
	var e9, tK, fa, tL, tM, tN, fb, tO, tP, cf, tQ, tR, tS, tT, fc, tU int64
	var aG, fd, tV, tW, fe, tX, ff, fg, cg, tY, tZ, t0, t1, t2, fh, t3 int64
	var t4, fi, fj, t5, t6, t7, fk, t8, t9, fl, ua, ub, fm, uc, ud, ue int64
	var uf, ch, ug, fn, uh, ui, uj, uk, ul, um, aH, fo, un, uo, up, uq int64
	var aI, fp, ur, us, ut, uu, fq, fr, uv, uw, fs, ft, ux, uy, fu, fv int64
	var fw, uz, uA, fx, uB, aJ, fy, uC, uD, fz, uE, fA, fB, uF, uG, fC int64
	var uH, uI, uJ, uK, uL, uM, fD, uN, uO, uP, uQ, uR, fE, fF, fG, fH int64
	var uS, uT, uU, uV, fI, ci, uW, uX, uY, uZ, u0, u1, u2, fJ, u3, u4 int64
	var u5, u6, fK, fL, u7, u8, u9, va, cj, vb, ck, fM, vc, fN, vd, fO int64
	var cl, ve, fP, fQ, al, vf, vg, vh, vi, vj, vk, vl, vm, am, vn, vo int64
	var vp, vq, vr, vs, vt, vu, vv, vw, fR, fS, fT, fU, vx, vy, vz, vA int64
	var fV, fW, E, fX, fY, fZ, f0, vB, vC, vD, vE, f1, f2, vF, vG, f3 int64
	var f4, f5, f6, vH, cm, f7, f8, f9, vI, cn, ga, gb, vJ, co, aK, gc int64
	var gd, ge, vK, cp, gf, gg, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, vX, vY, gh, gi, vZ, v0, v1, v2, v3, v4, gj, gk, gl, gm int64
	var v5, v6, v7, v8, gn, gp, F, gq, gr, gs, gt, v9, wa, wb, wc, wd int64
	var we, wf, wg, wh, wi, gu, gv, gw, gx, wj, cq, gy, gz, gA, wk, cr int64
	var gB, gC, wl, cs, gD, gE, gF, wm, ct, gG, gH, wn, wo, gI, wp, wq int64
	var wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, gJ, wE, wF int64
	var gK, wG, wH, gL, gM, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, gN, gO int64
	var wR, wS, wT, wU, wV, wW, wX, wY, cu, wZ, w0, w1, gP, gQ, w2, w3 int64
	var w4, w5, w6, w7, w8, w9, gR, xa, xb, xc, xd, xe, xf, gS, gT, xg int64
	var xh, gU, gV, aL, gW, xi, xj, xk, xl, gX, gY, xm, xn, gZ, g0, xo int64
	var xp, xq, xr, g1, g2, g3, xs, xt, xu, g4, xv, xw, g5, xx, xy, xz int64
	var g6, xA, g7, xB, xC, xD, aM, g8, xE, xF, xG, xH, xI, xJ, xK, xL int64
	var g9, ha, xM, xN, hb, hc, cv, xO, xP, xQ, xR, xS, hd, he, cw, xT int64
	var xU, xV, hf, hg, xW, xX, xY, hh, hi, xZ, hj, x0, x1, hk, hl, hm int64
	var aN, x2, x3, x4, cx, x5, x6, x7, hn, ho, x8, x9, ya, yb, yc, yd int64
	var ye, cy, yf, yg, yh, hp, hq, hr, aO, yi, yj, yk, yl, ym, hs, yn int64
	var yo, yp, yq, yr, ys, ht, hu, yt, yu, yv, yw, hv, yx, yy, hw, hx int64
	var yz, yA, hy, hz, yB, yC, hA, N, yD, yE, yF, yG, yH, yI, hB, yJ int64
	var yK, hC, hD, hE, yL, yM, hF, hG, yN, yO, hH, hI, hJ, yP, yQ, hK int64
	var hL, yR, yS, hM, yT, yU, hN, yV, yW, yX, yY, hO, hP, hQ, hR, yZ int64
	var y0, hS, hT, y1, y2, hU, y3, y4, hV, y5, y6, hW, hX, hY, y7, y8 int64
	var y9, za, zb, zc, zd, hZ, h0, ze, zf, zg, zh, zi, h1, zj, zk, h2 int64
	var zl, zm, cz, h3, h4, zn, zo, h5, zp, zq, h6, h7, zr, zs, h8, zt int64
	var h9, zu, zv, ia, cA, zw, zx, zy, ib, ic, zz, zA, id, zB, zC, zD int64
	var zE, zF, ie, cB, zG, zH, zI, ig, zJ, zK, ih, zL, ii, ij, cC, zM int64
	var zN, zO, ik, zP, zQ, zR, zS, zT, zU, zV, cD, zW, zX, zY, zZ, z0 int64
	var z1, z2, il, im, z3, z4, cE, in, io, ip, z5, z6, z7, z8, z9, Aa int64
	var iq, ir, Ab, Ac, is, it, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am int64
	var iu, An, Ao, Ap, Aq, Ar, cF, iv, iw, As, ix, G, iy, iz, iA, iB int64
	var At, Au, Av, Aw, Ax, Ay, Az, AA, iC, iD, iE, iF, AB, cG, iG, iH int64
	var AC, cH, iI, iJ, AD, cI, iK, iL, iM, iN, AE, cJ, iO, iP, AF, AG int64
	var iQ, iR, AH, AI, AJ, AK, AL, AM, iS, AN, AO, AP, AQ, AR, AS, AT int64
	var AU, AV, AW, AX, AY, AZ, A0, A1, iT, A2, A3, A4, A5, A6, iU, A7 int64
	var A8, A9, Ba, iV, iW, Bb, Bc, Bd, Be, Bf, iX, Bg, Bh, Bi, Bj, Bk int64
	var Bl, Bm, Bn, Bo, iY, Bp, Bq, Br, Bs, Bt, Bu, Bv, iZ, Bw, i0, Bx int64
	var By, Bz, BA, i1, cK, i2, BB, BC, cL, i3, i4, BD, BE, cM, i5, i6 int64
	var BF, BG, BH, BI, cN, BJ, BK, BL, i7, i8, BM, BN, i9, BO, BP, BQ int64
	var BR, ja, BS, BT, BU, BV, BW, cO, jb, BX, jc, jd, H, je, jf, jg int64
	var jh, BY, BZ, B0, B1, B2, B3, B4, B5, ji, jj, B6, cP, jk, jl, jm int64
	var jn, B7, cQ, jo, jp, B8, B9, jq, jr, js, jt, Ca, Cb, Cc, Cd, Ce int64
	var Cf, ju, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct int64
	var Cu, Cv, Cw, jv, Cx, Cy, Cz, CA, CB, jw, CC, CD, CE, CF, CG, CH int64
	var CI, CJ, CK, CL, jx, CM, CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW int64
	var CX, CY, CZ, cR, jy, jz, C0, C1, C2, C3, C4, C5, C6, C7, jA, C8 int64
	var C9, Da, Db, Dc, jB int64
	var Dd, b, f, c, De, jC, jD, cS, aP, Df, Dg, Dh, Di, an, Dj, jE int32
	var aQ, jF, jG, Dk, jH, Dl, aR, jI, jJ, Dm, Dn, Do, Dp, Dq, Dr, Ds int32
	var Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI int32
	var DJ, DK, DL, DM, DN, jK, jL, DO, v, jM, jN, DP, aS, jO, jP, DQ int32
	var w, jQ, jR, DR, aT, jS, jT, DS, x, jU, jV, DT, aU, jW, jX, DU int32
	var y, jY, jZ, DV, aV, DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5, D6 int32
	var D7, D8, D9, Ea, j0, j1, Eb, Ec, Ed, Ee, Ef, z, j2, j3, Eg, aW int32
	var p, q, j4, j5, Eh, j6, j7, j8, j9, Ei, Ej, cT, Ek, El, ka, kb int32
	var cU, aX, Em, En, Eo, Ep, ao, Eq, kc, aY, kd, cV, ke, Er, Es, kf int32
	var Et, Eu, Ev, Ew, Ex, kg, Ey, kh, ki, cW, aZ, Ez, EA, EB, EC, a0 int32
	var ED, EE, a1, kj, kk, kl, A, EF, km, EG, EH, EI, EJ, EK, EL, a2 int32
	var EM, a3, kn, EN, EO, EP, EQ, ER, ES, h, ko, ET, kp, cX, EU, EV int32
	var EW, EX, EY, EZ, E0, E1, kq, kr, cY, a4, E2, E3, E4, E5, a5, E6 int32
	var E7, a6, ks, kt, ku, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, kv int32
	var kw, cZ, a7, Fi, Fj, Fk, Fl, a8, Fm, Fn, a9, kx, ky, kz, O, Fo int32
	var kA, Fp, Fq, Fr, Fs, Ft, kB, kC, c0, ba, Fu, Fv, Fw, Fx, bb, Fy int32
	var Fz, bc, kD, kE, kF, P, FA, kG, FB, FC, FD, bd, FE, be, kH, FF int32
	var FG, FH, kI, kJ, FI, FJ, FK, FL, FM, kK, kL, bf, bg, FN, FO, FP int32
	var FQ, FR, FS, FT, FU, kM, kN, FV, FW, FX, FY, FZ, kO, kP, F0, F1 int32
	var F2, F3, F4, F5, F6, Q, F7, F8, F9, Ga, Gb, Gc, Gd, kQ, Ge, Gf int32
	var kR, kS, Gg, bh, kT, kU, Gh, Gi, kV, kW, Gj, kX, kY, Gk, Gl, kZ int32
	var k0, Gm, Gn, Go, k1, c1, Gp, i, k2, Gq, k3, c2, Gr, Gs, Gt, Gu int32
	var Gv, Gw, Gx, Gy, k4, k5, c3, bi, Gz, GA, GB, GC, bj, GD, GE, bk int32
	var k6, k7, k8, GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, k9 int32
	var la, GR, bl, GS, lb, c4, GT, j, lc, GU, ld, c5, GV, GW, GX, GY int32
	var GZ, G1, G2, G3, le, lf, c6, bm, G4, G5, G6, G7, bn, G8, G9, bo int32
	var lg, lh, li, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, Hk, lj, lk int32
	var Hl, Hm, Hn, ll, Ho, Hp, lm, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy int32
	var Hz, HA, HB, HC, HD, HE, ln, lo, HF, HG, HH, ap, lp, c7, HI, lq int32
	var c8, lr, bp, c9, ls, HJ, HK, HL, HM, HN, HO, HP, HQ, HR, HS, HT int32
	var HU, lt, lu, lv, lw, HV, HW, HX, HY, HZ, H0, H1, H2, H3, H4, B int32
	var t, H5, H6, H7, lx, H8, H9, Ia, Ib, ly, Ic, r, R, Id, Ie, lz int32
	var If, lA, lB, Ig, Ih, Ii, Ij, lC, Ik, lD, lE, Il, Im, In, Io, lF int32
	var Ip, lG, lH, Iq, Ir, Is, It, lI, Iu, lJ, lK, Iv, Iw, Ix, lL, Iy int32
	var Iz, IA, lM, IB, lN, lO, da, IC, ID, lP, IE, IF, IG, IH, II, IJ int32
	var IK, S, lQ, IL, lR, IM, lS, lT, IN, IO, T, lU, IP, lV, IQ, lW int32
	var lX, IR, IS, U, lY, IT, IU, lZ, IV, l4, l5, IW, IX, IY, IZ, l6 int32
	var I0, I1, I2, I3, I4, I5, db, l7, dc, I6, l8, l9, ma, dd, I7, I8 int32
	var I9, Ja, mb, Jb, Jc, Jd, Je, Jf, Jg, mc, md, de, Jh, Ji, Jj, Jk int32
	var me, mf, df, Jl, Jm, mg, mh, mi, Jn, Jo, Jp, V, mj, Jq, mk, Jr int32
	var ml, mm, Js, Jt, W, bq, Ju, mn, mo, Jv, Jw, Jx, mp, Jy, mq, mr int32
	var Jz, JA, ms, mt, JB, JC, JD, JE, JF, JG, mu, mv, JH, mw, mx, my int32
	var mz, dg, JI, k, mA, JJ, mB, dh, JK, JL, JM, JN, JO, JP, JQ, JR int32
	var mC, mD, di, br, JS, JT, JU, JV, bs, JW, JX, bt, mE, mF, mG, JY int32
	var JZ, J0, J1, J2, J3, J4, J5, J6, J7, J8, mH, mI, dj, bu, J9, Ka int32
	var Kb, Kc, bv, Kd, Ke, bw, mJ, mK, mL, X, Kf, mM, Kg, Kh, Ki, Kj int32
	var Kk, mN, mO, dk, bx, Kl, Km, Kn, Ko, by, Kp, Kq, bz, mP, mQ, mR int32
	var Y, Kr, mS, Ks, Kt, Ku, Kv, bA, Kw, bB, mT, Kx, Ky, Kz, KA, mU int32
	var mV, dl, bC, KB, KC, KD, KE, bD, KF, KG, bE, mW, mX, mY, Z, KH int32
	var mZ, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, m0, KS, KT, aq, m1 int32
	var dm, KU, m2, m3, KV, KW, dn, KX, KY, KZ, K0, K1, K2, m4, m5, K3 int32
	var m6, m7, m8, do, K4, l, m9, K5, na, dp, K6, K7, K8, K9, La, Lb int32
	var Lc, Ld, nb, nc, dq, bF, Le, Lf, Lg, Lh, bG, Li, Lj, bH, nd, ne int32
	var nf, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, ng, nh, dr, bI, Lt, Lu int32
	var Lv, Lw, bJ, Lx, Ly, bK, ni, nj, nk, aa, Lz, nl, LA, LB, LC, LD int32
	var LE, nm, nn, ds, bL, LF, LG, LH, LI, bM, LJ, LK, bN, no, np, nq int32
	var ab, LL, nr, LM, LN, LO, LP, bO, LQ, bP, ns, LR, LS, LT, LU, nt int32
	var nu, dt, bQ, LV, LW, LX, LY, bR, LZ, L0, bS, nv, nw, nx, ac, L2 int32
	var ny, L3, L4, L5, L6, L7, L8, L9, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh int32
	var Mi, Mj int32
	var Mk, Ml, Mm, d, Mn, ad, n, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw float64
	var Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ, MK, du, ML float64
	var MM, MN, MO, MP, s, MQ, ae, nz, MR, I, nA, dv, nB, dw, nC, nD float64
	var MS, dx, nE, MT, MU, nF, dy, MV, bT, nG, nH, MW, dz, bU, ar, bV float64
	var nI, nJ, bW, nK, nL, nM, nN, nO, nP, nQ, nR, MX, J, nS, nT, bX float64
	var bY, bZ, MY, MZ, M0, nU, nV, as, at, M1, M2, M3, M4, M5, M6, nW float64
	var M7, K, nX, dA, nY, M8, dB, nZ, M9, Na, dC, n0, Nb, n1, n2, dD float64
	var dE, Nc, n3, n4, Nd, n5, n6, n7, n8, Ne, n9, oa, ob, oc, od, oe float64
	var of, og, oh, oi, oj, ok, ol, om, Nf, on, oo, Ng, op, oq, Nh, or float64
	var os, ot, dF, ou, dG, ov, ow, ox, oy, oz, oA, Ni, Nj, Nk, Nl, L float64
	var Nm, af, Nn, No, oB, oC, au, u, oD, oE, ag, Np, Nq, oF, oG, av float64
	var aw, oH, oI, oJ, oK, Nr, oL, Ns, oM, Nt, oN, oO, oP, oQ, oR, oS float64
	var Nu, oT, oU, oV, dH, oW, oX, Nv, Nw, Nx, oY, oZ, o0, o1, o2, o3 float64
	var Ny, Nz, o4, o5, NA, o6, o7, NB, o8, o9, NC, pa, pb, pc, dI, dJ float64
	var pd, pe, pf, ND, NE, NF, NG, pg, dK, ph, pi, dL, pj, NH, NI, pk float64
	var pl, NJ, NK, NL, pm, pn, NM, po, pp, NN, pq, pr, NO, ps, pt, pu float64
	var dM, pv, NP, pw, px, NQ, NR, NS, NT, NU, NV, NW, py, pz, pA, NX float64
	var ah, ax, NY, NZ, pB, pC, ay, az, N0, N1, N2, N3, N4, N5, N6, N7 float64
	var N8, N9, Oa, Ob, pD, pE, Oc, Od, Oe, dN, pF, dO, dP, pG, Of, Og float64
	var Oh, Oi, pH, pI, Oj, Ok, pJ, pK, pL, Ol, ai, Om, On, pM, pN, aA float64
	var Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, Oy, Oz, OA, OB float64
	e = 0
	Dd = m.G0
	b = Dd - 7936
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	c = f + l1
	Mk = *(*float64)(unsafe.Add(a, uint32(c)+8))
	pO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = pO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Mk
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Ml = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Ml
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = dQ
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = pP
	Fn736(m, b+7872, b+6024)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	jC = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(jC<<1)+uint32(_consts[83]))))
	cS = jC * 12
	aP = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[84])))
	Df = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[85])))
	if uint32(Df) <= uint32(aP) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[84]))) = aP + jD
	Dg = *(*int32)(unsafe.Add(a, _consts[86]))
	Dh = 72
	*(*uint8)(unsafe.Add(a, uint32(Dg+int32(uint32(aP)>>4)))) = uint8(Dh)
	an = aP
cj:
	Dj = 0
	jE = *(*int32)(unsafe.Add(a, _consts[75]))
	aQ = jE + an
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = Dj
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 4
	jF = an + 16
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = jF
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	base.MemoryFill(m, jE+jF, int32(0), int32(32))
	jG = f + an
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	Dk = *(*int32)(unsafe.Add(a, uint32(c)))
	jH = f + Dk
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(jH)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dR
	Mm = *(*float64)(unsafe.Add(a, uint32(jH)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Mm
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Mn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Mn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(an)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dR
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = dS
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = pR
	Fn1680(m, b+7824, b+6008, b+5992)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	aR = base.I32_trunc_sat_f64_u(ad)
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	dT = aj & 4294967295
	if dT != 0 {
		goto ck
	}
	if aR == 0 {
		goto i
	}
ck:
	jI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(jI)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	n = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = n
	jJ = f + jI
	Mo = *(*float64)(unsafe.Add(a, uint32(jJ)+1368))
	pS = int64(*(*uint8)(unsafe.Add(a, uint32(jJ)+1376)))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = pS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = pT
	Dm = Fn2593(m, b+5976, 84744, 8)
	a = m.M
	if Dm != 0 {
		goto cl
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = pV
	Dn = Fn2593(m, b+5944, 84792, 7)
	a = m.M
	if Dn != 0 {
		goto s
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = pX
	Do = Fn2593(m, b+5928, 84808, 5)
	a = m.M
	if Do != 0 {
		goto s
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = pZ
	Dp = Fn2593(m, b+5912, 89896, 7)
	a = m.M
	if Dp != 0 {
		goto cm
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = p1
	Dq = Fn2593(m, b+5896, 89784, 8)
	a = m.M
	if Dq != 0 {
		goto cn
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = p3
	Dr = Fn2593(m, b+5880, 90144, 10)
	a = m.M
	if Dr != 0 {
		goto aG
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = p5
	Ds = Fn2593(m, b+5864, 90008, 9)
	a = m.M
	if Ds != 0 {
		goto aG
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = p7
	Dt = Fn2593(m, b+5848, 89480, 5)
	a = m.M
	if Dt != 0 {
		goto co
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = p9
	Du = Fn2593(m, b+5784, 89752, 8)
	a = m.M
	if Du != 0 {
		goto f
	}
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = qb
	Dv = Fn2593(m, b+5768, 89768, 8)
	a = m.M
	if Dv != 0 {
		goto f
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = qd
	Dw = Fn2593(m, b+5752, 89960, 9)
	a = m.M
	if Dw != 0 {
		goto f
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qf
	Dx = Fn2593(m, b+5736, 82784, 9)
	a = m.M
	if Dx != 0 {
		goto f
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qh
	Dy = Fn2593(m, b+5720, 89928, 7)
	a = m.M
	if Dy != 0 {
		goto f
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qj
	Dz = Fn2593(m, b+5704, 89864, 8)
	a = m.M
	if Dz != 0 {
		goto f
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ql
	DA = Fn2593(m, b+5688, 90056, 9)
	a = m.M
	if DA != 0 {
		goto f
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = qn
	DB = Fn2593(m, b+5672, 89592, 11)
	a = m.M
	if DB != 0 {
		goto f
	}
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = qp
	DC = Fn2593(m, b+5656, 89736, 4)
	a = m.M
	if DC != 0 {
		goto g
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qr
	DD = Fn2593(m, b+5640, 89880, 7)
	a = m.M
	if DD != 0 {
		goto g
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = qt
	DE = Fn2593(m, b+5624, 90024, 9)
	a = m.M
	if DE != 0 {
		goto g
	}
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = qv
	DF = Fn2593(m, b+5608, 89832, 8)
	a = m.M
	if DF != 0 {
		goto g
	}
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = qx
	DG = Fn2593(m, b+5592, 90040, 9)
	a = m.M
	if DG != 0 {
		goto g
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = qz
	DH = Fn2593(m, b+5576, 89848, 8)
	a = m.M
	if DH != 0 {
		goto g
	}
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = qB
	DI = Fn2593(m, b+5560, 89944, 9)
	a = m.M
	if DI != 0 {
		goto g
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = qD
	DJ = Fn2593(m, b+5544, 89712, 4)
	a = m.M
	if DJ != 0 {
		goto g
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = qF
	DK = Fn2593(m, b+5528, 89624, 11)
	a = m.M
	if DK != 0 {
		goto t
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = qH
	DL = Fn2593(m, b+5512, 89800, 8)
	a = m.M
	if DL != 0 {
		goto t
	}
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = qJ
	DM = Fn2593(m, b+5496, 90072, 9)
	a = m.M
	if DM != 0 {
		goto t
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = qL
	DN = Fn2593(m, b+5480, 90128, 10)
	a = m.M
	if DN != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(jK)
	dU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dU
	jL = f + jK
	Mp = *(*float64)(unsafe.Add(a, uint32(jL)+uint32(_consts[152])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Mp
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[154]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = dV
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = dV
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = qO
	DO = m.G0
	v = DO - 32
	m.G0 = v
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	if dW != 1 {
		goto cp
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	Mq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	Mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	aS = base.B2i32(qP == 1) & base.F64_eq(Mq, Mr)
E:
	m.G0 = v + 32
	if aS != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	jO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(jO)
	dX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = dX
	jP = f + jO
	Mu = *(*float64)(unsafe.Add(a, uint32(jP)+uint32(_consts[160])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Mu
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[162]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dY
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = dY
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = qW
	DQ = m.G0
	w = DQ - 32
	m.G0 = w
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if dZ != 1 {
		goto cq
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	Mv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	Mw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	aT = base.B2i32(qX == 1) & base.F64_eq(Mv, Mw)
G:
	m.G0 = w + 32
	if aT != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	jS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(jS)
	d0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d0
	jT = f + jS
	Mz = *(*float64)(unsafe.Add(a, uint32(jT)+uint32(_consts[168])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Mz
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[170]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = d1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = d1
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q4
	DS = m.G0
	x = DS - 32
	m.G0 = x
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	if d2 != 1 {
		goto cr
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	MA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	MB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	aU = base.B2i32(q5 == 1) & base.F64_eq(MA, MB)
H:
	m.G0 = x + 32
	if aU != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	jW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(jW)
	d3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d3
	jX = f + jW
	ME = *(*float64)(unsafe.Add(a, uint32(jX)+uint32(_consts[164])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = ME
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(jX)+uint32(_consts[165]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d4
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = d4
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = rc
	DU = m.G0
	y = DU - 32
	m.G0 = y
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if d5 != 1 {
		goto cs
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	MF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	MG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	aV = base.B2i32(rd == 1) & base.F64_eq(MF, MG)
I:
	m.G0 = y + 32
	if aV != 0 {
		goto ct
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = rj
	DW = Fn2593(m, b+5336, 89464, 6)
	a = m.M
	if DW != 0 {
		goto aH
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = rl
	DX = Fn2593(m, b+5320, 94392, 9)
	a = m.M
	if DX != 0 {
		goto aH
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = rn
	DY = Fn2593(m, b+5304, 89576, 5)
	a = m.M
	if DY != 0 {
		goto cu
	}
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = rp
	DZ = Fn2593(m, b+5288, 89704, 4)
	a = m.M
	if DZ != 0 {
		goto J
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = rr
	D0 = Fn2593(m, b+5272, 89744, 3)
	a = m.M
	if D0 != 0 {
		goto J
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = rt
	D1 = Fn2593(m, b+5256, 89512, 5)
	a = m.M
	if D1 != 0 {
		goto J
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = rv
	D2 = Fn2593(m, b+5240, 94408, 17)
	a = m.M
	if D2 != 0 {
		goto h
	}
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = rx
	D3 = Fn2593(m, b+5224, 94432, 18)
	a = m.M
	if D3 != 0 {
		goto h
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = rz
	D4 = Fn2593(m, b+5208, 90088, 13)
	a = m.M
	if D4 != 0 {
		goto h
	}
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = rB
	D5 = Fn2593(m, b+5192, 89608, 11)
	a = m.M
	if D5 != 0 {
		goto h
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = rD
	D6 = Fn2593(m, b+5176, 89672, 11)
	a = m.M
	if D6 != 0 {
		goto h
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = rF
	D7 = Fn2593(m, b+5160, 90176, 10)
	a = m.M
	if D7 != 0 {
		goto h
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = rH
	D8 = Fn2593(m, b+5144, 89688, 11)
	a = m.M
	if D8 != 0 {
		goto h
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = rJ
	D9 = Fn2593(m, b+5128, 89976, 9)
	a = m.M
	if D9 != 0 {
		goto h
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = rL
	Ea = Fn2593(m, b+5112, 89384, 6)
	a = m.M
	if Ea == 0 {
		goto cv
	}
	p = 5520
	q = 5512
	s = n
	o = g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(j4)
	j5 = f + j4
	rY = int64(*(*uint8)(unsafe.Add(a, uint32(j5+p))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = rY
	MQ = *(*float64)(unsafe.Add(a, uint32(j5+q)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = MQ
	ae = s
	b2 = o
cw:
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ee
	nz = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = nz
	if ee == 1 {
		I = nz
		goto cx
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = r0
	Fn1001(m, b+7920, b+5064)
	a = m.M
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	MR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	I = MR
cx:
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto cy
	}
	j7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
cz:
	ef = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ef
	j8 = int32(uint32(j7)>>2) & 1
	dw = base.F64_convert_i32_u(j8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dw
	nC = float64(0)
	j9 = base.F64_gt(dw, nC) | base.F64_lt(dw, nC)
	if j9 == 0 {
		goto cA
	}
	if j9 != 0 {
		goto cB
	}
	nD = float64(1)
cC:
	b3 = ef
	dy = nD
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dy
	if j8 == 0 {
		bT = ad
		aB = aj
		goto aJ
	}
	if dT != 7 {
		goto cD
	}
	if aR == 0 {
		goto cE
	}
cD:
	cT = base.I32_wrap_i64(aj)
	if cT < 6 {
		goto K
	}
	if base.B2i32(cT == 7)&base.B2i32(aR == 0) != 0 {
		goto K
	}
	if cT|128 == 195 {
		goto K
	}
	ej = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = ej
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = ek
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = ek
	Fn1127(m, b+7920, b+5016, b+5000)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = r7
cF:
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = el
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = sb
	em = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = el
	Fn1168(m, b+7856, b+4984, b+4968)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	MV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	bT = MV
	aB = sc
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aB
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(ka<<1)+uint32(_consts[83]))))
	cU = ka * 12
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[84])))
	Em = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[85])))
	if uint32(Em) <= uint32(aX) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[84]))) = aX + kb
	En = *(*int32)(unsafe.Add(a, _consts[86]))
	Eo = 72
	*(*uint8)(unsafe.Add(a, uint32(En+int32(uint32(aX)>>4)))) = uint8(Eo)
	ao = aX
cH:
	Eq = 0
	kc = *(*int32)(unsafe.Add(a, _consts[75]))
	aY = kc + ao
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = Eq
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 4
	kd = ao + 16
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = kd
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	base.MemoryFill(m, kc+kd, int32(0), int32(32))
	cV = f + ao
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(ao)
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eo
	ke = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	eq = eo & 4294967295
	if eq != 7 {
		goto aK
	}
	if base.I32_trunc_sat_f64_u(nG) != 0 {
		goto aK
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	MW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	aE = se
	aF = ep
	bY = nH
	bZ = MW
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bZ
	ER = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ER == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = eE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	sO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	MY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = MY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sO
	ES = m.G0
	h = ES - 48
	m.G0 = h
	ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	if ko == 6 {
		goto cI
	}
	if ko != 33 {
		goto cJ
	}
	ET = 0
	kp = *(*int32)(unsafe.Add(a, _consts[75]))
	MZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	cX = kp + base.I32_trunc_sat_f64_u(MZ)
	EU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if EU == ET {
		goto cK
	}
	EV = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if EV != 0 {
		goto cL
	}
cK:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = eF
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eF
u:
	eH = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eI
	*(*int64)(unsafe.Add(a, uint32(h))) = eI
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eH
	Fn1221(m, b+7008, h)
	a = m.M
aL:
	m.G0 = h + 48
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	if 1 < uint64(eJ+-1) {
		goto cM
	}
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	nV = float64(0)
	if base.F64_gt(nU, nV)|base.F64_lt(nU, nV) == 1 {
		goto aM
	}
aN:
	Fn2501(m, 42, 68104)
	a = m.M
	Mj = m.ExcPending
	if Mj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ci:
	Di = Fn2503(m, jD, 72)
	a = m.M
	an = Di
	goto cj
i:
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = e6
	nW = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = nW
	if e6 == 1 {
		K = nW
		goto cN
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = tF
	Fn1001(m, b+7920, b+4344)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	M7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	K = M7
cN:
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto cO
	}
	kJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
cP:
	if kJ&7 != 0 {
		goto cQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	M8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = M8
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = e7
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = tG
	FI = Fn2593(m, b+4328, 90056, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	dB = base.F64_convert_i32_s(FI)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dB
	nZ = float64(0)
	if base.F64_gt(dB, nZ)|base.F64_lt(dB, nZ) != 0 {
		goto cR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 37
	M9 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = M9
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = e8
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = tH
	FJ = Fn2593(m, b+4312, 89688, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_s(FJ)
cR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	Na = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = Na
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = tJ
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e9
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = tK
	FK = Fn2593(m, b+4296, 89864, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	dC = base.F64_convert_i32_s(FK)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dC
	n0 = float64(0)
	if base.F64_gt(dC, n0)|base.F64_lt(dC, n0) != 0 {
		goto cS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 37
	Nb = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = Nb
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = fa
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = tL
	FL = Fn2593(m, b+4280, 90176, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_s(FL)
cS:
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = tN
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 1 < uint64(fb+-1) {
		goto cT
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	n2 = float64(0)
	if base.F64_gt(n1, n2)|base.F64_lt(n1, n2) == 1 {
		goto aO
	}
e:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if 1 < uint64(fl+-1) {
		goto cU
	}
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	oc = float64(0)
	if base.F64_gt(ob, oc)|base.F64_lt(ob, oc) != 1 {
		goto M
	}
N:
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = uf
	Fn2612(m, b+7920, b+4040, 67944, 1167632)
	a = m.M
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ch
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ug
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if ch != 1 {
		goto cV
	}
	if fn != 1 {
		goto k
	}
	if base.F64_ne(og, of) != 0 {
		goto k
	}
	Q = b + 7872
v:
	fu = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fu
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if 1 < uint64(fw+-1) {
		goto cW
	}
	ol = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	om = float64(0)
	if base.F64_gt(ol, om)|base.F64_lt(ol, om) == 1 {
		goto aP
	}
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 0
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = u6
w:
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	oA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if fL != 1 {
		goto cX
	}
	if fK != 1 {
		goto l
	}
	if base.F64_ne(oz, oA) != 0 {
		goto l
	}
d:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	if 1 < uint64(gR+-1) {
		goto cY
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	oQ = float64(0)
	if base.F64_gt(oP, oQ)|base.F64_lt(oP, oQ) == 1 {
		goto aR
	}
aS:
	gS = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = gS
	gT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gT
	Fn1510(m, b+7920, b+2824, -199021106)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xh
cZ:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gU
	Fn2612(m, b+7920, b+2808, 94288, 1169576)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aL
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aL
	if 1 < uint64(aL+-1) {
		goto c0
	}
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	oS = float64(0)
	if base.F64_gt(oR, oS)|base.F64_lt(oR, oS) == 1 {
		goto aT
	}
O:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gZ
	HB = Fn2593(m, b+2744, 89432, 6)
	a = m.M
	if HB != 0 {
		goto c1
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = xp
	HC = Fn2593(m, b+2728, 30872, 5)
	a = m.M
	if HC == 0 {
		goto aU
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = xr
	Fn2612(m, b+7920, b+2712, 68448, 1169720)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g1
	HE = Fn2593(m, b+2696, 95064, 4)
	a = m.M
	if HE == 0 {
		goto aU
	}
c1:
	g3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g3
	ln = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(ln)
	lo = f + ln
	xs = int64(*(*uint8)(unsafe.Add(a, uint32(lo)+uint32(_consts[138]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = xs
	Nu = *(*float64)(unsafe.Add(a, uint32(lo)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Nu
x:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if 1 < uint64(hj+-1) {
		goto c2
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	o5 = float64(0)
	if base.F64_gt(o4, o5)|base.F64_lt(o4, o5) == 1 {
		goto aV
	}
m:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cy
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = yf
	if 1 < uint64(cy+-1) {
		goto c3
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	o9 = float64(0)
	if base.F64_gt(o8, o9)|base.F64_lt(o8, o9) == 1 {
		goto aW
	}
y:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	if 1 < uint64(hs+-1) {
		goto c4
	}
	pa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	pb = float64(0)
	if base.F64_gt(pa, pb)|base.F64_lt(pa, pb) == 1 {
		goto aX
	}
aY:
	ht = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = ht
	hu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hu
	Fn1510(m, b+7920, b+2152, -199021106)
	a = m.M
	H4 = m.ExcPending
	if H4 != 0 {
		goto a
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = yu
c5:
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = yw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	pc = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pc
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(B)
	if B|128 != 195 {
		goto b
	}
	t = f + base.I32_trunc_sat_f64_u(pc)
	H5 = *(*int32)(unsafe.Add(a, uint32(t)))
	switch H5 + -5 {
	case 0:
		goto c6
	default:
	case 2:
		goto c7
	case 3:
		goto c8
	case 4:
		goto c9
	case 6:
		goto da
	case 10:
		goto db
	}
b:
	h1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h1
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	pg = base.F64_convert_i32_u(db)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = pg
	l7 = f + db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1328)))
	dK = *(*float64)(unsafe.Add(a, uint32(l7)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(dc) & 255
	if 1 < uint32((dc+-1)&255) {
		goto dc
	}
	ph = float64(0)
	if base.F64_gt(dK, ph)|base.F64_lt(dK, ph) != 1 {
		goto aZ
	}
dd:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 37
	NM = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = NM
	id = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = id
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = zB
	Jd = Fn2593(m, b+1656, 90272, 16)
	a = m.M
	if Jd != 0 {
		goto de
	}
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = zD
	Je = Fn2593(m, b+1640, 90320, 14)
	a = m.M
	if Je != 0 {
		goto df
	}
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = zF
	Jf = Fn2593(m, b+1624, 90344, 17)
	a = m.M
	if Jf == 0 {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4681315341035372544
n:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cB
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zG
	if 1 < uint64(cB+-1) {
		goto dh
	}
	po = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	pp = float64(0)
	if base.F64_gt(po, pp)|base.F64_lt(po, pp) == 1 {
		goto a0
	}
o:
	i2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i2
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(aq)
	m1 = f + aq
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+uint32(_consts[122]))))
	dP = *(*float64)(unsafe.Add(a, uint32(m1)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(dm) & 255
	if 1 < uint32((dm+-1)&255) {
		goto di
	}
	pG = float64(0)
	if base.F64_gt(dP, pG)|base.F64_lt(dP, pG) == 1 {
		m3 = aq
		goto a1
	}
	dn = aq
a2:
	cM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = i5
	Oh = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Oh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Oi = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Oi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i6
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = BF
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i6
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = BG
	Fn744(m, b+7920, dn, b+664, b+648)
	a = m.M
	KX = m.ExcPending
	if KX != 0 {
		goto a
	}
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = BI
dj:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cN
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = BJ
	if 1 < uint64(cN+-1) {
		goto dk
	}
	pH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	pI = float64(0)
	if base.F64_gt(pH, pI)|base.F64_lt(pH, pI) == 1 {
		goto a3
	}
p:
	cR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = jy
	Oz = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Oz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	OA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = OA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jz
	L9 = *(*int32)(unsafe.Add(a, uint32(c)))
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jz
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C7
	Fn845(m, b+7920, L9, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	Ma = m.ExcPending
	if Ma != 0 {
		goto a
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	OB = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = OB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jA
	Mb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jA
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Da
	Fn491(m, b+7920, Mb, b+24, b+8)
	a = m.M
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	Md = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Md == 0 {
		goto dl
	}
	Db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Dc
dm:
	m.G0 = b + 7936
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5504
	q = 5496
	s = n
	o = g
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5488
	q = 5480
	s = n
	o = g
	goto c
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5472
	q = 5464
	s = n
	o = g
	goto c
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5456
	q = 5448
	s = n
	o = g
	goto c
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5424
	q = 5416
	s = n
	o = g
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5392
	q = 5384
	s = n
	o = g
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5344
	q = 5336
	s = n
	o = g
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5328
	q = 5320
	s = n
	o = g
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5312
	q = 5304
	s = n
	o = g
	goto c
co:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ML = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ML
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = d9
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = rS
	Fn2612(m, b+7920, b+5832, 82976, 1166840)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eb
	ec = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = ec
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = ea
	Ef = m.G0
	z = Ef - 32
	m.G0 = z
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	if ed != b1 {
		goto dn
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	MM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	MN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	aW = base.B2i32(rT == 1) & base.F64_eq(MM, MN)
P:
	m.G0 = z + 32
	if aW != 0 {
		goto i
	}
	goto f
Q:
	p = 5296
	q = 5288
	s = du
	o = b0
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	du = n
	b0 = g
	goto Q
cn:
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4680902474419142656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	du = float64(89728)
	b0 = d8
	goto Q
cm:
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4680890929547051008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	du = float64(89560)
	b0 = d7
	goto Q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	p = 5280
	q = 5272
	s = n
	o = g
	goto c
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	MJ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = MJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = d6
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = rQ
	Fn737(m, b+7136, b+5960)
	a = m.M
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	if rR != 1 {
		goto s
	}
	MK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if base.F64_eq(MK, float64(0)) != 0 {
		goto i
	}
	goto s
cp:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	jN = base.I32_wrap_i64(dW)
	if jN&-129 != 67 {
		goto do
	}
	if jM&-129 == 67 {
		qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = qQ
		qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = qR
		qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
		*(*int64)(unsafe.Add(a, uint32(v))) = qS
		qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = qT
		DP = Fn2594(m, v+16, v)
		a = m.M
		aS = DP
		goto E
	}
do:
	if jN != jM {
		aS = 0
		goto E
	}
	Ms = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	Mt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	aS = base.B2i32(base.I32_trunc_sat_f64_u(Ms) == base.I32_trunc_sat_f64_u(Mt))
	goto E
cq:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	jR = base.I32_wrap_i64(dZ)
	if jR&-129 != 67 {
		goto dp
	}
	if jQ&-129 == 67 {
		qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = qY
		qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = qZ
		q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
		*(*int64)(unsafe.Add(a, uint32(w))) = q0
		q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = q1
		DR = Fn2594(m, w+16, w)
		a = m.M
		aT = DR
		goto G
	}
dp:
	if jR != jQ {
		aT = 0
		goto G
	}
	Mx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	My = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	aT = base.B2i32(base.I32_trunc_sat_f64_u(Mx) == base.I32_trunc_sat_f64_u(My))
	goto G
cr:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	jV = base.I32_wrap_i64(d2)
	if jV&-129 != 67 {
		goto dq
	}
	if jU&-129 == 67 {
		q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = q6
		q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = q7
		q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
		*(*int64)(unsafe.Add(a, uint32(x))) = q8
		q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = q9
		DT = Fn2594(m, x+16, x)
		a = m.M
		aU = DT
		goto H
	}
dq:
	if jV != jU {
		aU = 0
		goto H
	}
	MC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	MD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	aU = base.B2i32(base.I32_trunc_sat_f64_u(MC) == base.I32_trunc_sat_f64_u(MD))
	goto H
cs:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	jZ = base.I32_wrap_i64(d5)
	if jZ&-129 != 67 {
		goto dr
	}
	if jY&-129 == 67 {
		re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = re
		rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = rf
		rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
		*(*int64)(unsafe.Add(a, uint32(y))) = rg
		rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = rh
		DV = Fn2594(m, y+16, y)
		a = m.M
		aV = DV
		goto I
	}
dr:
	if jZ != jY {
		aV = 0
		goto I
	}
	MH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	MI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	aV = base.B2i32(base.I32_trunc_sat_f64_u(MH) == base.I32_trunc_sat_f64_u(MI))
	goto I
cv:
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = rN
	j0 = 5536
	j1 = 5528
	Eb = Fn2593(m, b+5096, 89400, 6)
	a = m.M
	if Eb != 0 {
		p = j0
		q = j1
		s = n
		o = g
		goto c
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = rP
	Ec = Fn2593(m, b+5080, 89288, 12)
	a = m.M
	if Ec != 0 {
		p = j0
		q = j1
		s = n
		o = g
		goto c
	}
	ae = n
	b2 = g
	goto cw
dn:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	j3 = base.I32_wrap_i64(ed)
	if j3&-129 != 67 {
		goto ds
	}
	if j2&-129 == 67 {
		rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = rU
		rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = rV
		rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
		*(*int64)(unsafe.Add(a, uint32(z))) = rW
		rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = rX
		Eg = Fn2594(m, z+16, z)
		a = m.M
		aW = Eg
		goto P
	}
ds:
	if j3 != j2 {
		aW = 0
		goto P
	}
	MO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	MP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	aW = base.B2i32(base.I32_trunc_sat_f64_u(MO) == base.I32_trunc_sat_f64_u(MP))
	goto P
cy:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		j6 = 0
		goto dt
	}
	nA = float64(4.294967296e+09)
	dv = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), nA)), I)
	if base.F64_lt(dv, float64(0)) != 0 {
		goto du
	}
	nB = dv
dv:
	j6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nB))
dt:
	j7 = j6
	goto cz
du:
	nB = base.F64_add(dv, nA)
	goto dv
cA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 37
	MS = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = MS
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = eg
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = r1
	eh = 2
	Ei = Fn2593(m, b+5048, 89464, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eh
	dx = base.F64_convert_i32_s(Ei)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dx
	nE = float64(0)
	if base.F64_gt(dx, nE)|base.F64_lt(dx, nE) != 1 {
		goto dw
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	MT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	b3 = r2
	dy = MT
	goto aI
cB:
	nD = float64(0)
	goto cC
dw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	MU = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = MU
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = ei
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = r3
	Ej = Fn2593(m, b+5032, 94392, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	nF = base.F64_convert_i32_s(Ej)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nF
	b3 = eh
	dy = nF
	goto aI
cE:
	en = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 0
	bT = float64(0)
	aB = en
	goto aJ
K:
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = r9
	goto cF
cG:
	Ep = Fn2503(m, kb, 72)
	a = m.M
	ao = Ep
	goto cH
aK:
	b4 = eq
	dz = nG
	aC = ep
	bU = nH
a4:
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = er
	Fn2612(m, b+7920, b+4952, 87856, 1166912)
	a = m.M
	Er = m.ExcPending
	if Er != 0 {
		goto a
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = sg
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	Fn2612(m, b+7920, b+4936, 87784, 1166984)
	a = m.M
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 2
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b5
	bV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bV
	kf = base.B2i32(b5 != 1)
	nI = base.F64_convert_i32_u(kf | base.F64_ne(bV, float64(26)))
	if base.F64_ne(bV, float64(5)) != 0 {
		goto dx
	}
	nJ = float64(0)
dy:
	if b5 != 1 {
		goto dz
	}
	bW = nJ
dA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bW
	nK = float64(0)
	if base.F64_gt(bW, nK)|base.F64_lt(bW, nK) != 1 {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(kf | base.F64_ne(bV, float64(27)))
dB:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = sh
	if 1 < uint64(b6+-1) {
		goto dC
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	nM = float64(0)
	if base.F64_gt(nL, nM)|base.F64_lt(nL, nM) != 1 {
		goto R
	}
a5:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = b7
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sk
	if 1 < uint64(b7+-1) {
		goto dD
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	nO = float64(0)
	if base.F64_gt(nN, nO)|base.F64_lt(nN, nO) != 1 {
		goto S
	}
a6:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = b8
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = sn
	if 1 < uint64(b8+-1) {
		goto dE
	}
	nP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	nQ = float64(0)
	if base.F64_gt(nP, nQ)|base.F64_lt(nP, nQ) != 1 {
		goto T
	}
	C = aC
	J = bU
a7:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if 1 < uint64(eC+-1) {
		goto dF
	}
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nT = float64(0)
	if base.F64_gt(nS, nT)|base.F64_lt(nS, nT) != 1 {
		goto U
	}
	aE = ak
	aF = C
	bY = J
	bZ = ar
	goto L
dG:
	aE = ak
	aF = C
	bY = J
	bZ = ar
	goto L
dx:
	nJ = nI
	goto dy
dz:
	bW = nI
	goto dA
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ak) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0))
	goto a5
dC:
	if b6 == 0 {
		goto R
	}
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = sj
	Et = Fn2487(m, b+4920)
	a = m.M
	if Et != 0 {
		goto a5
	}
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(aB) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bT) == 0))
	goto a6
dD:
	if b7 == 0 {
		goto S
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = sm
	Eu = Fn2487(m, b+4904)
	a = m.M
	if Eu != 0 {
		goto a6
	}
	goto S
T:
	Ew = *(*int32)(unsafe.Add(a, uint32(c)))
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = st
	Fn447(m, b+7568, Ew, b+4872, b+4856)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if b9 != 0 {
		goto dH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
	ca = 37
a8:
	C = ca
	J = d
	goto a7
dE:
	if b8 == 0 {
		goto T
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = sp
	Ev = Fn2487(m, b+4888)
	a = m.M
	if Ev != 0 {
		C = aC
		J = bU
		goto a7
	}
	goto T
dH:
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	kg = base.B2i32(b9 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(nR) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(kg)
	et = 37
	if kg != 1 {
		ca = et
		goto a8
	}
	Ey = 3
	kh = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(kh<<1)+uint32(_consts[83]))))
	cW = kh * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[84])))
	Ez = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
	if uint32(Ez) <= uint32(aZ) {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[84]))) = aZ + ki
	EA = *(*int32)(unsafe.Add(a, _consts[86]))
	EB = 7
	*(*uint8)(unsafe.Add(a, uint32(EA+int32(uint32(aZ)>>4)))) = uint8(EB)
	a0 = aZ
dJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = base.F64_convert_i32_u(a0)
	ED = 0
	EE = *(*int32)(unsafe.Add(a, _consts[75]))
	a1 = EE + a0
	*(*uint16)(unsafe.Add(a, uint32(a1)+2)) = uint16(Ey)
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(ED)
	*(*int64)(unsafe.Add(a, uint32(a1)+4)) = 65536
	kj = a0 + 16
	kk = 2147483647
	if uint32(kj) < uint32(kk) {
		goto dK
	}
	kl = kk
dL:
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = kl
	MX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	A = f + base.I32_trunc_sat_f64_u(MX)
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = dz
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = nR
	*(*float64)(unsafe.Add(a, uint32(A)+40)) = ar
	EF = 3
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(EF)
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	if km != 0 {
		goto dM
	}
	EG = Fn2581(m, 94696)
	a = m.M
	EH = m.ExcPending
	if EH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(EG)
	eu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = eu
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = sw
	Fn1456(m, b+7904, b+4840, 1060568, b+4824)
	a = m.M
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
dN:
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sy
	EJ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if EJ == 0 {
		goto dO
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = ev
	Fn2612(m, b+7520, b+4808, 68512, 1167272)
	a = m.M
	EK = m.ExcPending
	if EK != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = ex
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = sC
	Fn1682(m, b+7552, b+4792, b+4776, b+4760)
	a = m.M
	EL = m.ExcPending
	if EL != 0 {
		goto a
	}
dP:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eA
	ca = et
	goto a8
dI:
	EC = Fn2503(m, ki, 7)
	a = m.M
	a0 = EC
	goto dJ
dK:
	kl = kj
	goto dL
dM:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(km)
	goto dN
dO:
	a2 = Fn2481(m, ke, 72)
	a = m.M
	EM = m.ExcPending
	if EM != 0 {
		goto a
	}
	a3 = f + a2
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a2 + 16
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = kn
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = sE
	Fn2575(m, a2, kn, b+4744)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = base.F64_convert_i32_u(a2)
	ez = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = ez
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = sH
	Fn1136(m, b+7920, b+4728, b+4712)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = sJ
	goto dP
U:
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = sN
	Fn2612(m, b+7920, b+4680, 4488, 1167344)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aD
	bX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bX
	if base.I32_wrap_i64(aD) != 7 {
		b4 = aD
		dz = bX
		aC = C
		bU = J
		goto a4
	}
	if base.I32_trunc_sat_f64_u(bX) != 0 {
		b4 = aD
		dz = bX
		aC = C
		bU = J
		goto a4
	}
	goto dG
dF:
	if eC == 0 {
		goto U
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = sL
	EP = Fn2487(m, b+4696)
	a = m.M
	if EP != 0 {
		aE = ak
		aF = C
		bY = J
		bZ = ar
		goto L
	}
	goto U
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = 2
	EX = *(*int32)(unsafe.Add(a, _consts[75]))
	M0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	EY = *(*int32)(unsafe.Add(a, uint32(EX+base.I32_trunc_sat_f64_u(M0))))
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(EY)+uint32(_consts[316]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = base.F64_convert_i32_u(int32(uint32(EZ)>>4) & 1)
	goto aL
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = 0
	goto aL
cL:
	EW = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	D = *(*int64)(unsafe.Add(a, uint32(kp+EW)))
	if D == 0 {
		eG = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = eG
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = eG
		goto u
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = D
		goto u
	}
	if D&4398046511104 != 0 {
		Fn2482(m, h+32, D)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto u
aM:
	E1 = 4
	kq = int32(*(*uint8)(unsafe.Add(a, _consts[317])))
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(kq<<1)+uint32(_consts[83]))))
	cY = kq * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[84])))
	E2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[85])))
	if uint32(E2) <= uint32(a4) {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[84]))) = a4 + kr
	E3 = *(*int32)(unsafe.Add(a, _consts[86]))
	E4 = 7
	*(*uint8)(unsafe.Add(a, uint32(E3+int32(uint32(a4)>>4)))) = uint8(E4)
	a5 = a4
dR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(a5)
	E6 = 0
	E7 = *(*int32)(unsafe.Add(a, _consts[75]))
	a6 = E7 + a5
	*(*uint16)(unsafe.Add(a, uint32(a6)+2)) = uint16(E1)
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(E6)
	*(*int64)(unsafe.Add(a, uint32(a6)+4)) = 65536
	ks = a5 + 16
	kt = 2147483647
	if uint32(ks) < uint32(kt) {
		goto dS
	}
	ku = kt
dT:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ku
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = sS
	Fn2612(m, b+7712, b+4632, 328, 1167416)
	a = m.M
	E8 = m.ExcPending
	if E8 != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = sW
	Fn1148(m, b+7920, b+4616, b+4600)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	eK = aj + -1
	if 3 < uint64(eK) {
		goto V
	}
	switch base.I32_wrap_i64(eK) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto dU
	}
	eL = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(eL) {
		goto dV
	}
	eM = eL
dW:
	cb = eM
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = cb
	switch base.I32_wrap_i64(b2) + -1 {
	case 0:
		goto dX
	default:
	case 3:
		goto dY
	}
dZ:
	cc = b2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = cc
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	eQ = eP + -1
	if 3 < uint64(eQ) {
		goto W
	}
	switch base.I32_wrap_i64(eQ) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto d0
	}
	eR = base.I64_reinterpret_f64(as)
	if 18444492273895866367 < uint64(eR) {
		goto d1
	}
	eS = eR
d2:
	cd = eS
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = cd
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	eU = eT + -1
	if 3 < uint64(eU) {
		goto X
	}
	switch base.I32_wrap_i64(eU) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto d3
	}
	eV = base.I64_reinterpret_f64(at)
	if 18444492273895866367 < uint64(eV) {
		goto d4
	}
	eW = eV
d5:
	ce = eW
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = ce
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = eY
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = eY
	Fn1718(m, b+7920, b+4584, b+4568, b+4552, 5, b+6968)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = s4
	Ff = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	if Ff == 0 {
		goto d6
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e0
	e1 = 4679444522000711680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = e1
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = e2
	Fn1139(m, b+7664, b+4536, b+4520, -378767545)
	a = m.M
	Fg = m.ExcPending
	if Fg != 0 {
		goto a
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s8
	Fh = 2
	kv = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(kv<<1)+uint32(_consts[83]))))
	cZ = kv * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[84])))
	Fi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[85])))
	if uint32(Fi) <= uint32(a7) {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[84]))) = a7 + kw
	Fj = *(*int32)(unsafe.Add(a, _consts[86]))
	Fk = 7
	*(*uint8)(unsafe.Add(a, uint32(Fj+int32(uint32(a7)>>4)))) = uint8(Fk)
	a8 = a7
d8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(a8)
	Fm = 0
	Fn = *(*int32)(unsafe.Add(a, _consts[75]))
	a9 = Fn + a8
	*(*uint16)(unsafe.Add(a, uint32(a9)+2)) = uint16(Fh)
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(Fm)
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = 65536
	kx = a8 + 16
	ky = 2147483647
	if uint32(kx) < uint32(ky) {
		goto d9
	}
	kz = ky
ea:
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = kz
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ta
	M1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	O = f + base.I32_trunc_sat_f64_u(M1)
	M2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(O)+24)) = M2
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(tb)
	M3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(O)+32)) = M3
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(O)+17)) = uint8(tc)
	Fo = 2
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(Fo)
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	if kA != 0 {
		goto eb
	}
	Fp = Fn2581(m, 94752)
	a = m.M
	Fq = m.ExcPending
	if Fq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = base.F64_convert_i32_u(Fp)
	e3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = e3
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = tf
	Fn1456(m, b+7920, b+4504, 1060640, b+4488)
	a = m.M
	Fr = m.ExcPending
	if Fr != 0 {
		goto a
	}
ec:
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = tl
	Fn1682(m, b+7696, b+4472, b+4456, b+4440)
	a = m.M
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	goto i
cM:
	if eJ == 0 {
		goto aN
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = sQ
	E0 = Fn2487(m, b+4648)
	a = m.M
	if E0 == 0 {
		goto aN
	}
	goto aM
dQ:
	E5 = Fn2503(m, kr, 7)
	a = m.M
	a5 = E5
	goto dR
dS:
	ku = ks
	goto dT
V:
	cb = aj<<43 | base.I64_extend_i32_u(aR) | -2251799813685248
	goto a9
dU:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto ed
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto V
	}
ed:
	sX = Fn2603(m, ad)
	a = m.M
	Fa = m.ExcPending
	if Fa != 0 {
		goto a
	}
	cb = sX
	goto a9
dV:
	eM = 9221120237041090560
	goto dW
dY:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto ee
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto dZ
	}
ee:
	sY = Fn2603(m, ae)
	a = m.M
	Fb = m.ExcPending
	if Fb != 0 {
		goto a
	}
	cc = sY
	goto ba
dX:
	eN = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(eN) {
		goto ef
	}
	eO = eN
eg:
	cc = eO
	goto ba
ef:
	eO = 9221120237041090560
	goto eg
W:
	cd = eP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(as)) | -2251799813685248
	goto bb
d0:
	if base.F64_ge(as, float64(0)) == 0 {
		goto eh
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		goto W
	}
eh:
	sZ = Fn2603(m, as)
	a = m.M
	Fc = m.ExcPending
	if Fc != 0 {
		goto a
	}
	cd = sZ
	goto bb
d1:
	eS = 9221120237041090560
	goto d2
X:
	ce = eT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(at)) | -2251799813685248
	goto bc
d3:
	if base.F64_ge(at, float64(0)) == 0 {
		goto ei
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		goto X
	}
ei:
	s0 = Fn2603(m, at)
	a = m.M
	Fd = m.ExcPending
	if Fd != 0 {
		goto a
	}
	ce = s0
	goto bc
d4:
	eW = 9221120237041090560
	goto d5
d6:
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tp
	Ft = 2
	kB = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(kB<<1)+uint32(_consts[83]))))
	c0 = kB * 12
	ba = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[84])))
	Fu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[85])))
	if uint32(Fu) <= uint32(ba) {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[84]))) = ba + kC
	Fv = *(*int32)(unsafe.Add(a, _consts[86]))
	Fw = 7
	*(*uint8)(unsafe.Add(a, uint32(Fv+int32(uint32(ba)>>4)))) = uint8(Fw)
	bb = ba
ek:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(bb)
	Fy = 0
	Fz = *(*int32)(unsafe.Add(a, _consts[75]))
	bc = Fz + bb
	*(*uint16)(unsafe.Add(a, uint32(bc)+2)) = uint16(Ft)
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(Fy)
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = 65536
	kD = bb + 16
	kE = 2147483647
	if uint32(kD) < uint32(kE) {
		goto el
	}
	kF = kE
em:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = kF
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = tr
	M4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	P = f + base.I32_trunc_sat_f64_u(M4)
	M5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(P)+24)) = M5
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(P)+16)) = uint8(ts)
	M6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(P)+32)) = M6
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(P)+17)) = uint8(tt)
	FA = 2
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(FA)
	kG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	if kG != 0 {
		goto en
	}
	FB = Fn2581(m, 94784)
	a = m.M
	FC = m.ExcPending
	if FC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = base.F64_convert_i32_u(FB)
	e4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = e4
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = tw
	Fn1456(m, b+7920, b+4424, 1060712, b+4408)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
eo:
	bd = Fn2481(m, ke, 72)
	a = m.M
	FE = m.ExcPending
	if FE != 0 {
		goto a
	}
	be = f + bd
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bd + 16
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = kH
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = ty
	Fn2575(m, bd, kH, b+4392)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = base.F64_convert_i32_u(bd)
	e5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = e5
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = tB
	Fn1136(m, b+7920, b+4376, b+4360)
	a = m.M
	FG = m.ExcPending
	if FG != 0 {
		goto a
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tD
	goto i
d7:
	Fl = Fn2503(m, kw, 7)
	a = m.M
	a8 = Fl
	goto d8
d9:
	kz = kx
	goto ea
eb:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(kA)
	goto ec
ej:
	Fx = Fn2503(m, kC, 7)
	a = m.M
	bb = Fx
	goto ek
el:
	kF = kD
	goto em
en:
	*(*uint16)(unsafe.Add(a, uint32(P)+6)) = uint16(kG)
	goto eo
cO:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		kI = 0
		goto ep
	}
	nX = float64(4.294967296e+09)
	dA = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), nX)), K)
	if base.F64_lt(dA, float64(0)) != 0 {
		goto eq
	}
	nY = dA
er:
	kI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nY))
ep:
	kJ = kI
	goto cP
eq:
	nY = base.F64_add(dA, nX)
	goto er
Y:
	Fn2501(m, 42, 68104)
	a = m.M
	Mi = m.ExcPending
	if Mi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn2501(m, 42, 68104)
	a = m.M
	Mh = m.ExcPending
	if Mh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2501(m, 42, 68104)
	a = m.M
	Mg = m.ExcPending
	if Mg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2501(m, 42, 68104)
	a = m.M
	Mf = m.ExcPending
	if Mf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Fn2501(m, 42, 67560)
	a = m.M
	Me = m.ExcPending
	if Me != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	kK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(kK)
	cf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = cf
	kL = f + kK
	dD = *(*float64)(unsafe.Add(a, uint32(kL)+uint32(_consts[143])))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[142]))))
	dE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = base.I64_extend_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(bf) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dD
	if bg != 1 {
		goto et
	}
	if bf&255 != 1 {
		goto q
	}
	if base.F64_ne(dE, dD) != 0 {
		goto q
	}
	goto e
cT:
	if fb == 0 {
		goto e
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = tP
	FM = Fn2487(m, b+4264)
	a = m.M
	if FM == 0 {
		goto e
	}
	goto aO
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Nc = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Nc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = fc
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = tU
	Fn2612(m, b+7920, b+4216, 82696, 1167488)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aG
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aG
	if 1 < uint64(aG+-1) {
		goto eu
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	n4 = float64(0)
	if base.F64_gt(n3, n4)|base.F64_lt(n3, n4) != 1 {
		goto ac
	}
bd:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cg
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = tY
	if 1 < uint64(cg+-1) {
		goto ev
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	n6 = float64(0)
	if base.F64_gt(n5, n6)|base.F64_lt(n5, n6) == 1 {
		goto be
	}
	goto e
et:
	if bg&127 != 67 {
		goto ew
	}
	if bf&127 == 67 {
		goto ex
	}
ew:
	if bg != bf&255 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(dE) != base.I32_trunc_sat_f64_u(dD) {
		goto q
	}
	goto e
ex:
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = tT
	FN = Fn2594(m, b+4248, b+4232)
	a = m.M
	if FN != 0 {
		goto e
	}
	goto q
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Nd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = fe
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = tX
	Fn2612(m, b+7920, b+4184, 82720, 1167560)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ff
	goto bd
eu:
	if aG == 0 {
		goto ac
	}
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = tW
	FP = Fn2487(m, b+4200)
	a = m.M
	if FP != 0 {
		goto bd
	}
	goto ac
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	FS = *(*int32)(unsafe.Add(a, uint32(c)))
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = t2
	Fn361(m, b+6824, FS, b+4152)
	a = m.M
	FT = m.ExcPending
	if FT != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388])))
	if 1 < uint64(fh+-1) {
		goto ey
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	n8 = float64(0)
	if base.F64_gt(n7, n8)|base.F64_lt(n7, n8) != 1 {
		goto ad
	}
	goto d
ev:
	if cg == 0 {
		goto e
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = t0
	FR = Fn2487(m, b+4168)
	a = m.M
	if FR == 0 {
		goto e
	}
	goto be
ad:
	fi = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = fi
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(kM)
	kN = f + kM
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(kN)+752)))
	Ne = *(*float64)(unsafe.Add(a, uint32(kN)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ne
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fj
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = fj
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = t7
	Fn1683(m, b+6808, b+4120, b+4104)
	a = m.M
	FV = m.ExcPending
	if FV != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396])))
	if 1 < uint64(fk+-1) {
		goto ez
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	oa = float64(0)
	if base.F64_gt(n9, oa)|base.F64_lt(n9, oa) != 1 {
		goto e
	}
	goto d
ey:
	if fh == 0 {
		goto ad
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = t4
	FU = Fn2487(m, b+4136)
	a = m.M
	if FU != 0 {
		goto d
	}
	goto ad
ez:
	if fk == 0 {
		goto e
	}
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = t9
	FW = Fn2487(m, b+4088)
	a = m.M
	if FW != 0 {
		goto d
	}
	goto e
M:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 1 < uint64(fm+-1) {
		goto eA
	}
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	oe = float64(0)
	if base.F64_gt(od, oe)|base.F64_lt(od, oe) == 1 {
		goto N
	}
	goto d
cU:
	if fl == 0 {
		goto M
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ub
	FX = Fn2487(m, b+4072)
	a = m.M
	if FX != 0 {
		goto N
	}
	goto M
eA:
	if fm == 0 {
		goto d
	}
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ud
	FY = Fn2487(m, b+4056)
	a = m.M
	if FY == 0 {
		goto d
	}
	goto N
k:
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = um
	Fn2612(m, b+7920, b+3992, 94816, 1167704)
	a = m.M
	F1 = m.ExcPending
	if F1 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aH
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aH
	if 1 < uint64(aH+-1) {
		goto eB
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	oi = float64(0)
	if base.F64_gt(oh, oi)|base.F64_lt(oh, oi) == 1 {
		goto bf
	}
bg:
	fs = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = fs
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ft
	Fn1510(m, b+7920, b+3912, -199021106)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uy
	Q = b + 7712
	goto v
cV:
	kO = base.I32_wrap_i64(fn)
	kP = base.I32_wrap_i64(ch)
	if kP&-129 != 67 {
		goto eC
	}
	if kO&-129 == 67 {
		goto eD
	}
eC:
	if kP != kO {
		goto k
	}
	if base.I32_trunc_sat_f64_u(og) != base.I32_trunc_sat_f64_u(of) {
		goto k
	}
	Q = b + 7872
	goto v
eD:
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = uk
	F0 = Fn2594(m, b+4024, b+4008)
	a = m.M
	if F0 == 0 {
		goto k
	}
	Q = b + 7872
	goto v
bf:
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = uq
	Fn2612(m, b+7920, b+3960, 94840, 1167776)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aI
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aI
	if 1 < uint64(aI+-1) {
		goto eE
	}
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	ok = float64(0)
	if base.F64_gt(oj, ok)|base.F64_lt(oj, ok) != 1 {
		goto ae
	}
bh:
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uw
	Q = b + 7712
	goto v
eB:
	if aH == 0 {
		goto bg
	}
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = uo
	F2 = Fn2487(m, b+3976)
	a = m.M
	if F2 == 0 {
		goto bg
	}
	goto bf
ae:
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = uu
	Fn2612(m, b+7920, b+3928, 94856, 1167848)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fq
	goto bh
eE:
	if aI == 0 {
		goto ae
	}
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = us
	F4 = Fn2487(m, b+3944)
	a = m.M
	if F4 != 0 {
		goto bh
	}
	goto ae
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Nf = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = fx
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = uB
	Fn2612(m, b+7920, b+3880, 82696, 1167920)
	a = m.M
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aJ
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	if 1 < uint64(aJ+-1) {
		goto eF
	}
	on = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	oo = float64(0)
	if base.F64_gt(on, oo)|base.F64_lt(on, oo) != 1 {
		goto af
	}
bi:
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = uG
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if 1 < uint64(fC+-1) {
		goto eG
	}
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	oq = float64(0)
	if base.F64_gt(op, oq)|base.F64_lt(op, oq) == 1 {
		goto bj
	}
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
eH:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fD
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uN
	if base.I32_wrap_i64(fD) == 7 {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
eJ:
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = uP
	Fn719(m, b+7632, b+3800)
	a = m.M
	Ge = m.ExcPending
	if Ge != 0 {
		goto a
	}
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = uR
	Fn2612(m, b+7920, b+3784, 87784, 1168064)
	a = m.M
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fE
	os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if fH != 1 {
		goto eK
	}
	bh = base.B2i32(fG != 1) | base.F64_ne(os, ot)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 2
	dF = base.F64_convert_i32_u(bh)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dF
	ou = float64(0)
	if base.F64_gt(dF, ou)|base.F64_lt(dF, ou) != 0 {
		goto eL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 2
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	kT = base.B2i32(fI != 1)
	dG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	kU = kT | base.F64_ne(dG, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(kU)
	if kU != 1 {
		goto eM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(kT | base.F64_ne(dG, float64(27)))
eM:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ci
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uW
	if 1 < uint64(ci+-1) {
		goto eN
	}
	ov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ow = float64(0)
	if base.F64_gt(ov, ow)|base.F64_lt(ov, ow) == 1 {
		goto bl
	}
ah:
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = u0
eL:
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = u2
eO:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(fJ+-1) {
		goto eP
	}
	ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	oy = float64(0)
	if base.F64_gt(ox, oy)|base.F64_lt(ox, oy) == 1 {
		goto bm
	}
	goto w
cW:
	if fw == 0 {
		goto aQ
	}
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = uA
	F7 = Fn2487(m, b+3896)
	a = m.M
	if F7 == 0 {
		goto aQ
	}
	goto aP
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Ng = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ng
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = fz
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = uE
	Fn2612(m, b+7920, b+3848, 82752, 1167992)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fA
	goto bi
eF:
	if aJ == 0 {
		goto af
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = uD
	F9 = Fn2487(m, b+3864)
	a = m.M
	if F9 != 0 {
		goto bi
	}
	goto af
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	Gc = *(*int32)(unsafe.Add(a, uint32(c)))
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = uK
	Fn361(m, b+7920, Gc, b+3816)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uM
	goto eH
eG:
	if fC == 0 {
		goto bk
	}
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = uI
	Gb = Fn2487(m, b+3832)
	a = m.M
	if Gb == 0 {
		goto bk
	}
	goto bj
eI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	Nh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	kQ = base.I32_trunc_sat_f64_u(Nh)
	if kQ != 0 {
		goto eQ
	}
	or = float64(0)
eR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = or
	if kQ == 0 {
		goto eO
	}
	goto eJ
eQ:
	or = float64(1)
	goto eR
eK:
	kR = base.I32_wrap_i64(fG)
	kS = base.I32_wrap_i64(fH)
	if kS&-129 != 67 {
		goto eS
	}
	if kR&-129 == 67 {
		uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		*(*int64)(unsafe.Add(a, uint32(b)+3776)) = uS
		uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		*(*int64)(unsafe.Add(a, uint32(b)+3768)) = uT
		uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+3752)) = uU
		uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		*(*int64)(unsafe.Add(a, uint32(b)+3760)) = uV
		Gg = Fn2594(m, b+3768, b+3752)
		a = m.M
		bh = base.B2i32(Gg == 0)
		goto ag
	}
eS:
	if kS != kR {
		bh = 1
		goto ag
	}
	bh = base.B2i32(base.I32_trunc_sat_f64_u(os) != base.I32_trunc_sat_f64_u(ot))
	goto ag
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.B2i32(fI != 1) | base.F64_ne(dG, float64(6)))
	goto ah
eN:
	if ci == 0 {
		goto ah
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = uY
	Gh = Fn2487(m, b+3736)
	a = m.M
	if Gh == 0 {
		goto ah
	}
	goto bl
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
	goto w
eP:
	if fJ == 0 {
		goto w
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = u4
	Gi = Fn2487(m, b+3720)
	a = m.M
	if Gi == 0 {
		goto w
	}
	goto bm
l:
	cj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cj
	kX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(kX)
	kY = f + kX
	vb = int64(*(*uint8)(unsafe.Add(a, uint32(kY)+uint32(_consts[180]))))
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cj
	Ni = *(*float64)(unsafe.Add(a, uint32(kY)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4681255967407472640
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4681241673756311552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4681257066919100416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Ni
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Nj = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = Nj
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = fM
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = vc
	Gk = Fn2593(m, b+3672, 90176, 10)
	a = m.M
	if Gk != 0 {
		goto bn
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	Nk = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Nk
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = fN
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = vd
	Gl = Fn2593(m, b+3656, 89688, 11)
	a = m.M
	if Gl != 0 {
		goto bn
	}
	fP = -536561674260024
	fQ = -536561674259816
eT:
	L = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if al == 0 {
		goto eU
	}
	if al != 7 {
		goto bo
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto bo
	}
eU:
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vg
eV:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vm
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if am == 0 {
		goto eW
	}
	if am != 7 {
		goto bp
	}
	Nm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(Nm) != 0 {
		goto bp
	}
eW:
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vo
eX:
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vw
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fS
	fT = 4681262564477239296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = fT
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fT
	Fn1168(m, b+7920, b+3608, b+3592)
	a = m.M
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	af = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = vA
	fV = base.I64_extend_i32_u(k1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fV
	c1 = b + 3576
	Gp = m.G0
	i = Gp - 48
	m.G0 = i
	k2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if k2 == 6 {
		goto eY
	}
	if k2 != 33 {
		goto eZ
	}
	Gq = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[75]))
	Nn = *(*float64)(unsafe.Add(a, uint32(c1)))
	c2 = k3 + base.I32_trunc_sat_f64_u(Nn)
	Gr = *(*int32)(unsafe.Add(a, uint32(c2)))
	if Gr == Gq {
		goto e0
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if Gs != 0 {
		goto e1
	}
e0:
	fW = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fW
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = fW
z:
	fY = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fZ
	*(*int64)(unsafe.Add(a, uint32(i))) = fZ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fY
	Fn1221(m, b+6728, i)
	a = m.M
bq:
	m.G0 = i + 48
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if 1 < uint64(f0+-1) {
		goto e2
	}
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	oC = float64(0)
	if base.F64_gt(oB, oC)|base.F64_lt(oB, oC) == 1 {
		goto br
	}
	goto Y
cX:
	kV = base.I32_wrap_i64(fK)
	kW = base.I32_wrap_i64(fL)
	if kW&-129 != 67 {
		goto e3
	}
	if kV&-129 == 67 {
		goto e4
	}
e3:
	if kW != kV {
		goto l
	}
	if base.I32_trunc_sat_f64_u(oz) != base.I32_trunc_sat_f64_u(oA) {
		goto l
	}
	goto d
e4:
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = va
	Gj = Fn2594(m, b+3704, b+3688)
	a = m.M
	if Gj != 0 {
		goto d
	}
	goto l
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(kZ)
	fO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = fO
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4681259815698169856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4681261464965611520
	k0 = f + kZ
	Nl = *(*float64)(unsafe.Add(a, uint32(k0)+uint32(_consts[149])))
	ve = int64(*(*uint8)(unsafe.Add(a, uint32(k0)+uint32(_consts[148]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4681258166430728192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ve
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Nl
	fP = -536561674259760
	fQ = -536561674259784
	goto eT
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = vi
	Fn725(m, b+7920, b, b+3640)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vk
	goto eV
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = vq
	Fn725(m, b+7920, b, b+3624)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vs
	goto eX
eY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = 2
	Gu = *(*int32)(unsafe.Add(a, _consts[75]))
	No = *(*float64)(unsafe.Add(a, uint32(c1)))
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(No))))
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(Gv)+uint32(_consts[316]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = base.F64_convert_i32_u(int32(uint32(Gw)>>4) & 1)
	goto bq
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = 0
	goto bq
e1:
	Gt = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	E = *(*int64)(unsafe.Add(a, uint32(k3+Gt)))
	if E == 0 {
		fX = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = fX
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = fX
		goto z
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = E
		goto z
	}
	if E&4398046511104 != 0 {
		Fn2482(m, i+32, E)
		a = m.M
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto z
br:
	Gy = 4
	k4 = int32(*(*uint8)(unsafe.Add(a, _consts[317])))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k4<<1)+uint32(_consts[83]))))
	c3 = k4 * 12
	bi = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[84])))
	Gz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[85])))
	if uint32(Gz) <= uint32(bi) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[84]))) = bi + k5
	GA = *(*int32)(unsafe.Add(a, _consts[86]))
	GB = 7
	*(*uint8)(unsafe.Add(a, uint32(GA+int32(uint32(bi)>>4)))) = uint8(GB)
	bj = bi
e6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(bj)
	GD = 0
	GE = *(*int32)(unsafe.Add(a, _consts[75]))
	bk = GE + bj
	*(*uint16)(unsafe.Add(a, uint32(bk)+2)) = uint16(Gy)
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(GD)
	*(*int64)(unsafe.Add(a, uint32(bk)+4)) = 65536
	k6 = bj + 16
	k7 = 2147483647
	if uint32(k6) < uint32(k7) {
		goto e7
	}
	k8 = k7
e8:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = k8
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = vE
	Fn2612(m, b+7920, b+3544, 328, 1168280)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f2
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = vG
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = f1
	Fn1148(m, b+7920, b+3528, b+3512)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = fQ
	au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	f4 = f3 + -1
	if 3 < uint64(f4) {
		goto ai
	}
	switch base.I32_wrap_i64(f4) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto e9
	}
	f5 = base.I64_reinterpret_f64(au)
	if 18444492273895866367 < uint64(f5) {
		goto fa
	}
	f6 = f5
fb:
	cm = f6
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = cm
	f7 = al + -1
	if 3 < uint64(f7) {
		goto aj
	}
	switch base.I32_wrap_i64(f7) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto fc
	}
	f8 = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(f8) {
		goto fd
	}
	f9 = f8
fe:
	cn = f9
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = cn
	switch k1 + -1 {
	case 0:
		goto ff
	default:
	case 3:
		goto fg
	}
fh:
	co = fV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = co
	u = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	gc = aK + -1
	if 3 < uint64(gc) {
		goto ak
	}
	switch base.I32_wrap_i64(gc) {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto fi
	}
	gd = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gd) {
		goto fj
	}
	ge = gd
fk:
	cp = ge
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = cp
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = gg
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = vM
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = gg
	Fn1718(m, b+7744, b+3496, b+3480, b+3464, 5, b+6688)
	a = m.M
	GL = m.ExcPending
	if GL != 0 {
		goto a
	}
	GM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if GM == 0 {
		goto fl
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = vQ
	Fn1531(m, b+7920, b+3448, 82352, b+3432, 1168352, 1)
	a = m.M
	GN = m.ExcPending
	if GN != 0 {
		goto a
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = vW
	Fn1531(m, b+7920, b+3416, 82696, b+3400, 1168424, 1)
	a = m.M
	GO = m.ExcPending
	if GO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	GP = *(*int32)(unsafe.Add(a, uint32(c)))
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = vY
	Fn361(m, b+6672, GP, b+3384)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto a
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if gi != 1 {
		goto fm
	}
	bl = base.B2i32(gh == 1) & base.F64_eq(oD, oE)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_s(bl)
	if bl == 0 {
		goto al
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = v4
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gk
	gl = 4681263663988867072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = gl
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gm
	Fn1168(m, b+7920, b+3336, b+3320)
	a = m.M
	GS = m.ExcPending
	if GS != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ag
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = v8
	gn = base.I64_extend_i32_u(lb)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gn
	c4 = b + 3304
	GT = m.G0
	j = GT - 48
	m.G0 = j
	lc = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if lc == 6 {
		goto fn
	}
	if lc != 33 {
		goto fo
	}
	GU = 0
	ld = *(*int32)(unsafe.Add(a, _consts[75]))
	Np = *(*float64)(unsafe.Add(a, uint32(c4)))
	c5 = ld + base.I32_trunc_sat_f64_u(Np)
	GV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if GV == GU {
		goto fp
	}
	GW = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if GW != 0 {
		goto fq
	}
fp:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = gp
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = gp
A:
	gr = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gs
	*(*int64)(unsafe.Add(a, uint32(j))) = gs
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gr
	Fn1221(m, b+6640, j)
	a = m.M
bx:
	m.G0 = j + 48
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	if 1 < uint64(gt+-1) {
		goto fr
	}
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	oG = float64(0)
	if base.F64_gt(oF, oG)|base.F64_lt(oF, oG) == 1 {
		goto by
	}
	goto Z
e2:
	if f0 == 0 {
		goto Y
	}
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = vC
	Gx = Fn2487(m, b+3560)
	a = m.M
	if Gx == 0 {
		goto Y
	}
	goto br
e5:
	GC = Fn2503(m, k5, 7)
	a = m.M
	bj = GC
	goto e6
e7:
	k8 = k6
	goto e8
ai:
	cm = f3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(au)) | -2251799813685248
	goto bs
e9:
	if base.F64_ge(au, float64(0)) == 0 {
		goto fs
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		goto ai
	}
fs:
	vH = Fn2603(m, au)
	a = m.M
	GH = m.ExcPending
	if GH != 0 {
		goto a
	}
	cm = vH
	goto bs
fa:
	f6 = 9221120237041090560
	goto fb
aj:
	cn = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto bt
fc:
	if base.F64_ge(L, float64(0)) == 0 {
		goto ft
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto aj
	}
ft:
	vI = Fn2603(m, L)
	a = m.M
	GI = m.ExcPending
	if GI != 0 {
		goto a
	}
	cn = vI
	goto bt
fd:
	f9 = 9221120237041090560
	goto fe
fg:
	if base.F64_ge(af, float64(0)) == 0 {
		goto fu
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto fh
	}
fu:
	vJ = Fn2603(m, af)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	co = vJ
	goto bu
ff:
	ga = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(ga) {
		goto fv
	}
	gb = ga
fw:
	co = gb
	goto bu
fv:
	gb = 9221120237041090560
	goto fw
ak:
	cp = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto bv
fi:
	if base.F64_ge(u, float64(0)) == 0 {
		goto fx
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto ak
	}
fx:
	vK = Fn2603(m, u)
	a = m.M
	GK = m.ExcPending
	if GK != 0 {
		goto a
	}
	cp = vK
	goto bv
fj:
	ge = 9221120237041090560
	goto fk
bz:
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wQ
	if base.I32_wrap_i64(al) == 7 {
		goto fy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4607182418800017408
fz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	gN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = gN
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = gO
	Ho = *(*int32)(unsafe.Add(a, uint32(c)))
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gO
	Fn751(m, b+7920, Ho, b+3032, b+3016, b+3000, b+2984, b+2968)
	a = m.M
	Hp = m.ExcPending
	if Hp != 0 {
		goto a
	}
fA:
	if base.I32_wrap_i64(am) != 7 {
		goto fB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	Ns = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	lm = base.I32_trunc_sat_f64_u(Ns)
	if lm != 0 {
		goto fC
	}
	oM = float64(0)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oM
	if lm == 0 {
		goto fE
	}
fB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	Nt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.B2i32(Hq != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Nt) != 0))
fE:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cu
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wZ
	if 1 < uint64(cu+-1) {
		goto fF
	}
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	oO = float64(0)
	if base.F64_gt(oN, oO)|base.F64_lt(oN, oO) == 1 {
		goto bA
	}
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	goto bz
fG:
	Fn2501(m, 42, 67560)
	a = m.M
	Hn = m.ExcPending
	if Hn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	Fn2501(m, 42, 67560)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wD
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if 1 < uint64(gJ+-1) {
		goto fH
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	oI = float64(0)
	if base.F64_gt(oH, oI)|base.F64_lt(oH, oI) == 1 {
		goto bB
	}
	goto j
fm:
	k9 = base.I32_wrap_i64(gh)
	la = base.I32_wrap_i64(gi)
	if la&-129 != 67 {
		goto fI
	}
	if k9&-129 == 67 {
		vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
		*(*int64)(unsafe.Add(a, uint32(b)+3376)) = vZ
		v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416])))
		*(*int64)(unsafe.Add(a, uint32(b)+3368)) = v0
		v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
		*(*int64)(unsafe.Add(a, uint32(b)+3352)) = v1
		v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
		*(*int64)(unsafe.Add(a, uint32(b)+3360)) = v2
		GR = Fn2594(m, b+3368, b+3352)
		a = m.M
		bl = GR
		goto bw
	}
fI:
	if la != k9 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
		goto al
	}
	bl = base.B2i32(base.I32_trunc_sat_f64_u(oD) == base.I32_trunc_sat_f64_u(oE))
	goto bw
fn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = 2
	GY = *(*int32)(unsafe.Add(a, _consts[75]))
	Nq = *(*float64)(unsafe.Add(a, uint32(c4)))
	GZ = *(*int32)(unsafe.Add(a, uint32(GY+base.I32_trunc_sat_f64_u(Nq))))
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(GZ)+uint32(_consts[316]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = base.F64_convert_i32_u(int32(uint32(G1)>>4) & 1)
	goto bx
fo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = 0
	goto bx
fq:
	GX = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	F = *(*int64)(unsafe.Add(a, uint32(ld+GX)))
	if F == 0 {
		gq = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = gq
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = gq
		goto A
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = F
		goto A
	}
	if F&4398046511104 != 0 {
		Fn2482(m, j+32, F)
		a = m.M
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto A
by:
	G3 = 4
	le = int32(*(*uint8)(unsafe.Add(a, _consts[317])))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le<<1)+uint32(_consts[83]))))
	c6 = le * 12
	bm = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[84])))
	G4 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[85])))
	if uint32(G4) <= uint32(bm) {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[84]))) = bm + lf
	G5 = *(*int32)(unsafe.Add(a, _consts[86]))
	G6 = 7
	*(*uint8)(unsafe.Add(a, uint32(G5+int32(uint32(bm)>>4)))) = uint8(G6)
	bn = bm
fK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(bn)
	G8 = 0
	G9 = *(*int32)(unsafe.Add(a, _consts[75]))
	bo = G9 + bn
	*(*uint16)(unsafe.Add(a, uint32(bo)+2)) = uint16(G3)
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(G8)
	*(*int64)(unsafe.Add(a, uint32(bo)+4)) = 65536
	lg = bn + 16
	lh = 2147483647
	if uint32(lg) < uint32(lh) {
		goto fL
	}
	li = lh
fM:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = li
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = we
	Fn2612(m, b+7536, b+3272, 328, 1168496)
	a = m.M
	Ha = m.ExcPending
	if Ha != 0 {
		goto a
	}
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = wi
	Fn1148(m, b+7920, b+3256, b+3240)
	a = m.M
	Hb = m.ExcPending
	if Hb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = fP
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	gv = gu + -1
	if 3 < uint64(gv) {
		goto am
	}
	switch base.I32_wrap_i64(gv) {
	default:
	case 1, 2:
		goto am
	case 3:
		goto fN
	}
	gw = base.I64_reinterpret_f64(av)
	if 18444492273895866367 < uint64(gw) {
		goto fO
	}
	gx = gw
fP:
	cq = gx
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = cq
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	gy = am + -1
	if 3 < uint64(gy) {
		goto an
	}
	switch base.I32_wrap_i64(gy) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto fQ
	}
	gz = base.I64_reinterpret_f64(aw)
	if 18444492273895866367 < uint64(gz) {
		goto fR
	}
	gA = gz
fS:
	cr = gA
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = cr
	switch lb + -1 {
	case 0:
		goto fT
	default:
	case 3:
		goto fU
	}
fV:
	cs = gn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = cs
	gD = aK + -1
	if 3 < uint64(gD) {
		goto ao
	}
	switch base.I32_wrap_i64(gD) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto fW
	}
	gE = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gE) {
		goto fX
	}
	gF = gE
fY:
	ct = gF
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = ct
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gH
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gH
	Fn1718(m, b+7920, b+3224, b+3208, b+3192, 5, b+6600)
	a = m.M
	Hg = m.ExcPending
	if Hg != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = gI
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = wp
	if base.I32_wrap_i64(gI) == 0 {
		goto fG
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = wt
	Fn1531(m, b+7920, b+3176, 82352, b+3160, 1168568, 1)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto a
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = wz
	Fn1531(m, b+7504, b+3144, 82696, b+3128, 1168640, 1)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wB
	goto al
fr:
	if gt == 0 {
		goto Z
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = wa
	G2 = Fn2487(m, b+3288)
	a = m.M
	if G2 == 0 {
		goto Z
	}
	goto by
fJ:
	G7 = Fn2503(m, lf, 7)
	a = m.M
	bn = G7
	goto fK
fL:
	li = lg
	goto fM
am:
	cq = gu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(av)) | -2251799813685248
	goto bC
fN:
	if base.F64_ge(av, float64(0)) == 0 {
		goto fZ
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		goto am
	}
fZ:
	wj = Fn2603(m, av)
	a = m.M
	Hc = m.ExcPending
	if Hc != 0 {
		goto a
	}
	cq = wj
	goto bC
fO:
	gx = 9221120237041090560
	goto fP
an:
	cr = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aw)) | -2251799813685248
	goto bD
fQ:
	if base.F64_ge(aw, float64(0)) == 0 {
		goto f0
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		goto an
	}
f0:
	wk = Fn2603(m, aw)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	cr = wk
	goto bD
fR:
	gA = 9221120237041090560
	goto fS
fU:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto f1
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto fV
	}
f1:
	wl = Fn2603(m, ag)
	a = m.M
	He = m.ExcPending
	if He != 0 {
		goto a
	}
	cs = wl
	goto bE
fT:
	gB = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(gB) {
		goto f2
	}
	gC = gB
f3:
	cs = gC
	goto bE
f2:
	gC = 9221120237041090560
	goto f3
ao:
	ct = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto bF
fW:
	if base.F64_ge(u, float64(0)) == 0 {
		goto f4
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto ao
	}
f4:
	wm = Fn2603(m, u)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
		goto a
	}
	ct = wm
	goto bF
fX:
	gF = 9221120237041090560
	goto fY
bB:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 1 < uint64(gK+-1) {
		goto f5
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	oK = float64(0)
	if base.F64_gt(oJ, oK)|base.F64_lt(oJ, oK) != 1 {
		goto j
	}
f6:
	gL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = gL
	lj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(lj)
	lk = f + lj
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(lk)+uint32(_consts[140]))))
	Nr = *(*float64)(unsafe.Add(a, uint32(lk)+uint32(_consts[141])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gM
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gM
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = wM
	Fn784(m, b+7920, b+3080, b+3064, b+3048)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = wO
	goto bz
fH:
	if gJ == 0 {
		goto j
	}
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = wF
	Hj = Fn2487(m, b+3112)
	a = m.M
	if Hj == 0 {
		goto j
	}
	goto bB
f5:
	if gK == 0 {
		goto j
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = wH
	Hk = Fn2487(m, b+3096)
	a = m.M
	if Hk == 0 {
		goto j
	}
	goto f6
fy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	ll = base.I32_trunc_sat_f64_u(L)
	if ll != 0 {
		goto f7
	}
	oL = float64(0)
f8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oL
	if ll == 0 {
		goto fA
	}
	goto fz
f7:
	oL = float64(1)
	goto f8
fC:
	oM = float64(1)
	goto fD
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	gP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = gP
	gQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = gQ
	Hs = *(*int32)(unsafe.Add(a, uint32(c)))
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gQ
	Fn751(m, b+7920, Hs, b+2936, b+2920, b+2904, b+2888, b+2872)
	a = m.M
	Ht = m.ExcPending
	if Ht != 0 {
		goto a
	}
	goto d
fF:
	if cu == 0 {
		goto d
	}
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = w1
	Hr = Fn2487(m, b+2952)
	a = m.M
	if Hr == 0 {
		goto d
	}
	goto bA
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = xd
	Fn725(m, b+7920, b, b+2840)
	a = m.M
	Hv = m.ExcPending
	if Hv != 0 {
		goto a
	}
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xf
	goto cZ
cY:
	if gR == 0 {
		goto aS
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = xb
	Hu = Fn2487(m, b+2856)
	a = m.M
	if Hu == 0 {
		goto aS
	}
	goto aR
aT:
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = xl
	Fn2612(m, b+7920, b+2776, 94288, 1169648)
	a = m.M
	Hz = m.ExcPending
	if Hz != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gX
	Fn1699(m, b+7920, b+2760)
	a = m.M
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = xn
	goto O
c0:
	if aL == 0 {
		goto O
	}
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = xj
	Hy = Fn2487(m, b+2792)
	a = m.M
	if Hy == 0 {
		goto O
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	HF = *(*int32)(unsafe.Add(a, uint32(c)))
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = xu
	Fn745(m, b+7920, HF, b+2680)
	a = m.M
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	if 1 < uint64(g4+-1) {
		goto f9
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	oU = float64(0)
	if base.F64_gt(oT, oU)|base.F64_lt(oT, oU) == 1 {
		goto bG
	}
bH:
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = xD
	Fn2612(m, b+7920, b+2632, 94288, 1170512)
	a = m.M
	HJ = m.ExcPending
	if HJ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aM
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aM
	if 1 < uint64(aM+-1) {
		goto ga
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	oZ = float64(0)
	if base.F64_gt(oY, oZ)|base.F64_lt(oY, oZ) == 1 {
		goto bI
	}
B:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cv
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = xO
	if 1 < uint64(cv+-1) {
		goto gb
	}
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	o1 = float64(0)
	if base.F64_gt(o0, o1)|base.F64_lt(o0, o1) == 1 {
		goto bJ
	}
ap:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cw
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xT
	if 1 < uint64(cw+-1) {
		goto gc
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	o3 = float64(0)
	if base.F64_gt(o2, o3)|base.F64_lt(o2, o3) == 1 {
		goto bK
	}
aq:
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = xY
	goto x
bG:
	g5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = g5
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	oV = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = oV
	lp = f + ap
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[136]))))
	dH = *(*float64)(unsafe.Add(a, uint32(lp)+uint32(_consts[137])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(c7) & 255
	if 1 < uint32((c7+-1)&255) {
		goto gd
	}
	oW = float64(0)
	if base.F64_gt(dH, oW)|base.F64_lt(dH, oW) != 1 {
		c8 = ap
		goto bL
	}
	c9 = ap
ge:
	g7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = g7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(c9)
	ls = f + c9
	xB = int64(*(*uint8)(unsafe.Add(a, uint32(ls)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = xB
	Nx = *(*float64)(unsafe.Add(a, uint32(ls)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Nx
	goto x
f9:
	if g4 == 0 {
		goto bH
	}
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = xw
	HH = Fn2487(m, b+2664)
	a = m.M
	if HH == 0 {
		goto bH
	}
	goto bG
bM:
	bp = f + lr
	xz = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[132]))))
	g6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = g6
	Nv = *(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = xz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Nv
	xA = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[130]))))
	Nw = *(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[131])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Nw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = xA
	goto x
bL:
	lr = c8
	oX = base.F64_convert_i32_u(c8)
	goto bM
gd:
	if c7&255 == 0 {
		lr = ap
		oX = oV
		goto bM
	}
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = xy
	HI = Fn2487(m, b+2648)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(c)))
	if HI != 0 {
		c9 = lq
		goto ge
	}
	c8 = lq
	goto bL
bN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	lv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(lv)
	hh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hh
	lw = f + lv
	Nz = *(*float64)(unsafe.Add(a, uint32(lw)+uint32(_consts[129])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Nz
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(lw)+uint32(_consts[128]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hi
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = xZ
	goto x
bI:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = xH
	Fn1699(m, b+6536, b+2600)
	a = m.M
	HL = m.ExcPending
	if HL != 0 {
		goto a
	}
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = xJ
	HM = Fn2593(m, b+2584, 30872, 5)
	a = m.M
	if HM == 0 {
		goto B
	}
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = xL
	Fn2612(m, b+7920, b+2568, 68448, 1170584)
	a = m.M
	HN = m.ExcPending
	if HN != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g9
	HO = Fn2593(m, b+2552, 94304, 8)
	a = m.M
	if HO != 0 {
		goto bN
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = xN
	Fn2612(m, b+7920, b+2536, 68448, 1170656)
	a = m.M
	HP = m.ExcPending
	if HP != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hb
	HQ = Fn2593(m, b+2520, 94152, 5)
	a = m.M
	if HQ != 0 {
		goto bN
	}
	goto B
ga:
	if aM == 0 {
		goto B
	}
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = xF
	HK = Fn2487(m, b+2616)
	a = m.M
	if HK == 0 {
		goto B
	}
	goto bI
bJ:
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = xS
	Fn2612(m, b+7920, b+2488, 87872, 1170728)
	a = m.M
	HS = m.ExcPending
	if HS != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hd
	Fn735(m, b+7712, b+2472)
	a = m.M
	HT = m.ExcPending
	if HT != 0 {
		goto a
	}
	goto ap
gb:
	if cv == 0 {
		goto ap
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = xQ
	HR = Fn2487(m, b+2504)
	a = m.M
	if HR == 0 {
		goto ap
	}
	goto bJ
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(lt)
	hf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hf
	lu = f + lt
	Ny = *(*float64)(unsafe.Add(a, uint32(lu)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Ny
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(lu)+uint32(_consts[138]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hg
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xW
	goto aq
gc:
	if cw == 0 {
		goto aq
	}
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = xV
	HU = Fn2487(m, b+2456)
	a = m.M
	if HU == 0 {
		goto aq
	}
	goto bK
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	NA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = NA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hm
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hm
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aN
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = x4
	Fn1689(m, b+7920, b+2424, b+2408, b+2392, b+2376)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cx
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = x5
	if 1 < uint64(cx+-1) {
		goto gf
	}
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	o7 = float64(0)
	if base.F64_gt(o6, o7)|base.F64_lt(o6, o7) != 1 {
		goto m
	}
gg:
	hn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	NB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = NB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = ho
	HY = *(*int32)(unsafe.Add(a, uint32(c)))
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = yb
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ho
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ye
	Fn489(m, b+7920, HY, b+2344, b+2328, b+2312, b+2296)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	goto y
c2:
	if hj == 0 {
		goto m
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = x1
	HV = Fn2487(m, b+2440)
	a = m.M
	if HV == 0 {
		goto m
	}
	goto aV
gf:
	if cx == 0 {
		goto m
	}
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = x7
	HX = Fn2487(m, b+2360)
	a = m.M
	if HX == 0 {
		goto m
	}
	goto gg
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 37
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	NC = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = NC
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hr
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = yi
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aO
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ym
	Fn2439(m, b+7920, b+2264, b+2248, b+2232, b+2216, b+2200)
	a = m.M
	H1 = m.ExcPending
	if H1 != 0 {
		goto a
	}
	goto y
c3:
	if cy == 0 {
		goto y
	}
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = yh
	H0 = Fn2487(m, b+2280)
	a = m.M
	if H0 == 0 {
		goto y
	}
	goto aW
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = yq
	Fn725(m, b+7920, b, b+2168)
	a = m.M
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ys
	goto c5
c4:
	if hs == 0 {
		goto aY
	}
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = yo
	H2 = Fn2487(m, b+2184)
	a = m.M
	if H2 == 0 {
		goto aY
	}
	goto aX
r:
	hZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	NG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = NG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = h0
	I4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = zf
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = h0
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = zi
	Fn138(m, b+7920, I4, b+1928, b+1912, b+1896)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	goto b
gh:
	if da&255 == 0 {
		goto r
	}
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = zd
	I3 = Fn2487(m, b+2072)
	a = m.M
	if I3 != 0 {
		goto b
	}
	goto r
ar:
	IZ = *(*int32)(unsafe.Add(a, uint32(c)))
	l6 = f + IZ
	I0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l6)+1488)) = uint8(I0)
	*(*int64)(unsafe.Add(a, uint32(l6)+1480)) = 0
	hX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	NF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = NF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hY
	I1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hY
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = zb
	Fn138(m, b+7920, I1, b+1816, b+1800, b+1784)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	goto b
gi:
	hV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = hV
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = y6
	hW = 4680916218314489856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hV
	IY = Fn2594(m, b+1848, b+1832)
	a = m.M
	if IY == 0 {
		goto b
	}
	goto ar
gj:
	hL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = hL
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = yS
	hM = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hL
	IF = Fn2594(m, b+1768, b+1752)
	a = m.M
	if IF == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	IG = *(*int32)(unsafe.Add(a, uint32(c)))
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = yU
	Fn745(m, b+7920, IG, b+1736)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	if 1 < uint64(hN+-1) {
		goto gk
	}
	pe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	pf = float64(0)
	if base.F64_gt(pe, pf)|base.F64_lt(pe, pf) != 1 {
		goto as
	}
bO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(S)
	lQ = f + S
	ND = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(lQ)+1496)) = ND
	hQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(lQ)+1504)) = uint8(hR)
	if uint32(base.I32_wrap_i64(hR)) < 3 {
		goto at
	}
	IL = 0
	lR = *(*int32)(unsafe.Add(a, _consts[441]))
	if lR == IL {
		goto at
	}
	if uint32(S) < uint32(lR) {
		goto gl
	}
	IM = *(*int32)(unsafe.Add(a, _consts[442]))
	lS = int32(uint32(S) >> 5)
	lT = IM + lS&134217472 + lS&224
	yZ = *(*int64)(unsafe.Add(a, uint32(lT)))
	y0 = *(*int64)(unsafe.Add(a, uint32(lT)+16))
	if yZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(S)>>4)))%64))&(y0^-1) == 0 {
		goto at
	}
gl:
	IN = *(*int32)(unsafe.Add(a, _consts[443]))
	IO = 1
	*(*uint8)(unsafe.Add(a, uint32(IN+int32(uint32(S)>>9)))) = uint8(IO)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(T)
	lU = f + T
	NE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(lU)+1544)) = NE
	hS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(lU)+1552)) = uint8(hT)
	if uint32(base.I32_wrap_i64(hT)) < 3 {
		goto au
	}
	IP = 0
	lV = *(*int32)(unsafe.Add(a, _consts[441]))
	if lV == IP {
		goto au
	}
	if uint32(T) < uint32(lV) {
		goto gm
	}
	IQ = *(*int32)(unsafe.Add(a, _consts[442]))
	lW = int32(uint32(T) >> 5)
	lX = IQ + lW&134217472 + lW&224
	y1 = *(*int64)(unsafe.Add(a, uint32(lX)))
	y2 = *(*int64)(unsafe.Add(a, uint32(lX)+16))
	if y1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(T)>>4)))%64))&(y2^-1) == 0 {
		goto au
	}
gm:
	IR = *(*int32)(unsafe.Add(a, _consts[443]))
	IS = 1
	*(*uint8)(unsafe.Add(a, uint32(IR+int32(uint32(T)>>9)))) = uint8(IS)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(U)
	lY = f + U
	*(*int64)(unsafe.Add(a, uint32(lY)+1512)) = 0
	hU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = hU
	IT = 7
	*(*uint8)(unsafe.Add(a, uint32(lY)+1520)) = uint8(IT)
	IU = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[441]))
	if lZ == IU {
		goto bP
	}
	if uint32(U) < uint32(lZ) {
		goto gn
	}
	IV = *(*int32)(unsafe.Add(a, _consts[442]))
	l4 = int32(uint32(U) >> 5)
	l5 = IV + l4&134217472 + l4&224
	y3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	y4 = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	if y3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(U)>>4)))%64))&(y4^-1) == 0 {
		goto bP
	}
gn:
	IW = *(*int32)(unsafe.Add(a, _consts[443]))
	IX = 1
	*(*uint8)(unsafe.Add(a, uint32(IW+int32(uint32(U)>>9)))) = uint8(IX)
bP:
	goto b
c6:
	if B != 195 {
		goto gp
	}
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	lP = IC
gq:
	if lP != 107 {
		goto b
	}
	hJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = hJ
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = yQ
	hK = 4680564374593601536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hJ
	IE = Fn2594(m, b+2136, b+2120)
	a = m.M
	if IE != 0 {
		goto r
	}
	goto b
db:
	if B != 195 {
		goto gr
	}
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	lM = Iz
gs:
	if lM != 115 {
		goto b
	}
	hG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = hG
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = yO
	hH = 4680936559279603712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hG
	IB = Fn2594(m, b+2104, b+2088)
	a = m.M
	if IB == 0 {
		goto b
	}
	hI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hI
	lN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(lN)
	lO = f + lN
	da = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+uint32(_consts[126]))))
	dJ = *(*float64)(unsafe.Add(a, uint32(lO)+uint32(_consts[127])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(da) & 255
	if 1 < uint32((da+-1)&255) {
		goto gh
	}
	pd = float64(0)
	if base.F64_gt(dJ, pd)|base.F64_lt(dJ, pd) != 1 {
		goto r
	}
	goto b
da:
	if B != 195 {
		goto gt
	}
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	lL = Iw
gu:
	if lL != 99 {
		goto b
	}
	hE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = hE
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = yM
	hF = 4680893128570306560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hE
	Iy = Fn2594(m, b+2056, b+2040)
	a = m.M
	if Iy != 0 {
		goto ar
	}
	goto b
c9:
	if B != 195 {
		goto gv
	}
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	lI = Is
gw:
	if lI != 109 {
		goto b
	}
	hB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = hB
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = yK
	hC = 4680918417337745408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hB
	Iu = Fn2594(m, b+2024, b+2008)
	a = m.M
	if Iu == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	lJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(lJ)
	lK = f + lJ
	*(*int64)(unsafe.Add(a, uint32(lK)+1480)) = 4607182418800017408
	hD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hD
	Iv = 2
	*(*uint8)(unsafe.Add(a, uint32(lK)+1488)) = uint8(Iv)
	goto b
c8:
	if B != 195 {
		goto gx
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	ly = Ia
gy:
	if ly != 102 {
		goto b
	}
	hz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = hz
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = yC
	hA = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hz
	Ic = Fn2594(m, b+1992, b+1976)
	a = m.M
	if Ic == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = dI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	R = f + r
	*(*int64)(unsafe.Add(a, uint32(R)+1496)) = 0
	N = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = N
	Id = 7
	*(*uint8)(unsafe.Add(a, uint32(R)+1504)) = uint8(Id)
	Ie = 0
	lz = *(*int32)(unsafe.Add(a, _consts[441]))
	if lz == Ie {
		goto bQ
	}
	if uint32(r) < uint32(lz) {
		goto gz
	}
	If = *(*int32)(unsafe.Add(a, _consts[442]))
	lA = int32(uint32(r) >> 5)
	lB = If + lA&134217472 + lA&224
	yD = *(*int64)(unsafe.Add(a, uint32(lB)))
	yE = *(*int64)(unsafe.Add(a, uint32(lB)+16))
	if yD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(yE^-1) == 0 {
		goto bQ
	}
gz:
	Ig = *(*int32)(unsafe.Add(a, _consts[443]))
	Ih = 1
	*(*uint8)(unsafe.Add(a, uint32(Ig+int32(uint32(r)>>9)))) = uint8(Ih)
bQ:
	Ii = 7
	*(*uint8)(unsafe.Add(a, uint32(R)+1552)) = uint8(Ii)
	*(*int64)(unsafe.Add(a, uint32(R)+1544)) = 0
	Ij = 0
	lC = *(*int32)(unsafe.Add(a, _consts[441]))
	if lC == Ij {
		goto bR
	}
	if uint32(r) < uint32(lC) {
		goto gA
	}
	Ik = *(*int32)(unsafe.Add(a, _consts[442]))
	lD = int32(uint32(r) >> 5)
	lE = Ik + lD&134217472 + lD&224
	yF = *(*int64)(unsafe.Add(a, uint32(lE)))
	yG = *(*int64)(unsafe.Add(a, uint32(lE)+16))
	if yF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(yG^-1) == 0 {
		goto bR
	}
gA:
	Il = *(*int32)(unsafe.Add(a, _consts[443]))
	Im = 1
	*(*uint8)(unsafe.Add(a, uint32(Il+int32(uint32(r)>>9)))) = uint8(Im)
bR:
	In = 7
	*(*uint8)(unsafe.Add(a, uint32(R)+1520)) = uint8(In)
	*(*int64)(unsafe.Add(a, uint32(R)+1512)) = 0
	Io = 0
	lF = *(*int32)(unsafe.Add(a, _consts[441]))
	if lF == Io {
		goto bS
	}
	if uint32(r) < uint32(lF) {
		goto gB
	}
	Ip = *(*int32)(unsafe.Add(a, _consts[442]))
	lG = int32(uint32(r) >> 5)
	lH = Ip + lG&134217472 + lG&224
	yH = *(*int64)(unsafe.Add(a, uint32(lH)))
	yI = *(*int64)(unsafe.Add(a, uint32(lH)+16))
	if yH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(yI^-1) == 0 {
		goto bS
	}
gB:
	Iq = *(*int32)(unsafe.Add(a, _consts[443]))
	Ir = 1
	*(*uint8)(unsafe.Add(a, uint32(Iq+int32(uint32(r)>>9)))) = uint8(Ir)
bS:
	goto b
c7:
	if B != 195 {
		goto gC
	}
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	lx = H6
gD:
	switch lx&65535 + -100 {
	case 0:
		goto gE
	default:
		goto b
	case 2:
		goto gj
	case 7:
		goto gF
	case 9:
		goto gi
	}
gC:
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	lx = H7
	goto gD
gF:
	hx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = hx
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = yA
	hy = 4680563275081973760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hx
	H9 = Fn2594(m, b+1960, b+1944)
	a = m.M
	if H9 != 0 {
		goto r
	}
	goto b
gE:
	hv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = hv
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = yy
	hw = 4680912919779606528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hv
	H8 = Fn2594(m, b+1880, b+1864)
	a = m.M
	if H8 != 0 {
		goto ar
	}
	goto b
gx:
	Ib = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	ly = Ib
	goto gy
gv:
	It = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	lI = It
	goto gw
gt:
	Ix = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	lL = Ix
	goto gu
gr:
	IA = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	lM = IA
	goto gs
gp:
	ID = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	lP = ID
	goto gq
as:
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = yY
	Fn2612(m, b+7920, b+1704, 93144, 1170800)
	a = m.M
	IJ = m.ExcPending
	if IJ != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hO
	IK = Fn2593(m, b+1688, 2608, 4)
	a = m.M
	if IK == 0 {
		goto b
	}
	goto bO
gk:
	if hN == 0 {
		goto as
	}
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = yW
	II = Fn2487(m, b+1720)
	a = m.M
	if II != 0 {
		goto bO
	}
	goto as
bT:
	h2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = h2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = pi
	ma = f + l9
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ma)+1312)))
	dL = *(*float64)(unsafe.Add(a, uint32(ma)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(dd) & 255
	if 1 < uint32((dd+-1)&255) {
		goto gG
	}
	pj = float64(0)
	if base.F64_gt(dL, pj)|base.F64_lt(dL, pj) == 1 {
		goto bU
	}
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	NJ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = NJ
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = h8
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = zt
	mb = Fn2593(m, b+1544, 84792, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_s(mb)
	if mb == 0 {
		goto gH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	NK = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = NK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = h9
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = zu
	Fn2612(m, b+7920, b+1528, 84760, 1173536)
	a = m.M
	Jb = m.ExcPending
	if Jb != 0 {
		goto a
	}
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = zv
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	NL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(base.B2i32(ia == 1) & base.F64_eq(NL, float64(229)))
gH:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cA
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = zw
	if 1 < uint64(cA+-1) {
		goto gI
	}
	pm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	pn = float64(0)
	if base.F64_gt(pm, pn)|base.F64_lt(pm, pn) == 1 {
		goto bW
	}
av:
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = zA
	goto n
aZ:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)))
	l9 = l8
	pi = base.F64_convert_i32_u(l8)
	goto bT
dc:
	if dc&255 == 0 {
		l9 = db
		pi = pg
		goto bT
	}
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = zk
	I6 = Fn2487(m, b+1672)
	a = m.M
	if I6 != 0 {
		goto dd
	}
	goto aZ
bU:
	cz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h3
	NH = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = NH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	NI = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = NI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h4
	I8 = *(*int32)(unsafe.Add(a, uint32(c)))
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = zn
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = h4
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = zo
	Fn741(m, b+7504, I8, b+1592, b+1576)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if 1 < uint64(h5+-1) {
		goto gJ
	}
	pk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	pl = float64(0)
	if base.F64_gt(pk, pl)|base.F64_lt(pk, pl) == 1 {
		goto bX
	}
aw:
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = zs
	goto n
gG:
	if dd&255 == 0 {
		goto bV
	}
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = zm
	I7 = Fn2487(m, b+1608)
	a = m.M
	if I7 == 0 {
		goto bV
	}
	goto bU
bX:
	h6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = h6
	h7 = 4681313691767930880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h6
	goto aw
gJ:
	if h5 == 0 {
		goto aw
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = zq
	Ja = Fn2487(m, b+1560)
	a = m.M
	if Ja == 0 {
		goto aw
	}
	goto bX
bW:
	ib = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ib
	ic = 4681312042500489216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ib
	goto av
gI:
	if cA == 0 {
		goto av
	}
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = zy
	Jc = Fn2487(m, b+1512)
	a = m.M
	if Jc == 0 {
		goto av
	}
	goto bW
dg:
	ie = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ie
	goto n
df:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4681313691767930880
	goto n
de:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4681312042500489216
	goto n
gK:
	Fn2501(m, 42, 67560)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ig = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ig
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = ig
	mc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(mc)
	md = f + mc
	de = int32(*(*uint8)(unsafe.Add(a, uint32(md)+1344)))
	NN = *(*float64)(unsafe.Add(a, uint32(md)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = NN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.I64_extend_i32_u(de) & 255
	if 1 < uint32((de+-1)&255) {
		goto gL
	}
	pq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	pr = float64(0)
	if base.F64_gt(pq, pr)|base.F64_lt(pq, pr) == 1 {
		goto bY
	}
ax:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cC
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = zM
	if 1 < uint64(cC+-1) {
		goto gM
	}
	pt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	pu = float64(0)
	if base.F64_gt(pt, pu)|base.F64_lt(pt, pu) == 1 {
		goto bZ
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	JC = *(*int32)(unsafe.Add(a, uint32(c)))
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Ai
	Fn752(m, b+7472, JC, b+1288, b+1272)
	a = m.M
	JD = m.ExcPending
	if JD != 0 {
		goto a
	}
	JE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if JE != 72 {
		goto gN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	NV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	JF = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(NV))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(JF)
gO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = 0
	iu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = iu
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if An != iu {
		goto gP
	}
	NW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 2
	py = float64(0)
	mu = base.F64_gt(NW, py)
	if mu != 0 {
		goto gQ
	}
	pz = py
gR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pz
	if mu != 0 {
		goto b0
	}
	goto o
dh:
	if cB == 0 {
		goto o
	}
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = zI
	Jg = Fn2487(m, b+1496)
	a = m.M
	if Jg == 0 {
		goto o
	}
	goto a0
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	NO = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = NO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ih
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = zL
	Fn2612(m, b+7920, b+1464, 84864, 1173608)
	a = m.M
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ii
	Jj = Fn2593(m, b+1448, 95760, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if Jj != 0 {
		goto gS
	}
	ps = float64(1)
gT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ps
	goto ax
gL:
	if de&255 == 0 {
		goto ax
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = zK
	Jh = Fn2487(m, b+1480)
	a = m.M
	if Jh == 0 {
		goto ax
	}
	goto bY
gS:
	ps = float64(0)
	goto gT
bZ:
	ik = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ik
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ik
	me = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(me)
	mf = f + me
	df = int32(*(*uint8)(unsafe.Add(a, uint32(mf)+1312)))
	dM = *(*float64)(unsafe.Add(a, uint32(mf)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.I64_extend_i32_u(df) & 255
	if 1 < uint32((df+-1)&255) {
		goto gU
	}
	pv = float64(0)
	if base.F64_gt(dM, pv)|base.F64_lt(dM, pv) != 1 {
		goto az
	}
b1:
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = zU
	mg = Fn2593(m, b+1320, 95712, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_s(mg)
	if mg == 0 {
		goto gV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	mh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(mh)
	mi = f + mh
	zV = int64(*(*uint8)(unsafe.Add(a, uint32(mi)+1312)))
	NP = *(*float64)(unsafe.Add(a, uint32(mi)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = NP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = zV
gV:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cD
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = zW
	if 1 < uint64(cD+-1) {
		goto gW
	}
	pw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	px = float64(0)
	if base.F64_gt(pw, px)|base.F64_lt(pw, px) == 1 {
		goto b2
	}
aA:
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = z2
gX:
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Ae
	goto ay
gM:
	if cC == 0 {
		goto ay
	}
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = zO
	Jk = Fn2487(m, b+1432)
	a = m.M
	if Jk == 0 {
		goto ay
	}
	goto bZ
gY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(V)
	mj = f + V
	NQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*float64)(unsafe.Add(a, uint32(mj)+1080)) = NQ
	il = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*uint8)(unsafe.Add(a, uint32(mj)+1088)) = uint8(im)
	if uint32(base.I32_wrap_i64(im)) < 3 {
		goto aB
	}
	Jq = 0
	mk = *(*int32)(unsafe.Add(a, _consts[441]))
	if mk == Jq {
		goto aB
	}
	if uint32(V) < uint32(mk) {
		goto gZ
	}
	Jr = *(*int32)(unsafe.Add(a, _consts[442]))
	ml = int32(uint32(V) >> 5)
	mm = Jr + ml&134217472 + ml&224
	z3 = *(*int64)(unsafe.Add(a, uint32(mm)))
	z4 = *(*int64)(unsafe.Add(a, uint32(mm)+16))
	if z3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(V)>>4)))%64))&(z4^-1) == 0 {
		goto aB
	}
gZ:
	Js = *(*int32)(unsafe.Add(a, _consts[443]))
	Jt = 1
	*(*uint8)(unsafe.Add(a, uint32(Js+int32(uint32(V)>>9)))) = uint8(Jt)
aB:
	cE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(W)
	bq = f + W
	NR = *(*float64)(unsafe.Add(a, uint32(bq)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = NR
	in = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = in
	io = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = io
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = io
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z5
	Fn1090(m, b+7920, b+1384, b+1368)
	a = m.M
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	NS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)))
	mo = f + mn
	z6 = int64(*(*uint8)(unsafe.Add(a, uint32(mo)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = z6
	NT = *(*float64)(unsafe.Add(a, uint32(mo)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = NT
	if base.F64_eq(NS, float64(0)) != 0 {
		goto g0
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = z8
	Fn2612(m, b+7920, b+1336, 4392, 1173824)
	a = m.M
	Jv = m.ExcPending
	if Jv != 0 {
		goto a
	}
g1:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	NU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(mn)
	*(*float64)(unsafe.Add(a, uint32(bq)+1064)) = NU
	ir = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ir
	*(*uint8)(unsafe.Add(a, uint32(bq)+1072)) = uint8(iq)
	if uint32(base.I32_wrap_i64(iq)) < 3 {
		goto aC
	}
	Jx = 0
	mp = *(*int32)(unsafe.Add(a, _consts[441]))
	if mp == Jx {
		goto aC
	}
	if uint32(W) < uint32(mp) {
		goto g2
	}
	Jy = *(*int32)(unsafe.Add(a, _consts[442]))
	mq = int32(uint32(W) >> 5)
	mr = Jy + mq&134217472 + mq&224
	Ab = *(*int64)(unsafe.Add(a, uint32(mr)))
	Ac = *(*int64)(unsafe.Add(a, uint32(mr)+16))
	if Ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(W)>>4)))%64))&(Ac^-1) == 0 {
		goto aC
	}
g2:
	Jz = *(*int32)(unsafe.Add(a, _consts[443]))
	JA = 1
	*(*uint8)(unsafe.Add(a, uint32(Jz+int32(uint32(W)>>9)))) = uint8(JA)
aC:
	is = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = is
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = is
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(ms)
	mt = f + ms
	JB = 2
	*(*uint8)(unsafe.Add(a, uint32(mt)+1312)) = uint8(JB)
	it = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(mt)+1304)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = it
	goto gX
az:
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = zS
	Jm = Fn2593(m, b+1400, 95688, 18)
	a = m.M
	if Jm != 0 {
		goto gY
	}
	goto b1
gU:
	if df&255 == 0 {
		goto az
	}
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = zQ
	Jl = Fn2487(m, b+1416)
	a = m.M
	if Jl != 0 {
		goto b1
	}
	goto az
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Jo = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn263(m, b+7440, Jo)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = z0
	goto aA
gW:
	if cD == 0 {
		goto aA
	}
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = zY
	Jn = Fn2487(m, b+1304)
	a = m.M
	if Jn == 0 {
		goto aA
	}
	goto b2
g0:
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Aa
	Fn2612(m, b+7920, b+1352, 92872, 1173896)
	a = m.M
	Jw = m.ExcPending
	if Jw != 0 {
		goto a
	}
	goto g1
gN:
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Ak
	Fn1690(m, b+7920, b+1256)
	a = m.M
	JG = m.ExcPending
	if JG != 0 {
		goto a
	}
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Am
	goto gO
b0:
	cF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cF
	mw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(mw)
	mx = f + mw
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(mx)+uint32(_consts[124]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cF
	NX = *(*float64)(unsafe.Add(a, uint32(mx)+uint32(_consts[125])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = NX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ah
	iw = base.I64_extend_i32_u(my)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iw
	ax = *(*float64)(unsafe.Add(a, uint32(c)+24))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iv
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = As
	dg = b + 1208
	JI = m.G0
	k = JI - 48
	m.G0 = k
	mA = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if mA == 6 {
		goto g3
	}
	if mA != 33 {
		goto g4
	}
	JJ = 0
	mB = *(*int32)(unsafe.Add(a, _consts[75]))
	NY = *(*float64)(unsafe.Add(a, uint32(dg)))
	dh = mB + base.I32_trunc_sat_f64_u(NY)
	JK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if JK == JJ {
		goto g5
	}
	JL = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if JL != 0 {
		goto g6
	}
g5:
	ix = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ix
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ix
C:
	iz = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = iA
	*(*int64)(unsafe.Add(a, uint32(k))) = iA
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iz
	Fn1221(m, b+6280, k)
	a = m.M
b3:
	m.G0 = k + 48
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	if 1 < uint64(iB+-1) {
		goto g7
	}
	pB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	pC = float64(0)
	if base.F64_gt(pB, pC)|base.F64_lt(pB, pC) == 1 {
		goto b4
	}
	goto aa
gP:
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Ar
	mv = Fn2606(m, b+1240, b+1224)
	a = m.M
	JH = m.ExcPending
	if JH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 2
	if mv == -1 {
		goto g8
	}
	pA = float64(0)
g9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pA
	if mv != -1 {
		goto o
	}
	goto b0
gQ:
	pz = float64(1)
	goto gR
g8:
	pA = float64(1)
	goto g9
g3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = 2
	JN = *(*int32)(unsafe.Add(a, _consts[75]))
	NZ = *(*float64)(unsafe.Add(a, uint32(dg)))
	JO = *(*int32)(unsafe.Add(a, uint32(JN+base.I32_trunc_sat_f64_u(NZ))))
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(JO)+uint32(_consts[316]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = base.F64_convert_i32_u(int32(uint32(JP)>>4) & 1)
	goto b3
g4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = 0
	goto b3
g6:
	JM = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	G = *(*int64)(unsafe.Add(a, uint32(mB+JM)))
	if G == 0 {
		iy = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = iy
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = iy
		goto C
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = G
		goto C
	}
	if G&4398046511104 != 0 {
		Fn2482(m, k+32, G)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto C
b4:
	JR = 4
	mC = int32(*(*uint8)(unsafe.Add(a, _consts[317])))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(mC<<1)+uint32(_consts[83]))))
	di = mC * 12
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[84])))
	JS = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[85])))
	if uint32(JS) <= uint32(br) {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[84]))) = br + mD
	JT = *(*int32)(unsafe.Add(a, _consts[86]))
	JU = 7
	*(*uint8)(unsafe.Add(a, uint32(JT+int32(uint32(br)>>4)))) = uint8(JU)
	bs = br
hb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(bs)
	JW = 0
	JX = *(*int32)(unsafe.Add(a, _consts[75]))
	bt = JX + bs
	*(*uint16)(unsafe.Add(a, uint32(bt)+2)) = uint16(JR)
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(JW)
	*(*int64)(unsafe.Add(a, uint32(bt)+4)) = 65536
	mE = bs + 16
	mF = 2147483647
	if uint32(mE) < uint32(mF) {
		goto hc
	}
	mG = mF
hd:
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = mG
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Aw
	Fn2612(m, b+7344, b+1176, 328, 1173968)
	a = m.M
	JY = m.ExcPending
	if JY != 0 {
		goto a
	}
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = AA
	Fn1148(m, b+7920, b+1160, b+1144)
	a = m.M
	JZ = m.ExcPending
	if JZ != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	iD = iC + -1
	if 3 < uint64(iD) {
		goto aD
	}
	switch base.I32_wrap_i64(iD) {
	default:
	case 1, 2:
		goto aD
	case 3:
		goto he
	}
	iE = base.I64_reinterpret_f64(ay)
	if 18444492273895866367 < uint64(iE) {
		goto hf
	}
	iF = iE
hg:
	cG = iF
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = cG
	switch my + -1 {
	case 0:
		goto hh
	default:
	case 3:
		goto hi
	}
hj:
	cH = iw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = cH
	switch mz + -1 {
	case 0:
		goto hk
	default:
	case 3:
		goto hl
	}
hm:
	cI = base.I64_extend_i32_u(mz)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ax)) | -2251799813685248
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = cI
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	iL = iK + -1
	if 3 < uint64(iL) {
		goto aE
	}
	switch base.I32_wrap_i64(iL) {
	default:
	case 1, 2:
		goto aE
	case 3:
		goto hn
	}
	iM = base.I64_reinterpret_f64(az)
	if 18444492273895866367 < uint64(iM) {
		goto ho
	}
	iN = iM
hp:
	cJ = iN
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = cJ
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iP
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = AG
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iP
	Fn1718(m, b+7408, b+1128, b+1112, b+1096, 5, b+6240)
	a = m.M
	J4 = m.ExcPending
	if J4 != 0 {
		goto a
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if J5 != 72 {
		goto hq
	}
	N0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	J6 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(N0))+12))
	if J6 == 0 {
		goto hr
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iQ
	Fn2612(m, b+7296, b+984, 68512, 1174040)
	a = m.M
	J7 = m.ExcPending
	if J7 != 0 {
		goto a
	}
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = AK
	N1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	J8 = 2
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(mH<<1)+uint32(_consts[83]))))
	dj = mH * 12
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[84])))
	J9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[85])))
	if uint32(J9) <= uint32(bu) {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[84]))) = bu + mI
	Ka = *(*int32)(unsafe.Add(a, _consts[86]))
	Kb = 7
	*(*uint8)(unsafe.Add(a, uint32(Ka+int32(uint32(bu)>>4)))) = uint8(Kb)
	bv = bu
ht:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.F64_convert_i32_u(bv)
	Kd = 0
	Ke = *(*int32)(unsafe.Add(a, _consts[75]))
	bw = Ke + bv
	*(*uint16)(unsafe.Add(a, uint32(bw)+2)) = uint16(J8)
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(Kd)
	*(*int64)(unsafe.Add(a, uint32(bw)+4)) = 65536
	mJ = bv + 16
	mK = 2147483647
	if uint32(mJ) < uint32(mK) {
		goto hu
	}
	mL = mK
hv:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = mL
	N2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	X = f + base.I32_trunc_sat_f64_u(N2)
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(AL)
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(X)+17)) = uint8(AM)
	*(*float64)(unsafe.Add(a, uint32(X)+24)) = N1
	N3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(X)+32)) = N3
	Kf = 2
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(Kf)
	mM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[471])))
	if mM != 0 {
		goto hw
	}
	Kg = Fn2581(m, 95768)
	a = m.M
	Kh = m.ExcPending
	if Kh != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = base.F64_convert_i32_u(Kg)
	iS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iS
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = AP
	Fn1456(m, b+7920, b+968, 1061432, b+952)
	a = m.M
	Ki = m.ExcPending
	if Ki != 0 {
		goto a
	}
hx:
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = AV
	Fn1682(m, b+7920, b+936, b+920, b+904)
	a = m.M
	Kj = m.ExcPending
	if Kj != 0 {
		goto a
	}
hy:
	N7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = N7
hz:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if 1 < uint64(iY+-1) {
		goto hA
	}
	pD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	pE = float64(0)
	if base.F64_gt(pD, pE)|base.F64_lt(pD, pE) == 1 {
		goto b9
	}
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Od = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Od
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iZ
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Bw
	Fn742(m, b+7440, b+760)
	a = m.M
	KQ = m.ExcPending
	if KQ != 0 {
		goto a
	}
	KR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if KR == 7 {
		goto hB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 4607182418800017408
hC:
	KS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if KS == 0 {
		goto gK
	}
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = BA
	Fn1531(m, b+7920, b+744, 73896, b+728, 1174400, 1)
	a = m.M
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = i1
	pF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = pF
	cK = i1
	dO = pF
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dO
	goto o
g7:
	if iB == 0 {
		goto aa
	}
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Au
	JQ = Fn2487(m, b+1192)
	a = m.M
	if JQ == 0 {
		goto aa
	}
	goto b4
ha:
	JV = Fn2503(m, mD, 7)
	a = m.M
	bs = JV
	goto hb
hc:
	mG = mE
	goto hd
aD:
	cG = iC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ay)) | -2251799813685248
	goto b5
he:
	if base.F64_ge(ay, float64(0)) == 0 {
		goto hD
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) != 0 {
		goto aD
	}
hD:
	AB = Fn2603(m, ay)
	a = m.M
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	cG = AB
	goto b5
hf:
	iF = 9221120237041090560
	goto hg
hi:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto hE
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto hj
	}
hE:
	AC = Fn2603(m, ah)
	a = m.M
	J1 = m.ExcPending
	if J1 != 0 {
		goto a
	}
	cH = AC
	goto b6
hh:
	iG = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(iG) {
		goto hF
	}
	iH = iG
hG:
	cH = iH
	goto b6
hF:
	iH = 9221120237041090560
	goto hG
hl:
	if base.F64_ge(ax, float64(0)) == 0 {
		goto hH
	}
	if base.F64_lt(ax, float64(4.294967296e+09)) != 0 {
		goto hm
	}
hH:
	AD = Fn2603(m, ax)
	a = m.M
	J2 = m.ExcPending
	if J2 != 0 {
		goto a
	}
	cI = AD
	goto b7
hk:
	iI = base.I64_reinterpret_f64(ax)
	if 18444492273895866367 < uint64(iI) {
		goto hI
	}
	iJ = iI
hJ:
	cI = iJ
	goto b7
hI:
	iJ = 9221120237041090560
	goto hJ
aE:
	cJ = iK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(az)) | -2251799813685248
	goto b8
hn:
	if base.F64_ge(az, float64(0)) == 0 {
		goto hK
	}
	if base.F64_lt(az, float64(4.294967296e+09)) != 0 {
		goto aE
	}
hK:
	AE = Fn2603(m, az)
	a = m.M
	J3 = m.ExcPending
	if J3 != 0 {
		goto a
	}
	cJ = AE
	goto b8
ho:
	iN = 9221120237041090560
	goto hp
hq:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iV
	Fn2612(m, b+7920, b+1080, 68512, 1470536)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Bb
	N8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = N8
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Bd
	N9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	KA = 2
	mU = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(mU<<1)+uint32(_consts[83]))))
	dl = mU * 12
	bC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[84])))
	KB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[85])))
	if uint32(KB) <= uint32(bC) {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[84]))) = bC + mV
	KC = *(*int32)(unsafe.Add(a, _consts[86]))
	KD = 7
	*(*uint8)(unsafe.Add(a, uint32(KC+int32(uint32(bC)>>4)))) = uint8(KD)
	bD = bC
hM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.F64_convert_i32_u(bD)
	KF = 0
	KG = *(*int32)(unsafe.Add(a, _consts[75]))
	bE = KG + bD
	*(*uint16)(unsafe.Add(a, uint32(bE)+2)) = uint16(KA)
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(KF)
	*(*int64)(unsafe.Add(a, uint32(bE)+4)) = 65536
	mW = bD + 16
	mX = 2147483647
	if uint32(mW) < uint32(mX) {
		goto hN
	}
	mY = mX
hO:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = mY
	Oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	Z = f + base.I32_trunc_sat_f64_u(Oa)
	Ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(Z)+24)) = Ob
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(Bf)
	*(*uint8)(unsafe.Add(a, uint32(Z)+17)) = uint8(Be)
	*(*float64)(unsafe.Add(a, uint32(Z)+32)) = N9
	KH = 2
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(KH)
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[474])))
	if mZ != 0 {
		goto hP
	}
	KI = Fn2581(m, 112120)
	a = m.M
	KJ = m.ExcPending
	if KJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = base.F64_convert_i32_u(KI)
	iX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iX
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Bi
	Fn1456(m, b+7920, b+1064, 1174112, b+1048)
	a = m.M
	KK = m.ExcPending
	if KK != 0 {
		goto a
	}
hQ:
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Bo
	Fn1682(m, b+7328, b+1032, b+1016, b+1000)
	a = m.M
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	goto hz
hr:
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = AZ
	Kk = 2
	mN = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(mN<<1)+uint32(_consts[83]))))
	dk = mN * 12
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[84])))
	Kl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[85])))
	if uint32(Kl) <= uint32(bx) {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[84]))) = bx + mO
	Km = *(*int32)(unsafe.Add(a, _consts[86]))
	Kn = 7
	*(*uint8)(unsafe.Add(a, uint32(Km+int32(uint32(bx)>>4)))) = uint8(Kn)
	by = bx
hS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(by)
	Kp = 0
	Kq = *(*int32)(unsafe.Add(a, _consts[75]))
	bz = Kq + by
	*(*uint16)(unsafe.Add(a, uint32(bz)+2)) = uint16(Kk)
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(Kp)
	*(*int64)(unsafe.Add(a, uint32(bz)+4)) = 65536
	mP = by + 16
	mQ = 2147483647
	if uint32(mP) < uint32(mQ) {
		goto hT
	}
	mR = mQ
hU:
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = mR
	N4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	Y = f + base.I32_trunc_sat_f64_u(N4)
	N5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = N5
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(A0)
	N6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(Y)+32)) = N6
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+17)) = uint8(A1)
	Kr = 2
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Kr)
	mS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[477])))
	if mS != 0 {
		goto hV
	}
	Ks = Fn2581(m, 95800)
	a = m.M
	Kt = m.ExcPending
	if Kt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = base.F64_convert_i32_u(Ks)
	iT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iT
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A4
	Fn1456(m, b+7920, b+888, 1061504, b+872)
	a = m.M
	Ku = m.ExcPending
	if Ku != 0 {
		goto a
	}
hW:
	Kv = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	bA = Fn2481(m, Kv, 72)
	a = m.M
	Kw = m.ExcPending
	if Kw != 0 {
		goto a
	}
	bB = f + bA
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bA + 16
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = mT
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A6
	Fn2575(m, bA, mT, b+856)
	a = m.M
	Kx = m.ExcPending
	if Kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = base.F64_convert_i32_u(bA)
	iU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iU
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A9
	Fn1136(m, b+7920, b+840, b+824)
	a = m.M
	Ky = m.ExcPending
	if Ky != 0 {
		goto a
	}
	goto hy
hs:
	Kc = Fn2503(m, mI, 7)
	a = m.M
	bv = Kc
	goto ht
hu:
	mL = mJ
	goto hv
hw:
	*(*uint16)(unsafe.Add(a, uint32(X)+6)) = uint16(mM)
	goto hx
hR:
	Ko = Fn2503(m, mO, 7)
	a = m.M
	by = Ko
	goto hS
hT:
	mR = mP
	goto hU
hV:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(mS)
	goto hW
hL:
	KE = Fn2503(m, mV, 7)
	a = m.M
	bD = KE
	goto hM
hN:
	mY = mW
	goto hO
hP:
	*(*uint16)(unsafe.Add(a, uint32(Z)+6)) = uint16(mZ)
	goto hQ
b9:
	KN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if KN == 0 {
		goto hX
	}
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Bu
	Fn1531(m, b+7312, b+792, 73896, b+776, 1174184, 1)
	a = m.M
	KO = m.ExcPending
	if KO != 0 {
		goto a
	}
	Oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	cK = Bv
	dO = Oc
	goto cb
hA:
	if iY == 0 {
		goto ca
	}
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Bq
	KM = Fn2487(m, b+808)
	a = m.M
	if KM == 0 {
		goto ca
	}
	goto b9
hX:
	Fn2501(m, 42, 67560)
	a = m.M
	KP = m.ExcPending
	if KP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	i0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = i0
	Oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	m0 = base.I32_trunc_sat_f64_u(Oe)
	if m0 != 0 {
		goto hY
	}
	dN = float64(0)
hZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = dN
	if m0 == 0 {
		cK = i0
		dO = dN
		goto cb
	}
	goto hC
hY:
	dN = float64(1)
	goto hZ
a1:
	cL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = i3
	Of = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Of
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Og = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Og
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i4
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = BD
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i4
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = BE
	Fn743(m, b+7776, m3, b+696, b+680)
	a = m.M
	KV = m.ExcPending
	if KV != 0 {
		goto a
	}
	goto dj
di:
	if dm&255 == 0 {
		dn = aq
		goto a2
	}
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = BC
	KU = Fn2487(m, b+712)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if KU == 0 {
		dn = m2
		goto a2
	}
	m3 = m2
	goto a1
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	i7 = 4681322487860953088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = i7
	i8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = i8
	KZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i7
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = BN
	Fn752(m, b+7408, KZ, b+616, b+600)
	a = m.M
	K0 = m.ExcPending
	if K0 != 0 {
		goto a
	}
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))))
	if i9 != 72 {
		goto h0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	Oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	K1 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Oj))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(K1)
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = 0
	ja = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = ja
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if BS != ja {
		goto h2
	}
	Ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	pJ = float64(0)
	m4 = base.F64_gt(Ok, pJ)
	if m4 != 0 {
		goto h3
	}
	pK = pJ
h4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pK
	if m4 != 0 {
		goto cc
	}
	goto p
dk:
	if cN == 0 {
		goto p
	}
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = BL
	KY = Fn2487(m, b+632)
	a = m.M
	if KY == 0 {
		goto p
	}
	goto a3
h0:
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = BP
	Fn1690(m, b+7920, b+584)
	a = m.M
	K2 = m.ExcPending
	if K2 != 0 {
		goto a
	}
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = BR
	goto h1
cc:
	cO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cO
	m6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(m6)
	m7 = f + m6
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[124]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cO
	Ol = *(*float64)(unsafe.Add(a, uint32(m7)+uint32(_consts[125])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Ol
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ai
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = BX
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jb
	jc = base.I64_extend_i32_u(m8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = jc
	do = b + 536
	K4 = m.G0
	l = K4 - 48
	m.G0 = l
	m9 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if m9 == 6 {
		goto h5
	}
	if m9 != 33 {
		goto h6
	}
	K5 = 0
	na = *(*int32)(unsafe.Add(a, _consts[75]))
	Om = *(*float64)(unsafe.Add(a, uint32(do)))
	dp = na + base.I32_trunc_sat_f64_u(Om)
	K6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if K6 == K5 {
		goto h7
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if K7 != 0 {
		goto h8
	}
h7:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = jd
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = jd
D:
	jf = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = jg
	*(*int64)(unsafe.Add(a, uint32(l))) = jg
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = jf
	Fn1221(m, b+6144, l)
	a = m.M
cd:
	m.G0 = l + 48
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	if 1 < uint64(jh+-1) {
		goto h9
	}
	pM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	pN = float64(0)
	if base.F64_gt(pM, pN)|base.F64_lt(pM, pN) == 1 {
		goto ce
	}
	goto ab
h2:
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = BW
	m5 = Fn2606(m, b+568, b+552)
	a = m.M
	K3 = m.ExcPending
	if K3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	if m5 == -1 {
		goto ia
	}
	pL = float64(0)
ib:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pL
	if m5 != -1 {
		goto p
	}
	goto cc
h3:
	pK = float64(1)
	goto h4
ia:
	pL = float64(1)
	goto ib
h5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = 2
	K9 = *(*int32)(unsafe.Add(a, _consts[75]))
	On = *(*float64)(unsafe.Add(a, uint32(do)))
	La = *(*int32)(unsafe.Add(a, uint32(K9+base.I32_trunc_sat_f64_u(On))))
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(La)+uint32(_consts[316]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = base.F64_convert_i32_u(int32(uint32(Lb)>>4) & 1)
	goto cd
h6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = 0
	goto cd
h8:
	K8 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	H = *(*int64)(unsafe.Add(a, uint32(na+K8)))
	if H == 0 {
		je = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = je
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = je
		goto D
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = H
		goto D
	}
	if H&4398046511104 != 0 {
		Fn2482(m, l+32, H)
		a = m.M
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto D
ce:
	Ld = 4
	nb = int32(*(*uint8)(unsafe.Add(a, _consts[317])))
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(nb<<1)+uint32(_consts[83]))))
	dq = nb * 12
	bF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[84])))
	Le = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[85])))
	if uint32(Le) <= uint32(bF) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[84]))) = bF + nc
	Lf = *(*int32)(unsafe.Add(a, _consts[86]))
	Lg = 7
	*(*uint8)(unsafe.Add(a, uint32(Lf+int32(uint32(bF)>>4)))) = uint8(Lg)
	bG = bF
id:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(bG)
	Li = 0
	Lj = *(*int32)(unsafe.Add(a, _consts[75]))
	bH = Lj + bG
	*(*uint16)(unsafe.Add(a, uint32(bH)+2)) = uint16(Ld)
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(Li)
	*(*int64)(unsafe.Add(a, uint32(bH)+4)) = 65536
	nd = bG + 16
	ne = 2147483647
	if uint32(nd) < uint32(ne) {
		goto ie
	}
	nf = ne
ig:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = nf
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B1
	Fn2612(m, b+7376, b+504, 328, 1175480)
	a = m.M
	Lk = m.ExcPending
	if Lk != 0 {
		goto a
	}
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B5
	Fn1148(m, b+7920, b+488, b+472)
	a = m.M
	Ll = m.ExcPending
	if Ll != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = -536561674265048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = -536561674258848
	switch m8 + -1 {
	case 0:
		goto ih
	default:
	case 3:
		goto ii
	}
ij:
	cP = jc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = cP
	aA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	jl = jk + -1
	if 3 < uint64(jl) {
		goto aF
	}
	switch base.I32_wrap_i64(jl) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto ik
	}
	jm = base.I64_reinterpret_f64(aA)
	if 18444492273895866367 < uint64(jm) {
		goto il
	}
	jn = jm
im:
	cQ = jn
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = cQ
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jp
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B9
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jp
	Fn1718(m, b+7472, b+456, b+440, b+424, 5, b+6104)
	a = m.M
	Lo = m.ExcPending
	if Lo != 0 {
		goto a
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if Lp != 72 {
		goto in
	}
	Oo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	Lq = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Oo))+12))
	if Lq == 0 {
		goto io
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jq
	Fn2612(m, b+7920, b+312, 68512, 1175552)
	a = m.M
	Lr = m.ExcPending
	if Lr != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = js
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Cb
	Op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	Ls = 2
	ng = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(ng<<1)+uint32(_consts[83]))))
	dr = ng * 12
	bI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[84])))
	Lt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[85])))
	if uint32(Lt) <= uint32(bI) {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[84]))) = bI + nh
	Lu = *(*int32)(unsafe.Add(a, _consts[86]))
	Lv = 7
	*(*uint8)(unsafe.Add(a, uint32(Lu+int32(uint32(bI)>>4)))) = uint8(Lv)
	bJ = bI
iq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(bJ)
	Lx = 0
	Ly = *(*int32)(unsafe.Add(a, _consts[75]))
	bK = Ly + bJ
	*(*uint16)(unsafe.Add(a, uint32(bK)+2)) = uint16(Ls)
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(Lx)
	*(*int64)(unsafe.Add(a, uint32(bK)+4)) = 65536
	ni = bJ + 16
	nj = 2147483647
	if uint32(ni) < uint32(nj) {
		goto ir
	}
	nk = nj
is:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = nk
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = Ce
	Oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	aa = f + base.I32_trunc_sat_f64_u(Oq)
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(Cc)
	*(*float64)(unsafe.Add(a, uint32(aa)+24)) = Op
	Or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(aa)+32)) = Or
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(aa)+17)) = uint8(Cf)
	Lz = 2
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(Lz)
	nl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[491])))
	if nl != 0 {
		goto it
	}
	LA = Fn2581(m, 95864)
	a = m.M
	LB = m.ExcPending
	if LB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = base.F64_convert_i32_u(LA)
	ju = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ju
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Ci
	Fn1456(m, b+7920, b+296, 1061576, b+280)
	a = m.M
	LC = m.ExcPending
	if LC != 0 {
		goto a
	}
iu:
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Co
	Fn1682(m, b+7920, b+264, b+248, b+232)
	a = m.M
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
ch:
	L7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if L7 == 0 {
		goto es
	}
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = CY
	Fn1531(m, b+7920, b+136, 73896, b+120, 1175696, 1)
	a = m.M
	L8 = m.ExcPending
	if L8 != 0 {
		goto a
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = CZ
	Oy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Oy
	goto p
h9:
	if jh == 0 {
		goto ab
	}
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = BZ
	Lc = Fn2487(m, b+520)
	a = m.M
	if Lc == 0 {
		goto ab
	}
	goto ce
ic:
	Lh = Fn2503(m, nc, 7)
	a = m.M
	bG = Lh
	goto id
ie:
	nf = nd
	goto ig
ii:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto iv
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto ij
	}
iv:
	B6 = Fn2603(m, ai)
	a = m.M
	Lm = m.ExcPending
	if Lm != 0 {
		goto a
	}
	cP = B6
	goto cf
ih:
	ji = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(ji) {
		goto iw
	}
	jj = ji
ix:
	cP = jj
	goto cf
iw:
	jj = 9221120237041090560
	goto ix
aF:
	cQ = jk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aA)) | -2251799813685248
	goto cg
ik:
	if base.F64_ge(aA, float64(0)) == 0 {
		goto iy
	}
	if base.F64_lt(aA, float64(4.294967296e+09)) != 0 {
		goto aF
	}
iy:
	B7 = Fn2603(m, aA)
	a = m.M
	Ln = m.ExcPending
	if Ln != 0 {
		goto a
	}
	cQ = B7
	goto cg
il:
	jn = 9221120237041090560
	goto im
in:
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = CG
	Fn2612(m, b+7920, b+408, 68512, 1470608)
	a = m.M
	LT = m.ExcPending
	if LT != 0 {
		goto a
	}
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = CK
	Ov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	LU = 2
	nt = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[83]))))
	dt = nt * 12
	bQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[84])))
	LV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[85])))
	if uint32(LV) <= uint32(bQ) {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[84]))) = bQ + nu
	LW = *(*int32)(unsafe.Add(a, _consts[86]))
	LX = 7
	*(*uint8)(unsafe.Add(a, uint32(LW+int32(uint32(bQ)>>4)))) = uint8(LX)
	bR = bQ
iA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.F64_convert_i32_u(bR)
	LZ = 0
	L0 = *(*int32)(unsafe.Add(a, _consts[75]))
	bS = L0 + bR
	*(*uint16)(unsafe.Add(a, uint32(bS)+2)) = uint16(LU)
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(LZ)
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = 65536
	nv = bR + 16
	nw = 2147483647
	if uint32(nv) < uint32(nw) {
		goto iB
	}
	nx = nw
iC:
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = nx
	Ow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	ac = f + base.I32_trunc_sat_f64_u(Ow)
	Ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(ac)+24)) = Ox
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(CL)
	*(*uint8)(unsafe.Add(a, uint32(ac)+17)) = uint8(i9)
	*(*float64)(unsafe.Add(a, uint32(ac)+32)) = Ov
	L2 = 2
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(L2)
	ny = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[494])))
	if ny != 0 {
		goto iD
	}
	L3 = Fn2581(m, 112152)
	a = m.M
	L4 = m.ExcPending
	if L4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = base.F64_convert_i32_u(L3)
	jx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jx
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = CO
	Fn1456(m, b+7920, b+392, 1175624, b+376)
	a = m.M
	L5 = m.ExcPending
	if L5 != 0 {
		goto a
	}
iE:
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = CU
	Fn1682(m, b+7920, b+360, b+344, b+328)
	a = m.M
	L6 = m.ExcPending
	if L6 != 0 {
		goto a
	}
	goto ch
io:
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Cs
	LE = 2
	nm = int32(*(*uint8)(unsafe.Add(a, _consts[341])))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(nm<<1)+uint32(_consts[83]))))
	ds = nm * 12
	bL = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[84])))
	LF = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[85])))
	if uint32(LF) <= uint32(bL) {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[84]))) = bL + nn
	LG = *(*int32)(unsafe.Add(a, _consts[86]))
	LH = 7
	*(*uint8)(unsafe.Add(a, uint32(LG+int32(uint32(bL)>>4)))) = uint8(LH)
	bM = bL
iG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(bM)
	LJ = 0
	LK = *(*int32)(unsafe.Add(a, _consts[75]))
	bN = LK + bM
	*(*uint16)(unsafe.Add(a, uint32(bN)+2)) = uint16(LE)
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(LJ)
	*(*int64)(unsafe.Add(a, uint32(bN)+4)) = 65536
	no = bM + 16
	np = 2147483647
	if uint32(no) < uint32(np) {
		goto iH
	}
	nq = np
iI:
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = nq
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Cu
	Os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ab = f + base.I32_trunc_sat_f64_u(Os)
	Ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = Ot
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(Cv)
	Ou = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(ab)+32)) = Ou
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(ab)+17)) = uint8(Cw)
	LL = 2
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(LL)
	nr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[497])))
	if nr != 0 {
		goto iJ
	}
	LM = Fn2581(m, 95896)
	a = m.M
	LN = m.ExcPending
	if LN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = base.F64_convert_i32_u(LM)
	jv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jv
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Cz
	Fn1456(m, b+7920, b+216, 1061648, b+200)
	a = m.M
	LO = m.ExcPending
	if LO != 0 {
		goto a
	}
iK:
	LP = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	bO = Fn2481(m, LP, 72)
	a = m.M
	LQ = m.ExcPending
	if LQ != 0 {
		goto a
	}
	bP = f + bO
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bO + 16
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = ns
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = CB
	Fn2575(m, bO, ns, b+184)
	a = m.M
	LR = m.ExcPending
	if LR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = base.F64_convert_i32_u(bO)
	jw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jw
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = CE
	Fn1136(m, b+7920, b+168, b+152)
	a = m.M
	LS = m.ExcPending
	if LS != 0 {
		goto a
	}
	goto ch
ip:
	Lw = Fn2503(m, nh, 7)
	a = m.M
	bJ = Lw
	goto iq
ir:
	nk = ni
	goto is
it:
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(nl)
	goto iu
iF:
	LI = Fn2503(m, nn, 7)
	a = m.M
	bM = LI
	goto iG
iH:
	nq = no
	goto iI
iJ:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(nr)
	goto iK
iz:
	LY = Fn2503(m, nu, 7)
	a = m.M
	bR = LY
	goto iA
iB:
	nx = nv
	goto iC
iD:
	*(*uint16)(unsafe.Add(a, uint32(ac)+6)) = uint16(ny)
	goto iE
dl:
	jB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
	*(*int64)(unsafe.Add(a, uint32(l0))) = jB
	goto dm
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, hx, b, c1, e, f, i, n, p, c, g, j, l, o, h, k int32
	var q, d, D, bx, hy, hz, hA, hB, hC, r, hD, by, hE, aX, aj, hF int32
	var E, c2, c3, hG, bz, aY, ak, hH, F, c4, c5, hI, bA, aZ, al, hJ int32
	var G, c6, c7, hK, bB, a0, am, hL, H, c8, c9, hM, bC, a1, an, hN int32
	var I, da, db, hO, bD, a2, ao, hP, J, dc, dd, hQ, bE, a3, ap, hR int32
	var K, de, df, hS, bF, a4, aq, hT, L, dg, dh, hU, bG, a5, ar, hV int32
	var N, di, dj, hW, bH, a6, as, hX, O, dk, dl, hY, bI, hZ, h0, dm int32
	var bX, dn, do, dp, h1, h2, h3, dq, bY, x, dr, h4, a7, at, h5, P int32
	var ds, dt, h6, bJ, h7, a8, au, h8, Q, du, dv, h9, bK, ia, ib, a9 int32
	var av, ic, R, dw, dx, id, bL, dy, dz, ba, aw, ie, S, dA, dB, ig int32
	var bM, bb, ax, ih, T, dC, dD, ii, bN, bZ, b0, ij, ik, il, dE, dF int32
	var im, in, dG, b1, b2, bc, dH, io, ip, dI, iq, dJ, ir, dK, dL, bO int32
	var dM, is, it, iu, iv, iw, ix, dN, iy, iz, bd, ay, iA, U, dO, dP int32
	var iB, be, iC, dQ, b3, dR, dS, ae, iD, iE, v, iF, bf, az, iG, V int32
	var dT, dU, iH, bg, iI, dV, b4, dW, dX, af, iJ, iK, iL, dY, b5, b6 int32
	var dZ, d0, iM, iN, iO, iP, iQ, d1, b7, d2, d3, d4, iR, iS, d5, iT int32
	var d6, b8, t, d7, d8, iU, iV, d9, b9, w, ea, eb, iW, bh, aA, iX int32
	var W, ec, ed, iY, bi, iZ, bj, aB, i0, X, ee, ef, i1, bk, eg, eh int32
	var i2, i3, i4, i5, i6, i7, bl, aC, i8, Y, ei, ej, i9, bP, ja, ek int32
	var jb, bm, aD, jc, Z, el, em, jd, bn, je, bo, aE, jf, aa, en, eo int32
	var jg, bQ, ep, jh, ji, eq, bR, er, es, jj, jk, et, ca, cb, eu, ev int32
	var jl, jm, jn, ew, cc, bp, ex, ey, jo, jp, cd, jq, ce, ez, eA, eB int32
	var cf, B, eC, jr, eD, js, eE, eF, jt, ju, jv, eG, jw, eH, eI, jx int32
	var jy, jz, jA, jB, jC, eJ, cg, bS, eK, eL, jD, jE, jF, jG, jH, ch int32
	var jI, eM, jJ, eN, eO, jK, jL, jM, eP, jN, eQ, eR, jO, jP, jQ, bT int32
	var jR, bU, eS, jS, jT, jU, jV, y, jW, eT, ci, eU, z, jX, bq, aF int32
	var jY, ab, eV, eW, jZ, bV, j0, eX, eY, j1, j2, eZ, cj, ck, br, e0 int32
	var j3, j4, e1, j5, e2, j6, e3, e4, ag, bs, e5, e6, j7, j8, j9, ka int32
	var kb, kc, e7, kd, ke, kf, kg, kh, ki, kj, e8, e9, kk, kl, fa, cl int32
	var cm, bt, fb, km, kn, fc, ko, fd, kp, fe, ff, ac, bu, fg, cn, kq int32
	var kr, ks, kt, ku, kv, kw, fh, kx, ky, A, bv, C, kz, fi, co, fj int32
	var aG, fk, kA, kB, fl, cp, fm, cq, fn, kC, kD, kE, fo, fp, cr, fq int32
	var fr, kF, cs, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV int32
	var s, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, ah, k6, ct, fs, k7 int64
	var k8, ft, k9, la, lb, lc, ld, cu, fu, le, lf, fv, lg, lh, li, lj int64
	var lk, cv, fw, ll, lm, fx, ln, lo, lp, lq, lr, cw, fy, ls, lt, fz int64
	var lu, lv, lw, lx, ly, cx, fA, lz, lA, fB, lB, lC, lD, lE, lF, cy int64
	var fC, lG, lH, fD, lI, lJ, lK, lL, lM, cz, fE, lN, lO, fF, lP, lQ int64
	var lR, lS, lT, cA, fG, lU, lV, fH, lW, lX, lY, lZ, l5, cB, fI, l6 int64
	var l7, fJ, l8, l9, ma, mb, mc, cC, fK, md, me, fL, mf, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, mC, mD, mE, fM, fN, mF, mG, fO, mH, mI, mJ, mK, mL int64
	var mM, mN, fP, fQ, fR, fS, fT, mO, mP, mQ, mR, mS, mT, mU, mV, mW int64
	var cD, fU, mX, mY, fV, mZ, m0, m1, m2, m3, cE, fW, m4, m5, fX, m6 int64
	var m7, m8, m9, na, cF, fY, nb, nc, fZ, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, f0, f1 int64
	var ny, nz, nA, nB, f2, f3, nC, nD, f4, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, cG, nM, nN, nO, nP, nQ, nR, nS, nT, nU, f5, f6, nV, nW, f7 int64
	var nX, nY, nZ, n0, n1, n2, n3, n4, cH, n5, n6, n7, n8, n9, oa, ob int64
	var oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH int64
	var oI, oJ, oK, oL, oM, oN, oO, f8, f9, oP, oQ, ga, oR, oS, oT, oU int64
	var oV, oW, oX, gb, gc, oY, oZ, gd, o0, o1, o2, o3, o4, ge, o5, o6 int64
	var gf, o7, o8, o9, pa, gg, gh, pb, pc, pd, pe, pf, pg, ph, pi, gi int64
	var gj, pj, pk, pl, pm, pn, po, pp, pq, gk, gl, pr, ps, gm, pt, pu int64
	var pv, pw, px, py, cI, pz, pA, pB, gn, gp, pC, pD, gq, pE, pF, pG int64
	var pH, pI, pJ, pK, gr, gs, pL, pM, gt, pN, pO, pP, pQ, pR, cJ, pS int64
	var pT, pU, cK, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int64
	var p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn int64
	var qo, ai, gu, gv, gw, qp, qq, qr, qs, qt, qu, gx, qv, qw, qx, qy int64
	var qz, qA, qB, gy, gz, ad, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int64
	var qM, qN, qO, qP, qQ, qR, qS, qT, gA, gB, gC, qU, qV, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, gD int64
	var gE, re, rf, gF, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr int64
	var rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH int64
	var rI, rJ, rK, rL, rM, rN, rO, gG, gH, rP, rQ, rR, rS, rT, rU, rV int64
	var rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int64
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int64
	var ss, gI, gJ, st, su, sv, gK int64
	var bw, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK float64
	var sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0 float64
	var s1, s2, s3, s4, s5, s6, s7, s8, s9, aH, gL, cL, gM, aI, gN, cM float64
	var gO, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to float64
	var tp, tq, tr, ts, tt, tu, tv, tw, tx, aJ, gP, cN, gQ, gR, gS, ty float64
	var tz, tA, tB, aK, gT, cO, gU, gV, gW, aL, gX, cP, gY, aM, gZ, cQ float64
	var g0, aN, g1, cR, g2, aO, g3, cS, g4, tC, tD, tE, tF, g5, tG, tH float64
	var tI, tJ, g6, tK, g7, g8, tL, tM, tN, tO, bW, g9, tP, ha, hb, tQ float64
	var tR, tS, tT, hc, tU, tV, tW, tX, hd, he, hf, hg, cT, aP, hh, cU float64
	var hi, aQ, hj, cV, hk, tY, tZ, aR, cW, aS, t0, t1, hl, hm, hn, aT float64
	var ho, cX, hp, hq, aU, hr, cY, hs, t2, t3, t4, t5, aV, ht, cZ, hu float64
	var aW, hv, c0, hw float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hE, il, in, io, iu, iw, jE, j0, j2, j3, j9, kb, kj, kl, km, kt
	_ = kv
	u = 0
	hx = m.G0
	b = hx - 4368
	m.G0 = b
	c1 = -1
	e = u
	f = u
	i = u
	n = u
	p = u
	c = u
	g = u
	j = u
	l = u
	o = u
	h = u
	k = u
	q = u
	d = u
	D = u
	bx = u
af:
	switch c1 + -1 {
	case 0:
		ag = q
		bs = D
		e5 = bx
		goto L
	case 1:
		ac = q
		bu = D
		fg = bx
		goto M
	case 2:
		bO = o
		dM = bx
		goto N
	default:
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = s
	hy = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hy != 9 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	hz = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(hz)
	kW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kX
	Fn1099(m, b+4256, b+2760)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
ah:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	r = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k5
	Fn2612(m, b+3968, b+2744, 87784, 1232072)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = ah
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = k6
	bw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	if ah != 1 {
		goto ai
	}
	if base.F64_eq(bw, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(bw, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(bw, float64(15)) != 0 {
		goto c
	}
	if base.F64_ne(bw, float64(1)) != 0 {
		goto g
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	q3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q6
	Fn837(m, b+3744, l1, b+616, b+600)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	y = base.B2i32(q7 == 1)
	if y == 0 {
		goto ak
	}
	eT = b + 4272
al:
	aU = *(*float64)(unsafe.Add(a, uint32(eT)))
	if base.F64_lt(base.F64_abs(aU), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	eU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
	z = q
an:
	if eU&4 == 0 {
		A = z
		bv = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	ra = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rb
	Fn2612(m, b+4240, b+568, 87856, 1232432)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = rd
	gD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gD
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gE
	re = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rf
	bq = b + 552
	aF = b + 536
	jY = m.G0
	ab = jY - 32
	m.G0 = ab
	gF = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	if gF != 1 {
		goto ao
	}
	rg = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	t2 = *(*float64)(unsafe.Add(a, uint32(bq)))
	t3 = *(*float64)(unsafe.Add(a, uint32(aF)))
	bV = base.B2i32(rg == 1) & base.F64_eq(t2, t3)
h:
	m.G0 = ab + 32
	if bV == 0 {
		goto ap
	}
	j0 = 0
	eX = *(*int32)(unsafe.Add(a, _consts[511]))
	eY = eX + 1
	*(*int32)(unsafe.Add(a, _consts[511])) = eY
	j1 = *(*int32)(unsafe.Add(a, _consts[512]))
	if eX < j1 {
		e2 = eY
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	j2 = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[511]))
	cj = *(*int32)(unsafe.Add(a, _consts[512]))
	if eZ <= cj {
		e0 = cj
		goto aq
	}
	ck = cj
ar:
	if ck != 0 {
		goto as
	}
	br = 8
at:
	if br < eZ {
		ck = br
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[512])) = br
	e0 = br
aq:
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[513]))
	e1 = Fn906(m, j4, e0*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[513])) = e1
	if e1 != 0 {
		goto au
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	gK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
	m.G0 = b + 4368
	return
b:
	goto av
a:
	kE = int32(m.ExcTag)
	sv = int64(m.ExcVals[0])
	m.ExcPending = 0
	if kE == 0 {
		goto aw
	}
	m.ExcPending = 1
ax:
	return
e:
	C = bv & 1
	if C == 0 {
		goto ay
	}
	fi = b + 4272
az:
	aV = *(*float64)(unsafe.Add(a, uint32(fi)))
	if base.F64_lt(base.F64_abs(aV), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	fj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
	aG = k
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	fk = fj & 64
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(fk)
	if fk == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	sl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sm
	Fn829(m, b+3600, l1, b+136)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
aC:
	if C == 0 {
		goto aD
	}
	fl = b + 4272
aE:
	aW = *(*float64)(unsafe.Add(a, uint32(fl)))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	fm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
	cq = h
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	fn = fm & 512
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(fn)
	if fn == 0 {
		goto b
	}
	sp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = sq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	sr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ss
	Fn2612(m, b+3568, b+104, 4488, 1236968)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	st = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = st
	su = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = su
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gI
	Fn789(m, b+3552, l1, b+88, b+72)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto b
M:
	if fg != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ac
	rP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = rQ
	cn = bu & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rS
	Fn2612(m, b+4192, b+264, 99032, 1232864)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = rU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rW
	Fn2612(m, b+4128, b+248, 99056, 1232936)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(cn)
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	r0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rZ
	r3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r6
	Fn2439(m, b+3648, b+232, b+216, b+200, b+184, b+168)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[511]))
	*(*int32)(unsafe.Add(a, _consts[511])) = ku + -1
	A = ac
	bv = bu
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rE
	Fn2612(m, b+4224, b+408, 68448, 1232648)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = rG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = rI
	Fn2612(m, b+4160, b+392, 87976, 1232720)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rM
	Fn370(m, b+4176, l1, b+376, b+360)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rO
	Fn2612(m, b+3664, b+344, 87936, 1232792)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = gH
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gG
	*(*int64)(unsafe.Add(a, uint32(l3))) = gH
	kj = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[511]))
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, _consts[511])) = e9
	kk = *(*int32)(unsafe.Add(a, _consts[512]))
	if e8 < kk {
		fd = e9
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	kl = 0
	fa = *(*int32)(unsafe.Add(a, _consts[511]))
	cl = *(*int32)(unsafe.Add(a, _consts[512]))
	if fa <= cl {
		fb = cl
		goto aI
	}
	cm = cl
aJ:
	if cm != 0 {
		goto aK
	}
	bt = 8
aL:
	if bt < fa {
		cm = bt
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[512])) = bt
	fb = bt
aI:
	km = 0
	kn = *(*int32)(unsafe.Add(a, _consts[513]))
	fc = Fn906(m, kn, fb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[513])) = fc
	if fc != 0 {
		goto aM
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if e5 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	e6 = bs & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(e6)
	rl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rm
	Fn2612(m, b+4224, b+456, 99008, 1232504)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(e6)
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rq
	Fn1693(m, b+3696, b+440, b+424)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[511]))
	*(*int32)(unsafe.Add(a, _consts[511])) = ka + -1
	A = ag
	bv = bs
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = q2
	Fn841(m, b+4144, b+1288, b+1272)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto b
R:
	qX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qY
	goto Q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	jQ = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	bT = Fn2481(m, jQ, 72)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	bU = eg + bT
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bT + 16
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = eS
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	qS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qT
	Fn2575(m, bT, eS, b+1352)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 1
	gA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gA
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gB
	gC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gC
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	qU = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gA
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gC
	Fn1138(m, b+4048, b+1336, b+1320, b+1304)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto R
S:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aR
	gv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = gv
	B = eB + l1
	t0 = *(*float64)(unsafe.Add(a, uint32(B)+3992))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4000)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = cW
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*float64)(unsafe.Add(a, uint32(B)+3992)) = t1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*uint8)(unsafe.Add(a, uint32(B)+4000)) = uint8(gw)
	if uint32(base.I32_wrap_i64(gw)) < 3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	jr = 0
	eD = *(*int32)(unsafe.Add(a, _consts[441]))
	if eD == jr {
		goto j
	}
	if uint32(l1) < uint32(eD) {
		goto aO
	}
	js = *(*int32)(unsafe.Add(a, _consts[442]))
	eE = int32(uint32(l1) >> 5)
	eF = js + eE&134217472 + eE&224
	qp = *(*int64)(unsafe.Add(a, uint32(eF)))
	qq = *(*int64)(unsafe.Add(a, uint32(eF)+16))
	if qp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qq^-1) == 0 {
		goto j
	}
aO:
	jt = *(*int32)(unsafe.Add(a, _consts[443]))
	ju = 1
	*(*uint8)(unsafe.Add(a, uint32(jt+int32(uint32(l1)>>9)))) = uint8(ju)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(B)+4016)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(B)+4008)) = aS
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	jv = 0
	eG = *(*int32)(unsafe.Add(a, _consts[441]))
	if eG == jv {
		goto T
	}
	if uint32(l1) < uint32(eG) {
		goto aQ
	}
	jw = *(*int32)(unsafe.Add(a, _consts[442]))
	eH = int32(uint32(l1) >> 5)
	eI = jw + eH&134217472 + eH&224
	qr = *(*int64)(unsafe.Add(a, uint32(eI)))
	qs = *(*int64)(unsafe.Add(a, uint32(eI)+16))
	if qr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qs^-1) == 0 {
		goto T
	}
aQ:
	jx = *(*int32)(unsafe.Add(a, _consts[443]))
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(jx+int32(uint32(l1)>>9)))) = uint8(jy)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = aS
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qu
	jz = Fn2487(m, b+1064)
	a = m.M
	if jz == 0 {
		goto f
	}
aS:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	if 1 < uint64(gx+-1) {
		goto aT
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[390])))
	hn = float64(0)
	if base.F64_gt(hm, hn)|base.F64_lt(hm, hn) == 1 {
		goto f
	}
U:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = 4611686018427387904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qy
	Fn2612(m, b+4192, b+1032, 88008, 1240856)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	if qz != 1 {
		goto aU
	}
	eJ = b + 4192
aV:
	aT = *(*float64)(unsafe.Add(a, uint32(eJ)))
	if base.F64_lt(base.F64_abs(aT), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	bS = i
	eK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = 2
	eL = eK & 8772
	if eL != 0 {
		goto aY
	}
	hq = float64(0)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = hq
	if eL == 0 {
		goto a0
	}
	gy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = gy
	gz = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = gy
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	jD = *(*int32)(unsafe.Add(a, _consts[514]))
	jE = Fn2579(m, jD+613, l1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ad
	qC = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	qE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qJ
	Fn840(m, b+4224, b+1000, l1, b+984, b+968, b+952, b+936, b+920)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	ch = bS
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(B)+4000)) = uint8(eC)
	*(*float64)(unsafe.Add(a, uint32(B)+3992)) = t0
	if uint32(eC&255) < 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	jI = 0
	eM = *(*int32)(unsafe.Add(a, _consts[441]))
	if eM == jI {
		goto k
	}
	if uint32(l1) < uint32(eM) {
		goto a2
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[442]))
	eN = int32(uint32(l1) >> 5)
	eO = jJ + eN&134217472 + eN&224
	qO = *(*int64)(unsafe.Add(a, uint32(eO)))
	qP = *(*int64)(unsafe.Add(a, uint32(eO)+16))
	if qO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qP^-1) == 0 {
		goto k
	}
a2:
	jK = *(*int32)(unsafe.Add(a, _consts[443]))
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(jK+int32(uint32(l1)>>9)))) = uint8(jL)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(B)+4016)) = uint8(cf)
	*(*float64)(unsafe.Add(a, uint32(B)+4008)) = cW
	if uint32(cf&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	jM = 0
	eP = *(*int32)(unsafe.Add(a, _consts[441]))
	if eP == jM {
		goto V
	}
	if uint32(l1) < uint32(eP) {
		goto a3
	}
	jN = *(*int32)(unsafe.Add(a, _consts[442]))
	eQ = int32(uint32(l1) >> 5)
	eR = jN + eQ&134217472 + eQ&224
	qQ = *(*int64)(unsafe.Add(a, uint32(eR)))
	qR = *(*int64)(unsafe.Add(a, uint32(eR)+16))
	if qQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qR^-1) == 0 {
		goto V
	}
a3:
	jO = *(*int32)(unsafe.Add(a, _consts[443]))
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jO+int32(uint32(l1)>>9)))) = uint8(jP)
V:
	goto b
W:
	ez = ce + l1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+4016)))
	tY = *(*float64)(unsafe.Add(a, uint32(ez)+4008))
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	eB = ce
	ai = qo
	aR = base.F64_convert_i32_u(l1)
	cf = eA
	cW = tY
	gu = base.I64_extend_i32_u(eA) & 255
	aS = tZ
	goto S
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qn
	Fn837(m, b+2800, l1, b+648, b+632)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto b
X:
	aQ = *(*float64)(unsafe.Add(a, uint32(ew)))
	if base.F64_lt(base.F64_abs(aQ), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	bp = f
	ex = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	ey = ex & 512
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(ey)
	if ey == 0 {
		cd = bp
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	qc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = qd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	qe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qf
	Fn2612(m, b+4192, b+696, 4488, 1243448)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qj
	Fn789(m, b+2816, l1, b+680, b+664)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	cd = bp
	goto l
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qb
	Fn1001(m, b+2832, b+712)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	ew = b + 2832
	goto X
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pY
	Fn837(m, b+2880, l1, b+840, b+824)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if pZ != 1 {
		goto a8
	}
	et = b + 4272
a9:
	aP = *(*float64)(unsafe.Add(a, uint32(et)))
	if base.F64_lt(base.F64_abs(aP), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	cb = e
	eu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	ev = eu & 512
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(ev)
	if ev == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = p3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	p4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p5
	Fn2612(m, b+4192, b+792, 4488, 1243376)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	p6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p9
	Fn789(m, b+2848, l1, b+776, b+760)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pq
	Fn2612(m, b+4240, b+1224, 87936, 1240712)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	gk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gk
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gl
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ps
	bl = b + 1208
	aC = b + 1192
	i8 = m.G0
	Y = i8 - 32
	m.G0 = Y
	gm = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if gm != 1 {
		goto bd
	}
	pt = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	tL = *(*float64)(unsafe.Add(a, uint32(bl)))
	tM = *(*float64)(unsafe.Add(a, uint32(aC)))
	bP = base.B2i32(pt == 1) & base.F64_eq(tL, tM)
m:
	m.G0 = Y + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = 2
	if bP != 0 {
		goto be
	}
	bW = float64(1)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = bW
	g9 = float64(0)
	if base.F64_gt(bW, g9)|base.F64_lt(bW, g9) != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = base.F64_convert_i32_u(l1)
	ja = *(*int32)(unsafe.Add(a, _consts[75]))
	ek = ja + l1
	py = int64(*(*uint8)(unsafe.Add(a, uint32(ek)+4000)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = py
	tP = *(*float64)(unsafe.Add(a, uint32(ek)+3992))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = tP
bg:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = cI
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = pz
	if 1 < uint64(cI+-1) {
		goto bh
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	hb = float64(0)
	if base.F64_gt(ha, hb)|base.F64_lt(ha, hb) != 1 {
		goto n
	}
	goto b
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oD
	Fn837(m, b+3152, l1, b+1736, b+1720)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	d5 = base.B2i32(oE == 1)
	if d5 == 0 {
		goto bj
	}
	d6 = b + 4272
bk:
	aN = *(*float64)(unsafe.Add(a, uint32(d6)))
	if base.F64_lt(base.F64_abs(aN), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	t = p
	d7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	d8 = d7 & 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(d8)
	if d8 == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oK
	Fn839(m, b+3120, l1, b+1688, b+1672)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
bn:
	if d5 == 0 {
		goto bo
	}
	d9 = b + 4272
bp:
	aO = *(*float64)(unsafe.Add(a, uint32(d9)))
	if base.F64_lt(base.F64_abs(aO), float64(9.223372036854776e+18)) == 0 {
		goto bq
	}
	w = n
	ea = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	eb = ea & 64
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(eb)
	if eb == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oO
	Fn2612(m, b+4224, b+1640, 87936, 1239776)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	f8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f8
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f9
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oQ
	bh = b + 1624
	aA = b + 1608
	iX = m.G0
	W = iX - 32
	m.G0 = W
	ga = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	if ga != 1 {
		goto bs
	}
	oR = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	tC = *(*float64)(unsafe.Add(a, uint32(bh)))
	tD = *(*float64)(unsafe.Add(a, uint32(aA)))
	bi = base.B2i32(oR == 1) & base.F64_eq(tC, tD)
o:
	m.G0 = W + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = 2
	if bi != 0 {
		goto bt
	}
	g5 = float64(1)
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = g5
	if bi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oX
	Fn2612(m, b+4160, b+1592, 94056, 1239848)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	gb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gb
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gc
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oZ
	bj = b + 1576
	aB = b + 1560
	i0 = m.G0
	X = i0 - 32
	m.G0 = X
	gd = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if gd != 1 {
		goto bv
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	tG = *(*float64)(unsafe.Add(a, uint32(bj)))
	tH = *(*float64)(unsafe.Add(a, uint32(aB)))
	bk = base.B2i32(o0 == 1) & base.F64_eq(tG, tH)
p:
	m.G0 = X + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = 2
	if bk != 0 {
		goto bw
	}
	g6 = float64(1)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = g6
	if bk != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, _consts[75]))
	eh = eg + l1
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(eh)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ge
	tK = *(*float64)(unsafe.Add(a, uint32(eh)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = tK
	if ge != 6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = o6
	Fn1507(m, b+3056, b+1464)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(gf+-1) {
		goto bz
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	g8 = float64(0)
	if base.F64_gt(g7, g8)|base.F64_lt(g7, g8) == 1 {
		goto Y
	}
	goto i
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = os
	Fn837(m, b+3200, l1, b+1848, b+1832)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if ot != 1 {
		goto bB
	}
	d1 = b + 4272
bC:
	aM = *(*float64)(unsafe.Add(a, uint32(d1)))
	if base.F64_lt(base.F64_abs(aM), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	d2 = c
	d3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	d4 = d3 & 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(d4)
	if d4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ow = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oz
	Fn838(m, b+3168, l1, b+1800, b+1784)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto b
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ol = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = oo
	Fn837(m, b+3216, l1, b+1912, b+1896)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	nR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nU
	Fn837(m, b+3312, l1, b+2120, b+2104)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	f5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = f5
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f6
	nV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nW
	bf = b + 2088
	az = b + 2072
	iG = m.G0
	V = iG - 32
	m.G0 = V
	f7 = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if f7 != 1 {
		goto bG
	}
	nX = *(*int64)(unsafe.Add(a, uint32(az)+8))
	ty = *(*float64)(unsafe.Add(a, uint32(bf)))
	tz = *(*float64)(unsafe.Add(a, uint32(az)))
	bg = base.B2i32(nX == 1) & base.F64_eq(ty, tz)
q:
	m.G0 = V + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_s(bg)
	if bg == 0 {
		af = j
		goto bH
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if n2 != 1 {
		goto bI
	}
	dV = b + 4272
bJ:
	aK = *(*float64)(unsafe.Add(a, uint32(dV)))
	if base.F64_lt(base.F64_abs(aK), float64(9.223372036854776e+18)) == 0 {
		goto bK
	}
	dW = j
	dX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(dX & 4)
	af = dW
bH:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = cH
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = n5
	if 1 < uint64(cH+-1) {
		goto bM
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	gW = float64(0)
	if base.F64_gt(gV, gW)|base.F64_lt(gV, gW) == 1 {
		goto Z
	}
r:
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if oa != 1 {
		goto bN
	}
	dY = b + 4272
bO:
	aL = *(*float64)(unsafe.Add(a, uint32(dY)))
	if base.F64_lt(base.F64_abs(aL), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	b6 = g
	dZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	d0 = dZ & 512
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(d0)
	if d0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	od = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = oe
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	of = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = og
	Fn2612(m, b+4192, b+1992, 4488, 1238984)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ok
	Fn789(m, b+3232, l1, b+1976, b+1960)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto b
bR:
	f2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = f2
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f3
	nC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = nD
	bd = b + 2264
	ay = b + 2248
	iA = m.G0
	U = iA - 32
	m.G0 = U
	f4 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if f4 != 1 {
		goto bS
	}
	nE = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	tu = *(*float64)(unsafe.Add(a, uint32(bd)))
	tv = *(*float64)(unsafe.Add(a, uint32(ay)))
	be = base.B2i32(nE == 1) & base.F64_eq(tu, tv)
s:
	m.G0 = U + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_s(be)
	if be == 0 {
		ae = l
		goto bT
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if nJ != 1 {
		goto bU
	}
	dQ = b + 4272
bV:
	aJ = *(*float64)(unsafe.Add(a, uint32(dQ)))
	if base.F64_lt(base.F64_abs(aJ), float64(9.223372036854776e+18)) == 0 {
		goto bW
	}
	dR = l
	dS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(dS & 4)
	ae = dR
bT:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = cG
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = nM
	if 1 < uint64(cG+-1) {
		goto bY
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	gS = float64(0)
	if base.F64_gt(gR, gS)|base.F64_lt(gR, gS) == 1 {
		goto aa
	}
	v = ae
	goto d
N:
	if dM != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	is = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(is)
	no = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nr
	Fn827(m, b+3408, b, b+2328, b+2312)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[511]))
	*(*int32)(unsafe.Add(a, _consts[511])) = iv + -1
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	hB = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(hB)
	kY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kZ
	Fn2612(m, b+3984, b+2776, 32800, 1232000)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = k1
	goto ah
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mx
	Fn837(m, b+3536, l1, b+2696, b+2680)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if my != 1 {
		goto b1
	}
	dq = b + 4272
b2:
	aI = *(*float64)(unsafe.Add(a, uint32(dq)))
	if base.F64_lt(base.F64_abs(aI), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	x = o
	dr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
b4:
	if dr&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = mC
	Fn2612(m, b+4240, b+2648, 87960, 1237040)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mE
	fM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = fM
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fN
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = mG
	a7 = b + 2632
	at = b + 2616
	h5 = m.G0
	P = h5 - 32
	m.G0 = P
	fO = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if fO != 1 {
		goto b5
	}
	mH = *(*int64)(unsafe.Add(a, uint32(at)+8))
	ta = *(*float64)(unsafe.Add(a, uint32(a7)))
	tb = *(*float64)(unsafe.Add(a, uint32(at)))
	bJ = base.B2i32(mH == 1) & base.F64_eq(ta, tb)
t:
	m.G0 = P + 32
	if bJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = mN
	Fn2612(m, b+3488, b+2600, 87840, 1237112)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = fQ
	fR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = fR
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fP
	a8 = b + 2584
	au = b + 2568
	h8 = m.G0
	Q = h8 - 32
	m.G0 = Q
	fT = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if fT != 1 {
		goto b6
	}
	mO = *(*int64)(unsafe.Add(a, uint32(au)+8))
	te = *(*float64)(unsafe.Add(a, uint32(a8)))
	tf = *(*float64)(unsafe.Add(a, uint32(au)))
	bK = base.B2i32(mO == 1) & base.F64_eq(te, tf)
u:
	m.G0 = Q + 32
	if bK != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mU
	Fn2612(m, b+4224, b+2552, 87840, 1237184)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mW
	Fn2612(m, b+4192, b+2536, 87784, 1237256)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cD
	fU = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cD
	a9 = b + 2520
	av = b + 2504
	ic = m.G0
	R = ic - 32
	m.G0 = R
	fV = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if fV != cD {
		goto b7
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(av)+8))
	ti = *(*float64)(unsafe.Add(a, uint32(a9)))
	tj = *(*float64)(unsafe.Add(a, uint32(av)))
	bL = base.B2i32(mZ == 1) & base.F64_eq(ti, tj)
v:
	m.G0 = R + 32
	dy = 1237400
	dz = 1237328
	if bL != 0 {
		bZ = dz
		b0 = dy
		goto ac
	}
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cE
	fW = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cE
	ba = b + 2488
	aw = b + 2472
	ie = m.G0
	S = ie - 32
	m.G0 = S
	fX = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if fX != cE {
		goto b8
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	tm = *(*float64)(unsafe.Add(a, uint32(ba)))
	tn = *(*float64)(unsafe.Add(a, uint32(aw)))
	bM = base.B2i32(m6 == 1) & base.F64_eq(tm, tn)
w:
	m.G0 = S + 32
	if bM != 0 {
		bZ = dz
		b0 = dy
		goto ac
	}
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cF
	fY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cF
	bb = b + 2456
	ax = b + 2440
	ih = m.G0
	T = ih - 32
	m.G0 = T
	fZ = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if fZ != cF {
		goto b9
	}
	nd = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	tq = *(*float64)(unsafe.Add(a, uint32(bb)))
	tr = *(*float64)(unsafe.Add(a, uint32(ax)))
	bN = base.B2i32(nd == 1) & base.F64_eq(tq, tr)
x:
	m.G0 = T + 32
	if bN == 0 {
		goto ab
	}
	bZ = 1237472
	b0 = 1237544
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ni = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = nj
	Fn2612(m, b+4160, b+2424, 87840, bZ)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nl
	Fn2612(m, b+4144, b+2408, 87856, b0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = nn
ab:
	il = 0
	dE = *(*int32)(unsafe.Add(a, _consts[511]))
	dF = dE + 1
	*(*int32)(unsafe.Add(a, _consts[511])) = dF
	im = *(*int32)(unsafe.Add(a, _consts[512]))
	if dE < im {
		dJ = dF
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	in = 0
	dG = *(*int32)(unsafe.Add(a, _consts[511]))
	b1 = *(*int32)(unsafe.Add(a, _consts[512]))
	if dG <= b1 {
		dH = b1
		goto ca
	}
	b2 = b1
cb:
	if b2 != 0 {
		goto cc
	}
	bc = 8
cd:
	if bc < dG {
		b2 = bc
		goto cb
	}
	*(*int32)(unsafe.Add(a, _consts[512])) = bc
	dH = bc
ca:
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[513]))
	dI = Fn906(m, ip, dH*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[513])) = dI
	if dI != 0 {
		goto ce
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mo
	Fn837(m, b+3792, l1, b+56, b+40)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if mp != 1 {
		goto cf
	}
	dm = b + 4272
cg:
	aH = *(*float64)(unsafe.Add(a, uint32(dm)))
	if base.F64_lt(base.F64_abs(aH), float64(9.223372036854776e+18)) == 0 {
		goto ch
	}
	dn = d
	do = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 1
	dp = do & 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = base.F64_convert_i32_u(dp)
	if dp == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ms = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mt
	Fn828(m, b+3760, l1, float64(5), b+8)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto b
g:
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ct
	fs = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ct
	aX = b + 2728
	aj = b + 2712
	hF = m.G0
	E = hF - 32
	m.G0 = E
	ft = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if ft != ct {
		goto cj
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	sw = *(*float64)(unsafe.Add(a, uint32(aX)))
	sx = *(*float64)(unsafe.Add(a, uint32(aj)))
	bz = base.B2i32(k9 == 1) & base.F64_eq(sw, sx)
y:
	m.G0 = E + 32
	if bz != 0 {
		goto b0
	}
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cu
	fu = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cu
	aY = b + 2296
	ak = b + 2280
	hH = m.G0
	F = hH - 32
	m.G0 = F
	fv = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if fv != cu {
		goto ck
	}
	lg = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	sA = *(*float64)(unsafe.Add(a, uint32(aY)))
	sB = *(*float64)(unsafe.Add(a, uint32(ak)))
	bA = base.B2i32(lg == 1) & base.F64_eq(sA, sB)
z:
	m.G0 = F + 32
	if bA != 0 {
		goto bR
	}
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cv
	fw = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cv
	aZ = b + 2184
	al = b + 2168
	hJ = m.G0
	G = hJ - 32
	m.G0 = G
	fx = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if fx != cv {
		goto cl
	}
	ln = *(*int64)(unsafe.Add(a, uint32(al)+8))
	sE = *(*float64)(unsafe.Add(a, uint32(aZ)))
	sF = *(*float64)(unsafe.Add(a, uint32(al)))
	bB = base.B2i32(ln == 1) & base.F64_eq(sE, sF)
A:
	m.G0 = G + 32
	if bB != 0 {
		v = l
		goto d
	}
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cw
	fy = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cw
	a0 = b + 2152
	am = b + 2136
	hL = m.G0
	H = hL - 32
	m.G0 = H
	fz = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if fz != cw {
		goto cm
	}
	lu = *(*int64)(unsafe.Add(a, uint32(am)+8))
	sI = *(*float64)(unsafe.Add(a, uint32(a0)))
	sJ = *(*float64)(unsafe.Add(a, uint32(am)))
	bC = base.B2i32(lu == 1) & base.F64_eq(sI, sJ)
B:
	m.G0 = H + 32
	if bC != 0 {
		v = l
		goto d
	}
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cx
	fA = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cx
	a1 = b + 1944
	an = b + 1928
	hN = m.G0
	I = hN - 32
	m.G0 = I
	fB = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if fB != cx {
		goto cn
	}
	lB = *(*int64)(unsafe.Add(a, uint32(an)+8))
	sM = *(*float64)(unsafe.Add(a, uint32(a1)))
	sN = *(*float64)(unsafe.Add(a, uint32(an)))
	bD = base.B2i32(lB == 1) & base.F64_eq(sM, sN)
C:
	m.G0 = I + 32
	if bD != 0 {
		goto bF
	}
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cy
	fC = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cy
	a2 = b + 1880
	ao = b + 1864
	hP = m.G0
	J = hP - 32
	m.G0 = J
	fD = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if fD != cy {
		goto co
	}
	lI = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	sQ = *(*float64)(unsafe.Add(a, uint32(a2)))
	sR = *(*float64)(unsafe.Add(a, uint32(ao)))
	bE = base.B2i32(lI == 1) & base.F64_eq(sQ, sR)
D:
	m.G0 = J + 32
	if bE != 0 {
		goto bA
	}
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cz
	fE = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cz
	a3 = b + 1768
	ap = b + 1752
	hR = m.G0
	K = hR - 32
	m.G0 = K
	fF = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if fF != cz {
		goto cp
	}
	lP = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	sU = *(*float64)(unsafe.Add(a, uint32(a3)))
	sV = *(*float64)(unsafe.Add(a, uint32(ap)))
	bF = base.B2i32(lP == 1) & base.F64_eq(sU, sV)
E:
	m.G0 = K + 32
	if bF != 0 {
		goto bi
	}
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cA
	fG = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cA
	a4 = b + 1256
	aq = b + 1240
	hT = m.G0
	L = hT - 32
	m.G0 = L
	fH = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if fH != cA {
		goto cq
	}
	lW = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	sY = *(*float64)(unsafe.Add(a, uint32(a4)))
	sZ = *(*float64)(unsafe.Add(a, uint32(aq)))
	bG = base.B2i32(lW == 1) & base.F64_eq(sY, sZ)
F:
	m.G0 = L + 32
	if bG != 0 {
		goto bc
	}
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cB
	fI = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	a5 = b + 872
	ar = b + 856
	hV = m.G0
	N = hV - 32
	m.G0 = N
	fJ = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if fJ != cB {
		goto cr
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	s2 = *(*float64)(unsafe.Add(a, uint32(a5)))
	s3 = *(*float64)(unsafe.Add(a, uint32(ar)))
	bH = base.B2i32(l8 == 1) & base.F64_eq(s2, s3)
G:
	m.G0 = N + 32
	if bH != 0 {
		goto a7
	}
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cC
	fK = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	a6 = b + 744
	as = b + 728
	hX = m.G0
	O = hX - 32
	m.G0 = O
	fL = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if fL != cC {
		goto cs
	}
	mf = *(*int64)(unsafe.Add(a, uint32(as)+8))
	s6 = *(*float64)(unsafe.Add(a, uint32(a6)))
	s7 = *(*float64)(unsafe.Add(a, uint32(as)))
	bI = base.B2i32(mf == 1) & base.F64_eq(s6, s7)
H:
	m.G0 = O + 32
	if bI == 0 {
		cd = f
		goto l
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if mk != 1 {
		goto a6
	}
	ew = b + 4272
	goto X
ai:
	by = base.I32_trunc_sat_f64_u(bw)
	hE = base.B2i32(base.I32_wrap_i64(ah) != 1)
	if base.I32_wrap_i64(ah) != 1 {
		goto ct
	}
	if by == 0 {
		goto c
	}
ct:
	if base.I32_wrap_i64(ah) != 1 {
		goto cu
	}
	if by == 11 {
		goto c
	}
cu:
	if base.I32_wrap_i64(ah) != 1 {
		goto cv
	}
	if by == 15 {
		goto c
	}
cv:
	if base.I32_wrap_i64(ah) != 1 {
		goto g
	}
	if by == 1 {
		goto aj
	}
	goto g
cj:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c3 = base.I32_wrap_i64(ft)
	if c3&-129 != 67 {
		goto cw
	}
	if c2&-129 == 67 {
		la = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = la
		lb = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = lb
		lc = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(E))) = lc
		ld = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = ld
		hG = Fn2594(m, E+16, E)
		a = m.M
		bz = hG
		goto y
	}
cw:
	if c3 != c2 {
		bz = 0
		goto y
	}
	sy = *(*float64)(unsafe.Add(a, uint32(aX)))
	sz = *(*float64)(unsafe.Add(a, uint32(aj)))
	bz = base.B2i32(base.I32_trunc_sat_f64_u(sy) == base.I32_trunc_sat_f64_u(sz))
	goto y
ck:
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c5 = base.I32_wrap_i64(fv)
	if c5&-129 != 67 {
		goto cx
	}
	if c4&-129 == 67 {
		lh = *(*int64)(unsafe.Add(a, uint32(aY)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = lh
		li = *(*int64)(unsafe.Add(a, uint32(aY)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = li
		lj = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(F))) = lj
		lk = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = lk
		hI = Fn2594(m, F+16, F)
		a = m.M
		bA = hI
		goto z
	}
cx:
	if c5 != c4 {
		bA = 0
		goto z
	}
	sC = *(*float64)(unsafe.Add(a, uint32(aY)))
	sD = *(*float64)(unsafe.Add(a, uint32(ak)))
	bA = base.B2i32(base.I32_trunc_sat_f64_u(sC) == base.I32_trunc_sat_f64_u(sD))
	goto z
cl:
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	c7 = base.I32_wrap_i64(fx)
	if c7&-129 != 67 {
		goto cy
	}
	if c6&-129 == 67 {
		lo = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = lo
		lp = *(*int64)(unsafe.Add(a, uint32(aZ)))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = lp
		lq = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(G))) = lq
		lr = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = lr
		hK = Fn2594(m, G+16, G)
		a = m.M
		bB = hK
		goto A
	}
cy:
	if c7 != c6 {
		bB = 0
		goto A
	}
	sG = *(*float64)(unsafe.Add(a, uint32(aZ)))
	sH = *(*float64)(unsafe.Add(a, uint32(al)))
	bB = base.B2i32(base.I32_trunc_sat_f64_u(sG) == base.I32_trunc_sat_f64_u(sH))
	goto A
cm:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	c9 = base.I32_wrap_i64(fz)
	if c9&-129 != 67 {
		goto cz
	}
	if c8&-129 == 67 {
		lv = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = lv
		lw = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = lw
		lx = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(H))) = lx
		ly = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = ly
		hM = Fn2594(m, H+16, H)
		a = m.M
		bC = hM
		goto B
	}
cz:
	if c9 != c8 {
		bC = 0
		goto B
	}
	sK = *(*float64)(unsafe.Add(a, uint32(a0)))
	sL = *(*float64)(unsafe.Add(a, uint32(am)))
	bC = base.B2i32(base.I32_trunc_sat_f64_u(sK) == base.I32_trunc_sat_f64_u(sL))
	goto B
cn:
	da = *(*int32)(unsafe.Add(a, uint32(an)+8))
	db = base.I32_wrap_i64(fB)
	if db&-129 != 67 {
		goto cA
	}
	if da&-129 == 67 {
		lC = *(*int64)(unsafe.Add(a, uint32(a1)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = lC
		lD = *(*int64)(unsafe.Add(a, uint32(a1)))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = lD
		lE = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(I))) = lE
		lF = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = lF
		hO = Fn2594(m, I+16, I)
		a = m.M
		bD = hO
		goto C
	}
cA:
	if db != da {
		bD = 0
		goto C
	}
	sO = *(*float64)(unsafe.Add(a, uint32(a1)))
	sP = *(*float64)(unsafe.Add(a, uint32(an)))
	bD = base.B2i32(base.I32_trunc_sat_f64_u(sO) == base.I32_trunc_sat_f64_u(sP))
	goto C
co:
	dc = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dd = base.I32_wrap_i64(fD)
	if dd&-129 != 67 {
		goto cB
	}
	if dc&-129 == 67 {
		lJ = *(*int64)(unsafe.Add(a, uint32(a2)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = lJ
		lK = *(*int64)(unsafe.Add(a, uint32(a2)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = lK
		lL = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(J))) = lL
		lM = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = lM
		hQ = Fn2594(m, J+16, J)
		a = m.M
		bE = hQ
		goto D
	}
cB:
	if dd != dc {
		bE = 0
		goto D
	}
	sS = *(*float64)(unsafe.Add(a, uint32(a2)))
	sT = *(*float64)(unsafe.Add(a, uint32(ao)))
	bE = base.B2i32(base.I32_trunc_sat_f64_u(sS) == base.I32_trunc_sat_f64_u(sT))
	goto D
cp:
	de = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	df = base.I32_wrap_i64(fF)
	if df&-129 != 67 {
		goto cC
	}
	if de&-129 == 67 {
		lQ = *(*int64)(unsafe.Add(a, uint32(a3)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = lQ
		lR = *(*int64)(unsafe.Add(a, uint32(a3)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = lR
		lS = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(K))) = lS
		lT = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = lT
		hS = Fn2594(m, K+16, K)
		a = m.M
		bF = hS
		goto E
	}
cC:
	if df != de {
		bF = 0
		goto E
	}
	sW = *(*float64)(unsafe.Add(a, uint32(a3)))
	sX = *(*float64)(unsafe.Add(a, uint32(ap)))
	bF = base.B2i32(base.I32_trunc_sat_f64_u(sW) == base.I32_trunc_sat_f64_u(sX))
	goto E
cq:
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dh = base.I32_wrap_i64(fH)
	if dh&-129 != 67 {
		goto cD
	}
	if dg&-129 == 67 {
		lX = *(*int64)(unsafe.Add(a, uint32(a4)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = lX
		lY = *(*int64)(unsafe.Add(a, uint32(a4)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = lY
		lZ = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(L))) = lZ
		l5 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = l5
		hU = Fn2594(m, L+16, L)
		a = m.M
		bG = hU
		goto F
	}
cD:
	if dh != dg {
		bG = 0
		goto F
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(a4)))
	s1 = *(*float64)(unsafe.Add(a, uint32(aq)))
	bG = base.B2i32(base.I32_trunc_sat_f64_u(s0) == base.I32_trunc_sat_f64_u(s1))
	goto F
cr:
	di = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dj = base.I32_wrap_i64(fJ)
	if dj&-129 != 67 {
		goto cE
	}
	if di&-129 == 67 {
		l9 = *(*int64)(unsafe.Add(a, uint32(a5)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = l9
		ma = *(*int64)(unsafe.Add(a, uint32(a5)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = ma
		mb = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(N))) = mb
		mc = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = mc
		hW = Fn2594(m, N+16, N)
		a = m.M
		bH = hW
		goto G
	}
cE:
	if dj != di {
		bH = 0
		goto G
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(a5)))
	s5 = *(*float64)(unsafe.Add(a, uint32(ar)))
	bH = base.B2i32(base.I32_trunc_sat_f64_u(s4) == base.I32_trunc_sat_f64_u(s5))
	goto G
cs:
	dk = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dl = base.I32_wrap_i64(fL)
	if dl&-129 != 67 {
		goto cF
	}
	if dk&-129 == 67 {
		mg = *(*int64)(unsafe.Add(a, uint32(a6)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = mg
		mh = *(*int64)(unsafe.Add(a, uint32(a6)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = mh
		mi = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(O))) = mi
		mj = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = mj
		hY = Fn2594(m, O+16, O)
		a = m.M
		bI = hY
		goto H
	}
cF:
	if dl != dk {
		bI = 0
		goto H
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(a6)))
	s9 = *(*float64)(unsafe.Add(a, uint32(as)))
	bI = base.B2i32(base.I32_trunc_sat_f64_u(s8) == base.I32_trunc_sat_f64_u(s9))
	goto H
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mr
	Fn1001(m, b+3776, b+24)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dm = b + 3776
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aH)&9223372036854775807 {
		bX = 0
		goto cG
	}
	gL = float64(4.294967296e+09)
	cL = base.F64_copysign(base.F64_sub(aH, base.F64_mul(base.F64_trunc(base.F64_mul(aH, float64(2.3283064365386963e-10))), gL)), aH)
	if base.F64_lt(cL, float64(0)) != 0 {
		goto cH
	}
	gM = cL
cI:
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gM))
cG:
	dn = bX
	do = bX
	goto ci
cH:
	gM = base.F64_add(cL, gL)
	goto cI
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mA
	Fn1001(m, b+3520, b+2664)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dq = b + 3520
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aI)&9223372036854775807 {
		bY = 0
		goto cJ
	}
	gN = float64(4.294967296e+09)
	cM = base.F64_copysign(base.F64_sub(aI, base.F64_mul(base.F64_trunc(base.F64_mul(aI, float64(2.3283064365386963e-10))), gN)), aI)
	if base.F64_lt(cM, float64(0)) != 0 {
		goto cK
	}
	gO = cM
cL:
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gO))
cJ:
	x = bY
	dr = bY
	goto b4
cK:
	gO = base.F64_add(cM, gN)
	goto cL
b5:
	ds = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dt = base.I32_wrap_i64(fO)
	if dt&-129 != 67 {
		goto cM
	}
	if ds&-129 == 67 {
		mI = *(*int64)(unsafe.Add(a, uint32(a7)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = mI
		mJ = *(*int64)(unsafe.Add(a, uint32(a7)))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = mJ
		mK = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(P))) = mK
		mL = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = mL
		h6 = Fn2594(m, P+16, P)
		a = m.M
		bJ = h6
		goto t
	}
cM:
	if dt != ds {
		bJ = 0
		goto t
	}
	tc = *(*float64)(unsafe.Add(a, uint32(a7)))
	td = *(*float64)(unsafe.Add(a, uint32(at)))
	bJ = base.B2i32(base.I32_trunc_sat_f64_u(tc) == base.I32_trunc_sat_f64_u(td))
	goto t
b6:
	du = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dv = base.I32_wrap_i64(fT)
	if dv&-129 != 67 {
		goto cN
	}
	if du&-129 == 67 {
		mP = *(*int64)(unsafe.Add(a, uint32(a8)+8))
		*(*int64)(unsafe.Add(a, uint32(Q)+24)) = mP
		mQ = *(*int64)(unsafe.Add(a, uint32(a8)))
		*(*int64)(unsafe.Add(a, uint32(Q)+16)) = mQ
		mR = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(Q))) = mR
		mS = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = mS
		h9 = Fn2594(m, Q+16, Q)
		a = m.M
		bK = h9
		goto u
	}
cN:
	if dv != du {
		bK = 0
		goto u
	}
	tg = *(*float64)(unsafe.Add(a, uint32(a8)))
	th = *(*float64)(unsafe.Add(a, uint32(au)))
	bK = base.B2i32(base.I32_trunc_sat_f64_u(tg) == base.I32_trunc_sat_f64_u(th))
	goto u
b7:
	dw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dx = base.I32_wrap_i64(fV)
	if dx&-129 != 67 {
		goto cO
	}
	if dw&-129 == 67 {
		m0 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(R)+24)) = m0
		m1 = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(R)+16)) = m1
		m2 = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(R))) = m2
		m3 = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = m3
		id = Fn2594(m, R+16, R)
		a = m.M
		bL = id
		goto v
	}
cO:
	if dx != dw {
		bL = 0
		goto v
	}
	tk = *(*float64)(unsafe.Add(a, uint32(a9)))
	tl = *(*float64)(unsafe.Add(a, uint32(av)))
	bL = base.B2i32(base.I32_trunc_sat_f64_u(tk) == base.I32_trunc_sat_f64_u(tl))
	goto v
b8:
	dA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dB = base.I32_wrap_i64(fX)
	if dB&-129 != 67 {
		goto cP
	}
	if dA&-129 == 67 {
		m7 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
		*(*int64)(unsafe.Add(a, uint32(S)+24)) = m7
		m8 = *(*int64)(unsafe.Add(a, uint32(ba)))
		*(*int64)(unsafe.Add(a, uint32(S)+16)) = m8
		m9 = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(S))) = m9
		na = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = na
		ig = Fn2594(m, S+16, S)
		a = m.M
		bM = ig
		goto w
	}
cP:
	if dB != dA {
		bM = 0
		goto w
	}
	to = *(*float64)(unsafe.Add(a, uint32(ba)))
	tp = *(*float64)(unsafe.Add(a, uint32(aw)))
	bM = base.B2i32(base.I32_trunc_sat_f64_u(to) == base.I32_trunc_sat_f64_u(tp))
	goto w
b9:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dD = base.I32_wrap_i64(fZ)
	if dD&-129 != 67 {
		goto cQ
	}
	if dC&-129 == 67 {
		ne = *(*int64)(unsafe.Add(a, uint32(bb)+8))
		*(*int64)(unsafe.Add(a, uint32(T)+24)) = ne
		nf = *(*int64)(unsafe.Add(a, uint32(bb)))
		*(*int64)(unsafe.Add(a, uint32(T)+16)) = nf
		ng = *(*int64)(unsafe.Add(a, uint32(ax)))
		*(*int64)(unsafe.Add(a, uint32(T))) = ng
		nh = *(*int64)(unsafe.Add(a, uint32(ax)+8))
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = nh
		ii = Fn2594(m, T+16, T)
		a = m.M
		bN = ii
		goto x
	}
cQ:
	if dD != dC {
		bN = 0
		goto x
	}
	ts = *(*float64)(unsafe.Add(a, uint32(bb)))
	tt = *(*float64)(unsafe.Add(a, uint32(ax)))
	bN = base.B2i32(base.I32_trunc_sat_f64_u(ts) == base.I32_trunc_sat_f64_u(tt))
	goto x
ad:
	ir = *(*int32)(unsafe.Add(a, _consts[513]))
	dK = ir + dJ*164 + -164
	dL = b + 2796
	if dL == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bO = x
	dM = 0
	goto N
ce:
	iq = *(*int32)(unsafe.Add(a, _consts[511]))
	dJ = iq
	goto ad
cc:
	bc = b2 << 1
	goto cd
cR:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[511]))
	*(*int32)(unsafe.Add(a, _consts[511])) = ix + -1
	ns = *(*int64)(unsafe.Add(a, _consts[515]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = ns
	nt = *(*int64)(unsafe.Add(a, _consts[516]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	dN = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(dN)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	nw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nx
	Fn2612(m, b+3392, b+2392, 4488, 1237616)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(dN)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	ny = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f0
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = nB
	Fn711(m, b+3376, l1, b+2376, b+2360, b+2344)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto b
bS:
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dP = base.I32_wrap_i64(f4)
	if dP&-129 != 67 {
		goto cS
	}
	if dO&-129 == 67 {
		nF = *(*int64)(unsafe.Add(a, uint32(bd)+8))
		*(*int64)(unsafe.Add(a, uint32(U)+24)) = nF
		nG = *(*int64)(unsafe.Add(a, uint32(bd)))
		*(*int64)(unsafe.Add(a, uint32(U)+16)) = nG
		nH = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(U))) = nH
		nI = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = nI
		iB = Fn2594(m, U+16, U)
		a = m.M
		be = iB
		goto s
	}
cS:
	if dP != dO {
		be = 0
		goto s
	}
	tw = *(*float64)(unsafe.Add(a, uint32(bd)))
	tx = *(*float64)(unsafe.Add(a, uint32(ay)))
	be = base.B2i32(base.I32_trunc_sat_f64_u(tw) == base.I32_trunc_sat_f64_u(tx))
	goto s
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nL
	Fn1001(m, b+3344, b+2232)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	dQ = b + 3344
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aJ)&9223372036854775807 {
		b3 = 0
		goto cT
	}
	gP = float64(4.294967296e+09)
	cN = base.F64_copysign(base.F64_sub(aJ, base.F64_mul(base.F64_trunc(base.F64_mul(aJ, float64(2.3283064365386963e-10))), gP)), aJ)
	if base.F64_lt(cN, float64(0)) != 0 {
		goto cU
	}
	gQ = cN
cV:
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gQ))
cT:
	dR = b3
	dS = b3
	goto bX
cU:
	gQ = base.F64_add(cN, gP)
	goto cV
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = nQ
	Fn835(m, b+3328, l1, b+2200)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	v = ae
	goto d
bY:
	if cG == 0 {
		v = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nO
	iD = Fn2487(m, b+2216)
	a = m.M
	if iD == 0 {
		v = ae
		goto d
	}
	goto aa
bG:
	dT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dU = base.I32_wrap_i64(f7)
	if dU&-129 != 67 {
		goto cW
	}
	if dT&-129 == 67 {
		nY = *(*int64)(unsafe.Add(a, uint32(bf)+8))
		*(*int64)(unsafe.Add(a, uint32(V)+24)) = nY
		nZ = *(*int64)(unsafe.Add(a, uint32(bf)))
		*(*int64)(unsafe.Add(a, uint32(V)+16)) = nZ
		n0 = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(V))) = n0
		n1 = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = n1
		iH = Fn2594(m, V+16, V)
		a = m.M
		bg = iH
		goto q
	}
cW:
	if dU != dT {
		bg = 0
		goto q
	}
	tA = *(*float64)(unsafe.Add(a, uint32(bf)))
	tB = *(*float64)(unsafe.Add(a, uint32(az)))
	bg = base.B2i32(base.I32_trunc_sat_f64_u(tA) == base.I32_trunc_sat_f64_u(tB))
	goto q
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = n4
	Fn1001(m, b+3280, b+2056)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dV = b + 3280
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aK)&9223372036854775807 {
		b4 = 0
		goto cX
	}
	gT = float64(4.294967296e+09)
	cO = base.F64_copysign(base.F64_sub(aK, base.F64_mul(base.F64_trunc(base.F64_mul(aK, float64(2.3283064365386963e-10))), gT)), aK)
	if base.F64_lt(cO, float64(0)) != 0 {
		goto cY
	}
	gU = cO
cZ:
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gU))
cX:
	dW = b4
	dX = b4
	goto bL
cY:
	gU = base.F64_add(cO, gT)
	goto cZ
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	n8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = n9
	Fn507(m, b+3264, l1, b+2024)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto r
bM:
	if cH == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = n7
	iJ = Fn2487(m, b+2040)
	a = m.M
	if iJ == 0 {
		goto r
	}
	goto Z
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oc
	Fn1001(m, b+3248, b+2008)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	dY = b + 3248
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aL)&9223372036854775807 {
		b5 = 0
		goto c0
	}
	gX = float64(4.294967296e+09)
	cP = base.F64_copysign(base.F64_sub(aL, base.F64_mul(base.F64_trunc(base.F64_mul(aL, float64(2.3283064365386963e-10))), gX)), aL)
	if base.F64_lt(cP, float64(0)) != 0 {
		goto c1
	}
	gY = cP
c2:
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gY))
c0:
	b6 = b5
	dZ = b5
	goto bQ
c1:
	gY = base.F64_add(cP, gX)
	goto c2
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ov
	Fn1001(m, b+3184, b+1816)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	d1 = b + 3184
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		b7 = 0
		goto c3
	}
	gZ = float64(4.294967296e+09)
	cQ = base.F64_copysign(base.F64_sub(aM, base.F64_mul(base.F64_trunc(base.F64_mul(aM, float64(2.3283064365386963e-10))), gZ)), aM)
	if base.F64_lt(cQ, float64(0)) != 0 {
		goto c4
	}
	g0 = cQ
c5:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g0))
c3:
	d2 = b7
	d3 = b7
	goto bE
c4:
	g0 = base.F64_add(cQ, gZ)
	goto c5
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oG
	Fn1001(m, b+3136, b+1704)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	d6 = b + 3136
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aN)&9223372036854775807 {
		b8 = 0
		goto c6
	}
	g1 = float64(4.294967296e+09)
	cR = base.F64_copysign(base.F64_sub(aN, base.F64_mul(base.F64_trunc(base.F64_mul(aN, float64(2.3283064365386963e-10))), g1)), aN)
	if base.F64_lt(cR, float64(0)) != 0 {
		goto c7
	}
	g2 = cR
c8:
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g2))
c6:
	t = b8
	d7 = b8
	goto bm
c7:
	g2 = base.F64_add(cR, g1)
	goto c8
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oM
	Fn1001(m, b+3104, b+1656)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	d9 = b + 3104
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aO)&9223372036854775807 {
		b9 = 0
		goto c9
	}
	g3 = float64(4.294967296e+09)
	cS = base.F64_copysign(base.F64_sub(aO, base.F64_mul(base.F64_trunc(base.F64_mul(aO, float64(2.3283064365386963e-10))), g3)), aO)
	if base.F64_lt(cS, float64(0)) != 0 {
		goto da
	}
	g4 = cS
db:
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g4))
c9:
	w = b9
	ea = b9
	goto br
da:
	g4 = base.F64_add(cS, g3)
	goto db
bs:
	ec = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ed = base.I32_wrap_i64(ga)
	if ed&-129 != 67 {
		goto dc
	}
	if ec&-129 == 67 {
		oS = *(*int64)(unsafe.Add(a, uint32(bh)+8))
		*(*int64)(unsafe.Add(a, uint32(W)+24)) = oS
		oT = *(*int64)(unsafe.Add(a, uint32(bh)))
		*(*int64)(unsafe.Add(a, uint32(W)+16)) = oT
		oU = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(W))) = oU
		oV = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = oV
		iY = Fn2594(m, W+16, W)
		a = m.M
		bi = iY
		goto o
	}
dc:
	if ed != ec {
		bi = 0
		goto o
	}
	tE = *(*float64)(unsafe.Add(a, uint32(bh)))
	tF = *(*float64)(unsafe.Add(a, uint32(aA)))
	bi = base.B2i32(base.I32_trunc_sat_f64_u(tE) == base.I32_trunc_sat_f64_u(tF))
	goto o
bt:
	g5 = float64(0)
	goto bu
bv:
	ee = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ef = base.I32_wrap_i64(gd)
	if ef&-129 != 67 {
		goto dd
	}
	if ee&-129 == 67 {
		o1 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
		*(*int64)(unsafe.Add(a, uint32(X)+24)) = o1
		o2 = *(*int64)(unsafe.Add(a, uint32(bj)))
		*(*int64)(unsafe.Add(a, uint32(X)+16)) = o2
		o3 = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(X))) = o3
		o4 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = o4
		i1 = Fn2594(m, X+16, X)
		a = m.M
		bk = i1
		goto p
	}
dd:
	if ef != ee {
		bk = 0
		goto p
	}
	tI = *(*float64)(unsafe.Add(a, uint32(bj)))
	tJ = *(*float64)(unsafe.Add(a, uint32(aB)))
	bk = base.B2i32(base.I32_trunc_sat_f64_u(tI) == base.I32_trunc_sat_f64_u(tJ))
	goto p
bw:
	g6 = float64(0)
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	ph = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pi
	Fn2612(m, b+4000, b+1544, 69336, 1474568)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	gi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gi
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pj = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gi
	pn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = po
	Fn1689(m, b+4064, b+1528, b+1512, b+1496, b+1480)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto Q
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pa
	Fn2612(m, b+4032, b+1432, 69336, 1240064)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	gg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gg
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pb = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gg
	pf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = pg
	Fn1689(m, b+4048, b+1416, b+1400, b+1384, b+1368)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto R
bz:
	if gf == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o8
	i2 = Fn2487(m, b+1448)
	a = m.M
	if i2 == 0 {
		goto i
	}
	goto Y
bd:
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ej = base.I32_wrap_i64(gm)
	if ej&-129 != 67 {
		goto de
	}
	if ei&-129 == 67 {
		pu = *(*int64)(unsafe.Add(a, uint32(bl)+8))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = pu
		pv = *(*int64)(unsafe.Add(a, uint32(bl)))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = pv
		pw = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(Y))) = pw
		px = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = px
		i9 = Fn2594(m, Y+16, Y)
		a = m.M
		bP = i9
		goto m
	}
de:
	if ej != ei {
		bP = 0
		goto m
	}
	tN = *(*float64)(unsafe.Add(a, uint32(bl)))
	tO = *(*float64)(unsafe.Add(a, uint32(aC)))
	bP = base.B2i32(base.I32_trunc_sat_f64_u(tN) == base.I32_trunc_sat_f64_u(tO))
	goto m
be:
	bW = float64(0)
	goto bf
n:
	gn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gn
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gp
	pC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pD
	bm = b + 1160
	aD = b + 1144
	jc = m.G0
	Z = jc - 32
	m.G0 = Z
	gq = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if gq != 1 {
		goto df
	}
	pE = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	tQ = *(*float64)(unsafe.Add(a, uint32(bm)))
	tR = *(*float64)(unsafe.Add(a, uint32(aD)))
	bn = base.B2i32(pE == 1) & base.F64_eq(tQ, tR)
I:
	m.G0 = Z + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 2
	if bn != 0 {
		goto dg
	}
	hc = float64(1)
dh:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = hc
	if bn != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pK
	Fn2612(m, b+4224, b+1128, 87936, 1240784)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	gr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gr
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gs
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pM
	bo = b + 1112
	aE = b + 1096
	jf = m.G0
	aa = jf - 32
	m.G0 = aa
	gt = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if gt != 1 {
		goto dj
	}
	pN = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	tU = *(*float64)(unsafe.Add(a, uint32(bo)))
	tV = *(*float64)(unsafe.Add(a, uint32(aE)))
	bQ = base.B2i32(pN == 1) & base.F64_eq(tU, tV)
J:
	m.G0 = aa + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = 2
	if bQ != 0 {
		goto dk
	}
	hd = float64(1)
dl:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = hd
di:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = cJ
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = pS
	if 1 < uint64(cJ+-1) {
		goto dm
	}
	ep = *(*int32)(unsafe.Add(a, _consts[75]))
	he = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	hf = float64(0)
	if base.F64_gt(he, hf)|base.F64_lt(he, hf) != 1 {
		bR = ep
		goto K
	}
	ce = ep
	goto W
bh:
	if cI == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pB
	jb = Fn2487(m, b+1176)
	a = m.M
	if jb != 0 {
		goto b
	}
	goto n
df:
	el = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	em = base.I32_wrap_i64(gq)
	if em&-129 != 67 {
		goto dn
	}
	if el&-129 == 67 {
		pF = *(*int64)(unsafe.Add(a, uint32(bm)+8))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = pF
		pG = *(*int64)(unsafe.Add(a, uint32(bm)))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = pG
		pH = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(Z))) = pH
		pI = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = pI
		jd = Fn2594(m, Z+16, Z)
		a = m.M
		bn = jd
		goto I
	}
dn:
	if em != el {
		bn = 0
		goto I
	}
	tS = *(*float64)(unsafe.Add(a, uint32(bm)))
	tT = *(*float64)(unsafe.Add(a, uint32(aD)))
	bn = base.B2i32(base.I32_trunc_sat_f64_u(tS) == base.I32_trunc_sat_f64_u(tT))
	goto I
dg:
	hc = float64(0)
	goto dh
dj:
	en = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	eo = base.I32_wrap_i64(gt)
	if eo&-129 != 67 {
		goto do
	}
	if en&-129 == 67 {
		pO = *(*int64)(unsafe.Add(a, uint32(bo)+8))
		*(*int64)(unsafe.Add(a, uint32(aa)+24)) = pO
		pP = *(*int64)(unsafe.Add(a, uint32(bo)))
		*(*int64)(unsafe.Add(a, uint32(aa)+16)) = pP
		pQ = *(*int64)(unsafe.Add(a, uint32(aE)))
		*(*int64)(unsafe.Add(a, uint32(aa))) = pQ
		pR = *(*int64)(unsafe.Add(a, uint32(aE)+8))
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = pR
		jg = Fn2594(m, aa+16, aa)
		a = m.M
		bQ = jg
		goto J
	}
do:
	if eo != en {
		bQ = 0
		goto J
	}
	tW = *(*float64)(unsafe.Add(a, uint32(bo)))
	tX = *(*float64)(unsafe.Add(a, uint32(aE)))
	bQ = base.B2i32(base.I32_trunc_sat_f64_u(tW) == base.I32_trunc_sat_f64_u(tX))
	goto J
dk:
	hd = float64(0)
	goto dl
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = 37
	hg = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = hg
	er = bR + l1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er)+4016)))
	cT = *(*float64)(unsafe.Add(a, uint32(er)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = cT
	cK = base.I64_extend_i32_u(es) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = cK
	eB = bR
	ai = cK
	aR = hg
	cf = es
	cW = cT
	gu = cK
	aS = cT
	goto S
dm:
	if cJ == 0 {
		jh = *(*int32)(unsafe.Add(a, _consts[75]))
		bR = jh
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pU
	ji = Fn2487(m, b+1080)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, _consts[75]))
	if ji != 0 {
		ce = eq
		goto W
	}
	bR = eq
	goto K
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p1
	Fn1001(m, b+2864, b+808)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	et = b + 2864
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aP)&9223372036854775807 {
		ca = 0
		goto dp
	}
	hh = float64(4.294967296e+09)
	cU = base.F64_copysign(base.F64_sub(aP, base.F64_mul(base.F64_trunc(base.F64_mul(aP, float64(2.3283064365386963e-10))), hh)), aP)
	if base.F64_lt(cU, float64(0)) != 0 {
		goto dq
	}
	hi = cU
dr:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hi))
dp:
	cb = ca
	eu = ca
	goto bb
dq:
	hi = base.F64_add(cU, hh)
	goto dr
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aQ)&9223372036854775807 {
		cc = 0
		goto ds
	}
	hj = float64(4.294967296e+09)
	cV = base.F64_copysign(base.F64_sub(aQ, base.F64_mul(base.F64_trunc(base.F64_mul(aQ, float64(2.3283064365386963e-10))), hj)), aQ)
	if base.F64_lt(cV, float64(0)) != 0 {
		goto dt
	}
	hk = cV
du:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hk))
ds:
	bp = cc
	ex = cc
	goto a5
dt:
	hk = base.F64_add(cV, hj)
	goto du
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qN
	Fn837(m, b+4224, l1, b+904, b+888)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	ch = i
	goto a1
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = ai
	if 1 < uint64(ai+-1) {
		goto dv
	}
	hl = float64(0)
	if base.F64_gt(aS, hl)|base.F64_lt(aS, hl) == 1 {
		goto aS
	}
	goto f
dv:
	if ai == 0 {
		goto f
	}
	goto aR
aT:
	if gx == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qw
	jA = Fn2487(m, b+1048)
	a = m.M
	if jA != 0 {
		goto f
	}
	goto U
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qB
	Fn1001(m, b+2928, b+1016)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	eJ = b + 2928
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(r)
	if 9218868437227405311 < base.I64_reinterpret_f64(aT)&9223372036854775807 {
		cg = 0
		goto dw
	}
	ho = float64(4.294967296e+09)
	cX = base.F64_copysign(base.F64_sub(aT, base.F64_mul(base.F64_trunc(base.F64_mul(aT, float64(2.3283064365386963e-10))), ho)), aT)
	if base.F64_lt(cX, float64(0)) != 0 {
		goto dx
	}
	hp = cX
dy:
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hp))
dw:
	bS = cg
	eK = cg
	goto aX
dx:
	hp = base.F64_add(cX, ho)
	goto dy
aY:
	hq = float64(1)
	goto aZ
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q9
	Fn1001(m, b+3728, b+584)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	eT = b + 3728
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(aU)&9223372036854775807 {
		ci = 0
		goto dz
	}
	hr = float64(4.294967296e+09)
	cY = base.F64_copysign(base.F64_sub(aU, base.F64_mul(base.F64_trunc(base.F64_mul(aU, float64(2.3283064365386963e-10))), hr)), aU)
	if base.F64_lt(cY, float64(0)) != 0 {
		goto dA
	}
	hs = cY
dB:
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hs))
dz:
	eU = ci
	z = ci
	goto an
dA:
	hs = base.F64_add(cY, hr)
	goto dB
ao:
	eV = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eW = base.I32_wrap_i64(gF)
	if eW&-129 != 67 {
		goto dC
	}
	if eV&-129 == 67 {
		rh = *(*int64)(unsafe.Add(a, uint32(bq)+8))
		*(*int64)(unsafe.Add(a, uint32(ab)+24)) = rh
		ri = *(*int64)(unsafe.Add(a, uint32(bq)))
		*(*int64)(unsafe.Add(a, uint32(ab)+16)) = ri
		rj = *(*int64)(unsafe.Add(a, uint32(aF)))
		*(*int64)(unsafe.Add(a, uint32(ab))) = rj
		rk = *(*int64)(unsafe.Add(a, uint32(aF)+8))
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = rk
		jZ = Fn2594(m, ab+16, ab)
		a = m.M
		bV = jZ
		goto h
	}
dC:
	if eW != eV {
		bV = 0
		goto h
	}
	t4 = *(*float64)(unsafe.Add(a, uint32(bq)))
	t5 = *(*float64)(unsafe.Add(a, uint32(aF)))
	bV = base.B2i32(base.I32_trunc_sat_f64_u(t4) == base.I32_trunc_sat_f64_u(t5))
	goto h
O:
	j6 = *(*int32)(unsafe.Add(a, _consts[513]))
	e3 = j6 + e2*164 + -164
	e4 = b + 2796
	if e4 == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	ag = z
	bs = y
	e5 = 0
	goto L
au:
	j5 = *(*int32)(unsafe.Add(a, _consts[511]))
	e2 = j5
	goto O
as:
	br = ck << 1
	goto at
dD:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[511]))
	*(*int32)(unsafe.Add(a, _consts[511])) = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	rr = *(*int64)(unsafe.Add(a, _consts[515]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = rr
	rs = *(*int64)(unsafe.Add(a, _consts[516]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = ru
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ag
	e7 = bs & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	rv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rw
	Fn2612(m, b+4192, b+520, 4488, 1232576)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(e7)
	rx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rC
	Fn711(m, b+3680, l1, b+504, b+488, b+472)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	A = ag
	bv = bs
	goto e
P:
	kp = *(*int32)(unsafe.Add(a, _consts[513]))
	fe = kp + fd*164 + -164
	ff = b + 2796
	if ff == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	ac = z
	bu = y
	fg = 0
	goto M
aM:
	ko = *(*int32)(unsafe.Add(a, _consts[511]))
	fd = ko
	goto P
aK:
	bt = cm << 1
	goto aL
dE:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	kv = 0
	kw = *(*int32)(unsafe.Add(a, _consts[511]))
	*(*int32)(unsafe.Add(a, _consts[511])) = kw + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	r7 = *(*int64)(unsafe.Add(a, _consts[515]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = r7
	r8 = *(*int64)(unsafe.Add(a, _consts[516]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = sa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ac
	fh = bu & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	sb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sc
	Fn2612(m, b+4192, b+328, 4488, 1233008)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(fh)
	sd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = si
	Fn711(m, b+3632, l1, b+312, b+296, b+280)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	A = ac
	bv = bu
	goto e
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sk
	Fn1001(m, b+3616, b+152)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	fi = b + 3616
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	if 9218868437227405311 < base.I64_reinterpret_f64(aV)&9223372036854775807 {
		co = 0
		goto dF
	}
	ht = float64(4.294967296e+09)
	cZ = base.F64_copysign(base.F64_sub(aV, base.F64_mul(base.F64_trunc(base.F64_mul(aV, float64(2.3283064365386963e-10))), ht)), aV)
	if base.F64_lt(cZ, float64(0)) != 0 {
		goto dG
	}
	hu = cZ
dH:
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hu))
dF:
	fj = co
	aG = co
	goto aB
dG:
	hu = base.F64_add(cZ, ht)
	goto dH
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = so
	Fn1001(m, b+3584, b+120)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	fl = b + 3584
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = uint8(C)
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		cp = 0
		goto dI
	}
	hv = float64(4.294967296e+09)
	c0 = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), hv)), aW)
	if base.F64_lt(c0, float64(0)) != 0 {
		goto dJ
	}
	hw = c0
dK:
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hw))
dI:
	fm = cp
	cq = cp
	goto aG
dJ:
	hw = base.F64_add(c0, hv)
	goto dK
aw:
	fo = int32(sv)
	m.G0 = b
	fp = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = b + 2796
	fr = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if fr == 0 {
		goto ae
	}
	if fq == 0 {
		goto ae
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if kF == fq {
		goto dL
	}
	cs = 0
dM:
	if cs != 0 {
		kG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
		kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))))
		kI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
		kJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
		kK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[507])))
		kL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
		kM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
		kN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
		kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
		kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
		kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
		kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
		kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
		kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
		kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
		c1 = cs
		e = kT
		f = kU
		i = kS
		n = kR
		p = kQ
		c = kP
		g = kO
		j = kN
		l = kM
		o = kL
		h = kK
		k = kJ
		q = kI
		d = kG
		D = kH
		bx = fp
		goto af
	}
	Fn20(m, cr, fp)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	cs = fr
	goto dM
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, g, h, p, q, r, s, t int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, i int64
	var d, j, e, k, S float64
	l = m.G0
	b = l - 208
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn2612(m, b+192, b+112, 88008, 1232144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if w == 1 {
		f = b + 192
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn1001(m, b+128, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = b + 128
c:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	if h&8772 == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn2612(m, b+176, b+80, 87840, 1232216)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = C
f:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q != 7 {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto b
	}
g:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn2612(m, b+160, b+64, 87824, 1232288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	Fn836(m, b+128, l1, b+48, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn2612(m, b+144, b, 87808, 1232360)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l3))) = R
		goto f
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		g = 0
		goto h
	}
	j = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), j)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	k = e
j:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
h:
	h = g
	goto e
i:
	k = base.F64_add(e, j)
	goto j
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 208
	return
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, c, d, j int32
	var e, f, k, l, n, o, p, q, g int64
	var r float64
	h = m.G0
	a = h - 112
	m.G0 = a
	e = 4644477853214179328
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn1139(m, a+96, a+48, a+32, 132808088)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+104))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+96))
	d = 0
	if base.B2i32(c != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != d) == d {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn1148(m, a+64, a+16, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 112
	return
b:
	return
}
