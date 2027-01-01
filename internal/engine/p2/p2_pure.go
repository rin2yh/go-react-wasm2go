package p2

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p1"
	"unsafe"
)

func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var JL, b, JM, JN, JO, JP, JQ, ei, b1, JR, JS, JT, B, jF, jG, JU int32
	var ej, JV, C, jH, jI, JW, ek, JX, D, jJ, jK, JY, el, JZ, E, jL int32
	var jM, J0, em, J1, F, jN, jO, J2, en, J3, G, jP, jQ, J4, eo, J5 int32
	var H, jR, jS, J6, ep, J7, I, jT, jU, J8, eq, J9, J, jV, jW, Ka int32
	var er, Kb, K, jX, jY, Kc, es, Kd, L, jZ, j0, Ke, et, Kf, N, j1 int32
	var j2, Kg, eu, Kh, O, j3, j4, Ki, ev, Kj, P, j5, j6, Kk, ew, Kl int32
	var Q, j7, j8, Km, ex, Kn, R, j9, ka, Ko, ey, db, b2, Kp, S, kb int32
	var kc, Kq, ez, dc, b3, Kr, T, kd, ke, Ks, eA, dd, b4, Kt, U, kf int32
	var kg, Ku, eB, de, b5, Kv, V, kh, ki, Kw, eC, df, b6, Kx, W, kj int32
	var kk, Ky, eD, Kz, KA, kl, km, kn, gF, eE, KB, KC, KD, b7, eF, ko int32
	var KE, kp, KF, gG, kq, kr, KG, KH, ks, kt, KI, ku, KJ, gH, kv, kw int32
	var KK, kx, KL, KM, KN, KO, KP, X, ky, kz, KQ, dg, KR, KS, KT, KU int32
	var KV, Y, kA, kB, KW, dh, KX, KY, KZ, kC, kD, kE, K0, K1, kF, K2 int32
	var K3, K4, K5, K6, K7, K8, K9, La, Lb, Z, kG, kH, Lc, eG, Ld, Le int32
	var aa, kI, kJ, Lf, eH, Lg, Lh, Li, Lj, Lk, Ll, ab, kK, kL, Lm, eI int32
	var Ln, Lo, ac, kM, kN, Lp, eJ, Lq, Lr, Ls, Lt, Lu, Lv, Lw, ad, kO int32
	var kP, Lx, eK, Ly, Lz, LA, LB, LC, LD, LE, kQ, kR, kS, LF, LG, kT int32
	var eL, LH, LI, LJ, ae, kU, kV, LK, eM, LL, LM, LN, af, kW, kX, LO int32
	var di, LP, LQ, LR, LS, ag, kY, kZ, LT, eN, LU, LV, LW, LX, k0, k1 int32
	var k2, LY, LZ, L0, L2, ah, k3, k4, L3, eO, L5, L6, L7, ai, k5, k6 int32
	var L8, dj, Ma, Mb, Mc, Md, aj, k7, k8, Me, eP, Mf, Mg, Mh, Mi, k9 int32
	var la, lb, Mj, Mk, Ml, Mm, Mn, ak, lc, ld, Mo, dk, Mp, Mq, Mr, al int32
	var le, lf, Ms, eQ, Mt, Mu, am, lg, lh, Mv, eR, Mw, Mx, an, li, lj int32
	var My, eS, Mz, ao, lk, ll, MA, eT, MB, MC, MD, ap, lm, ln, ME, eU int32
	var MF, MG, MH, lo, MI, MJ, MK, ML, MM, MN, lp, lq, lr, ls, lt, MO int32
	var MP, MQ, MR, MS, lu, lv, lw, MT, MU, MV, MW, aq, lx, ly, MX, dl int32
	var MY, MZ, ar, lz, lA, M0, eV, M1, M2, M3, M4, M5, M6, M7, lB, lC int32
	var lD, M8, M9, Na, Nb, Nc, Nd, lE, lF, lG, Ne, Nf, Ng, as, lH, lI int32
	var Nh, eW, Ni, Nj, at, lJ, lK, Nk, eX, Nl, Nm, Nn, au, lL, lM, No int32
	var eY, Np, Nq, av, lN, lO, Nr, eZ, Ns, Nt, aw, lP, lQ, Nu, e0, Nv int32
	var ax, lR, lS, Nw, e1, Nx, Ny, Nz, ay, lT, lU, NA, e2, NB, NC, ND int32
	var lV, NE, NF, NG, NH, NI, NJ, lW, lX, lY, lZ, l5, NK, NL, NM, NN int32
	var NO, l6, l7, l8, NP, NQ, NR, NS, az, l9, ma, NT, dm, NU, NV, aA int32
	var mb, mc, NW, e3, NX, NY, NZ, N0, N1, N2, N3, md, me, mf, N4, N5 int32
	var N6, N7, N8, N9, Oa, mg, mh, mi, Ob, Oc, Od, aB, mj, mk, Oe, e4 int32
	var Of, aC, ml, mm, Og, dn, Oh, Oi, aD, mn, mo, Oj, e5, Ok, Ol, Om int32
	var aE, mp, mq, On, do, Oo, Op, Oq, aF, mr, ms, Or, e6, Os, Ot, Ou int32
	var Ov, Ow, aG, mt, mu, Ox, e7, Oy, Oz, OA, OB, OC, OD, OE, aH, mv int32
	var mw, OF, dp, OG, OH, OI, aI, mx, my, OJ, e8, OK, OL, OM, ON, OO int32
	var aJ, mz, mA, OP, dq, OQ, OR, OS, mB, mC, mD, OT, OU, aK, mE, mF int32
	var OV, dr, OW, OX, OY, OZ, mG, mH, mI, O0, O1, O2, O3, O4, O5, aL int32
	var mJ, mK, O6, ds, O7, O8, O9, Pa, Pb, Pc, mL, mM, mN, Pd, Pe, Pf int32
	var Pg, Ph, Pi, Pj, Pk, aM, mO, mP, Pl, e9, Pm, Pn, Po, Pp, Pq, mQ int32
	var mR, mS, mT, Pr, Ps, aN, mU, mV, Pt, fa, Pu, mW, aO, Pv, aP, mX int32
	var mY, Pw, fb, Px, aQ, mZ, m0, Py, fc, Pz, PA, PB, PC, m1, m2, m3 int32
	var PD, PE, aR, m4, m5, PF, fd, PG, PH, aS, m6, m7, PI, fe, PJ, PK int32
	var PL, m8, m9, na, PM, PN, PO, PP, PQ, PR, PS, PT, PU, dt, b8, PV int32
	var aT, nb, nc, PW, ff, PX, PY, du, b9, PZ, aU, nd, ne, P0, fg, P1 int32
	var P2, nf, ng, nh, P3, gI, P4, P5, P6, P7, P8, P9, aV, ni, nj, Qa int32
	var fh, Qb, Qc, aW, nk, nl, Qd, dv, Qe, nm, nn, Qf, Qg, no, Qh, Qi int32
	var Qj, Qk, np, nq, nr, Ql, Qm, Qn, Qo, Qp, Qq, dw, ca, Qr, aX, ns int32
	var nt, Qs, fi, Qt, Qu, Qv, nu, nv, nw, Qw, Qx, Qy, Qz, QA, QB, QC int32
	var dx, cb, QD, aY, nx, ny, QE, dy, QF, QG, QH, QI, QJ, QK, QL, QM int32
	var gJ, QN, QO, nz, gK, nA, QP, gL, QQ, QR, QS, fj, QT, QU, nB, QV int32
	var QW, nC, nD, nE, QX, dz, cc, QY, aZ, nF, nG, QZ, fk, Q0, Q1, Q2 int32
	var Q3, nH, nI, nJ, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf int32
	var Rg, Rh, dA, cd, Ri, a0, nK, nL, Rj, fl, dB, ce, Rk, a1, nM, nN int32
	var Rl, fm, Rm, dC, cf, Rn, a2, nO, nP, Ro, fn, dD, cg, Rp, a3, nQ int32
	var nR, Rq, dE, nS, Rr, Rs, Rt, nT, nU, nV, Ru, nW, Rv, Rw, Rx, nX int32
	var nY, nZ, Ry, dF, Rz, n0, n1, n2, n3, RA, RB, RC, RD, n4, n5, n6 int32
	var RE, RF, RG, RH, n7, n8, n9, oa, RI, RJ, RK, ob, oc, od, RL, RM int32
	var RN, dG, ch, RO, a4, oe, of, RP, dH, RQ, RR, dI, ci, RS, a5, og int32
	var oh, RT, dJ, RU, dK, cj, RV, a6, oi, oj, RW, fo, RX, RY, RZ, dL int32
	var ck, R0, a7, ok, ol, R1, fp, R2, R3, R4, R5, R6, dM, cl, R7, a8 int32
	var om, on, R8, dN, R9, Sa, dO, cm, Sb, a9, oo, op, Sc, fq, Sd, Se int32
	var Sf, Sg, dP, cn, Sh, ba, oq, or, Si, dQ, Sj, Sk, Sl, os, ot, ou int32
	var Sm, dR, co, Sn, bb, ov, ow, So, dS, Sp, ox, Sq, dT, cp, Sr, bc int32
	var oy, oz, Ss, dU, St, Su, Sv, Sw, dV, cq, Sx, bd, oA, oB, Sy, dW int32
	var Sz, SA, SB, oC, oD, oE, SC, SD, oF, SE, SF, SG, SH, SI, oG, oH int32
	var oI, SJ, SK, SL, SM, SN, SO, SP, oJ, oK, oL, gM, fr, SQ, SR, SS int32
	var dX, fs, ST, oM, SU, gN, oN, oO, SV, SW, oP, SX, SY, SZ, S0, S1 int32
	var oQ, oR, oS, gO, ft, S2, S3, S4, dY, fu, S5, oT, S6, gP, oU, oV int32
	var S7, S8, oW, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, oX, oY, oZ, gQ, fv int32
	var Th, Ti, Tj, dZ, fw, Tk, o0, Tl, gR, o1, o2, Tm, Tn, o3, To, Tp int32
	var Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB, TC, TD, TE, TF int32
	var TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, d0, cr, TQ, be, o4, o5 int32
	var TR, fx, TS, TT, TU, TV, TW, TX, TY, d1, cs, TZ, bf, o6, o7, T0 int32
	var fy, T1, d2, ct, T2, bg, o8, o9, T3, fz, T4, d3, cu, T5, bh, pa int32
	var pb, T6, fA, T7, d4, cv, T8, bi, pc, pd, T9, fB, Ua, Ub, Uc, Ud int32
	var Ue, Uf, d, Ug, Uh, Ui, Uj, Uk, Ul, Um, Un, pe, pf, pg, Uo, Up int32
	var Uq, Ur, Us, Ut, Uu, Uv, Uw, ph, pi, pj, Ux, Uy, Uz, UA, UB, gS int32
	var UC, UD, UE, UF, d5, cw, UG, bj, pk, pl, UH, d6, UI, UJ, pm, UK int32
	var pn, po, UL, UM, gT, UN, UO, UP, UQ, pp, pq, pr, gU, fC, UR, US int32
	var UT, d7, fD, UU, ps, UV, gV, pt, pu, UW, UX, pv, UY, UZ, U0, U1 int32
	var pw, px, py, gW, fE, U2, U3, U4, d8, fF, U5, pz, U6, gX, pA, pB int32
	var U7, U8, pC, U9, Va, Vb, Vc, pD, pE, pF, gY, fG, Vd, Ve, Vf, d9 int32
	var fH, Vg, pG, Vh, gZ, pH, pI, Vi, Vj, pJ, Vk, Vl, Vm, Vn, pK, pL int32
	var pM, g0, fI, Vo, Vp, Vq, ea, fJ, Vr, pN, Vs, g1, pO, pP, Vt, Vu int32
	var pQ, Vv, Vw, Vx, Vy, Vz, bk, pR, pS, VA, fK, VB, pT, pU, pV, g2 int32
	var fL, VC, VD, VE, eb, fM, VF, pW, VG, g3, pX, pY, VH, VI, pZ, VJ int32
	var VK, VL, p0, bl, VM, VN, VO, VP, VQ, VR, bm, p1, p2, VS, fN, VT int32
	var VU, bn, p3, p4, VV, fO, VW, bo, p5, p6, VX, fP, VY, VZ, V0, V1 int32
	var bp, p7, p8, V2, fQ, V3, bq, p9, qa, V4, fR, V5, V6, br, qb, qc int32
	var V7, fS, V8, V9, Wa, qd, qe, qf, g4, fT, Wb, Wc, Wd, cx, fU, We int32
	var qg, Wf, g5, qh, qi, Wg, Wh, qj, Wi, qk, Wj, g6, ql, qm, Wk, qn int32
	var Wl, Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, bX, bs, Wu, Wv, Ww, Wx, Wy int32
	var Wz, WA, bt, qo, qp, WB, fV, WC, bu, qq, qr, WD, fW, WE, WF, fX int32
	var bY, WG, WH, WI, qs, WJ, WK, WL, WM, WN, qt, WO, WP, WQ, WR, WS int32
	var qu, WT, WU, WV, WW, WX, WY, qv, qw, g7, fY, WZ, W0, W1, W2, fZ int32
	var W3, W4, f0, qx, qy, qz, f1, W5, qA, W6, W7, bv, W8, ec, g8, qB int32
	var g9, W9, Xa, Xb, ha, hb, hc, Xc, Xd, qC, qD, Xe, Xf, Xg, Xh, Xi int32
	var Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, qE, qF, hd int32
	var f2, Xw, Xx, Xy, Xz, f3, XA, XB, f4, qG, qH, qI, f5, XC, qJ, XD int32
	var XE, bw, XF, ed, he, qK, hf, XG, XH, XI, hg, hh, hi, XJ, XK, qL int32
	var qM, XL, XM, XN, XO, XP, XQ, XR, XS, XT, XU, XV, XW, XX, XY, XZ int32
	var X0, X1, X2, X3, X4, X5, X6, X7, bx, qN, qO, X8, f6, X9, Ya, by int32
	var qP, qQ, Yb, f7, Yc, Yd, bz, qR, qS, Ye, f8, Yf, Yg, Yh, Yi, Yj int32
	var bA, qT, qU, Yk, f9, Yl, Ym, bB, qV, qW, Yn, ga, Yo, Yp, bC, qX int32
	var qY, Yq, gb, Yr, Ys, Yt, Yu, Yv, bD, qZ, q0, Yw, gc, Yx, Yy, bE int32
	var q1, q2, Yz, gd, YA, YB, bF, q3, q4, YC, ge, YD, YE, bG, q5, q6 int32
	var YF, gf, YG, YH, YI, bH, q7, q8, YJ, gg, YK, YL, YM, YN, YO, hj int32
	var YP, bI, q9, ra, YQ, gh, YR, YS, YT, ee, o, YU, YV, YW, rb, YX int32
	var YY, rc, YZ, Y0, Y1, rd, Y2, Y3, Y4, re, Y5, Y6, Y7, Y8, Y9, Za int32
	var Zb, Zc, Zd, Ze, Zf, Zg, Zh, rf, rg, rh, Zi, Zj, Zk, bJ, ri, rj int32
	var Zl, gi, Zm, Zn, Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz int32
	var ZA, ZB, rk, rl, rm, ZC, ZD, ZE, ZF, ZG, bK, rn, ro, ZH, ef, ZI int32
	var ZJ, ZK, ZL, bL, rp, rq, ZM, gj, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, rr int32
	var rs, rt, ZU, ZV, ZW, ZX, ru, rv, rw, ZY, ZZ, Z0, Z1, Z2 int32
	var c, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, hk, aab, hl, aac, aad, rx, ry int64
	var aae, aaf, aag, aah, aai, hm, aaj, aak, rz, rA, aal, aam, aan, aao, aap, hn int64
	var aaq, aar, rB, rC, aas, aat, aau, aav, aaw, ho, aax, aay, rD, rE, aaz, aaA int64
	var aaB, aaC, aaD, hp, aaE, aaF, rF, rG, aaG, aaH, aaI, aaJ, aaK, hq, aaL, aaM int64
	var rH, rI, aaN, aaO, aaP, aaQ, aaR, hr, aaS, aaT, rJ, rK, aaU, aaV, aaW, aaX int64
	var aaY, hs, aaZ, aa0, rL, rM, aa1, aa2, aa3, aa4, aa5, ht, aa6, aa7, rN, rO int64
	var aa8, aa9, aba, abb, abc, hu, abd, abe, rP, rQ, abf, abg, abh, abi, abj, hv int64
	var abk, abl, rR, rS, abm, abn, abo, abp, abq, hw, abr, abs, rT, rU, abt, abu int64
	var abv, abw, abx, hx, aby, abz, rV, rW, abA, abB, abC, abD, abE, hy, abF, abG int64
	var rX, rY, abH, abI, abJ, abK, abL, hz, abM, abN, rZ, r0, abO, abP, abQ, abR int64
	var abS, hA, abT, abU, r1, r2, abV, abW, abX, abY, abZ, hB, ab0, ab1, r3, r4 int64
	var ab2, ab3, ab4, ab5, ab6, hC, ab7, ab8, r5, r6, ab9, aca, acb, acc, acd, hD int64
	var ace, acf, r7, r8, acg, ach, aci, acj, ack, hE, acl, acm, r9, sa, acn, aco int64
	var acp, acq, acr, hF, acs, act, sb, sc, acu, acv, acw, acx, acy, acz, acA, acB int64
	var acC, sd, se, sf, sg, sh, si, sj, gk, sk, acD, acE, sl, sm, sn, so int64
	var sp, gl, sq, bM, sr, ss, st, acF, su, sv, e, acG, acH, acI, acJ, sw int64
	var sx, hG, hH, acK, acL, sy, acM, acN, acO, acP, acQ, acR, acS, sz, sA, sB int64
	var sC, acT, acU, sD, sE, sF, sG, acV, acW, sH, acX, acY, acZ, ac0, ac1, sI int64
	var sJ, ac2, ac3, sK, ac4, ac5, ac6, sL, ac7, ac8, ac9, ada, adb, sM, adc, add int64
	var ade, gm, sN, adf, adg, adh, adi, adj, adk, adl, adm, adn, ado, adp, adq, adr int64
	var ads, sO, sP, adt, adu, sQ, sR, adv, adw, sS, adx, ady, adz, adA, adB, adC int64
	var adD, sT, sU, sV, sW, sX, adE, adF, adG, adH, adI, adJ, adK, sY, adL, adM int64
	var adN, adO, adP, adQ, adR, adS, sZ, s0, adT, adU, s1, s2, s3, s4, adV, adW int64
	var s5, adX, adY, adZ, ad0, ad1, ad2, ad3, s6, s7, ad4, ad5, s8, ad6, ad7, ad8 int64
	var ad9, aea, aeb, aec, aed, aee, aef, aeg, aeh, aei, aej, aek, s9, ta, ael, aem int64
	var aen, aeo, aep, aeq, aer, aes, aet, aeu, tb, aev, aew, aex, aey, aez, aeA, tc int64
	var td, aeB, aeC, te, aeD, aeE, aeF, aeG, aeH, aeI, aeJ, aeK, aeL, aeM, aeN, aeO int64
	var aeP, aeQ, aeR, aeS, aeT, tf, tg, aeU, aeV, aeW, aeX, aeY, th, aeZ, ae0, ae1 int64
	var ti, tj, ae2, ae3, ae4, ae5, tk, ae6, tl, tm, ae7, ae8, tn, to, tp, tq int64
	var ae9, afa, tr, afb, afc, afd, afe, aff, afg, afh, hI, afi, afj, afk, ts, tt int64
	var afl, afm, tu, afn, afo, afp, afq, afr, afs, aft, tv, afu, afv, afw, afx, tw int64
	var tx, ty, tz, tA, afy, afz, afA, afB, afC, afD, afE, tB, tC, afF, afG, afH int64
	var afI, afJ, tD, afK, afL, afM, afN, afO, afP, afQ, tE, tF, tG, tH, afR, afS int64
	var tI, afT, afU, afV, afW, afX, afY, afZ, hJ, af0, af1, af2, tJ, tK, af3, af4 int64
	var tL, af5, af6, af7, af8, af9, aga, agb, tM, agc, agd, age, agf, tN, tO, tP int64
	var tQ, tR, agg, agh, agi, agj, agk, agl, agm, tS, tT, agn, ago, agp, agq, agr int64
	var tU, ags, agt, agu, tV, agv, agw, agx, agy, hK, agz, agA, agB, tW, tX, agC int64
	var agD, tY, agE, agF, agG, agH, agI, agJ, agK, agL, agM, tZ, t0, t1, t2, agN int64
	var agO, t3, agP, agQ, agR, agS, agT, agU, agV, t4, t5, t6, t7, t8, agW, agX int64
	var agY, agZ, ag0, ag1, ag2, ag3, ag4, t9, ua, ag5, ag6, ub, ag7, ag8, ag9, aha int64
	var ahb, uc, ud, ahc, ahd, ue, ahe, ahf, ahg, ahh, ahi, uf, ahj, ahk, ahl, ahm int64
	var ug, uh, ui, uj, ahn, aho, uk, ahp, ahq, ahr, ahs, aht, ahu, ahv, ul, um int64
	var hL, ahw, ahx, ahy, un, ahz, ahA, ahB, ahC, ahD, ahE, ahF, ahG, ahH, ahI, ahJ int64
	var ahK, ahL, ahM, ahN, ahO, uo, up, ahP, ahQ, uq, ur, us, ut, ahR, ahS, uu int64
	var ahT, ahU, ahV, uv, ahW, ahX, ahY, ahZ, ah0, ah1, ah2, uw, ux, ah3, ah4, uy int64
	var ah5, ah6, ah7, ah8, ah9, aia, aib, uz, uA, uB, uC, uD, aic, aid, aie, aif int64
	var aig, hM, aih, aii, aij, aik, ail, uE, aim, ain, aio, aip, aiq, uF, uG, air int64
	var ais, ait, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, aiF, aiG, aiH int64
	var aiI, aiJ, aiK, aiL, aiM, aiN, aiO, aiP, aiQ, aiR, aiS, aiT, aiU, aiV, aiW, uH int64
	var uI, uJ, uK, aiX, aiY, uL, aiZ, ai0, ai1, ai2, ai3, ai4, ai5, uM, uN, uO int64
	var uP, uQ, ai6, ai7, ai8, ai9, aja, ajb, ajc, uR, uS, uT, uU, uV, uW, uX int64
	var ajd, aje, ajf, ajg, ajh, aji, ajj, uY, uZ, ajk, ajl, u0, ajm, ajn, ajo, ajp int64
	var ajq, ajr, ajs, u1, u2, u3, u4, u5, ajt, aju, ajv, ajw, ajx, u6, u7, ajy int64
	var ajz, u8, ajA, ajB, ajC, ajD, ajE, u9, ajF, ajG, ajH, ajI, hN, hO, va, vb int64
	var vc, ajJ, ajK, ajL, ajM, ajN, ajO, ajP, vd, ve, hP, ajQ, ajR, ajS, vf, ajT int64
	var ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4, aj5, aj6, aj7, aj8, vg int64
	var vh, aj9, aka, vi, vj, vk, vl, akb, akc, vm, akd, ake, akf, vn, akg, akh int64
	var aki, akj, akk, akl, akm, akn, ako, vo, vp, akp, akq, vq, akr, aks, akt, aku int64
	var akv, akw, akx, vr, vs, vt, vu, vv, aky, akz, akA, akB, akC, hQ, akD, akE int64
	var akF, akG, akH, vw, akI, akJ, akK, akL, akM, vx, vy, akN, akO, akP, akQ, akR int64
	var akS, akT, akU, akV, akW, akX, akY, akZ, ak0, ak1, ak2, ak3, ak4, ak5, ak6, ak7 int64
	var ak8, ak9, ala, alb, alc, ald, ale, alf, alg, alh, ali, alj, alk, all, alm, vz int64
	var vA, aln, alo, vB, alp, alq, alr, als, alt, vC, vD, alu, alv, vE, alw, alx int64
	var aly, alz, alA, alB, alC, vF, vG, vH, vI, vJ, alD, alE, alF, alG, alH, alI int64
	var alJ, alK, alL, alM, alN, hR, hS, vK, vL, vM, vN, vO, alO, alP, alQ, alR int64
	var alS, alT, alU, vP, vQ, vR, vS, vT, vU, vV, alV, alW, alX, alY, alZ, hT int64
	var al0, al1, al2, al3, al4, vW, vX, vY, vZ, v0, v1, v2, v3, v4, al5, al6 int64
	var al7, al8, al9, hU, ama, amb, amc, amd, ame, v5, v6, v7, v8, amf, amg, v9 int64
	var wa, amh, ami, wb, wc, wd, we, wf, amj, amk, aml, amm, amn, amo, amp, wg int64
	var wh, wi, wj, wk, wl, wm, amq, amr, ams, amt, amu, hV, amv, amw, amx, amy int64
	var amz, wn, wo, amA, amB, wp, wq, amC, amD, amE, amF, wr, amG, amH, amI, amJ int64
	var amK, ws, amL, amM, wt, amN, amO, amP, wu, amQ, amR, amS, wv, ww, amT, amU int64
	var amV, amW, wx, amX, amY, amZ, am0, am1, am2, am3, hW, am4, am5, am6, am7, am8 int64
	var wy, am9, wz, wA, ana, anb, wB, anc, and, ane, wC, anf, ang, anh, ani, anj int64
	var ank, anl, anm, ann, wD, wE, ano, anp, anq, anr, wF, wG, ans, ant, wH, anu int64
	var anv, anw, anx, anz, anA, anB, wI, wJ, wK, wL, anC, anD, wM, wN, anE, anF int64
	var anG, anH, anI, wO, anJ, anK, anL, anM, anN, anO, anP, anQ, anR, wP, wQ, anS int64
	var anT, anU, anV, anW, anX, hX, hY, wR, wS, wT, anY, anZ, an0, an1, an2, an3 int64
	var an4, an5, an6, an7, an8, an9, aoa, aob, aoc, aod, aoe, aof, aog, aoh, hZ, h0 int64
	var wU, wV, wW, aoi, aoj, aok, aol, aom, wX, wY, aon, aoo, wZ, h1, w0, aop int64
	var w1, aoq, aor, aos, aot, aou, w2, w3, aov, aow, w4, aox, aoy, aoz, aoA, aoB int64
	var aoC, aoD, aoE, aoF, aoG, aoH, aoI, aoJ, aoK, aoL, aoM, aoN, aoO, w5, w6, w7 int64
	var w8, aoP, aoQ, w9, aoR, aoS, aoT, aoU, aoV, aoW, aoX, xa, xb, xc, xd, xe int64
	var aoY, aoZ, ao0, ao1, ao2, xf, xg, ao3, ao4, ao5, ao6, ao7, xh, ao8, ao9, apa int64
	var apb, apc, xi, xj, apd, ape, apf, apg, xk, xl, aph, api, apj, apk, apl, apm int64
	var apn, apo, app, apq, xm, xn, apr, aps, apt, apu, apv, apw, apx, apy, xo, xp int64
	var xq, xr, apz, apA, xs, apB, apC, apD, apE, apF, apG, apH, apI, apJ, apK, apL int64
	var xt, xu, xv, xw, apM, apN, xx, apO, apP, apQ, apR, apS, apT, apU, xy, apV int64
	var xz, apW, apX, apY, xA, apZ, ap0, ap1, ap2, ap3, ap4, ap5, ap6, ap7, xB, xC int64
	var ap8, ap9, aqa, aqb, xD, xE, aqc, aqd, xF, xG, xH, xI, aqe, aqf, xJ, aqg int64
	var aqh, aqi, aqj, aqk, aql, aqm, xK, xL, xM, xN, xO, aqn, aqo, aqp, aqq, aqr int64
	var xP, xQ, gn, aqs, aqt, aqu, aqv, aqw, aqx, h2, aqy, aqz, aqA, xR, xS, aqB int64
	var aqC, aqD, aqE, aqF, xT, aqG, aqH, aqI, aqJ, aqK, h3, xU, aqL, aqM, xV, xW int64
	var aqN, aqO, aqP, aqQ, xX, aqR, aqS, aqT, aqU, aqV, aqW, xY, xZ, aqX, aqY, x0 int64
	var aqZ, aq0, aq1, aq2, aq3, x1, x2, aq4, aq5, x3, aq6, aq7, aq8, x4, aq9, ara int64
	var arb, arc, ard, are, arf, x5, x6, arg, arh, ari, arj, ark, arl, arm, arn, aro int64
	var arp, x7, x8, arq, arr, ars, art, x9, ya, yb, yc, yd, aru, arv, arw, arx int64
	var ary, arz, arA, ye, yf, h4, arB, arC, arD, arE, arF, yg, yh, h5, arG, arH int64
	var arI, arJ, arK, h6, arL, arM, arN, h7, arO, arP, arQ, arR, arS, yi, arT, arU int64
	var arV, arW, yj, gp, arX, yk, arY, arZ, ar0, ar1, ar2, yl, ar3, ar4, ar5, ym int64
	var yn, ar6, ar7, ar8, ar9, h8, yo, asa, asb, yp, asc, asd, ase, asf, asg, h9 int64
	var ash, asi, asj, yq, yr, ask, asl, ys, asm, asn, aso, yt, asp, asq, asr, ass int64
	var ast, ia, yu, asu, asv, yv, yw, asw, asx, asy, asz, asA, asB, ib, asC, asD int64
	var asE, asF, asG, asH, asI, asJ, asK, asL, asM, asN, asO, asP, asQ, asR, asS, asT int64
	var asU, yx, yy, asV, asW, asX, asY, yz, yA, yB, yC, yD, asZ, as0, as1, as2 int64
	var as3, yE, yF, as4, as5, yG, as6, as7, as8, as9, ata, atb, atc, yH, yI, yJ int64
	var yK, yL, atd, ate, atf, atg, ath, yM, ati, atj, atk, yN, atl, atm, atn, ato int64
	var atp, yO, yP, atq, atr, yQ, ats, att, atu, yR, atv, atw, atx, yS, yT, aty int64
	var atz, yU, yV, atA, atB, yW, atC, atD, atE, yX, atF, atG, atH, yY, yZ, atI int64
	var atJ, atK, atL, atM, atN, atO, atP, atQ, atR, atS, atT, atU, atV, atW, atX, ic int64
	var atY, atZ, at0, at1, at2, at3, at4, y0, at5, at6, at7, y1, y2, at8, at9, y3 int64
	var aua, aub, auc, y4, aud, aue, auf, y5, y6, aug, auh, aui, auj, auk, aul, aum int64
	var aun, auo, aup, y7, y8, y9, za, auq, aur, zb, aus, aut, auu, auv, auw, aux int64
	var auy, auz, auA, zc, zd, auB, auC, auD, auE, id, ie, auF, auG, ze, auH, auI int64
	var auJ, auK, auL, auM, auN, zf, zg, zh, zi, zj, auO, auP, auQ, auR, auS, ig int64
	var auT, auU, auV, auW, auX, zk, zl, zm, zn, zo, zp, zq, auY, auZ, au0, au1 int64
	var au2, ih, au3, au4, au5, au6, au7, zr, zs, zt, zu, zv, zw, au8, au9, zx int64
	var zy, zz, zA, zB, ava, avb, avc, avd, ave, avf, avg, zC, zD, zE, zF, avh int64
	var avi, zG, avj, avk, avl, avm, avn, ii, avo, avp, avq, avr, avs, zH, zI, zJ int64
	var zK, zL, avt, avu, avv, avw, avx, zM, avy, avz, avA, avB, avC, zN, zO, avD int64
	var avE, avF, avG, avH, zP, avI, avJ, avK, zQ, zR, zS, zT, avL, avM, zU, avN int64
	var avO, avP, avQ, avR, zV, avS, ij, ik, avT, avU, zW, avV, avW, avX, avY, avZ int64
	var av0, av1, zX, zY, il, im, av2, av3, zZ, z0, z1, z2, av4, av5, z3, av6 int64
	var av7, av8, av9, awa, z4, z5, awb, awc, awd, awe, awf, z6, awg, awh, awi, z7 int64
	var z8, z9, awj, awk, awl, Aa, Ab, awm, awn, awo, awp, awq, Ac, awr, aws, awt int64
	var awu, awv, aww, awx, awy, awz, Ad, Ae, Af, Ag, Ah, Ai, Aj, gq, Ak, bN int64
	var Al, Am, An, awA, Ao, Ap, f, awB, awC, Aq, Ar, As, At, Au, Av, Aw int64
	var gr, Ax, bO, Ay, Az, AA, awD, AB, AC, g, awE, awF, AD, AE, AF, AG int64
	var AH, AI, AJ, gs, AK, bP, AL, AM, AN, awG, AO, AP, h, awH, awI, awJ int64
	var awK, AQ, AR, AS, AT, awL, awM, AU, awN, awO, awP, awQ, awR, awS, awT, awU int64
	var awV, awW, awX, awY, awZ, aw0, aw1, aw2, aw3, aw4, aw5, aw6, aw7, aw8, aw9, AV int64
	var AW, axa, axb, AX, AY, AZ, A0, A1, axc, axd, axe, axf, axg, axh, axi, in int64
	var io, A2, A3, axj, axk, A4, axl, axm, axn, axo, axp, axq, axr, A5, A6, A7 int64
	var A8, A9, axs, axt, axu, axv, axw, axx, axy, Ba, Bb, Bc, Bd, axz, axA, Be int64
	var axB, axC, axD, axE, axF, axG, axH, axI, axJ, axK, axL, axM, axN, axO, axP, axQ int64
	var axR, axS, axT, axU, axV, axW, axX, Bf, gt, axY, axZ, ax0, ax1, ax2, ax3, ax4 int64
	var ax5, ax6, Bg, Bh, ax7, ax8, Bi, ax9, Bj, Bk, Bl, aya, ayb, ayc, ayd, aye int64
	var ayf, ayg, ayh, ayi, ayj, ayk, ayl, aym, ayn, Bm, Bn, ayo, ayp, Bo, Bp, Bq int64
	var ayq, ayr, ays, ayt, ayu, ayv, ayw, ayx, ayy, ayz, ayA, ayB, Br, ayC, ayD, ayE int64
	var Bs, ayF, ayG, ayH, Bt, Bu, Bv, ayI, Bw, ayJ, ayK, ayL, ayM, ayN, ayO, ayP int64
	var ayQ, ayR, ayS, ayT, ayU, ayV, ayW, ayX, ayY, ayZ, ay0, Bx, By, ay1, ay2, ay3 int64
	var ay4, Bz, BA, BB, BC, BD, BE, BF, gu, BG, bQ, BH, BI, BJ, ay5, BK int64
	var BL, i, ay6, ay7, BM, BN, BO, BP, BQ, BR, BS, gv, BT, bR, BU, BV int64
	var BW, ay8, BX, BY, j, ay9, aza, BZ, B0, B1, B2, B3, B4, B5, gw, B6 int64
	var bS, B7, B8, B9, azb, Ca, Cb, k, azc, azd, Cc, Cd, Ce, Cf, Cg, Ch int64
	var Ci, gx, Cj, bT, Ck, Cl, Cm, aze, Cn, Co, l, azf, azg, azh, azi, azj int64
	var Cp, Cq, Cr, Cs, Ct, azk, azl, azm, azn, azo, Cu, Cv, Cw, Cx, Cy, Cz int64
	var CA, gy, CB, bU, CC, CD, CE, azp, CF, CG, n, azq, azr, CH, azs, CI int64
	var CJ, azt, azu, CK, azv, azw, azx, azy, CL, CM, azz, azA, CN, CO, ip, iq int64
	var CP, azB, CQ, azC, azD, azE, azF, azG, azH, azI, ir, is, CR, it, CS, azJ int64
	var azK, azL, azM, azN, iu, azO, azP, CT, CU, azQ, azR, azS, azT, azU, azV, azW int64
	var CV, CW, CX, azX, azY, azZ, az0, az1, az2, az3, CY, CZ, az4, az5, C0, az6 int64
	var az7, az8, az9, aAa, C1, C2, aAb, aAc, C3, aAd, aAe, aAf, aAg, aAh, aAi, aAj int64
	var C4, C5, C6, C7, C8, aAk, aAl, aAm, aAn, aAo, aAp, aAq, C9, Da, aAr, aAs int64
	var Db, aAt, aAu, iv, Dc, aAv, aAw, Dd, De, Df, Dg, Dh, gz, Di, Dj, Dk int64
	var Dl, Dm, Dn, Do, Dp, gA, Dq, bV, Dr, aAx, aAy, aAz, aAA, aAB, Ds, Dt int64
	var iw, ix, aAC, aAD, aAE, aAF, aAG, aAH, Du, aAI, aAJ, aAK, aAL, aAM, aAN, aAO int64
	var aAP, aAQ, aAR, aAS, aAT, aAU, Dv, aAV, Dw, Dx, aAW, aAX, Dy, aAY, aAZ, aA0 int64
	var aA1, Dz, aA2, DA, DB, iy, DC, aA3, aA4, DD, aA5, aA6, aA7, aA8, aA9, iz int64
	var aBa, aBb, DE, DF, aBc, aBd, aBe, aBf, aBg, DG, DH, iA, iB, DI, DJ, aBh int64
	var aBi, aBj, aBk, aBl, aBm, DK, aBn, aBo, DL, DM, DN, iC, iD, DO, DP, aBp int64
	var aBq, aBr, aBs, aBt, aBu, DQ, aBv, aBw, DR, DS, DT, iE, iF, DU, DV, aBx int64
	var aBy, aBz, aBA, aBB, aBC, DW, aBD, aBE, DX, DY, aBF, aBG, DZ, aBH, aBI, D0 int64
	var aBJ, aBK, aBL, aBM, aBN, D1, D2, aBO, aBP, D3, D4, aBQ, D5, D6, aBR, D7 int64
	var aBS, aBT, aBU, D8, D9, iG, iH, Ea, Eb, aBV, aBW, Ec, aBX, Ed, Ee, aBY int64
	var aBZ, Ef, Eg, Eh, Ei, aB0, aB1, Ej, Ek, aB2, aB3, aB4, aB5, aB6, aB7, El int64
	var Em, aB8, aB9, aCa, aCb, aCc, aCd, aCe, aCf, aCg, aCh, iI, iJ, En, Eo, aCi int64
	var aCj, aCk, aCl, aCm, aCn, aCo, aCp, iK, aCq, aCr, aCs, Ep, Eq, aCt, aCu, Er int64
	var Es, aCv, aCw, Et, aCx, aCy, aCz, aCA, aCB, Eu, Ev, aCC, aCD, Ew, Ex, aCE int64
	var aCF, aCG, Ey, Ez, aCH, EA, aCI, aCJ, aCK, aCL, aCM, aCN, aCO, aCP, aCQ, aCR int64
	var aCS, aCT, aCU, aCV, aCW, iL, iM, aCX, aCY, aCZ, aC0, aC1, aC2, aC3, aC4, EB int64
	var EC, iN, iO, ED, EE, aC5, aC6, aC7, aC8, aC9, aDa, aDb, aDc, aDd, aDe, aDf int64
	var aDg, aDh, aDi, aDj, aDk, iP, aDl, aDm, aDn, aDo, aDp, aDq, aDr, aDs, aDt, aDu int64
	var aDv, aDw, aDx, aDy, aDz, aDA, aDB, aDC, aDD, aDE, aDF, aDG, aDH, aDI, aDJ, EF int64
	var aDK, aDL, aDM, aDN, aDO, EG, aDP, aDQ, aDR, aDS, aDT, aDU, aDV, iQ, iR, EH int64
	var EI, EJ, aDW, aDX, aDY, aDZ, aD0, aD1, aD2, EK, EL, EM, iS, EN, aD3, aD4 int64
	var aD5, aD6, aD7, aD8, aD9, EO, EP, EQ, iT, ER, aEa, aEb, aEc, aEd, aEe, ES int64
	var ET, EU, EV, aEf, aEg, EW, EX, aEh, aEi, aEj, aEk, aEl, aEm, EY, EZ, E0 int64
	var iU, E1, aEn, aEo, aEp, aEq, aEr, aEs, aEt, E2, E3, E4, iV, E5, aEu, aEv int64
	var aEw, aEx, aEy, aEz, aEA, E6, E7, E8, E9, Fa, aEB, aEC, aED, aEE, aEF, aEG int64
	var aEH, Fb, aEI, aEJ, aEK, aEL, aEM, aEN, aEO, aEP, aEQ, aER, aES, aET, aEU, aEV int64
	var aEW, Fc, aEX, aEY, aEZ, aE0, aE1, aE2, aE3, Fd, Fe, Ff, Fg, Fh, aE4, aE5 int64
	var aE6, aE7, aE8, aE9, aFa, Fi, Fj, Fk, Fl, Fm, aFb, aFc, aFd, aFe, aFf, aFg int64
	var aFh, Fn, Fo, aFi, aFj, Fp, aFk, aFl, aFm, aFn, aFo, aFp, aFq, iW, iX, Fq int64
	var Fr, Fs, Ft, Fu, aFr, aFs, aFt, aFu, aFv, aFw, aFx, Fv, Fw, aFy, aFz, aFA int64
	var aFB, aFC, aFD, aFE, aFF, aFG, aFH, aFI, aFJ, aFK, aFL, Fx, Fy, Fz, FA, FB int64
	var aFM, aFN, aFO, aFP, aFQ, aFR, aFS, aFT, aFU, aFV, aFW, aFX, aFY, aFZ, aF0, aF1 int64
	var aF2, FC, aF3, aF4, FD, FE, aF5, aF6, FF, FG, aF7, aF8, FH, FI, aF9, aGa int64
	var FJ, FK, aGb, aGc, FL, aGd, aGe, iY, aGf, aGg, aGh, FM, aGi, aGj, aGk, aGl int64
	var aGm, FN, FO, aGn, aGo, FP, aGp, aGq, aGr, FQ, aGs, aGt, aGu, aGv, aGw, aGx int64
	var aGy, FR, FS, FT, FU, aGz, aGA, FV, aGB, aGC, aGD, aGE, aGF, aGG, aGH, FW int64
	var FX, aGI, aGJ, aGK, aGL, FY, FZ, aGM, aGN, aGO, aGP, aGQ, aGR, aGS, aGT, F0 int64
	var aGU, F1, F2, aGV, aGW, F3, aGX, aGY, aGZ, aG0, aG1, aG2, aG3, aG4, aG5, aG6 int64
	var aG7, aG8, aG9, aHa, aHb, aHc, aHd, aHe, aHf, aHg, aHh, aHi, aHj, aHk, aHl, aHm int64
	var F4, F5, aHn, aHo, aHp, aHq, aHr, F6, aHs, aHt, aHu, aHv, aHw, F7, F8, aHx int64
	var aHy, aHz, aHA, F9, aHB, aHC, aHD, aHE, aHF, aHG, aHH, aHI, aHJ, aHK, aHL, aHM int64
	var aHN, aHO, aHP, aHQ, aHR, aHS, aHT, aHU, aHV, aHW, aHX, Ga, Gb, aHY, aHZ, Gc int64
	var aH0, aH1, aH2, aH3, aH4, aH5, aH6, Gd, Ge, gB, Gf, aH7, aH8, aH9, aIa, aIb int64
	var aIc, aId, aIe, aIf, aIg, aIh, aIi, aIj, aIk, aIl, iZ, aIm, aIn, aIo, Gg, Gh int64
	var aIp, aIq, aIr, aIs, aIt, Gi, aIu, aIv, aIw, aIx, aIy, aIz, aIA, aIB, aIC, aID int64
	var aIE, aIF, aIG int64
	var eg, aIH, aII, aIJ, aIK, aIL, aIM, aIN, aIO, aIP, aIQ, aIR, aIS, aIT, aIU, aIV float64
	var aIW, aIX, aIY, aIZ, aI0, aI1, aI2, aI3, aI4, aI5, aI6, aI7, aI8, aI9, aJa, aJb float64
	var aJc, aJd, aJe, aJf, aJg, aJh, aJi, aJj, aJk, aJl, aJm, aJn, aJo, aJp, aJq, aJr float64
	var aJs, aJt, aJu, aJv, aJw, aJx, aJy, aJz, aJA, aJB, aJC, aJD, aJE, aJF, aJG, aJH float64
	var aJI, aJJ, aJK, aJL, aJM, aJN, aJO, aJP, aJQ, aJR, aJS, aJT, aJU, aJV, aJW, aJX float64
	var aJY, aJZ, aJ0, aJ1, aJ2, p, q, aJ3, aJ4, aJ5, aJ6, Gj, aJ7, aJ8, aJ9, aKa float64
	var Gk, cy, Gl, i0, Gm, aKb, Gn, Go, aKc, aKd, aKe, aKf, aKg, aKh, aKi, aKj float64
	var Gp, Gq, aKk, aKl, aKm, aKn, aKo, aKp, aKq, aKr, Gr, Gs, aKs, aKt, aKu, aKv float64
	var cz, Gt, i1, Gu, Gv, aKw, aKx, aKy, aKz, aKA, aKB, aKC, aKD, aKE, aKF, Gw float64
	var Gx, Gy, aKG, aKH, aKI, aKJ, cA, Gz, i2, GA, aKK, aKL, aKM, aKN, aKO, aKP float64
	var aKQ, aKR, aKS, GB, GC, GD, aKT, aKU, aKV, aKW, cB, GE, i3, GF, GG, GH float64
	var aKX, aKY, aKZ, aK0, aK1, GI, aK2, aK3, aK4, aK5, aK6, aK7, aK8, aK9, aLa, aLb float64
	var aLc, aLd, aLe, aLf, aLg, aLh, GJ, GK, aLi, aLj, aLk, aLl, GL, GM, aLm, cC float64
	var GN, i4, GO, cD, GP, i5, GQ, aLn, aLo, aLp, aLq, GR, aLr, aLs, aLt, aLu float64
	var GS, GT, GU, GV, cE, GW, cF, GX, i6, GY, cG, GZ, i7, G1, aLv, aLw float64
	var aLx, aLy, aLz, aLA, aLB, aLC, aLD, aLE, aLF, aLG, aLH, aLI, aLJ, aLK, aLL, aLM float64
	var aLN, aLO, aLP, aLQ, aLR, aLS, G2, G3, aLT, aLU, aLV, aLW, G4, G5, aLX, cH float64
	var G6, i8, G7, cI, G8, i9, G9, aLY, aLZ, aL0, aL1, Ha, aL2, aL3, aL4, aL5 float64
	var Hb, Hc, Hd, He, cJ, Hf, cK, Hg, ja, Hh, cL, Hi, jb, Hj, aL6, aL7 float64
	var aL8, aL9, Hk, aMa, aMb, aMc, aMd, Hl, aMe, aMf, aMg, aMh, Hm, aMi, aMj, aMk float64
	var aMl, aMm, Hn, aMn, aMo, aMp, aMq, Ho, Hp, Hq, aMr, aMs, aMt, aMu, Hr, Hs float64
	var Ht, aMv, aMw, aMx, aMy, Hu, aMz, aMA, aMB, aMC, Hv, Hw, Hx, aMD, aME, aMF float64
	var aMG, Hy, cM, Hz, jc, HA, aMH, aMI, aMJ, aMK, HB, HC, HD, cN, HE, jd float64
	var HF, aML, aMM, aMN, aMO, cO, HG, je, HH, aMP, aMQ, aMR, aMS, cP, HI, jf float64
	var HJ, aMT, aMU, aMV, aMW, eh, aMX, aMY, aMZ, aM0, aM1, aM2, aM3, aM4, aM5, cQ float64
	var HK, jg, HL, aM6, aM7, aM8, aM9, aNa, aNb, aNc, aNd, cR, HM, jh, HN, aNe float64
	var aNf, aNg, aNh, aNi, aNj, aNk, aNl, aNm, cS, HO, ji, HP, aNn, HQ, HR, aNo float64
	var aNp, aNq, aNr, aNs, aNt, aNu, aNv, HS, aNw, aNx, HT, aNy, HU, HV, cT, HW float64
	var jj, HX, HY, HZ, aNz, aNA, aNB, aNC, cU, H0, jk, H1, aND, aNE, aNF, aNG float64
	var H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, jl, Ic, Id, Ie, If, aNH float64
	var Ig, aNI, Ih, aNJ, Ii, Ij, Ik, aNK, aNL, aNM, aNN, Il, Im, In, cV, Io float64
	var jm, Ip, Iq, Ir, aNO, aNP, aNQ, aNR, Is, aNS, aNT, aNU, aNV, aNW, aNX, aNY float64
	var aNZ, It, aN0, aN1, aN2, aN3, Iu, cW, Iv, jn, Iw, aN4, cX, Ix, jo, Iy float64
	var aN5, cY, Iz, jp, IA, cZ, IB, jq, IC, ID, IE, c0, IF, jr, IG, c1 float64
	var IH, js, II, aN6, aN7, aN8, aN9, IJ, aOa, aOb, aOc, aOd, IK, aOe, aOf, aOg float64
	var aOh, IL, IM, IN, aOi, aOj, aOk, aOl, IO, IP, IQ, aOm, aOn, aOo, aOp, IR float64
	var aOq, aOr, aOs, aOt, IS, IT, IU, aOu, aOv, aOw, aOx, aOy, IV, c2, IW, jt float64
	var IX, aOz, aOA, aOB, aOC, IY, aOD, aOE, aOF, aOG, aOH, IZ, aOI, aOJ, aOK, aOL float64
	var I0, c3, I1, ju, I2, aOM, c4, I3, jv, I4, r, s, t, aON, aOO, aOP float64
	var aOQ, aOR, aOS, aOT, aOU, I5, aOV, aOW, aOX, aOY, aOZ, aO0, aO1, aO2, aO3, aO4 float64
	var aO5, aO6, jw, bW, aO7, aO8, I6, I7, c5, I8, jx, I9, c6, Ja, jy, Jb float64
	var Jc, Jd, jz, Je, aO9, aPa, aPb, aPc, aPd, aPe, aPf, aPg, aPh, Jf, Jg, u float64
	var v, w, x, aPi, aPj, aPk, aPl, y, gC, aPm, Jh, Ji, aPn, aPo, aPp, aPq float64
	var aPr, aPs, aPt, aPu, aPv, aPw, aPx, aPy, aPz, aPA, gD, aPB, aPC, aPD, aPE, aPF float64
	var aPG, aPH, aPI, aPJ, aPK, aPL, aPM, Jj, Jk, bZ, Jl, z, A, aPN, gE, aPO float64
	var Jm, Jn, aPP, aPQ, aPR, aPS, aPT, aPU, aPV, aPW, aPX, aPY, aPZ, aP0, Jo, Jp float64
	var aP1, aP2, Jq, Jr, aP3, aP4, aP5, aP6, aP7, aP8, aP9, aQa, aQb, aQc, aQd, aQe float64
	var aQf, aQg, aQh, aQi, aQj, aQk, aQl, aQm, aQn, aQo, aQp, aQq, aQr, aQs, aQt, aQu float64
	var aQv, aQw, aQx, aQy, aQz, aQA, aQB, aQC, aQD, aQE, aQF, aQG, aQH, aQI, aQJ, aQK float64
	var aQL, aQM, aQN, aQO, aQP, aQQ, aQR, Js, Jt, b0, Ju, c7, Jv, jA, Jw, aQS float64
	var aQT, aQU, aQV, aQW, Jx, Jy, c8, Jz, jB, JA, aQX, aQY, aQZ, aQ0, JB, aQ1 float64
	var aQ2, aQ3, aQ4, jC, JC, JD, JE, c9, JF, jD, JG, JH, JI, da, JJ, jE float64
	var JK float64
	_, _ = JR, JS
	JL = m.G0
	b = JL - 22368
	m.G0 = b
	if 33030144 <= uint32(b+20288) {
		goto cp
	}
	JM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(JM-(b+20288)) < 131073 {
		goto cp
	}
	Fn946(m, b+20288)
	a = m.M
	JN = m.ExcPending
	if JN != 0 {
		goto a
	}
cp:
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
	Z3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Z3
	Z4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Z4
	Fn2673(m, b+20256, b+15568, 87784, 1372904)
	a = m.M
	JO = m.ExcPending
	if JO != 0 {
		goto a
	}
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Z8
	Fn624(m, b+22352, l1, b+15552)
	a = m.M
	JP = m.ExcPending
	if JP != 0 {
		goto a
	}
	Z9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aaa
	Fn2673(m, b+22352, b+15536, 87664, 1372976)
	a = m.M
	JQ = m.ExcPending
	if JQ != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = hk
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aab
	eg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if hk != 1 {
		goto dK
	}
	if base.F64_eq(eg, float64(16)) != 0 {
		goto c
	}
	if base.F64_eq(eg, float64(15)) != 0 {
		goto c
	}
	if base.F64_eq(eg, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(eg, float64(11)) != 0 {
		goto v
	}
c:
	aIF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aIF
	aIG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aIG
	Fn538(m, b+22352, b)
	a = m.M
	Z2 = m.ExcPending
	if Z2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 22368
	return
a:
	return
v:
	hl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hl
	aac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aad
	rx = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hl
	JT = m.G0
	B = JT - 32
	m.G0 = B
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if ry != hl {
		goto dL
	}
	aae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	aIH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	aII = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ej = base.B2i32(aae == 1) & base.F64_eq(aIH, aII)
w:
	m.G0 = B + 32
	if ej != 0 {
		goto c
	}
	hm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hm
	aaj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aaj
	aak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aak
	rz = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = hm
	JV = m.G0
	C = JV - 32
	m.G0 = C
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if rA != hm {
		goto dM
	}
	aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aIL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	aIM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	ek = base.B2i32(aal == 1) & base.F64_eq(aIL, aIM)
x:
	m.G0 = C + 32
	if ek != 0 {
		goto c
	}
	hn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hn
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aar
	rB = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hn
	JX = m.G0
	D = JX - 32
	m.G0 = D
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if rC != hn {
		goto dN
	}
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	aIP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	aIQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	el = base.B2i32(aas == 1) & base.F64_eq(aIP, aIQ)
y:
	m.G0 = D + 32
	if el != 0 {
		goto c
	}
	ho = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ho
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aay
	rD = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ho
	JZ = m.G0
	E = JZ - 32
	m.G0 = E
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if rE != ho {
		goto dO
	}
	aaz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	aIT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	aIU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	em = base.B2i32(aaz == 1) & base.F64_eq(aIT, aIU)
z:
	m.G0 = E + 32
	if em != 0 {
		goto c
	}
	hp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = hp
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aaF
	rF = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = hp
	J1 = m.G0
	F = J1 - 32
	m.G0 = F
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if rG != hp {
		goto dP
	}
	aaG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	aIX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	aIY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	en = base.B2i32(aaG == 1) & base.F64_eq(aIX, aIY)
A:
	m.G0 = F + 32
	if en != 0 {
		goto c
	}
	hq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = hq
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aaL
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aaM
	rH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = hq
	J3 = m.G0
	G = J3 - 32
	m.G0 = G
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if rI != hq {
		goto dQ
	}
	aaN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	aI1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	aI2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	eo = base.B2i32(aaN == 1) & base.F64_eq(aI1, aI2)
B:
	m.G0 = G + 32
	if eo != 0 {
		goto dR
	}
	hr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hr
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = aaS
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = aaT
	rJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = hr
	J5 = m.G0
	H = J5 - 32
	m.G0 = H
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if rK != hr {
		goto dS
	}
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	aI5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	aI6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	ep = base.B2i32(aaU == 1) & base.F64_eq(aI5, aI6)
C:
	m.G0 = H + 32
	if ep != 0 {
		goto dT
	}
	hs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = hs
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = aa0
	rL = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = hs
	J7 = m.G0
	I = J7 - 32
	m.G0 = I
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if rM != hs {
		goto dU
	}
	aa1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	aI9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	aJa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	eq = base.B2i32(aa1 == 1) & base.F64_eq(aI9, aJa)
D:
	m.G0 = I + 32
	if eq != 0 {
		goto dV
	}
	ht = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ht
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = aa7
	rN = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ht
	J9 = m.G0
	J = J9 - 32
	m.G0 = J
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if rO != ht {
		goto dW
	}
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	aJd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	aJe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	er = base.B2i32(aa8 == 1) & base.F64_eq(aJd, aJe)
E:
	m.G0 = J + 32
	if er != 0 {
		goto dX
	}
	hu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = hu
	abd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = abd
	abe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = abe
	rP = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = hu
	Kb = m.G0
	K = Kb - 32
	m.G0 = K
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if rQ != hu {
		goto dY
	}
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	aJh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	aJi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	es = base.B2i32(abf == 1) & base.F64_eq(aJh, aJi)
F:
	m.G0 = K + 32
	if es != 0 {
		goto dZ
	}
	hv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = hv
	abk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = abk
	abl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = abl
	rR = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = hv
	Kd = m.G0
	L = Kd - 32
	m.G0 = L
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if rS != hv {
		goto d0
	}
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	aJl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	aJm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	et = base.B2i32(abm == 1) & base.F64_eq(aJl, aJm)
G:
	m.G0 = L + 32
	if et != 0 {
		goto d1
	}
	hw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = hw
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = abs
	rT = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = hw
	Kf = m.G0
	N = Kf - 32
	m.G0 = N
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if rU != hw {
		goto d2
	}
	abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	aJp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	aJq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	eu = base.B2i32(abt == 1) & base.F64_eq(aJp, aJq)
H:
	m.G0 = N + 32
	if eu != 0 {
		goto d3
	}
	hx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = hx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = abz
	rV = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = hx
	Kh = m.G0
	O = Kh - 32
	m.G0 = O
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if rW != hx {
		goto d4
	}
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	aJt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	aJu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	ev = base.B2i32(abA == 1) & base.F64_eq(aJt, aJu)
I:
	m.G0 = O + 32
	if ev != 0 {
		goto d5
	}
	hy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = hy
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = abG
	rX = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = hy
	Kj = m.G0
	P = Kj - 32
	m.G0 = P
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if rY != hy {
		goto d6
	}
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	aJx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	aJy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	ew = base.B2i32(abH == 1) & base.F64_eq(aJx, aJy)
J:
	m.G0 = P + 32
	if ew != 0 {
		goto d7
	}
	hz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = hz
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = abN
	rZ = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = hz
	Kl = m.G0
	Q = Kl - 32
	m.G0 = Q
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if r0 != hz {
		goto d8
	}
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	aJB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	aJC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	ex = base.B2i32(abO == 1) & base.F64_eq(aJB, aJC)
K:
	m.G0 = Q + 32
	if ex != 0 {
		goto d9
	}
	hA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = hA
	abT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = abU
	r1 = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = hA
	Kn = m.G0
	R = Kn - 32
	m.G0 = R
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if r2 != hA {
		goto ea
	}
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	aJF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	aJG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	ey = base.B2i32(abV == 1) & base.F64_eq(aJF, aJG)
L:
	m.G0 = R + 32
	if ey != 0 {
		goto eb
	}
	hB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = hB
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ab0
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ab1
	r3 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hB
	db = b + 1904
	b2 = b + 1888
	Kp = m.G0
	S = Kp - 32
	m.G0 = S
	r4 = *(*int64)(unsafe.Add(a, uint32(db)+8))
	if r4 != hB {
		goto ec
	}
	ab2 = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	aJJ = *(*float64)(unsafe.Add(a, uint32(db)))
	aJK = *(*float64)(unsafe.Add(a, uint32(b2)))
	ez = base.B2i32(ab2 == 1) & base.F64_eq(aJJ, aJK)
M:
	m.G0 = S + 32
	if ez != 0 {
		goto cq
	}
	hC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = hC
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ab7
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ab8
	r5 = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hC
	dc = b + 1872
	b3 = b + 1856
	Kr = m.G0
	T = Kr - 32
	m.G0 = T
	r6 = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	if r6 != hC {
		goto ed
	}
	ab9 = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	aJN = *(*float64)(unsafe.Add(a, uint32(dc)))
	aJO = *(*float64)(unsafe.Add(a, uint32(b3)))
	eA = base.B2i32(ab9 == 1) & base.F64_eq(aJN, aJO)
N:
	m.G0 = T + 32
	if eA != 0 {
		goto cq
	}
	hD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hD
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = acf
	r7 = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hD
	dd = b + 624
	b4 = b + 608
	Kt = m.G0
	U = Kt - 32
	m.G0 = U
	r8 = *(*int64)(unsafe.Add(a, uint32(dd)+8))
	if r8 != hD {
		goto ee
	}
	acg = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	aJR = *(*float64)(unsafe.Add(a, uint32(dd)))
	aJS = *(*float64)(unsafe.Add(a, uint32(b4)))
	eB = base.B2i32(acg == 1) & base.F64_eq(aJR, aJS)
O:
	m.G0 = U + 32
	if eB != 0 {
		goto ef
	}
	hE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = hE
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = acm
	r9 = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hE
	de = b + 352
	b5 = b + 336
	Kv = m.G0
	V = Kv - 32
	m.G0 = V
	sa = *(*int64)(unsafe.Add(a, uint32(de)+8))
	if sa != hE {
		goto eg
	}
	acn = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	aJV = *(*float64)(unsafe.Add(a, uint32(de)))
	aJW = *(*float64)(unsafe.Add(a, uint32(b5)))
	eC = base.B2i32(acn == 1) & base.F64_eq(aJV, aJW)
P:
	m.G0 = V + 32
	if eC != 0 {
		goto eh
	}
	hF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = hF
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = act
	sb = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = sb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hF
	df = b + 320
	b6 = b + 304
	Kx = m.G0
	W = Kx - 32
	m.G0 = W
	sc = *(*int64)(unsafe.Add(a, uint32(df)+8))
	if sc != hF {
		goto ei
	}
	acu = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	aJZ = *(*float64)(unsafe.Add(a, uint32(df)))
	aJ0 = *(*float64)(unsafe.Add(a, uint32(b6)))
	eD = base.B2i32(acu == 1) & base.F64_eq(aJZ, aJ0)
Q:
	m.G0 = W + 32
	if eD != 0 {
		goto ej
	}
	acz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = acz
	acA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = acA
	Fn2673(m, b+22352, b+192, 87664, 1401920)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = acB
	acC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = acC
	KA = *(*int32)(unsafe.Add(a, _consts[155]))
	kl = 72
	km = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(km<<1)+uint32(_consts[157]))))
	gF = km * 12
	eE = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[158])))
	KB = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[159])))
	if uint32(KB) <= uint32(eE) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[158]))) = eE + kn
	KC = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(KC+int32(uint32(eE)>>4)))) = uint8(kl)
	b7 = eE
el:
	eF = KA + b7
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = b7 + 16
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	sd = 4639692778610098176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = sd
	se = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = se
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = se
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sd
	ko = b + 176
	p = *(*float64)(unsafe.Add(a, uint32(ko)))
	sf = *(*int64)(unsafe.Add(a, uint32(ko)+8))
	sg = sf + -1
	if 3 < uint64(sg) {
		goto R
	}
	switch base.I32_wrap_i64(sg) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto em
	}
	sh = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(sh) {
		goto en
	}
	si = sh
eo:
	gk = si
cr:
	KG = 0
	KH = *(*int32)(unsafe.Add(a, _consts[155]))
	ks = KH + b7
	*(*int32)(unsafe.Add(a, uint32(ks))) = 1
	if gk == 0 {
		goto ep
	}
	sk = gk
eq:
	*(*int64)(unsafe.Add(a, uint32(ks+KG)+16)) = sk
	acD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = acD
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = acE
	kt = b + 160
	q = *(*float64)(unsafe.Add(a, uint32(kt)))
	sl = *(*int64)(unsafe.Add(a, uint32(kt)+8))
	sm = sl + -1
	if 3 < uint64(sm) {
		goto S
	}
	switch base.I32_wrap_i64(sm) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto er
	}
	sn = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(sn) {
		goto es
	}
	so = sn
et:
	gl = so
cs:
	KK = *(*int32)(unsafe.Add(a, _consts[155]))
	kx = KK + b7
	*(*int32)(unsafe.Add(a, uint32(kx))) = 2
	if gl == 0 {
		goto eu
	}
	sq = gl
ev:
	*(*int64)(unsafe.Add(a, uint32(kx+8)+16)) = sq
	*(*int32)(unsafe.Add(a, uint32(eF))) = 2
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bM
	sr = 4639692778610098176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = sr
	ss = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ss
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.F64_convert_i32_u(b7)
	st = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = st
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = st
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = acF
	Fn840(m, b+22352, b+144, b+128, b+112, b+96)
	a = m.M
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sv
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = su
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn1108(m, b+15632, b+80, b+64, b+48, b+32)
	a = m.M
	KM = m.ExcPending
	if KM != 0 {
		goto a
	}
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = acH
	Fn2560(m, b+16)
	a = m.M
	KN = m.ExcPending
	if KN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	ei = base.I32_trunc_sat_f64_u(eg)
	b1 = base.I32_wrap_i64(hk)
	JR = base.B2i32(b1 != 1)
	if b1 != 1 {
		goto ew
	}
	if ei == 16 {
		goto c
	}
ew:
	if b1 != 1 {
		goto ex
	}
	if ei == 15 {
		goto c
	}
ex:
	JS = base.B2i32(b1 != 1)
	if b1 != 1 {
		goto ey
	}
	if ei == 0 {
		goto c
	}
ey:
	if b1 != 1 {
		goto v
	}
	if ei == 11 {
		goto c
	}
	goto v
dL:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	jG = base.I32_wrap_i64(ry)
	if jG&-129 != 67 {
		goto ez
	}
	if jF&-129 == 67 {
		aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = aaf
		aag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = aag
		aah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(B))) = aah
		aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = aai
		JU = Fn2655(m, B+16, B)
		a = m.M
		ej = JU
		goto w
	}
ez:
	if jG != jF {
		ej = 0
		goto w
	}
	aIJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	aIK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ej = base.B2i32(base.I32_trunc_sat_f64_u(aIJ) == base.I32_trunc_sat_f64_u(aIK))
	goto w
dM:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	jI = base.I32_wrap_i64(rA)
	if jI&-129 != 67 {
		goto eA
	}
	if jH&-129 == 67 {
		aam = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = aam
		aan = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = aan
		aao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		*(*int64)(unsafe.Add(a, uint32(C))) = aao
		aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = aap
		JW = Fn2655(m, C+16, C)
		a = m.M
		ek = JW
		goto x
	}
eA:
	if jI != jH {
		ek = 0
		goto x
	}
	aIN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	aIO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	ek = base.B2i32(base.I32_trunc_sat_f64_u(aIN) == base.I32_trunc_sat_f64_u(aIO))
	goto x
dN:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	jK = base.I32_wrap_i64(rC)
	if jK&-129 != 67 {
		goto eB
	}
	if jJ&-129 == 67 {
		aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = aat
		aau = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = aau
		aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
		*(*int64)(unsafe.Add(a, uint32(D))) = aav
		aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = aaw
		JY = Fn2655(m, D+16, D)
		a = m.M
		el = JY
		goto y
	}
eB:
	if jK != jJ {
		el = 0
		goto y
	}
	aIR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	aIS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	el = base.B2i32(base.I32_trunc_sat_f64_u(aIR) == base.I32_trunc_sat_f64_u(aIS))
	goto y
dO:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	jM = base.I32_wrap_i64(rE)
	if jM&-129 != 67 {
		goto eC
	}
	if jL&-129 == 67 {
		aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = aaA
		aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = aaB
		aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
		*(*int64)(unsafe.Add(a, uint32(E))) = aaC
		aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = aaD
		J0 = Fn2655(m, E+16, E)
		a = m.M
		em = J0
		goto z
	}
eC:
	if jM != jL {
		em = 0
		goto z
	}
	aIV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	aIW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	em = base.B2i32(base.I32_trunc_sat_f64_u(aIV) == base.I32_trunc_sat_f64_u(aIW))
	goto z
dP:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	jO = base.I32_wrap_i64(rG)
	if jO&-129 != 67 {
		goto eD
	}
	if jN&-129 == 67 {
		aaH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = aaH
		aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = aaI
		aaJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
		*(*int64)(unsafe.Add(a, uint32(F))) = aaJ
		aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = aaK
		J2 = Fn2655(m, F+16, F)
		a = m.M
		en = J2
		goto A
	}
eD:
	if jO != jN {
		en = 0
		goto A
	}
	aIZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	aI0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	en = base.B2i32(base.I32_trunc_sat_f64_u(aIZ) == base.I32_trunc_sat_f64_u(aI0))
	goto A
eE:
	Fn2562(m, 42, 67664)
	a = m.M
	Z1 = m.ExcPending
	if Z1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aID = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = aID
	aIE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = aIE
	Fn538(m, b+22352, b+14576)
	a = m.M
	Z0 = m.ExcPending
	if Z0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
U:
	Ga = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Ga
	Gb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = Gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Ga
	aHY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = aHY
	aHZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = aHZ
	ZL = m.G0
	bL = ZL - 32
	m.G0 = bL
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if Gc != 1 {
		goto eF
	}
	aH0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	aQ1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	aQ2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	gj = base.B2i32(aH0 == 1) & base.F64_eq(aQ1, aQ2)
V:
	m.G0 = bL + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	jC = base.F64_convert_i32_s(gj)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jC
	JC = float64(0)
	if base.F64_gt(jC, JC)|base.F64_lt(jC, JC) != 0 {
		goto eG
	}
	aH5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = aH5
	aH6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = aH6
	Fn2673(m, b+22352, b+14768, 87816, 1377224)
	a = m.M
	ZN = m.ExcPending
	if ZN != 0 {
		goto a
	}
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Gd
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ge
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = Ge
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = Gd
	Fn2673(m, b+22352, b+14752, 93952, 1377296)
	a = m.M
	ZO = m.ExcPending
	if ZO != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gB
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gB
	if 1 < uint64(gB+-1) {
		goto eH
	}
	JD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	JE = float64(0)
	if base.F64_gt(JD, JE)|base.F64_lt(JD, JE) == 1 {
		goto ct
	}
W:
	aIk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aIk
	aIl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aIl
eG:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iZ
	aIm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aIm
	if 1 < uint64(iZ+-1) {
		goto eI
	}
	JH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	JI = float64(0)
	if base.F64_gt(JH, JI)|base.F64_lt(JH, JI) != 1 {
		goto X
	}
cu:
	aIB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aIB
	aIC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aIC
	goto T
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	aHv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = aHv
	aHw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = aHw
	Fn2673(m, b+22352, b+14048, 87856, 1379744)
	a = m.M
	ZF = m.ExcPending
	if ZF != 0 {
		goto a
	}
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F8
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = F7
	*(*int64)(unsafe.Add(a, uint32(l2))) = F8
	aHx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = aHx
	aHy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = aHy
	aHz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = aHz
	aHA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = aHA
	ZG = m.G0
	bK = ZG - 32
	m.G0 = bK
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	if F9 != 1 {
		goto eJ
	}
	aHB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	aQX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	aQY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	ef = base.B2i32(aHB == 1) & base.F64_eq(aQX, aQY)
Z:
	m.G0 = bK + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if ef != 0 {
		goto eK
	}
	JB = float64(1)
eL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = JB
	if ef != 0 {
		goto eM
	}
	aHG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = aHG
	aHH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = aHH
	Fn420(m, b+22352, b+14000)
	a = m.M
	ZI = m.ExcPending
	if ZI != 0 {
		goto a
	}
	aHI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aHI
	aHJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aHJ
eM:
	aHK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = aHK
	aHL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = aHL
	Fn538(m, b+22352, b+13984)
	a = m.M
	ZJ = m.ExcPending
	if ZJ != 0 {
		goto a
	}
	aHM = *(*int64)(unsafe.Add(a, uint32(l3)))
	aHN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aHO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = aHO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = aHN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = aHM
	aHP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = aHP
	aHQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aHR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aHS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = aHS
	aHT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = aHT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = aHR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = aHQ
	aHU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = aHU
	aHV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = aHV
	Fn89(m, b+22352, l1, b+13968, b+13952, b+13936, b+13920, b+13904)
	a = m.M
	ZK = m.ExcPending
	if ZK != 0 {
		goto a
	}
	aHW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aHW
	aHX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aHX
	goto m
eN:
	Fn2562(m, 42, 67664)
	a = m.M
	ZE = m.ExcPending
	if ZE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	Fn2562(m, 42, 67664)
	a = m.M
	ZD = m.ExcPending
	if ZD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aHl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = aHl
	aHm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = aHm
	Fn538(m, b+22352, b+13520)
	a = m.M
	Zy = m.ExcPending
	if Zy != 0 {
		goto a
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Zz == 0 {
		goto eN
	}
	F4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = F4
	F5 = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = F5
	aHn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = aHn
	aHo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = aHo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = F5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = F4
	Fn1266(m, b+20096, b+13504, b+13488, 1568779969)
	a = m.M
	ZA = m.ExcPending
	if ZA != 0 {
		goto a
	}
	aHp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if aHp == 1 {
		rk = b + 20096
		goto eP
	}
	aHq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = aHq
	aHr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = aHr
	Fn1125(m, b+22336, b+13472)
	a = m.M
	ZB = m.ExcPending
	if ZB != 0 {
		goto a
	}
	rk = b + 22336
eP:
	c8 = *(*float64)(unsafe.Add(a, uint32(rk)))
	if base.F64_lt(base.F64_abs(c8), float64(9.223372036854776e+18)) == 0 {
		goto eQ
	}
	rm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
eR:
	F6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = F6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = base.F64_convert_i32_s(rm & -33554433)
	aHs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = aHs
	aHt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = aHt
	aHu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = aHu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = F6
	Fn1576(m, b+22352, b+13456, 87888, b+13440, 1382120, 1)
	a = m.M
	ZC = m.ExcPending
	if ZC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Gv
	F0 = int64(*(*uint8)(unsafe.Add(a, uint32(eL)+432)))
	aQW = *(*float64)(unsafe.Add(a, uint32(eL)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aQW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = F0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = F0
	aGU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = aGU
	Fn2673(m, b+22352, b+13680, 69896, 1380248)
	a = m.M
	Zq = m.ExcPending
	if Zq != 0 {
		goto a
	}
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = F1
	*(*int64)(unsafe.Add(a, uint32(l2))) = F2
	aGV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = aGV
	aGW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = aGW
	Fn823(m, b+19168, l1, b+13664)
	a = m.M
	Zr = m.ExcPending
	if Zr != 0 {
		goto a
	}
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if 1 < uint64(F3+-1) {
		goto eS
	}
	Jx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	Jy = float64(0)
	if base.F64_gt(Jx, Jy)|base.F64_lt(Jx, Jy) == 1 {
		goto cw
	}
cx:
	aG3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = aG3
	aG4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = aG4
	aG5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aG5
	aG6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = aG6
	aG7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aG7
	aG8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aG8
	Fn423(m, b+22352, b, b+13616, b+13600, b+13584)
	a = m.M
	Zu = m.ExcPending
	if Zu != 0 {
		goto a
	}
	aG9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aG9
	aHa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aHa
	Zv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Zv == 0 {
		goto eO
	}
	aHb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = aHb
	aHc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = aHc
	aHd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = aHd
	aHe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = aHe
	Fn1576(m, b+22352, b+13568, 87736, b+13552, 1382048, 1)
	a = m.M
	Zw = m.ExcPending
	if Zw != 0 {
		goto a
	}
	aHf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aHf
	aHg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aHg
	aHh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = aHh
	aHi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = aHi
	Fn420(m, b+22352, b+13536)
	a = m.M
	Zx = m.ExcPending
	if Zx != 0 {
		goto a
	}
	aHj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aHj
	aHk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aHk
	goto n
j:
	aGl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = aGl
	aGm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = aGm
	Fn538(m, b+22352, b+10352)
	a = m.M
	Ze = m.ExcPending
	if Ze != 0 {
		goto a
	}
	Zf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Zf == 0 {
		goto eT
	}
	FN = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = FN
	FO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = FO
	aGn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = aGn
	aGo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = aGo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = FN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = FO
	Fn1266(m, b+22352, b+10336, b+10320, 1568779969)
	a = m.M
	Zg = m.ExcPending
	if Zg != 0 {
		goto a
	}
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = FP
	aGp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aGp
	if FP == 1 {
		rf = b + 20080
		goto eU
	}
	aGq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = aGq
	aGr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = aGr
	Fn1125(m, b+22336, b+10304)
	a = m.M
	Zh = m.ExcPending
	if Zh != 0 {
		goto a
	}
	rf = b + 22336
eU:
	c7 = *(*float64)(unsafe.Add(a, uint32(rf)))
	if base.F64_lt(base.F64_abs(c7), float64(9.223372036854776e+18)) == 0 {
		goto eV
	}
	rh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
eW:
	FQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = FQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.F64_convert_i32_s(rh & -33554433)
	aGs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = aGs
	aGt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aGt
	aGu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aGu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = FQ
	Fn1576(m, b+22352, b+10288, 87888, b+10272, 1385720, 1)
	a = m.M
	Zi = m.ExcPending
	if Zi != 0 {
		goto a
	}
	aGv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aGv
	aGw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aGw
	aGx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = aGx
	aGy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = aGy
	Fn2673(m, b+22352, b+10256, 68552, 1385792)
	a = m.M
	Zj = m.ExcPending
	if Zj != 0 {
		goto a
	}
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = FS
	FT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = FT
	FU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = FU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = FU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = FT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = FS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = FR
	aGz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = aGz
	aGA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = aGA
	Zk = m.G0
	bJ = Zk - 32
	m.G0 = bJ
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	if FV != 1 {
		goto eX
	}
	aGB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	aQS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	aQT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	gi = base.B2i32(aGB == 1) & base.F64_eq(aQS, aQT)
aa:
	m.G0 = bJ + 32
	if gi == 0 {
		goto eY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 0
eZ:
	aGI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aGI
	aGJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aGJ
	aGK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = aGK
	aGL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = aGL
	Fn2673(m, b+22352, b+10192, 87784, 1385936)
	a = m.M
	Zn = m.ExcPending
	if Zn != 0 {
		goto a
	}
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = FZ
	aGM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = aGM
	aGN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = aGN
	aGO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = aGO
	aGP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = aGP
	aGQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = aGQ
	aGR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = aGR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = FY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = FZ
	aGS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = aGS
	aGT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = aGT
	Fn89(m, b+22352, l1, b+10176, b+10160, b+10144, b+10128, b+10112)
	a = m.M
	Zo = m.ExcPending
	if Zo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	gE = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gE
	bX = *(*int32)(unsafe.Add(a, _consts[155]))
	bs = bX + l1
	Dv = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+432)))
	aPO = *(*float64)(unsafe.Add(a, uint32(bs)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aPO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = Dv
	aAV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = aAV
	Fn2673(m, b+22352, b+12928, 69896, 1382552)
	a = m.M
	Wu = m.ExcPending
	if Wu != 0 {
		goto a
	}
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Dw
	aAW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = aAW
	aAX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aAX
	Fn823(m, b+18912, l1, b+12912)
	a = m.M
	Wv = m.ExcPending
	if Wv != 0 {
		goto a
	}
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	if 1 < uint64(Dy+-1) {
		goto e0
	}
	Jm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	Jn = float64(0)
	if base.F64_gt(Jm, Jn)|base.F64_lt(Jm, Jn) == 1 {
		goto cz
	}
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gE
	Dz = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+400)))
	aPP = *(*float64)(unsafe.Add(a, uint32(bs)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aPP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = Dz
	aA2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = aA2
	Fn2673(m, b+22352, b+12864, 69896, 1382624)
	a = m.M
	Wy = m.ExcPending
	if Wy != 0 {
		goto a
	}
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = DB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = DB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = DA
	Fn422(m, b+20112, b+12848)
	a = m.M
	Wz = m.ExcPending
	if Wz != 0 {
		goto a
	}
	iy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = iy
	DC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = DC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = DC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = iy
	aA3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = aA3
	aA4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = aA4
	WA = m.G0
	bt = WA - 32
	m.G0 = bt
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	if DD != iy {
		goto e1
	}
	aA5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	aPQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	aPR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	fV = base.B2i32(aA5 == 1) & base.F64_eq(aPQ, aPR)
ab:
	m.G0 = bt + 32
	if fV != 0 {
		goto e2
	}
	iz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = iz
	aBa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = aBa
	aBb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = aBb
	DE = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = DE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = DE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = iz
	WC = m.G0
	bu = WC - 32
	m.G0 = bu
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	if DF != iz {
		goto e3
	}
	aBc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	aPU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	aPV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	fW = base.B2i32(aBc == 1) & base.F64_eq(aPU, aPV)
ac:
	m.G0 = bu + 32
	if fW == 0 {
		goto e4
	}
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = DH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = DH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = DG
	Fn2673(m, b+22352, b+12688, 109656, 1382768)
	a = m.M
	WE = m.ExcPending
	if WE != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iA
	DI = 4682273565418979328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = DI
	DJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = DJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = DJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = DI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = iA
	aBh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = aBh
	aBi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = aBi
	aBj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = aBj
	aBk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = aBk
	Fn1735(m, b+22352, b+12672, b+12656, b+12640, b+12624)
	a = m.M
	WF = m.ExcPending
	if WF != 0 {
		goto a
	}
	aBl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aBl
	aBm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aBm
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gE
	EF = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+688)))
	aP3 = *(*float64)(unsafe.Add(a, uint32(bs)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aP3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = EF
	aDK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = aDK
	aDL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = aDL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = EF
	aDM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = aDM
	aDN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = aDN
	aDO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = aDO
	Fn1731(m, b+22352, b+11520, b+11504, b+11488)
	a = m.M
	X4 = m.ExcPending
	if X4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gE
	EG = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+704)))
	aP4 = *(*float64)(unsafe.Add(a, uint32(bs)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aP4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = EG
	aDP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = aDP
	aDQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = aDQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = EG
	aDR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = aDR
	aDS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = aDS
	aDT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = aDT
	Fn1731(m, b+22352, b+11472, b+11456, b+11440)
	a = m.M
	X5 = m.ExcPending
	if X5 != 0 {
		goto a
	}
	aDU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = aDU
	aDV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = aDV
	Fn2673(m, b+22352, b+11424, 87720, 1384208)
	a = m.M
	X6 = m.ExcPending
	if X6 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iR
	EH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = EH
	EI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = EI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = EH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = EI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = iQ
	X7 = m.G0
	bx = X7 - 32
	m.G0 = bx
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if EJ != 1 {
		goto e5
	}
	aDW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	aP5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	aP6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	f6 = base.B2i32(aDW == 1) & base.F64_eq(aP5, aP6)
ad:
	m.G0 = bx + 32
	if f6 != 0 {
		goto o
	}
e6:
	aD1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = aD1
	aD2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = aD2
	Fn2673(m, b+22352, b+11376, 87664, 1384280)
	a = m.M
	X9 = m.ExcPending
	if X9 != 0 {
		goto a
	}
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = EL
	EM = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = EM
	iS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = EM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = EL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = EK
	Ya = m.G0
	by = Ya - 32
	m.G0 = by
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	if EN != iS {
		goto e7
	}
	aD3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	aP9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	aQa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	f7 = base.B2i32(aD3 == 1) & base.F64_eq(aP9, aQa)
ae:
	m.G0 = by + 32
	if f7 != 0 {
		goto e8
	}
	aD8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = aD8
	aD9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = aD9
	Fn2673(m, b+22352, b+11328, 87664, 1384352)
	a = m.M
	Yc = m.ExcPending
	if Yc != 0 {
		goto a
	}
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = EP
	EQ = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = EQ
	iT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = EQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = EP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = EO
	Yd = m.G0
	bz = Yd - 32
	m.G0 = bz
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	if ER != iT {
		goto e9
	}
	aEa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	aQd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	aQe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	f8 = base.B2i32(aEa == 1) & base.F64_eq(aQd, aQe)
af:
	m.G0 = bz + 32
	if f8 == 0 {
		goto fa
	}
e8:
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ET
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ET
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = ES
	Fn2673(m, b+22352, b+11280, 97168, 1384424)
	a = m.M
	Yf = m.ExcPending
	if Yf != 0 {
		goto a
	}
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = EV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = EV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = EU
	aEf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = aEf
	aEg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = aEg
	Fn2673(m, b+22352, b+11264, 87736, 1384496)
	a = m.M
	Yg = m.ExcPending
	if Yg != 0 {
		goto a
	}
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = EX
	aEh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = aEh
	aEi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = aEi
	aEj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = aEj
	aEk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = aEk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = EX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = EW
	Fn1728(m, b+22352, b+11248, b+11232, b+11216)
	a = m.M
	Yh = m.ExcPending
	if Yh != 0 {
		goto a
	}
ag:
	aET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = aET
	aEU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = aEU
	aEV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = aEV
	aEW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = aEW
	Yv = m.G0
	bD = Yv - 32
	m.G0 = bD
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	if Fc != 1 {
		goto fb
	}
	aEX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	aQt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	aQu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	gc = base.B2i32(aEX == 1) & base.F64_eq(aQt, aQu)
ah:
	m.G0 = bD + 32
	if gc != 0 {
		goto o
	}
	aE2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = aE2
	aE3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = aE3
	Fn2673(m, b+22352, b+11024, 87688, 1385000)
	a = m.M
	Yx = m.ExcPending
	if Yx != 0 {
		goto a
	}
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Fe
	Ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = Ff
	Fg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = Fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = Ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = Fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = Fd
	Yy = m.G0
	bE = Yy - 32
	m.G0 = bE
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370])))
	if Fh != 1 {
		goto fc
	}
	aE4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
	aQx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[369])))
	aQy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
	gd = base.B2i32(aE4 == 1) & base.F64_eq(aQx, aQy)
ai:
	m.G0 = bE + 32
	if gd == 0 {
		goto fd
	}
fe:
	aE9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = aE9
	aFa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = aFa
	Fn2673(m, b+22352, b+10976, 4488, 1385072)
	a = m.M
	YA = m.ExcPending
	if YA != 0 {
		goto a
	}
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Fj
	Fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = Fk
	Fl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = Fl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = Fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = Fl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = Fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = Fi
	YB = m.G0
	bF = YB - 32
	m.G0 = bF
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	if Fm != 1 {
		goto ff
	}
	aFb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	aQB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	aQC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	ge = base.B2i32(aFb == 1) & base.F64_eq(aQB, aQC)
aj:
	m.G0 = bF + 32
	if ge != 0 {
		goto o
	}
	aFg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = aFg
	aFh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = aFh
	Fn2673(m, b+22352, b+10928, 4488, 1385144)
	a = m.M
	YD = m.ExcPending
	if YD != 0 {
		goto a
	}
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = Fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = Fn
	aFi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = aFi
	aFj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = aFj
	YE = m.G0
	bG = YE - 32
	m.G0 = bG
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384])))
	if Fp != 1 {
		goto fg
	}
	aFk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386])))
	aQF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	aQG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	gf = base.B2i32(aFk == 1) & base.F64_eq(aQF, aQG)
ak:
	m.G0 = bG + 32
	if gf != 0 {
		goto o
	}
	aFp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = aFp
	aFq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = aFq
	Fn2673(m, b+22352, b+10880, 4488, 1385216)
	a = m.M
	YG = m.ExcPending
	if YG != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = iW
	Fn2673(m, b+22352, b+10864, 87688, 1385000)
	a = m.M
	YH = m.ExcPending
	if YH != 0 {
		goto a
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Fr
	Fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = Fs
	Ft = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = Ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = Ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = Fr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = Fq
	YI = m.G0
	bH = YI - 32
	m.G0 = bH
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	if Fu != 1 {
		goto fh
	}
	aFr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	aQJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	aQK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	gg = base.B2i32(aFr == 1) & base.F64_eq(aQJ, aQK)
al:
	m.G0 = bH + 32
	if gg != 0 {
		goto fe
	}
fd:
	aFw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = aFw
	aFx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = aFx
	Fn2673(m, b+22352, b+10816, 87688, 1385288)
	a = m.M
	YK = m.ExcPending
	if YK != 0 {
		goto a
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Fv
	aFy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = aFy
	aFz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = aFz
	Fn2673(m, b+22352, b+10800, 4488, 1385360)
	a = m.M
	YL = m.ExcPending
	if YL != 0 {
		goto a
	}
	aFA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aFA
	aFB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aFB
	YM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if YM == 0 {
		goto fi
	}
	aFC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = aFC
	aFD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = aFD
	aFE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = aFE
	aFF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = aFF
	Fn1576(m, b+22352, b+10784, 4488, b+10768, 1385432, 1)
	a = m.M
	YN = m.ExcPending
	if YN != 0 {
		goto a
	}
	aFG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aFG
	aFH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aFH
	aFI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = aFI
	aFJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = aFJ
	Fn2673(m, b+22352, b+10752, 87688, 1385504)
	a = m.M
	YO = m.ExcPending
	if YO != 0 {
		goto a
	}
	aFK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aFK
	aFL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aFL
	hj = b + 20240
fj:
	Fx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = Fx
	Fy = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(hj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(hj)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = FA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Fx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = FA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = Fz
	YP = m.G0
	bI = YP - 32
	m.G0 = bI
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	if FB != 1 {
		goto fk
	}
	aFM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	aQN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	aQO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	gh = base.B2i32(aFM == 1) & base.F64_eq(aQN, aQO)
am:
	m.G0 = bI + 32
	if gh == 0 {
		goto e6
	}
o:
	YR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if YR == 0 {
		goto fl
	}
	aFR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = aFR
	aFS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = aFS
	aFT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = aFT
	aFU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = aFU
	Fn1576(m, b+22352, b+10640, 87736, b+10624, 1385576, 1)
	a = m.M
	YS = m.ExcPending
	if YS != 0 {
		goto a
	}
	aFV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aFV
	aFW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aFW
	aFX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = aFX
	aFY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = aFY
	aFZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = aFZ
	aF0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = aF0
	aF1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = aF1
	aF2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = aF2
	Fn304(m, b+22352, l1, b+10608, b+10592, b+10576)
	a = m.M
	YT = m.ExcPending
	if YT != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ee|128 != 195 {
		goto d
	}
	aQR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	o = bX + base.I32_trunc_sat_f64_u(aQR)
	YU = *(*int32)(unsafe.Add(a, uint32(o)))
	switch YU + -3 {
	case 0:
		goto fm
	default:
	case 2:
		goto fn
	case 3:
		goto fo
	case 5:
		goto fp
	}
d:
	b0 = float64(0)
p:
	FM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = FM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = FM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b0
	aGi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aGi
	Ju = float64(0)
	if base.F64_gt(b0, Ju)|base.F64_lt(b0, Ju) != 1 {
		goto j
	}
	aGj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = aGj
	aGk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = aGk
	Fn420(m, b+22352, b+10368)
	a = m.M
	Zd = m.ExcPending
	if Zd != 0 {
		goto a
	}
	goto j
fq:
	Fn2562(m, 42, 67664)
	a = m.M
	Wt = m.ExcPending
	if Wt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aAT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = aAT
	aAU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = aAU
	Fn538(m, b+22352, b+8752)
	a = m.M
	Ws = m.ExcPending
	if Ws != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	azh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if azh&4294967167 == 67 {
		goto cB
	}
	azi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = azi
	azj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = azj
	Fn2673(m, b+22352, b+9664, 87736, 1386152)
	a = m.M
	Vy = m.ExcPending
	if Vy != 0 {
		goto a
	}
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Cq
	Cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = Cr
	Cs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = Cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = Cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = Cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Cp
	Vz = m.G0
	bk = Vz - 32
	m.G0 = bk
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	if Ct != 1 {
		goto fr
	}
	azk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	aPi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[427])))
	aPj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	fK = base.B2i32(azk == 1) & base.F64_eq(aPi, aPj)
an:
	m.G0 = bk + 32
	if fK == 0 {
		goto cB
	}
	VB = *(*int32)(unsafe.Add(a, _consts[155]))
	pT = 72
	pU = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(pU<<1)+uint32(_consts[157]))))
	g2 = pU * 12
	fL = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[158])))
	VC = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[159])))
	if uint32(VC) <= uint32(fL) {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[158]))) = fL + pV
	VD = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(VD+int32(uint32(fL)>>4)))) = uint8(pT)
	eb = fL
ft:
	fM = VB + eb
	*(*int64)(unsafe.Add(a, uint32(fM)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = eb + 16
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	Cu = 4640044622330986496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Cu
	Cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = Cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = Cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = Cu
	y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	Cx = Cw + -1
	if 3 < uint64(Cx) {
		goto ao
	}
	switch base.I32_wrap_i64(Cx) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto fu
	}
	Cy = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(Cy) {
		goto fv
	}
	Cz = Cy
fw:
	gy = Cz
cC:
	VH = 0
	VI = *(*int32)(unsafe.Add(a, _consts[155]))
	pZ = VI + eb
	*(*int32)(unsafe.Add(a, uint32(pZ))) = 1
	if gy == 0 {
		goto fx
	}
	CB = gy
fy:
	*(*int64)(unsafe.Add(a, uint32(pZ+VH)+16)) = CB
	*(*int32)(unsafe.Add(a, uint32(fM))) = 1
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = bU
	CC = 4640044622330986496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = CC
	CD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = CD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = base.F64_convert_i32_u(eb)
	CE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = CE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = CD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = CC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = CE
	azp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = azp
	Fn840(m, b+22352, b+9600, b+9584, b+9568, b+9552)
	a = m.M
	VJ = m.ExcPending
	if VJ != 0 {
		goto a
	}
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CG
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = CF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = CG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = n
	Fn1108(m, b+18272, b+9536, b+9520, b+9504, b+9488)
	a = m.M
	VK = m.ExcPending
	if VK != 0 {
		goto a
	}
	azq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = azq
	azr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = azr
	Fn2560(m, b+9472)
	a = m.M
	VL = m.ExcPending
	if VL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Vn = *(*int32)(unsafe.Add(a, _consts[155]))
	pK = 72
	pL = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL<<1)+uint32(_consts[157]))))
	g0 = pL * 12
	fI = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[158])))
	Vo = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[159])))
	if uint32(Vo) <= uint32(fI) {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[158]))) = fI + pM
	Vp = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(Vp+int32(uint32(fI)>>4)))) = uint8(pK)
	ea = fI
fA:
	fJ = Vn + ea
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = ea + 16
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	Cc = 4644301931353735168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Cc
	Cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = Cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Cc
	x = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471])))
	Cf = Ce + -1
	if 3 < uint64(Cf) {
		goto aq
	}
	switch base.I32_wrap_i64(Cf) {
	default:
	case 1, 2:
		goto aq
	case 3:
		goto fB
	}
	Cg = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(Cg) {
		goto fC
	}
	Ch = Cg
fD:
	gx = Ch
cD:
	Vt = 0
	Vu = *(*int32)(unsafe.Add(a, _consts[155]))
	pQ = Vu + ea
	*(*int32)(unsafe.Add(a, uint32(pQ))) = 1
	if gx == 0 {
		goto fE
	}
	Cj = gx
fF:
	*(*int64)(unsafe.Add(a, uint32(pQ+Vt)+16)) = Cj
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 1
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = bT
	Ck = 4644301931353735168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = Ck
	Cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = Cl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = base.F64_convert_i32_u(ea)
	Cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = Cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = Cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Cm
	aze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = aze
	Fn840(m, b+22352, b+8064, b+8048, b+8032, b+8016)
	a = m.M
	Vv = m.ExcPending
	if Vv != 0 {
		goto a
	}
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Co
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = Cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = Co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = l
	Fn1108(m, b+17904, b+8000, b+7984, b+7968, b+7952)
	a = m.M
	Vw = m.ExcPending
	if Vw != 0 {
		goto a
	}
	azf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = azf
	azg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = azg
	Fn2560(m, b+7936)
	a = m.M
	Vx = m.ExcPending
	if Vx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Vc = *(*int32)(unsafe.Add(a, _consts[155]))
	pD = 72
	pE = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(pE<<1)+uint32(_consts[157]))))
	gY = pE * 12
	fG = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[158])))
	Vd = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[159])))
	if uint32(Vd) <= uint32(fG) {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[158]))) = fG + pF
	Ve = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(Ve+int32(uint32(fG)>>4)))) = uint8(pD)
	d9 = fG
fH:
	fH = Vc + d9
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = d9 + 16
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	BZ = 4648110639632351232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = BZ
	B0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = B0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = B0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = BZ
	w = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[510])))
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	B2 = B1 + -1
	if 3 < uint64(B2) {
		goto as
	}
	switch base.I32_wrap_i64(B2) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto fI
	}
	B3 = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(B3) {
		goto fJ
	}
	B4 = B3
fK:
	gw = B4
cE:
	Vi = 0
	Vj = *(*int32)(unsafe.Add(a, _consts[155]))
	pJ = Vj + d9
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 1
	if gw == 0 {
		goto fL
	}
	B6 = gw
fM:
	*(*int64)(unsafe.Add(a, uint32(pJ+Vi)+16)) = B6
	*(*int32)(unsafe.Add(a, uint32(fH))) = 1
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = bS
	B7 = 4648110639632351232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = B7
	B8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = B8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = base.F64_convert_i32_u(d9)
	B9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = B9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = B8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = B7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = B9
	azb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = azb
	Fn840(m, b+22352, b+8224, b+8208, b+8192, b+8176)
	a = m.M
	Vk = m.ExcPending
	if Vk != 0 {
		goto a
	}
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Cb
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = Ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = Cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = k
	Fn1108(m, b+17744, b+8160, b+8144, b+8128, b+8112)
	a = m.M
	Vl = m.ExcPending
	if Vl != 0 {
		goto a
	}
	azc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = azc
	azd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = azd
	Fn2560(m, b+8096)
	a = m.M
	Vm = m.ExcPending
	if Vm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	U1 = *(*int32)(unsafe.Add(a, _consts[155]))
	pw = 72
	px = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	py = int32(*(*uint16)(unsafe.Add(a, uint32(px<<1)+uint32(_consts[157]))))
	gW = px * 12
	fE = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[158])))
	U2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[159])))
	if uint32(U2) <= uint32(fE) {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[158]))) = fE + py
	U3 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(U3+int32(uint32(fE)>>4)))) = uint8(pw)
	d8 = fE
fO:
	fF = U1 + d8
	*(*int64)(unsafe.Add(a, uint32(fF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = d8 + 16
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	BM = 4644301931353735168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = BM
	BN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = BN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = BN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = BM
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547])))
	BP = BO + -1
	if 3 < uint64(BP) {
		goto au
	}
	switch base.I32_wrap_i64(BP) {
	default:
	case 1, 2:
		goto au
	case 3:
		goto fP
	}
	BQ = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(BQ) {
		goto fQ
	}
	BR = BQ
fR:
	gv = BR
cF:
	U7 = 0
	U8 = *(*int32)(unsafe.Add(a, _consts[155]))
	pC = U8 + d8
	*(*int32)(unsafe.Add(a, uint32(pC))) = 1
	if gv == 0 {
		goto fS
	}
	BT = gv
fT:
	*(*int64)(unsafe.Add(a, uint32(pC+U7)+16)) = BT
	*(*int32)(unsafe.Add(a, uint32(fF))) = 1
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = bR
	BU = 4644301931353735168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = BU
	BV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = BV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = base.F64_convert_i32_u(d8)
	BW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = BW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = BV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = BU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = BW
	ay8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = ay8
	Fn840(m, b+22352, b+6656, b+6640, b+6624, b+6608)
	a = m.M
	U9 = m.ExcPending
	if U9 != 0 {
		goto a
	}
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = BY
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = BX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = BY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = j
	Fn1108(m, b+17280, b+6592, b+6576, b+6560, b+6544)
	a = m.M
	Va = m.ExcPending
	if Va != 0 {
		goto a
	}
	ay9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = ay9
	aza = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = aza
	Fn2560(m, b+6528)
	a = m.M
	Vb = m.ExcPending
	if Vb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	UQ = *(*int32)(unsafe.Add(a, _consts[155]))
	pp = 72
	pq = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(pq<<1)+uint32(_consts[157]))))
	gU = pq * 12
	fC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[158])))
	UR = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[159])))
	if uint32(UR) <= uint32(fC) {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[158]))) = fC + pr
	US = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(US+int32(uint32(fC)>>4)))) = uint8(pp)
	d7 = fC
fV:
	fD = UQ + d7
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = d7 + 16
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	Bz = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = Bz
	BA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = BA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = BA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = Bz
	u = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	BC = BB + -1
	if 3 < uint64(BC) {
		goto aw
	}
	switch base.I32_wrap_i64(BC) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto fW
	}
	BD = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(BD) {
		goto fX
	}
	BE = BD
fY:
	gu = BE
cG:
	UW = 0
	UX = *(*int32)(unsafe.Add(a, _consts[155]))
	pv = UX + d7
	*(*int32)(unsafe.Add(a, uint32(pv))) = 1
	if gu == 0 {
		goto fZ
	}
	BG = gu
f0:
	*(*int64)(unsafe.Add(a, uint32(pv+UW)+16)) = BG
	*(*int32)(unsafe.Add(a, uint32(fD))) = 1
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = bQ
	BH = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = BH
	BI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = BI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = base.F64_convert_i32_u(d7)
	BJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = BJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = BI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = BH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = BJ
	ay5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = ay5
	Fn840(m, b+22352, b+6816, b+6800, b+6784, b+6768)
	a = m.M
	UY = m.ExcPending
	if UY != 0 {
		goto a
	}
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = BL
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = BK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = BL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = i
	Fn1108(m, b+17120, b+6752, b+6736, b+6720, b+6704)
	a = m.M
	UZ = m.ExcPending
	if UZ != 0 {
		goto a
	}
	ay6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = ay6
	ay7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = ay7
	Fn2560(m, b+6688)
	a = m.M
	U0 = m.ExcPending
	if U0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	ayk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ayk
	ayl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ayl
	aym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aym
	ayn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ayn
	Fn2673(m, b+22352, b+2192, 109800, 1399688)
	a = m.M
	Ux = m.ExcPending
	if Ux != 0 {
		goto a
	}
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Bm
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Bn
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Bn
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Bm
	Uy = Fn2654(m, b+2176, 107840, 7)
	a = m.M
	if Uy != 0 {
		goto i
	}
	ayo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ayo
	ayp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ayp
	Fn2673(m, b+22352, b+2160, 109800, 1399760)
	a = m.M
	Uz = m.ExcPending
	if Uz != 0 {
		goto a
	}
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bp
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = Bp
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Bo
	UA = Fn2654(m, b+2144, 109816, 9)
	a = m.M
	if UA != 0 {
		goto i
	}
	Bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(Bq+-1) {
		goto f1
	}
	Jc = *(*float64)(unsafe.Add(a, uint32(l4)))
	Jd = float64(0)
	if base.F64_gt(Jc, Jd)|base.F64_lt(Jc, Jd) == 1 {
		goto cI
	}
i:
	ayu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ayu
	ayv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ayv
	ayw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ayw
	ayx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ayx
	Fn412(m, b+22352, l1, b+2000, b+1984)
	a = m.M
	UD = m.ExcPending
	if UD != 0 {
		goto a
	}
	ayy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ayy
	ayz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ayz
f2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bW
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	aPh = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aPh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.I64_extend_i32_u(gT) & 255
	if 1 < uint32((gT+-1)&255) {
		goto f3
	}
	Jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Jg = float64(0)
	if base.F64_gt(Jf, Jg)|base.F64_lt(Jf, Jg) == 1 {
		goto cJ
	}
ax:
	ay3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay3
	ay4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay4
	goto b
ay:
	ayh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if ayh == 1 {
		ph = b + 20128
		goto f4
	}
	ayi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ayi
	ayj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ayj
	Fn1125(m, b+22352, b+2208)
	a = m.M
	Uw = m.ExcPending
	if Uw != 0 {
		goto a
	}
	ph = b + 22352
f4:
	c6 = *(*float64)(unsafe.Add(a, uint32(ph)))
	if base.F64_lt(base.F64_abs(c6), float64(9.223372036854776e+18)) == 0 {
		goto f5
	}
	pj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c6))
f6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(pj & 1)
	goto cH
f7:
	Fn2562(m, 42, 67664)
	a = m.M
	Uv = m.ExcPending
	if Uv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	Fn2562(m, 42, 67664)
	a = m.M
	Uu = m.ExcPending
	if Uu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	Fn2562(m, 42, 67664)
	a = m.M
	Ut = m.ExcPending
	if Ut != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	Fn2562(m, 42, 67664)
	a = m.M
	Us = m.ExcPending
	if Us != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	Fn2562(m, 42, 67664)
	a = m.M
	Ur = m.ExcPending
	if Ur != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	Fn2562(m, 42, 67664)
	a = m.M
	Uq = m.ExcPending
	if Uq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Fn2562(m, 42, 67664)
	a = m.M
	Up = m.ExcPending
	if Up != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	axa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = axa
	axb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = axb
	Fn2673(m, b+22352, b+2640, 109632, 1398968)
	a = m.M
	TY = m.ExcPending
	if TY != 0 {
		goto a
	}
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = AY
	AZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = AZ
	A0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = A0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = AZ
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = A0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = AY
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = AX
	d1 = b + 2624
	cs = b + 2608
	TZ = m.G0
	bf = TZ - 32
	m.G0 = bf
	A1 = *(*int64)(unsafe.Add(a, uint32(d1)+8))
	if A1 != 1 {
		goto ge
	}
	axc = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	aOR = *(*float64)(unsafe.Add(a, uint32(d1)))
	aOS = *(*float64)(unsafe.Add(a, uint32(cs)))
	fy = base.B2i32(axc == 1) & base.F64_eq(aOR, aOS)
az:
	m.G0 = bf + 32
	if fy != 0 {
		goto gf
	}
	axh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = axh
	axi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = axi
	Fn2673(m, b+22352, b+2576, 109632, 1399040)
	a = m.M
	T1 = m.ExcPending
	if T1 != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = io
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = in
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = in
	*(*int64)(unsafe.Add(a, uint32(l2))) = io
	*(*int64)(unsafe.Add(a, uint32(l4))) = io
	A2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = A2
	A3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = A3
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = A3
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = A2
	axj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = axj
	axk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = axk
	I5 = float64(1)
	d2 = b + 2560
	ct = b + 2544
	T2 = m.G0
	bg = T2 - 32
	m.G0 = bg
	A4 = *(*int64)(unsafe.Add(a, uint32(d2)+8))
	if A4 != 1 {
		goto gg
	}
	axl = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	aOV = *(*float64)(unsafe.Add(a, uint32(d2)))
	aOW = *(*float64)(unsafe.Add(a, uint32(ct)))
	fz = base.B2i32(axl == 1) & base.F64_eq(aOV, aOW)
aA:
	m.G0 = bg + 32
	if fz != 0 {
		jw = I5
		goto cK
	}
gh:
	axq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = axq
	axr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = axr
	Fn2673(m, b+22352, b+2528, 87704, 1399112)
	a = m.M
	T4 = m.ExcPending
	if T4 != 0 {
		goto a
	}
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = A6
	A7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = A7
	A8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = A8
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = A7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = A8
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = A6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = A5
	d3 = b + 2512
	cu = b + 2496
	T5 = m.G0
	bh = T5 - 32
	m.G0 = bh
	A9 = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	if A9 != 1 {
		goto gi
	}
	axs = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	aOZ = *(*float64)(unsafe.Add(a, uint32(d3)))
	aO0 = *(*float64)(unsafe.Add(a, uint32(cu)))
	fA = base.B2i32(axs == 1) & base.F64_eq(aOZ, aO0)
aB:
	m.G0 = bh + 32
	if fA != 0 {
		goto gj
	}
	jw = float64(0)
cK:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l4))) = jw
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if Ua == 0 {
		goto ga
	}
	axG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = axG
	axH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = axH
	axI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = axI
	axJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = axJ
	Fn1576(m, b+22352, b+2432, 109616, b+2416, 1399256, 1)
	a = m.M
	Ub = m.ExcPending
	if Ub != 0 {
		goto a
	}
	axK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = axK
	axL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = axL
	axM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = axM
	axN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = axN
	Fn2673(m, b+22352, b+2400, 87688, 1399328)
	a = m.M
	Uc = m.ExcPending
	if Uc != 0 {
		goto a
	}
	axO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = axO
	axP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = axP
	Ud = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Ud == 0 {
		goto f9
	}
	axQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = axQ
	axR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = axR
	axS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = axS
	axT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = axT
	Fn1576(m, b+22352, b+2384, 109632, b+2368, 1399400, 1)
	a = m.M
	Ue = m.ExcPending
	if Ue != 0 {
		goto a
	}
	axU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = axU
	axV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = axV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	bW = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bW
	axW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = axW
	axX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = axX
	Uf = *(*int32)(unsafe.Add(a, _consts[155]))
	d = Uf + l1
	Bf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2336)))
	aO7 = *(*float64)(unsafe.Add(a, uint32(d)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aO7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Bf
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Bf
	axY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = axY
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gt
	Fn1739(m, b+22352, b+2352, b+2336)
	a = m.M
	Ug = m.ExcPending
	if Ug != 0 {
		goto a
	}
	axZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = axZ
	ax0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ax0
	Uh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if Uh == 0 {
		goto f8
	}
	ax1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ax1
	ax2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ax2
	ax3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ax3
	ax4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ax4
	Fn1576(m, b+22352, b+2320, 109920, b+2304, 1399472, 1)
	a = m.M
	Ui = m.ExcPending
	if Ui != 0 {
		goto a
	}
	ax5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ax5
	ax6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ax6
	Uj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Uj == 0 {
		goto f7
	}
	Bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = Bg
	Bh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Bh
	ax7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ax7
	ax8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ax8
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Bg
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Bh
	Fn1576(m, b+22352, b+2288, 87688, b+2272, 1399544, 1)
	a = m.M
	Uk = m.ExcPending
	if Uk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bW
	Bi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2672)))
	aO8 = *(*float64)(unsafe.Add(a, uint32(d)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aO8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Bi
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Bi
	ax9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ax9
	Fn2673(m, b+22352, b+2256, 69896, 1399616)
	a = m.M
	Ul = m.ExcPending
	if Ul != 0 {
		goto a
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Bj
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(Bl+-1) {
		goto gk
	}
	I6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	I7 = float64(0)
	if base.F64_gt(I6, I7)|base.F64_lt(I6, I7) == 1 {
		goto cL
	}
	goto ay
aC:
	awJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = awJ
	awK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = awK
	Fn2673(m, b+22352, b+2784, 109960, 1398680)
	a = m.M
	TP = m.ExcPending
	if TP != 0 {
		goto a
	}
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = AR
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = AQ
	*(*int64)(unsafe.Add(a, uint32(l2))) = AR
	AS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = AS
	AT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = AT
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = AT
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = AS
	awL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = awL
	awM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = awM
	d0 = b + 2768
	cr = b + 2752
	TQ = m.G0
	be = TQ - 32
	m.G0 = be
	AU = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	if AU != 1 {
		goto gl
	}
	awN = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	aON = *(*float64)(unsafe.Add(a, uint32(d0)))
	aOO = *(*float64)(unsafe.Add(a, uint32(cr)))
	fx = base.B2i32(awN == 1) & base.F64_eq(aON, aOO)
aD:
	m.G0 = be + 32
	if fx != 0 {
		goto gm
	}
	TS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if TS == 0 {
		goto gd
	}
	awS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = awS
	awT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = awT
	awU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = awU
	awV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = awV
	Fn1576(m, b+22352, b+2704, 87688, b+2688, 1398752, 1)
	a = m.M
	TT = m.ExcPending
	if TT != 0 {
		goto a
	}
	awW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = awW
	awX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = awX
gn:
	aw4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aw4
	aw5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw5
	TW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if TW == 0 {
		goto gb
	}
	aw6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aw6
	aw7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aw7
	aw8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aw8
	aw9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aw9
	Fn1576(m, b+22352, b+2672, 109960, b+2656, 1398896, 1)
	a = m.M
	TX = m.ExcPending
	if TX != 0 {
		goto a
	}
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = AW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = AW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = AV
	goto g
gp:
	Fn2562(m, 42, 67664)
	a = m.M
	TO = m.ExcPending
	if TO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	Fn2562(m, 42, 67664)
	a = m.M
	TN = m.ExcPending
	if TN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	Fn2562(m, 42, 67664)
	a = m.M
	TM = m.ExcPending
	if TM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	Fn2562(m, 42, 67664)
	a = m.M
	TL = m.ExcPending
	if TL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	Fn2562(m, 42, 67664)
	a = m.M
	TK = m.ExcPending
	if TK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	Fn2562(m, 42, 67664)
	a = m.M
	TJ = m.ExcPending
	if TJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	Fn2562(m, 42, 67664)
	a = m.M
	TI = m.ExcPending
	if TI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	Fn2562(m, 42, 67664)
	a = m.M
	TH = m.ExcPending
	if TH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	Fn2562(m, 42, 67664)
	a = m.M
	TG = m.ExcPending
	if TG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	Fn2562(m, 42, 67664)
	a = m.M
	TF = m.ExcPending
	if TF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	Fn2562(m, 42, 67664)
	a = m.M
	TE = m.ExcPending
	if TE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	Fn2562(m, 42, 67664)
	a = m.M
	TD = m.ExcPending
	if TD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	Fn2562(m, 42, 67664)
	a = m.M
	TC = m.ExcPending
	if TC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	Fn2562(m, 42, 67664)
	a = m.M
	TB = m.ExcPending
	if TB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	Fn2562(m, 42, 67664)
	a = m.M
	TA = m.ExcPending
	if TA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	Fn2562(m, 42, 67664)
	a = m.M
	Tz = m.ExcPending
	if Tz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	Fn2562(m, 42, 67664)
	a = m.M
	Ty = m.ExcPending
	if Ty != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	Fn2562(m, 42, 67664)
	a = m.M
	Tx = m.ExcPending
	if Tx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	Fn2562(m, 42, 67664)
	a = m.M
	Tw = m.ExcPending
	if Tw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	Fn2562(m, 42, 67664)
	a = m.M
	Tv = m.ExcPending
	if Tv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	Fn2562(m, 42, 67664)
	a = m.M
	Tu = m.ExcPending
	if Tu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	Fn2562(m, 42, 67664)
	a = m.M
	Tt = m.ExcPending
	if Tt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	Fn2562(m, 42, 67664)
	a = m.M
	Ts = m.ExcPending
	if Ts != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	Fn2562(m, 42, 67664)
	a = m.M
	Tr = m.ExcPending
	if Tr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	Tg = *(*int32)(unsafe.Add(a, _consts[155]))
	oX = 72
	oY = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(oY<<1)+uint32(_consts[157]))))
	gQ = oY * 12
	fv = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[158])))
	Th = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[159])))
	if uint32(Th) <= uint32(fv) {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[158]))) = fv + oZ
	Ti = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(Ti+int32(uint32(fv)>>4)))) = uint8(oX)
	dZ = fv
gP:
	fw = Tg + dZ
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = dZ + 16
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	AD = 4648119435725373440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = AD
	AE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = AE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = AE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = AD
	t = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	AG = AF + -1
	if 3 < uint64(AG) {
		goto aE
	}
	switch base.I32_wrap_i64(AG) {
	default:
	case 1, 2:
		goto aE
	case 3:
		goto gQ
	}
	AH = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(AH) {
		goto gR
	}
	AI = AH
gS:
	gs = AI
cM:
	Tm = 0
	Tn = *(*int32)(unsafe.Add(a, _consts[155]))
	o3 = Tn + dZ
	*(*int32)(unsafe.Add(a, uint32(o3))) = 1
	if gs == 0 {
		goto gT
	}
	AK = gs
gU:
	*(*int64)(unsafe.Add(a, uint32(o3+Tm)+16)) = AK
	*(*int32)(unsafe.Add(a, uint32(fw))) = 1
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = bP
	AL = 4648119435725373440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = AL
	AM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = AM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = base.F64_convert_i32_u(dZ)
	AN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = AN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = AM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = AL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = AN
	awG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = awG
	Fn840(m, b+22352, b+7680, b+7664, b+7648, b+7632)
	a = m.M
	To = m.ExcPending
	if To != 0 {
		goto a
	}
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = AP
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = AO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = AP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = h
	Fn1108(m, b+17520, b+7616, b+7600, b+7584, b+7568)
	a = m.M
	Tp = m.ExcPending
	if Tp != 0 {
		goto a
	}
	awH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = awH
	awI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = awI
	Fn2560(m, b+7552)
	a = m.M
	Tq = m.ExcPending
	if Tq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	Fn2562(m, 42, 67664)
	a = m.M
	Tf = m.ExcPending
	if Tf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	Fn2562(m, 42, 67664)
	a = m.M
	Te = m.ExcPending
	if Te != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	Fn2562(m, 42, 67664)
	a = m.M
	Td = m.ExcPending
	if Td != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	Fn2562(m, 42, 67664)
	a = m.M
	Tc = m.ExcPending
	if Tc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	S1 = *(*int32)(unsafe.Add(a, _consts[155]))
	oQ = 72
	oR = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR<<1)+uint32(_consts[157]))))
	gO = oR * 12
	ft = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[158])))
	S2 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[159])))
	if uint32(S2) <= uint32(ft) {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[158]))) = ft + oS
	S3 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(S3+int32(uint32(ft)>>4)))) = uint8(oQ)
	dY = ft
g1:
	fu = S1 + dY
	*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = dY + 16
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	Aq = 4640044622330986496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = Aq
	Ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = Ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = Ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = Aq
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[674])))
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673])))
	At = As + -1
	if 3 < uint64(At) {
		goto aF
	}
	switch base.I32_wrap_i64(At) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto g2
	}
	Au = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(Au) {
		goto g3
	}
	Av = Au
g4:
	gr = Av
cN:
	S7 = 0
	S8 = *(*int32)(unsafe.Add(a, _consts[155]))
	oW = S8 + dY
	*(*int32)(unsafe.Add(a, uint32(oW))) = 1
	if gr == 0 {
		goto g5
	}
	Ax = gr
g6:
	*(*int64)(unsafe.Add(a, uint32(oW+S7)+16)) = Ax
	*(*int32)(unsafe.Add(a, uint32(fu))) = 1
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = bO
	Ay = 4640044622330986496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Ay
	Az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = Az
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = base.F64_convert_i32_u(dY)
	AA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = AA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = Az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = Ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = AA
	awD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = awD
	Fn840(m, b+22352, b+10032, b+10016, b+10000, b+9984)
	a = m.M
	S9 = m.ExcPending
	if S9 != 0 {
		goto a
	}
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = AC
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = AB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = AC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = g
	Fn1108(m, b+19008, b+9968, b+9952, b+9936, b+9920)
	a = m.M
	Ta = m.ExcPending
	if Ta != 0 {
		goto a
	}
	awE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = awE
	awF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = awF
	Fn2560(m, b+9904)
	a = m.M
	Tb = m.ExcPending
	if Tb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	Fn2562(m, 42, 67664)
	a = m.M
	S0 = m.ExcPending
	if S0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	oJ = 72
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(oK<<1)+uint32(_consts[157]))))
	gM = oK * 12
	fr = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[158])))
	SQ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[159])))
	if uint32(SQ) <= uint32(fr) {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[158]))) = fr + oL
	SR = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(SR+int32(uint32(fr)>>4)))) = uint8(oJ)
	dX = fr
ha:
	fs = kT + dX
	*(*int64)(unsafe.Add(a, uint32(fs)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = dX + 16
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	Ad = 4640044622330986496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = Ad
	Ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = Ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = Ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = Ad
	r = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[712])))
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711])))
	Ag = Af + -1
	if 3 < uint64(Ag) {
		goto aG
	}
	switch base.I32_wrap_i64(Ag) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto hb
	}
	Ah = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(Ah) {
		goto hc
	}
	Ai = Ah
hd:
	gq = Ai
cO:
	SV = 0
	SW = *(*int32)(unsafe.Add(a, _consts[155]))
	oP = SW + dX
	*(*int32)(unsafe.Add(a, uint32(oP))) = 1
	if gq == 0 {
		goto he
	}
	Ak = gq
hf:
	*(*int64)(unsafe.Add(a, uint32(oP+SV)+16)) = Ak
	*(*int32)(unsafe.Add(a, uint32(fs))) = 1
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = bN
	Al = 4640044622330986496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = Al
	Am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = Am
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = base.F64_convert_i32_u(dX)
	An = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = An
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = Am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = Al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = An
	awA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = awA
	Fn840(m, b+22352, b+13360, b+13344, b+13328, b+13312)
	a = m.M
	SX = m.ExcPending
	if SX != 0 {
		goto a
	}
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ap
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = Ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = Ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = f
	Fn1108(m, b+19264, b+13296, b+13280, b+13264, b+13248)
	a = m.M
	SY = m.ExcPending
	if SY != 0 {
		goto a
	}
	awB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = awB
	awC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = awC
	Fn2560(m, b+13232)
	a = m.M
	SZ = m.ExcPending
	if SZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	Fn2562(m, 42, 67664)
	a = m.M
	SP = m.ExcPending
	if SP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	Fn2562(m, 42, 67664)
	a = m.M
	SO = m.ExcPending
	if SO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	Fn2562(m, 42, 67664)
	a = m.M
	SN = m.ExcPending
	if SN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	Fn2562(m, 42, 67664)
	a = m.M
	SM = m.ExcPending
	if SM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	awy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = awy
	awz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = awz
	Fn538(m, b+22352, b+15328)
	a = m.M
	SL = m.ExcPending
	if SL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
dQ:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	jQ = base.I32_wrap_i64(rI)
	if jQ&-129 != 67 {
		goto hk
	}
	if jP&-129 == 67 {
		aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = aaO
		aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = aaP
		aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
		*(*int64)(unsafe.Add(a, uint32(G))) = aaQ
		aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = aaR
		J4 = Fn2655(m, G+16, G)
		a = m.M
		eo = J4
		goto B
	}
hk:
	if jQ != jP {
		eo = 0
		goto B
	}
	aI3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	aI4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	eo = base.B2i32(base.I32_trunc_sat_f64_u(aI3) == base.I32_trunc_sat_f64_u(aI4))
	goto B
ej:
	SG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if SG == 0 {
		goto gp
	}
	Aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = Aa
	Ab = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = Ab
	awm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = awm
	awn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = awn
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Ab
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Aa
	Fn1266(m, b+19968, b+288, b+272, -1554927784)
	a = m.M
	SH = m.ExcPending
	if SH != 0 {
		goto a
	}
	awo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if awo == 1 {
		oG = b + 19968
		goto hl
	}
	awp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = awp
	awq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = awq
	Fn1125(m, b+22336, b+256)
	a = m.M
	SI = m.ExcPending
	if SI != 0 {
		goto a
	}
	oG = b + 22336
hl:
	c4 = *(*float64)(unsafe.Add(a, uint32(oG)))
	if base.F64_lt(base.F64_abs(c4), float64(9.223372036854776e+18)) == 0 {
		goto hm
	}
	oI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c4))
hn:
	Ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = Ac
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = base.F64_convert_i32_s(oI | 33554432)
	awr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = awr
	aws = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aws
	awt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = awt
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Ac
	Fn1576(m, b+22352, b+240, 32888, b+224, 1401848, 1)
	a = m.M
	SJ = m.ExcPending
	if SJ != 0 {
		goto a
	}
	awu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = awu
	awv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = awv
	aww = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aww
	awx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = awx
	Fn538(m, b+22352, b+208)
	a = m.M
	SK = m.ExcPending
	if SK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
eh:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ef:
	ij = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ij
	ik = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ij
	avT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = avT
	avU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = avU
	dT = b + 592
	cp = b + 576
	Sr = m.G0
	bc = Sr - 32
	m.G0 = bc
	zW = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	if zW != 1 {
		goto ho
	}
	avV = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	aOE = *(*float64)(unsafe.Add(a, uint32(dT)))
	aOF = *(*float64)(unsafe.Add(a, uint32(cp)))
	dU = base.B2i32(avV == 1) & base.F64_eq(aOE, aOF)
aH:
	m.G0 = bc + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if dU != 0 {
		goto hp
	}
	IZ = float64(1)
hq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = IZ
	if dU != 0 {
		goto hr
	}
	av0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av0
	av1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av1
	Fn2673(m, b+22352, b+560, 87816, 1401488)
	a = m.M
	St = m.ExcPending
	if St != 0 {
		goto a
	}
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = zY
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = zY
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = zX
	Fn2673(m, b+22352, b+544, 69448, 1401560)
	a = m.M
	Su = m.ExcPending
	if Su != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = im
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = il
	*(*int64)(unsafe.Add(a, uint32(l4))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = il
hr:
	av2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av2
	av3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av3
	Fn2673(m, b+22352, b+528, 87816, 1401632)
	a = m.M
	Sv = m.ExcPending
	if Sv != 0 {
		goto a
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = zZ
	Fn2673(m, b+22352, b+512, 69448, 1401704)
	a = m.M
	Sw = m.ExcPending
	if Sw != 0 {
		goto a
	}
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = z2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z1
	av4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av4
	av5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av5
	dV = b + 496
	cq = b + 480
	Sx = m.G0
	bd = Sx - 32
	m.G0 = bd
	z3 = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	if z3 != 1 {
		goto hs
	}
	av6 = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	aOI = *(*float64)(unsafe.Add(a, uint32(dV)))
	aOJ = *(*float64)(unsafe.Add(a, uint32(cq)))
	dW = base.B2i32(av6 == 1) & base.F64_eq(aOI, aOJ)
aI:
	m.G0 = bd + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if dW != 0 {
		goto ht
	}
	I0 = float64(1)
hu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = I0
	if dW != 0 {
		goto hv
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Sz == 0 {
		goto gq
	}
	z4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = z4
	z5 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = z5
	awb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = awb
	awc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = awc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z5
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z4
	Fn1266(m, b+19968, b+464, b+448, -1554927784)
	a = m.M
	SA = m.ExcPending
	if SA != 0 {
		goto a
	}
	awd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if awd == 1 {
		oC = b + 19968
		goto hw
	}
	awe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = awe
	awf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = awf
	Fn1125(m, b+22336, b+432)
	a = m.M
	SB = m.ExcPending
	if SB != 0 {
		goto a
	}
	oC = b + 22336
hw:
	c3 = *(*float64)(unsafe.Add(a, uint32(oC)))
	if base.F64_lt(base.F64_abs(c3), float64(9.223372036854776e+18)) == 0 {
		goto hx
	}
	oE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
hy:
	z6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = z6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = base.F64_convert_i32_s(oE | 2048)
	awg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = awg
	awh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = awh
	awi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = awi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z6
	Fn1576(m, b+22352, b+416, 32888, b+400, 1401776, 1)
	a = m.M
	SC = m.ExcPending
	if SC != 0 {
		goto a
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = z8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = z8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = z7
hv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(l1)
	SD = *(*int32)(unsafe.Add(a, _consts[155]))
	oF = SD + l1
	z9 = int64(*(*uint8)(unsafe.Add(a, uint32(oF)+2416)))
	aOM = *(*float64)(unsafe.Add(a, uint32(oF)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aOM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z9
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z9
	awj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = awj
	Fn409(m, b+22352, l1, b+384)
	a = m.M
	SE = m.ExcPending
	if SE != 0 {
		goto a
	}
	awk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = awk
	awl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = awl
	Fn538(m, b+22352, b+368)
	a = m.M
	SF = m.ExcPending
	if SF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
cq:
	asV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = asV
	asW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = asW
	Fn411(m, b+22352, l1, b+1840)
	a = m.M
	Rf = m.ExcPending
	if Rf != 0 {
		goto a
	}
	Fn410(m, b+22352, l1)
	a = m.M
	Rg = m.ExcPending
	if Rg != 0 {
		goto a
	}
	asX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = asX
	asY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = asY
	Fn2673(m, b+22352, b+1824, 87816, 1399904)
	a = m.M
	Rh = m.ExcPending
	if Rh != 0 {
		goto a
	}
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = yA
	yB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = yB
	yC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = yC
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = yB
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = yC
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = yz
	dA = b + 1808
	cd = b + 1792
	Ri = m.G0
	a0 = Ri - 32
	m.G0 = a0
	yD = *(*int64)(unsafe.Add(a, uint32(dA)+8))
	if yD != 1 {
		goto hz
	}
	asZ = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	aNO = *(*float64)(unsafe.Add(a, uint32(dA)))
	aNP = *(*float64)(unsafe.Add(a, uint32(cd)))
	fl = base.B2i32(asZ == 1) & base.F64_eq(aNO, aNP)
aJ:
	m.G0 = a0 + 32
	yE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = yE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	yF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = yF
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = yF
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = yE
	if fl != 0 {
		goto hA
	}
	Is = float64(1)
hB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Is
	as4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = as4
	as5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = as5
	dB = b + 1776
	ce = b + 1760
	Rk = m.G0
	a1 = Rk - 32
	m.G0 = a1
	yG = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	if yG != 1 {
		goto hC
	}
	as6 = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	aNS = *(*float64)(unsafe.Add(a, uint32(dB)))
	aNT = *(*float64)(unsafe.Add(a, uint32(ce)))
	fm = base.B2i32(as6 == 1) & base.F64_eq(aNS, aNT)
aK:
	m.G0 = a1 + 32
	if fm != 0 {
		goto hD
	}
	atb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = atb
	atc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = atc
	Fn2673(m, b+22352, b+1664, 87816, 1399976)
	a = m.M
	Rm = m.ExcPending
	if Rm != 0 {
		goto a
	}
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yI
	yJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = yJ
	yK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = yK
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = yK
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = yI
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = yH
	dC = b + 1648
	cf = b + 1632
	Rn = m.G0
	a2 = Rn - 32
	m.G0 = a2
	yL = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	if yL != 1 {
		goto hE
	}
	atd = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	aNW = *(*float64)(unsafe.Add(a, uint32(dC)))
	aNX = *(*float64)(unsafe.Add(a, uint32(cf)))
	fn = base.B2i32(atd == 1) & base.F64_eq(aNW, aNX)
aL:
	m.G0 = a2 + 32
	if fn != 0 {
		goto hF
	}
	It = float64(1)
hG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = It
	yM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = yM
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = yM
	ati = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ati
	atj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = atj
	atk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = atk
	dD = b + 1616
	cg = b + 1600
	Rp = m.G0
	a3 = Rp - 32
	m.G0 = a3
	yN = *(*int64)(unsafe.Add(a, uint32(dD)+8))
	if yN != 1 {
		goto hH
	}
	atl = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	aN0 = *(*float64)(unsafe.Add(a, uint32(dD)))
	aN1 = *(*float64)(unsafe.Add(a, uint32(cg)))
	dE = base.B2i32(atl == 1) & base.F64_eq(aN0, aN1)
aM:
	m.G0 = a3 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if dE != 0 {
		goto hI
	}
	Iu = float64(1)
hJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Iu
	nS = b + 20192
	if dE != 0 {
		dF = nS
		goto aN
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Rr == 0 {
		goto gu
	}
	yO = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = yO
	yP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = yP
	atq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = atq
	atr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = atr
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = yO
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = yP
	Fn1266(m, b+22352, b+1584, b+1568, -1554927784)
	a = m.M
	Rs = m.ExcPending
	if Rs != 0 {
		goto a
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = yQ
	ats = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ats
	if yQ == 1 {
		nT = b + 19984
		goto hK
	}
	att = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = att
	atu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = atu
	Fn1125(m, b+22336, b+1552)
	a = m.M
	Rt = m.ExcPending
	if Rt != 0 {
		goto a
	}
	nT = b + 22336
hK:
	cW = *(*float64)(unsafe.Add(a, uint32(nT)))
	if base.F64_lt(base.F64_abs(cW), float64(9.223372036854776e+18)) == 0 {
		goto hL
	}
	nV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
hM:
	yR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = yR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = base.F64_convert_i32_s(nV | 8192)
	atv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = atv
	atw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = atw
	atx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = atx
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = yR
	Fn1576(m, b+22352, b+1536, 32888, b+1520, 1400048, 1)
	a = m.M
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = yT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yS
	dF = nS
aN:
	atI = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = atI
	atJ = *(*int64)(unsafe.Add(a, uint32(dF)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = atJ
	aN5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_eq(aN5, float64(0)) != 0 {
		goto hN
	}
	atK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if atK == 1 {
		n0 = l4
		goto hO
	}
	atL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = atL
	atM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = atM
	Fn1125(m, b+22352, b+1488)
	a = m.M
	Rz = m.ExcPending
	if Rz != 0 {
		goto a
	}
	n0 = b + 22352
hO:
	cY = *(*float64)(unsafe.Add(a, uint32(n0)))
	if base.F64_lt(base.F64_abs(cY), float64(9.223372036854776e+18)) == 0 {
		goto hP
	}
	n2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
hQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	n3 = int32(uint32(n2)>>29) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(n3)
	if n3 == 0 {
		goto hR
	}
	RA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if RA != 9 {
		goto hS
	}
	atN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = atN
	atO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = atO
	Fn1082(m, b+22352, b+1456)
	a = m.M
	RB = m.ExcPending
	if RB != 0 {
		goto a
	}
	atP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = atP
	atQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = atQ
hT:
	atV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if atV == 1 {
		n4 = b + 20176
		goto hU
	}
	atW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = atW
	atX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = atX
	Fn1125(m, b+22352, b+1440)
	a = m.M
	RD = m.ExcPending
	if RD != 0 {
		goto a
	}
	n4 = b + 22352
hU:
	cZ = *(*float64)(unsafe.Add(a, uint32(n4)))
	if base.F64_lt(base.F64_abs(cZ), float64(9.223372036854776e+18)) == 0 {
		goto hV
	}
	n6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
hW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(int32(uint32(n6^-1)>>7) & 1)
hR:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ic
	atY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = atY
	if 1 < uint64(ic+-1) {
		goto hX
	}
	ID = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	IE = float64(0)
	if base.F64_gt(ID, IE)|base.F64_lt(ID, IE) == 1 {
		goto cP
	}
aO:
	aui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aui
	auj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = auj
hY:
	auo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = auo
	aup = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aup
	Fn2673(m, b+22352, b+1280, 87840, 1400408)
	a = m.M
	RN = m.ExcPending
	if RN != 0 {
		goto a
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = y8
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = y7
	*(*int64)(unsafe.Add(a, uint32(l4))) = y8
	y9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = y9
	za = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = za
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = za
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = y9
	auq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = auq
	aur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aur
	dG = b + 1264
	ch = b + 1248
	RO = m.G0
	a4 = RO - 32
	m.G0 = a4
	zb = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	if zb != 1 {
		goto hZ
	}
	aus = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	aN6 = *(*float64)(unsafe.Add(a, uint32(dG)))
	aN7 = *(*float64)(unsafe.Add(a, uint32(ch)))
	dH = base.B2i32(aus == 1) & base.F64_eq(aN6, aN7)
aP:
	m.G0 = a4 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if dH != 0 {
		goto h0
	}
	IJ = float64(1)
h1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = IJ
	if dH != 0 {
		goto h2
	}
	aux = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aux
	auy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = auy
	auz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = auz
	auA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = auA
	Fn2673(m, b+22352, b+1232, 98384, 1400480)
	a = m.M
	RQ = m.ExcPending
	if RQ != 0 {
		goto a
	}
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zd
	auB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = auB
	auC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = auC
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = zd
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = zc
	Fn462(m, b+22352, l1, b+1216, b+1200)
	a = m.M
	RR = m.ExcPending
	if RR != 0 {
		goto a
	}
	auD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = auD
	auE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = auE
h2:
	id = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = id
	ie = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = id
	auF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = auF
	auG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = auG
	dI = b + 1184
	ci = b + 1168
	RS = m.G0
	a5 = RS - 32
	m.G0 = a5
	ze = *(*int64)(unsafe.Add(a, uint32(dI)+8))
	if ze != 1 {
		goto h3
	}
	auH = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	aOa = *(*float64)(unsafe.Add(a, uint32(dI)))
	aOb = *(*float64)(unsafe.Add(a, uint32(ci)))
	dJ = base.B2i32(auH == 1) & base.F64_eq(aOa, aOb)
aQ:
	m.G0 = a5 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	if dJ != 0 {
		goto h4
	}
	IK = float64(1)
h5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = IK
	if dJ != 0 {
		goto h6
	}
	auM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = auM
	auN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = auN
	Fn2673(m, b+22352, b+1152, 87816, 1400552)
	a = m.M
	RU = m.ExcPending
	if RU != 0 {
		goto a
	}
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zg
	zh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = zh
	zi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = zi
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = zh
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = zi
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = zg
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = zf
	dK = b + 1136
	cj = b + 1120
	RV = m.G0
	a6 = RV - 32
	m.G0 = a6
	zj = *(*int64)(unsafe.Add(a, uint32(dK)+8))
	if zj != 1 {
		goto h7
	}
	auO = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	aOe = *(*float64)(unsafe.Add(a, uint32(dK)))
	aOf = *(*float64)(unsafe.Add(a, uint32(cj)))
	fo = base.B2i32(auO == 1) & base.F64_eq(aOe, aOf)
aR:
	m.G0 = a6 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	if fo != 0 {
		goto h8
	}
	IL = float64(1)
h9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = IL
h6:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ig
	auT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = auT
	if 1 < uint64(ig+-1) {
		goto ia
	}
	IM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	IN = float64(0)
	if base.F64_gt(IM, IN)|base.F64_lt(IM, IN) == 1 {
		goto cQ
	}
aS:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ih
	au3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = au3
	if 1 < uint64(ih+-1) {
		goto ib
	}
	IP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	IQ = float64(0)
	if base.F64_gt(IP, IQ)|base.F64_lt(IP, IQ) == 1 {
		goto cR
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	au8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = au8
	au9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au9
	Fn2673(m, b+22352, b+960, 87816, 1400984)
	a = m.M
	R6 = m.ExcPending
	if R6 != 0 {
		goto a
	}
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = zy
	zz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = zz
	zA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = zz
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = zy
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = zx
	dM = b + 944
	cl = b + 928
	R7 = m.G0
	a8 = R7 - 32
	m.G0 = a8
	zB = *(*int64)(unsafe.Add(a, uint32(dM)+8))
	if zB != 1 {
		goto ic
	}
	ava = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	aOm = *(*float64)(unsafe.Add(a, uint32(dM)))
	aOn = *(*float64)(unsafe.Add(a, uint32(cl)))
	dN = base.B2i32(ava == 1) & base.F64_eq(aOm, aOn)
aU:
	m.G0 = a8 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	if dN != 0 {
		goto id
	}
	IR = float64(1)
ie:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = IR
	if dN != 0 {
		goto ig
	}
	avf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = avf
	avg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = avg
	Fn2673(m, b+22352, b+912, 87816, 1401056)
	a = m.M
	R9 = m.ExcPending
	if R9 != 0 {
		goto a
	}
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = zC
	Fn2673(m, b+20000, b+896, 99432, 1401128)
	a = m.M
	Sa = m.ExcPending
	if Sa != 0 {
		goto a
	}
	zE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = zE
	zF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = zF
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = zF
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = zE
	avh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = avh
	avi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = avi
	dO = b + 880
	cm = b + 864
	Sb = m.G0
	a9 = Sb - 32
	m.G0 = a9
	zG = *(*int64)(unsafe.Add(a, uint32(dO)+8))
	if zG != 1 {
		goto ih
	}
	avj = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	aOq = *(*float64)(unsafe.Add(a, uint32(dO)))
	aOr = *(*float64)(unsafe.Add(a, uint32(cm)))
	fq = base.B2i32(avj == 1) & base.F64_eq(aOq, aOr)
aV:
	m.G0 = a9 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	if fq != 0 {
		goto ii
	}
	IS = float64(1)
ij:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = IS
ig:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ii
	avo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = avo
	if 1 < uint64(ii+-1) {
		goto ik
	}
	IT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	IU = float64(0)
	if base.F64_gt(IT, IU)|base.F64_lt(IT, IU) == 1 {
		goto cS
	}
aW:
	avu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = avu
	avv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = avv
	avw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = avw
	avx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = avx
	dP = b + 784
	cn = b + 768
	Sh = m.G0
	ba = Sh - 32
	m.G0 = ba
	zM = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	if zM != 1 {
		goto il
	}
	avy = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	aOv = *(*float64)(unsafe.Add(a, uint32(dP)))
	aOw = *(*float64)(unsafe.Add(a, uint32(cn)))
	dQ = base.B2i32(avy == 1) & base.F64_eq(aOv, aOw)
aX:
	m.G0 = ba + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 2
	if dQ != 0 {
		goto im
	}
	IV = float64(1)
in:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = IV
	if dQ != 0 {
		goto io
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Sj == 0 {
		goto gr
	}
	zN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = zN
	zO = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = zO
	avD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = avD
	avE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = avE
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = zO
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = zN
	Fn1266(m, b+19968, b+752, b+736, -1554927784)
	a = m.M
	Sk = m.ExcPending
	if Sk != 0 {
		goto a
	}
	avF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if avF == 1 {
		os = b + 19968
		goto ip
	}
	avG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = avG
	avH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = avH
	Fn1125(m, b+22336, b+720)
	a = m.M
	Sl = m.ExcPending
	if Sl != 0 {
		goto a
	}
	os = b + 22336
ip:
	c2 = *(*float64)(unsafe.Add(a, uint32(os)))
	if base.F64_lt(base.F64_abs(c2), float64(9.223372036854776e+18)) == 0 {
		goto iq
	}
	ou = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c2))
ir:
	zP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = zP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = base.F64_convert_i32_s(ou | 2048)
	avI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = avI
	avJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = avJ
	avK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = avK
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = zP
	Fn1576(m, b+22352, b+704, 32888, b+688, 1401416, 1)
	a = m.M
	Sm = m.ExcPending
	if Sm != 0 {
		goto a
	}
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = zR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = zR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = zQ
io:
	zS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = zS
	zT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = zT
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = zT
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = zS
	avL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = avL
	avM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = avM
	dR = b + 672
	co = b + 656
	Sn = m.G0
	bb = Sn - 32
	m.G0 = bb
	zU = *(*int64)(unsafe.Add(a, uint32(dR)+8))
	if zU != 1 {
		goto is
	}
	avN = *(*int64)(unsafe.Add(a, uint32(co)+8))
	aOz = *(*float64)(unsafe.Add(a, uint32(dR)))
	aOA = *(*float64)(unsafe.Add(a, uint32(co)))
	dS = base.B2i32(avN == 1) & base.F64_eq(aOz, aOA)
aY:
	m.G0 = bb + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	if dS != 0 {
		goto it
	}
	IY = float64(1)
iu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = IY
	if dS != 0 {
		goto iv
	}
	Sp = *(*int32)(unsafe.Add(a, _consts[155]))
	ox = Sp + l1
	zV = int64(*(*uint8)(unsafe.Add(a, uint32(ox)+2384)))
	aOD = *(*float64)(unsafe.Add(a, uint32(ox)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aOD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = zV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = zV
	avS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = avS
	Fn111(m, b+22352, l1, b+640)
	a = m.M
	Sq = m.ExcPending
	if Sq != 0 {
		goto a
	}
iv:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
eb:
	anU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = anU
	anV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = anV
	Fn413(m, b+22352, l1, b+4928)
	a = m.M
	Pi = m.ExcPending
	if Pi != 0 {
		goto a
	}
	anW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = anW
	anX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = anX
	Fn2673(m, b+22352, b+4912, 87816, 1391120)
	a = m.M
	Pj = m.ExcPending
	if Pj != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hY
	wR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = wR
	wS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = wR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = hX
	Pk = m.G0
	aM = Pk - 32
	m.G0 = aM
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794])))
	if wT != 1 {
		goto iw
	}
	anY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796])))
	aMP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[793])))
	aMQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[795])))
	e9 = base.B2i32(anY == 1) & base.F64_eq(aMP, aMQ)
aZ:
	m.G0 = aM + 32
	if e9 == 0 {
		goto ix
	}
	an3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = an3
	an4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = an4
	Fn538(m, b+22352, b+4864)
	a = m.M
	Pm = m.ExcPending
	if Pm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d9:
	anQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = anQ
	anR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = anR
	Fn2673(m, b+22352, b+5008, 68552, 1391048)
	a = m.M
	Pf = m.ExcPending
	if Pf != 0 {
		goto a
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = wP
	Fn409(m, b+22352, l1, b+4992)
	a = m.M
	Pg = m.ExcPending
	if Pg != 0 {
		goto a
	}
	anS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = anS
	anT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = anT
	Fn538(m, b+22352, b+4976)
	a = m.M
	Ph = m.ExcPending
	if Ph != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d7:
	Fn403(m, b+22352, l1)
	a = m.M
	O4 = m.ExcPending
	if O4 != 0 {
		goto a
	}
	wF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = wF
	wG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = wG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = wF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = wG
	ans = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = ans
	ant = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = ant
	O5 = m.G0
	aL = O5 - 32
	m.G0 = aL
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	if wH != 1 {
		goto iy
	}
	anu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	aML = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	aMM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	ds = base.B2i32(anu == 1) & base.F64_eq(aML, aMM)
a0:
	m.G0 = aL + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_s(ds)
	if ds == 0 {
		goto iz
	}
	anA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = anA
	anB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = anB
	Fn2673(m, b+22352, b+5184, 87736, 1390832)
	a = m.M
	O7 = m.ExcPending
	if O7 != 0 {
		goto a
	}
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = wI
	Fn2673(m, b+22352, b+5168, 71480, 1390904)
	a = m.M
	O8 = m.ExcPending
	if O8 != 0 {
		goto a
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = wK
	Fn302(m, b+22352, l1, b+5152)
	a = m.M
	O9 = m.ExcPending
	if O9 != 0 {
		goto a
	}
	anC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = anC
	anD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = anD
iz:
	Pa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Pa == 0 {
		goto gG
	}
	wM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = wM
	wN = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = wN
	anE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = anE
	anF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = anF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = wN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = wM
	Fn1266(m, b+19984, b+5136, b+5120, -1554927784)
	a = m.M
	Pb = m.ExcPending
	if Pb != 0 {
		goto a
	}
	anG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if anG == 1 {
		mL = b + 19984
		goto iA
	}
	anH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = anH
	anI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = anI
	Fn1125(m, b+22336, b+5104)
	a = m.M
	Pc = m.ExcPending
	if Pc != 0 {
		goto a
	}
	mL = b + 22336
iA:
	cO = *(*float64)(unsafe.Add(a, uint32(mL)))
	if base.F64_lt(base.F64_abs(cO), float64(9.223372036854776e+18)) == 0 {
		goto iB
	}
	mN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
iC:
	wO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = wO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = base.F64_convert_i32_s(mN | 67108864)
	anJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = anJ
	anK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = anK
	anL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = anL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = wO
	Fn1576(m, b+22352, b+5088, 32888, b+5072, 1390976, 1)
	a = m.M
	Pd = m.ExcPending
	if Pd != 0 {
		goto a
	}
	anM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = anM
	anN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = anN
	anO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = anO
	anP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = anP
	Fn538(m, b+22352, b+5056)
	a = m.M
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d5:
	aiV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = aiV
	aiW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = aiW
	Fn2673(m, b+22352, b+7408, 87816, 1387808)
	a = m.M
	Nf = m.ExcPending
	if Nf != 0 {
		goto a
	}
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uI
	uJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = uJ
	uK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = uH
	aiX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = aiX
	aiY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = aiY
	Ng = m.G0
	as = Ng - 32
	m.G0 = as
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	if uL != 1 {
		goto iD
	}
	aiZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	aLv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	aLw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	eW = base.B2i32(aiZ == 1) & base.F64_eq(aLv, aLw)
a1:
	m.G0 = as + 32
	if eW != 0 {
		goto iE
	}
	ai4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = ai4
	ai5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = ai5
	Fn2673(m, b+22352, b+7360, 87816, 1387880)
	a = m.M
	Ni = m.ExcPending
	if Ni != 0 {
		goto a
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uN
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = uO
	uP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = uO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = uM
	Nj = m.G0
	at = Nj - 32
	m.G0 = at
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846])))
	if uQ != 1 {
		goto iF
	}
	ai6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848])))
	aLz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[845])))
	aLA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[847])))
	eX = base.B2i32(ai6 == 1) & base.F64_eq(aLz, aLA)
a2:
	m.G0 = at + 32
	if eX != 0 {
		goto a3
	}
	ajb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = ajc
	Fn2673(m, b+22352, b+7312, 87816, 1387952)
	a = m.M
	Nl = m.ExcPending
	if Nl != 0 {
		goto a
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = uR
	Fn2673(m, b+22352, b+7296, 93936, 1388024)
	a = m.M
	Nm = m.ExcPending
	if Nm != 0 {
		goto a
	}
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uU
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = uV
	uW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = uV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = uU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = uT
	Nn = m.G0
	au = Nn - 32
	m.G0 = au
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856])))
	if uX != 1 {
		goto iG
	}
	ajd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858])))
	aLD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	aLE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
	eY = base.B2i32(ajd == 1) & base.F64_eq(aLD, aLE)
a4:
	m.G0 = au + 32
	if eY != 0 {
		goto a3
	}
iE:
	aji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = aji
	ajj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = ajj
	Fn823(m, b+20144, l1, b+7248)
	a = m.M
	Np = m.ExcPending
	if Np != 0 {
		goto a
	}
	uY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = uY
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = uY
	ajk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = ajk
	ajl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = ajl
	Nq = m.G0
	av = Nq - 32
	m.G0 = av
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
	if u0 != 1 {
		goto iH
	}
	ajm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
	aLH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	aLI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	eZ = base.B2i32(ajm == 1) & base.F64_eq(aLH, aLI)
a5:
	m.G0 = av + 32
	if eZ != 0 {
		goto cT
	}
	ajr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = ajs
	Fn2673(m, b+22352, b+7200, 93936, 1388096)
	a = m.M
	Ns = m.ExcPending
	if Ns != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u2
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = u3
	u4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = u4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = u4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = u2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = u1
	Nt = m.G0
	aw = Nt - 32
	m.G0 = aw
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872])))
	if u5 != 1 {
		goto iI
	}
	ajt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874])))
	aLL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[871])))
	aLM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[873])))
	e0 = base.B2i32(ajt == 1) & base.F64_eq(aLL, aLM)
a6:
	m.G0 = aw + 32
	if e0 != 0 {
		goto cT
	}
	u6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = u6
	u7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = u6
	ajy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = ajy
	ajz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = ajz
	Nv = m.G0
	ax = Nv - 32
	m.G0 = ax
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878])))
	if u8 != 1 {
		goto iJ
	}
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880])))
	aLP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[877])))
	aLQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[879])))
	e1 = base.B2i32(ajA == 1) & base.F64_eq(aLP, aLQ)
a7:
	m.G0 = ax + 32
	if e1 == 0 {
		goto iK
	}
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(u9+-1) {
		goto iL
	}
	G2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	G3 = float64(0)
	if base.F64_gt(G2, G3)|base.F64_lt(G2, G3) == 1 {
		goto cU
	}
	goto at
d3:
	agL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = agL
	agM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = agM
	Fn2673(m, b+22352, b+8704, 87816, 1386944)
	a = m.M
	Mq = m.ExcPending
	if Mq != 0 {
		goto a
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t0
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = tZ
	*(*int64)(unsafe.Add(a, uint32(l4))) = t0
	t1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = t1
	t2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = t1
	agN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = agN
	agO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = agO
	Mr = m.G0
	al = Mr - 32
	m.G0 = al
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885])))
	if t3 != 1 {
		goto iM
	}
	agP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888])))
	aK2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[886])))
	aK3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[887])))
	eQ = base.B2i32(agP == 1) & base.F64_eq(aK2, aK3)
a8:
	m.G0 = al + 32
	if eQ != 0 {
		goto iN
	}
	agU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = agV
	Fn2673(m, b+22352, b+8656, 87816, 1387016)
	a = m.M
	Mt = m.ExcPending
	if Mt != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t5
	t6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = t6
	t7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = t7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = t7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = t4
	Mu = m.G0
	am = Mu - 32
	m.G0 = am
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894])))
	if t8 != 1 {
		goto iO
	}
	agW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896])))
	aK6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[893])))
	aK7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[895])))
	eR = base.B2i32(agW == 1) & base.F64_eq(aK6, aK7)
a9:
	m.G0 = am + 32
	if eR != 0 {
		goto cV
	}
iN:
	ag1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = ag1
	ag2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = ag2
	Fn823(m, b+22352, l1, b+8608)
	a = m.M
	Mw = m.ExcPending
	if Mw != 0 {
		goto a
	}
	ag3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag3
	ag4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ag4
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = t9
	ua = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = ua
	ag5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = ag5
	ag6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = ag6
	Mx = m.G0
	an = Mx - 32
	m.G0 = an
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
	if ub != 1 {
		goto iP
	}
	ag7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	aLa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[901])))
	aLb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	eS = base.B2i32(ag7 == 1) & base.F64_eq(aLa, aLb)
ba:
	m.G0 = an + 32
	if eS != 0 {
		goto iQ
	}
	uc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = uc
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = uc
	ahc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = ahc
	ahd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = ahd
	Mz = m.G0
	ao = Mz - 32
	m.G0 = ao
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908])))
	if ue != 1 {
		goto iR
	}
	ahe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910])))
	aLe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[907])))
	aLf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[909])))
	eT = base.B2i32(ahe == 1) & base.F64_eq(aLe, aLf)
bb:
	m.G0 = ao + 32
	if eT == 0 {
		goto iS
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(uf+-1) {
		goto iT
	}
	GJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	GK = float64(0)
	if base.F64_gt(GJ, GK)|base.F64_lt(GJ, GK) == 1 {
		goto cW
	}
	goto ap
d1:
	tV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(tV+-1) {
		goto iU
	}
	GG = *(*float64)(unsafe.Add(a, uint32(l2)))
	GH = float64(0)
	if base.F64_gt(GG, GH)|base.F64_lt(GG, GH) == 1 {
		goto cX
	}
	goto l
dZ:
	afN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = afN
	afO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = afO
	Fn115(m, b+22352, l1, b+13088)
	a = m.M
	LZ = m.ExcPending
	if LZ != 0 {
		goto a
	}
	afP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = afP
	afQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = afQ
	Fn2673(m, b+22352, b+13072, 68552, 1382192)
	a = m.M
	L0 = m.ExcPending
	if L0 != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tF
	tG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = tG
	tH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tE
	afR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = afR
	afS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = afS
	L2 = m.G0
	ah = L2 - 32
	m.G0 = ah
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918])))
	if tI != 1 {
		goto iV
	}
	afT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920])))
	aKK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[917])))
	aKL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
	eO = base.B2i32(afT == 1) & base.F64_eq(aKK, aKL)
bc:
	m.G0 = ah + 32
	if eO != 0 {
		goto bd
	}
	afY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = afZ
	Fn2673(m, b+22352, b+13024, 87736, 1382264)
	a = m.M
	L5 = m.ExcPending
	if L5 != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hJ
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = af0
	if hJ == 0 {
		goto bd
	}
	if hJ != 7 {
		goto iW
	}
	aKO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(aKO) == 0 {
		goto bd
	}
iW:
	af1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = af1
	af2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = af2
	Fn2673(m, b+22352, b+13008, 87856, 1382336)
	a = m.M
	L6 = m.ExcPending
	if L6 != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = tJ
	af3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = af4
	L7 = m.G0
	ai = L7 - 32
	m.G0 = ai
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926])))
	if tL != 1 {
		goto iX
	}
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928])))
	aKP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[925])))
	aKQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[927])))
	dj = base.B2i32(af5 == 1) & base.F64_eq(aKP, aKQ)
be:
	m.G0 = ai + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if dj != 0 {
		goto iY
	}
	GB = float64(1)
iZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = GB
	if dj != 0 {
		goto j
	}
	aga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = aga
	agb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = agb
	Fn420(m, b+22352, b+12960)
	a = m.M
	Ma = m.ExcPending
	if Ma != 0 {
		goto a
	}
	goto j
dX:
	ae4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = ae4
	ae5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = ae5
	Fn115(m, b+22352, l1, b+13856)
	a = m.M
	LG = m.ExcPending
	if LG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	Gv = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Gv
	kT = *(*int32)(unsafe.Add(a, _consts[155]))
	eL = kT + l1
	tk = int64(*(*uint8)(unsafe.Add(a, uint32(eL)+400)))
	aKw = *(*float64)(unsafe.Add(a, uint32(eL)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aKw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = tk
	ae6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = ae6
	Fn2673(m, b+22352, b+13840, 69896, 1379816)
	a = m.M
	LH = m.ExcPending
	if LH != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = tm
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = tl
	*(*int64)(unsafe.Add(a, uint32(l4))) = tm
	ae7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = ae7
	ae8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = ae8
	Fn2673(m, b+22352, b+13824, 68552, 1379888)
	a = m.M
	LI = m.ExcPending
	if LI != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = to
	tp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = tp
	tq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = to
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tn
	ae9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = ae9
	afa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = afa
	LJ = m.G0
	ae = LJ - 32
	m.G0 = ae
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940])))
	if tr != 1 {
		goto i0
	}
	afb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942])))
	aKx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[939])))
	aKy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[941])))
	eM = base.B2i32(afb == 1) & base.F64_eq(aKx, aKy)
bf:
	m.G0 = ae + 32
	if eM != 0 {
		goto bg
	}
	afg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = afg
	afh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = afh
	Fn2673(m, b+22352, b+13776, 87736, 1379960)
	a = m.M
	LL = m.ExcPending
	if LL != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hI
	afi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = afi
	if hI == 0 {
		goto bg
	}
	if hI != 7 {
		goto i1
	}
	aKB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(aKB) == 0 {
		goto bg
	}
i1:
	afj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = afj
	afk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = afk
	Fn2673(m, b+22352, b+13760, 87856, 1380032)
	a = m.M
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = tt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = ts
	afl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = afl
	afm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = afm
	LN = m.G0
	af = LN - 32
	m.G0 = af
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948])))
	if tu != 1 {
		goto i2
	}
	afn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950])))
	aKC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[947])))
	aKD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[949])))
	di = base.B2i32(afn == 1) & base.F64_eq(aKC, aKD)
bh:
	m.G0 = af + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if di != 0 {
		goto i3
	}
	Gw = float64(1)
i4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Gw
	if di != 0 {
		goto n
	}
	afs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = aft
	Fn420(m, b+22352, b+13712)
	a = m.M
	LP = m.ExcPending
	if LP != 0 {
		goto a
	}
	goto n
dV:
	adR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = adR
	adS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = adS
	Fn2673(m, b+22352, b+14528, 68552, 1377656)
	a = m.M
	Lj = m.ExcPending
	if Lj != 0 {
		goto a
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sZ
	adT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = adT
	adU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = adU
	Fn2673(m, b+22352, b+14512, 87816, 1377728)
	a = m.M
	Lk = m.ExcPending
	if Lk != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s2
	s3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = s3
	s4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s1
	adV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = adV
	adW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = adW
	Ll = m.G0
	ab = Ll - 32
	m.G0 = ab
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960])))
	if s5 != 1 {
		goto i5
	}
	adX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962])))
	aKk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[959])))
	aKl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[961])))
	eI = base.B2i32(adX == 1) & base.F64_eq(aKk, aKl)
bi:
	m.G0 = ab + 32
	if eI == 0 {
		goto i6
	}
	ad2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = ad3
	Fn420(m, b+22352, b+14464)
	a = m.M
	Ln = m.ExcPending
	if Ln != 0 {
		goto a
	}
	s6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = s6
	s7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = s6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = s7
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = ad4
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = ad5
	Lo = m.G0
	ac = Lo - 32
	m.G0 = ac
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968])))
	if s8 != 1 {
		goto i7
	}
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
	aKo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
	aKp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
	eJ = base.B2i32(ad6 == 1) & base.F64_eq(aKo, aKp)
bj:
	m.G0 = ac + 32
	if eJ != 0 {
		goto i8
	}
	aeb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = aec
	Fn538(m, b+22352, b+14320)
	a = m.M
	Lq = m.ExcPending
	if Lq != 0 {
		goto a
	}
	aed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = aee
	aef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = aeg
	Fn92(m, b+22352, l1, b+14304, b+14288)
	a = m.M
	Lr = m.ExcPending
	if Lr != 0 {
		goto a
	}
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aeh
	aei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aei
	goto m
dT:
	acI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978]))) = acJ
	Fn2673(m, b+22352, b+15280, 87736, 1374488)
	a = m.M
	KO = m.ExcPending
	if KO != 0 {
		goto a
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sx
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = sw
	*(*int64)(unsafe.Add(a, uint32(l4))) = sx
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = hG
	hH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = hG
	acK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = acL
	KP = m.G0
	X = KP - 32
	m.G0 = X
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981])))
	if sy != 1 {
		goto i9
	}
	acM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984])))
	aJ3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
	aJ4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[983])))
	dg = base.B2i32(acM == 1) & base.F64_eq(aJ3, aJ4)
bk:
	m.G0 = X + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if dg != 0 {
		goto ja
	}
	Gj = float64(1)
jb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Gj
	if dg != 0 {
		goto jc
	}
	acR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = acS
	Fn2673(m, b+22352, b+15232, 87816, 1374560)
	a = m.M
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = sz
	Fn2673(m, b+22352, b+15216, 69448, 1374632)
	a = m.M
	KS = m.ExcPending
	if KS != 0 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = sB
jc:
	acT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = acU
	Fn2673(m, b+22352, b+15200, 87816, 1374704)
	a = m.M
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = sD
	Fn2673(m, b+22352, b+15184, 69448, 1374776)
	a = m.M
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = sF
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = acW
	KV = m.G0
	Y = KV - 32
	m.G0 = Y
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994])))
	if sH != 1 {
		goto jd
	}
	acX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
	aJ7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[993])))
	aJ8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[995])))
	dh = base.B2i32(acX == 1) & base.F64_eq(aJ7, aJ8)
bl:
	m.G0 = Y + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	if dh != 0 {
		goto je
	}
	Gk = float64(1)
jf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Gk
	if dh != 0 {
		goto jg
	}
	KX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if KX == 0 {
		goto hj
	}
	sI = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = sI
	sJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = sJ
	ac2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = ac2
	ac3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = ac3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = sJ
	Fn1266(m, b+22352, b+15136, b+15120, -1554927784)
	a = m.M
	KY = m.ExcPending
	if KY != 0 {
		goto a
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sK
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac4
	if sK == 1 {
		kC = b + 20176
		goto jh
	}
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = ac6
	Fn1125(m, b+22336, b+15104)
	a = m.M
	KZ = m.ExcPending
	if KZ != 0 {
		goto a
	}
	kC = b + 22336
jh:
	cy = *(*float64)(unsafe.Add(a, uint32(kC)))
	if base.F64_lt(base.F64_abs(cy), float64(9.223372036854776e+18)) == 0 {
		goto ji
	}
	kE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cy))
jj:
	sL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = sL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = base.F64_convert_i32_s(kE | 2048)
	ac7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = ac9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = sL
	Fn1576(m, b+22352, b+15088, 32888, b+15072, 1374848, 1)
	a = m.M
	K0 = m.ExcPending
	if K0 != 0 {
		goto a
	}
	ada = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = adb
jg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l1)
	K1 = *(*int32)(unsafe.Add(a, _consts[155]))
	kF = K1 + l1
	sM = int64(*(*uint8)(unsafe.Add(a, uint32(kF)+2416)))
	aKb = *(*float64)(unsafe.Add(a, uint32(kF)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aKb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = sM
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = adc
	Fn409(m, b+22352, l1, b+15056)
	a = m.M
	K2 = m.ExcPending
	if K2 != 0 {
		goto a
	}
	Fn403(m, b+22352, l1)
	a = m.M
	K3 = m.ExcPending
	if K3 != 0 {
		goto a
	}
	add = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = add
	ade = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = ade
	Fn2673(m, b+22352, b+15040, 105144, 1374920)
	a = m.M
	K4 = m.ExcPending
	if K4 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gm
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gm
	if 1 < uint64(gm+-1) {
		goto jk
	}
	Gn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Go = float64(0)
	if base.F64_gt(Gn, Go)|base.F64_lt(Gn, Go) == 1 {
		goto cY
	}
bm:
	sQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = sQ
	sR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = sQ
	adv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = adv
	adw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = adw
	Lb = m.G0
	Z = Lb - 32
	m.G0 = Z
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018])))
	if sS != 1 {
		goto jl
	}
	adx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
	aKc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
	aKd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019])))
	eG = base.B2i32(adx == 1) & base.F64_eq(aKc, aKd)
bn:
	m.G0 = Z + 32
	if eG != 0 {
		goto jm
	}
	adC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = adD
	Fn2673(m, b+22352, b+14896, 87720, 1375208)
	a = m.M
	Ld = m.ExcPending
	if Ld != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sU
	sV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = sV
	sW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = sV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = sT
	Le = m.G0
	aa = Le - 32
	m.G0 = aa
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026])))
	if sX != 1 {
		goto jn
	}
	adE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028])))
	aKg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025])))
	aKh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027])))
	eH = base.B2i32(adE == 1) & base.F64_eq(aKg, aKh)
bo:
	m.G0 = aa + 32
	if eH == 0 {
		goto T
	}
jm:
	adJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = adJ
	adK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = adK
	Fn823(m, b+19520, l1, b+14848)
	a = m.M
	Lg = m.ExcPending
	if Lg != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031])))
	if 1 < uint64(sY+-1) {
		goto jo
	}
	Gp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032])))
	Gq = float64(0)
	if base.F64_gt(Gp, Gq)|base.F64_lt(Gp, Gq) == 1 {
		goto cZ
	}
	goto U
dS:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	jS = base.I32_wrap_i64(rK)
	if jS&-129 != 67 {
		goto jp
	}
	if jR&-129 == 67 {
		aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = aaV
		aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = aaW
		aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
		*(*int64)(unsafe.Add(a, uint32(H))) = aaX
		aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = aaY
		J6 = Fn2655(m, H+16, H)
		a = m.M
		ep = J6
		goto C
	}
jp:
	if jS != jR {
		ep = 0
		goto C
	}
	aI7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	aI8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	ep = base.B2i32(base.I32_trunc_sat_f64_u(aI7) == base.I32_trunc_sat_f64_u(aI8))
	goto C
dU:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	jU = base.I32_wrap_i64(rM)
	if jU&-129 != 67 {
		goto jq
	}
	if jT&-129 == 67 {
		aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = aa2
		aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = aa3
		aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
		*(*int64)(unsafe.Add(a, uint32(I))) = aa4
		aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = aa5
		J8 = Fn2655(m, I+16, I)
		a = m.M
		eq = J8
		goto D
	}
jq:
	if jU != jT {
		eq = 0
		goto D
	}
	aJb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	aJc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	eq = base.B2i32(base.I32_trunc_sat_f64_u(aJb) == base.I32_trunc_sat_f64_u(aJc))
	goto D
dW:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	jW = base.I32_wrap_i64(rO)
	if jW&-129 != 67 {
		goto jr
	}
	if jV&-129 == 67 {
		aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = aa9
		aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = aba
		abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
		*(*int64)(unsafe.Add(a, uint32(J))) = abb
		abc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = abc
		Ka = Fn2655(m, J+16, J)
		a = m.M
		er = Ka
		goto E
	}
jr:
	if jW != jV {
		er = 0
		goto E
	}
	aJf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	aJg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	er = base.B2i32(base.I32_trunc_sat_f64_u(aJf) == base.I32_trunc_sat_f64_u(aJg))
	goto E
dY:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	jY = base.I32_wrap_i64(rQ)
	if jY&-129 != 67 {
		goto js
	}
	if jX&-129 == 67 {
		abg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = abg
		abh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = abh
		abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
		*(*int64)(unsafe.Add(a, uint32(K))) = abi
		abj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = abj
		Kc = Fn2655(m, K+16, K)
		a = m.M
		es = Kc
		goto F
	}
js:
	if jY != jX {
		es = 0
		goto F
	}
	aJj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	aJk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	es = base.B2i32(base.I32_trunc_sat_f64_u(aJj) == base.I32_trunc_sat_f64_u(aJk))
	goto F
d0:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	j0 = base.I32_wrap_i64(rS)
	if j0&-129 != 67 {
		goto jt
	}
	if jZ&-129 == 67 {
		abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = abn
		abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = abo
		abp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
		*(*int64)(unsafe.Add(a, uint32(L))) = abp
		abq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = abq
		Ke = Fn2655(m, L+16, L)
		a = m.M
		et = Ke
		goto G
	}
jt:
	if j0 != jZ {
		et = 0
		goto G
	}
	aJn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	aJo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	et = base.B2i32(base.I32_trunc_sat_f64_u(aJn) == base.I32_trunc_sat_f64_u(aJo))
	goto G
d2:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	j2 = base.I32_wrap_i64(rU)
	if j2&-129 != 67 {
		goto ju
	}
	if j1&-129 == 67 {
		abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = abu
		abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = abv
		abw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
		*(*int64)(unsafe.Add(a, uint32(N))) = abw
		abx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = abx
		Kg = Fn2655(m, N+16, N)
		a = m.M
		eu = Kg
		goto H
	}
ju:
	if j2 != j1 {
		eu = 0
		goto H
	}
	aJr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	aJs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	eu = base.B2i32(base.I32_trunc_sat_f64_u(aJr) == base.I32_trunc_sat_f64_u(aJs))
	goto H
d4:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	j4 = base.I32_wrap_i64(rW)
	if j4&-129 != 67 {
		goto jv
	}
	if j3&-129 == 67 {
		abB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = abB
		abC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = abC
		abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
		*(*int64)(unsafe.Add(a, uint32(O))) = abD
		abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = abE
		Ki = Fn2655(m, O+16, O)
		a = m.M
		ev = Ki
		goto I
	}
jv:
	if j4 != j3 {
		ev = 0
		goto I
	}
	aJv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	aJw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	ev = base.B2i32(base.I32_trunc_sat_f64_u(aJv) == base.I32_trunc_sat_f64_u(aJw))
	goto I
d6:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	j6 = base.I32_wrap_i64(rY)
	if j6&-129 != 67 {
		goto jw
	}
	if j5&-129 == 67 {
		abI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = abI
		abJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = abJ
		abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
		*(*int64)(unsafe.Add(a, uint32(P))) = abK
		abL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = abL
		Kk = Fn2655(m, P+16, P)
		a = m.M
		ew = Kk
		goto J
	}
jw:
	if j6 != j5 {
		ew = 0
		goto J
	}
	aJz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	aJA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	ew = base.B2i32(base.I32_trunc_sat_f64_u(aJz) == base.I32_trunc_sat_f64_u(aJA))
	goto J
d8:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	j8 = base.I32_wrap_i64(r0)
	if j8&-129 != 67 {
		goto jx
	}
	if j7&-129 == 67 {
		abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
		*(*int64)(unsafe.Add(a, uint32(Q)+24)) = abP
		abQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
		*(*int64)(unsafe.Add(a, uint32(Q)+16)) = abQ
		abR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
		*(*int64)(unsafe.Add(a, uint32(Q))) = abR
		abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = abS
		Km = Fn2655(m, Q+16, Q)
		a = m.M
		ex = Km
		goto K
	}
jx:
	if j8 != j7 {
		ex = 0
		goto K
	}
	aJD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	aJE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	ex = base.B2i32(base.I32_trunc_sat_f64_u(aJD) == base.I32_trunc_sat_f64_u(aJE))
	goto K
ea:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	ka = base.I32_wrap_i64(r2)
	if ka&-129 != 67 {
		goto jy
	}
	if j9&-129 == 67 {
		abW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
		*(*int64)(unsafe.Add(a, uint32(R)+24)) = abW
		abX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
		*(*int64)(unsafe.Add(a, uint32(R)+16)) = abX
		abY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
		*(*int64)(unsafe.Add(a, uint32(R))) = abY
		abZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = abZ
		Ko = Fn2655(m, R+16, R)
		a = m.M
		ey = Ko
		goto L
	}
jy:
	if ka != j9 {
		ey = 0
		goto L
	}
	aJH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	aJI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	ey = base.B2i32(base.I32_trunc_sat_f64_u(aJH) == base.I32_trunc_sat_f64_u(aJI))
	goto L
ec:
	kb = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kc = base.I32_wrap_i64(r4)
	if kc&-129 != 67 {
		goto jz
	}
	if kb&-129 == 67 {
		ab3 = *(*int64)(unsafe.Add(a, uint32(db)+8))
		*(*int64)(unsafe.Add(a, uint32(S)+24)) = ab3
		ab4 = *(*int64)(unsafe.Add(a, uint32(db)))
		*(*int64)(unsafe.Add(a, uint32(S)+16)) = ab4
		ab5 = *(*int64)(unsafe.Add(a, uint32(b2)))
		*(*int64)(unsafe.Add(a, uint32(S))) = ab5
		ab6 = *(*int64)(unsafe.Add(a, uint32(b2)+8))
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = ab6
		Kq = Fn2655(m, S+16, S)
		a = m.M
		ez = Kq
		goto M
	}
jz:
	if kc != kb {
		ez = 0
		goto M
	}
	aJL = *(*float64)(unsafe.Add(a, uint32(db)))
	aJM = *(*float64)(unsafe.Add(a, uint32(b2)))
	ez = base.B2i32(base.I32_trunc_sat_f64_u(aJL) == base.I32_trunc_sat_f64_u(aJM))
	goto M
ed:
	kd = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ke = base.I32_wrap_i64(r6)
	if ke&-129 != 67 {
		goto jA
	}
	if kd&-129 == 67 {
		aca = *(*int64)(unsafe.Add(a, uint32(dc)+8))
		*(*int64)(unsafe.Add(a, uint32(T)+24)) = aca
		acb = *(*int64)(unsafe.Add(a, uint32(dc)))
		*(*int64)(unsafe.Add(a, uint32(T)+16)) = acb
		acc = *(*int64)(unsafe.Add(a, uint32(b3)))
		*(*int64)(unsafe.Add(a, uint32(T))) = acc
		acd = *(*int64)(unsafe.Add(a, uint32(b3)+8))
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = acd
		Ks = Fn2655(m, T+16, T)
		a = m.M
		eA = Ks
		goto N
	}
jA:
	if ke != kd {
		eA = 0
		goto N
	}
	aJP = *(*float64)(unsafe.Add(a, uint32(dc)))
	aJQ = *(*float64)(unsafe.Add(a, uint32(b3)))
	eA = base.B2i32(base.I32_trunc_sat_f64_u(aJP) == base.I32_trunc_sat_f64_u(aJQ))
	goto N
ee:
	kf = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	kg = base.I32_wrap_i64(r8)
	if kg&-129 != 67 {
		goto jB
	}
	if kf&-129 == 67 {
		ach = *(*int64)(unsafe.Add(a, uint32(dd)+8))
		*(*int64)(unsafe.Add(a, uint32(U)+24)) = ach
		aci = *(*int64)(unsafe.Add(a, uint32(dd)))
		*(*int64)(unsafe.Add(a, uint32(U)+16)) = aci
		acj = *(*int64)(unsafe.Add(a, uint32(b4)))
		*(*int64)(unsafe.Add(a, uint32(U))) = acj
		ack = *(*int64)(unsafe.Add(a, uint32(b4)+8))
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = ack
		Ku = Fn2655(m, U+16, U)
		a = m.M
		eB = Ku
		goto O
	}
jB:
	if kg != kf {
		eB = 0
		goto O
	}
	aJT = *(*float64)(unsafe.Add(a, uint32(dd)))
	aJU = *(*float64)(unsafe.Add(a, uint32(b4)))
	eB = base.B2i32(base.I32_trunc_sat_f64_u(aJT) == base.I32_trunc_sat_f64_u(aJU))
	goto O
eg:
	kh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ki = base.I32_wrap_i64(sa)
	if ki&-129 != 67 {
		goto jC
	}
	if kh&-129 == 67 {
		aco = *(*int64)(unsafe.Add(a, uint32(de)+8))
		*(*int64)(unsafe.Add(a, uint32(V)+24)) = aco
		acp = *(*int64)(unsafe.Add(a, uint32(de)))
		*(*int64)(unsafe.Add(a, uint32(V)+16)) = acp
		acq = *(*int64)(unsafe.Add(a, uint32(b5)))
		*(*int64)(unsafe.Add(a, uint32(V))) = acq
		acr = *(*int64)(unsafe.Add(a, uint32(b5)+8))
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = acr
		Kw = Fn2655(m, V+16, V)
		a = m.M
		eC = Kw
		goto P
	}
jC:
	if ki != kh {
		eC = 0
		goto P
	}
	aJX = *(*float64)(unsafe.Add(a, uint32(de)))
	aJY = *(*float64)(unsafe.Add(a, uint32(b5)))
	eC = base.B2i32(base.I32_trunc_sat_f64_u(aJX) == base.I32_trunc_sat_f64_u(aJY))
	goto P
ei:
	kj = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	kk = base.I32_wrap_i64(sc)
	if kk&-129 != 67 {
		goto jD
	}
	if kj&-129 == 67 {
		acv = *(*int64)(unsafe.Add(a, uint32(df)+8))
		*(*int64)(unsafe.Add(a, uint32(W)+24)) = acv
		acw = *(*int64)(unsafe.Add(a, uint32(df)))
		*(*int64)(unsafe.Add(a, uint32(W)+16)) = acw
		acx = *(*int64)(unsafe.Add(a, uint32(b6)))
		*(*int64)(unsafe.Add(a, uint32(W))) = acx
		acy = *(*int64)(unsafe.Add(a, uint32(b6)+8))
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = acy
		Ky = Fn2655(m, W+16, W)
		a = m.M
		eD = Ky
		goto Q
	}
jD:
	if kk != kj {
		eD = 0
		goto Q
	}
	aJ1 = *(*float64)(unsafe.Add(a, uint32(df)))
	aJ2 = *(*float64)(unsafe.Add(a, uint32(b6)))
	eD = base.B2i32(base.I32_trunc_sat_f64_u(aJ1) == base.I32_trunc_sat_f64_u(aJ2))
	goto Q
ek:
	KD = Fn2564(m, kn, kl)
	a = m.M
	b7 = KD
	goto el
R:
	gk = sf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto cr
em:
	if base.F64_ge(p, float64(0)) == 0 {
		goto jE
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto R
	}
jE:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto c0
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto c0
	}
	kr = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
jF:
	gk = base.I64_extend_i32_u(kr) | -2212217395085312
	goto cr
en:
	si = 9221120237041090560
	goto eo
c0:
	KE = 0
	kp = Fn2542(m, KE, 4)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, _consts[155]))
	gG = kp + KF
	sj = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(gG)+8)) = sj
	*(*int32)(unsafe.Add(a, uint32(gG))) = base.F64_lt(p, float64(0))
	if uint64(sj) < 4294967296 {
		goto jG
	}
	kq = 2
jH:
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = kq
	kr = kp
	goto jF
jG:
	kq = 1
	goto jH
ep:
	sk = -2243003720663040
	goto eq
S:
	gl = sl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto cs
er:
	if base.F64_ge(q, float64(0)) == 0 {
		goto jI
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto S
	}
jI:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto c1
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto c1
	}
	kw = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
jJ:
	gl = base.I64_extend_i32_u(kw) | -2212217395085312
	goto cs
es:
	so = 9221120237041090560
	goto et
c1:
	KI = 0
	ku = Fn2542(m, KI, 4)
	a = m.M
	KJ = *(*int32)(unsafe.Add(a, _consts[155]))
	gH = ku + KJ
	sp = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(gH)+8)) = sp
	*(*int32)(unsafe.Add(a, uint32(gH))) = base.F64_lt(q, float64(0))
	if uint64(sp) < 4294967296 {
		goto jK
	}
	kv = 2
jL:
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = kv
	kw = ku
	goto jJ
jK:
	kv = 1
	goto jL
eu:
	sq = -2243003720663040
	goto ev
i9:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[984])))
	kz = base.I32_wrap_i64(sy)
	if kz&-129 != 67 {
		goto jM
	}
	if ky&-129 == 67 {
		acN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981])))
		*(*int64)(unsafe.Add(a, uint32(X)+24)) = acN
		acO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
		*(*int64)(unsafe.Add(a, uint32(X)+16)) = acO
		acP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983])))
		*(*int64)(unsafe.Add(a, uint32(X))) = acP
		acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984])))
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = acQ
		KQ = Fn2655(m, X+16, X)
		a = m.M
		dg = KQ
		goto bk
	}
jM:
	if kz != ky {
		dg = 0
		goto bk
	}
	aJ5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
	aJ6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[983])))
	dg = base.B2i32(base.I32_trunc_sat_f64_u(aJ5) == base.I32_trunc_sat_f64_u(aJ6))
	goto bk
ja:
	Gj = float64(0)
	goto jb
jd:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
	kB = base.I32_wrap_i64(sH)
	if kB&-129 != 67 {
		goto jN
	}
	if kA&-129 == 67 {
		acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994])))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = acY
		acZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993])))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = acZ
		ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995])))
		*(*int64)(unsafe.Add(a, uint32(Y))) = ac0
		ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ac1
		KW = Fn2655(m, Y+16, Y)
		a = m.M
		dh = KW
		goto bl
	}
jN:
	if kB != kA {
		dh = 0
		goto bl
	}
	aJ9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[993])))
	aKa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[995])))
	dh = base.B2i32(base.I32_trunc_sat_f64_u(aJ9) == base.I32_trunc_sat_f64_u(aKa))
	goto bl
je:
	Gk = float64(0)
	goto jf
ji:
	if 9218868437227405311 < base.I64_reinterpret_f64(cy)&9223372036854775807 {
		kD = 0
		goto jO
	}
	Gl = float64(4.294967296e+09)
	i0 = base.F64_copysign(base.F64_sub(cy, base.F64_mul(base.F64_trunc(base.F64_mul(cy, float64(2.3283064365386963e-10))), Gl)), cy)
	if base.F64_lt(i0, float64(0)) != 0 {
		goto jP
	}
	Gm = i0
jQ:
	kD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Gm))
jO:
	kE = kD
	goto jj
jP:
	Gm = base.F64_add(i0, Gl)
	goto jQ
cY:
	adh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = adh
	adi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = adi
	adj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = adj
	adk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = adk
	Fn2673(m, b+22352, b+15008, 105144, 1374992)
	a = m.M
	K6 = m.ExcPending
	if K6 != 0 {
		goto a
	}
	adl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = adm
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if K7 == 0 {
		goto hi
	}
	adn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = ado
	adp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = adp
	adq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = adq
	Fn1576(m, b+22352, b+14992, 67704, b+14976, 1375064, 1)
	a = m.M
	K8 = m.ExcPending
	if K8 != 0 {
		goto a
	}
	adr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = adr
	ads = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ads
	K9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if K9 == 0 {
		goto hh
	}
	sO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = sO
	sP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = sP
	adt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = adt
	adu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = adu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = sO
	Fn1576(m, b+20160, b+14960, 105144, b+14944, 1375136, 1)
	a = m.M
	La = m.ExcPending
	if La != 0 {
		goto a
	}
	goto bm
jk:
	if gm == 0 {
		goto bm
	}
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = adg
	K5 = Fn2548(m, b+15024)
	a = m.M
	if K5 == 0 {
		goto bm
	}
	goto cY
jl:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
	kH = base.I32_wrap_i64(sS)
	if kH&-129 != 67 {
		goto jR
	}
	if kG&-129 == 67 {
		ady = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018])))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = ady
		adz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = adz
		adA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019])))
		*(*int64)(unsafe.Add(a, uint32(Z))) = adA
		adB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = adB
		Lc = Fn2655(m, Z+16, Z)
		a = m.M
		eG = Lc
		goto bn
	}
jR:
	if kH != kG {
		eG = 0
		goto bn
	}
	aKe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
	aKf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019])))
	eG = base.B2i32(base.I32_trunc_sat_f64_u(aKe) == base.I32_trunc_sat_f64_u(aKf))
	goto bn
jn:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1028])))
	kJ = base.I32_wrap_i64(sX)
	if kJ&-129 != 67 {
		goto jS
	}
	if kI&-129 == 67 {
		adF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026])))
		*(*int64)(unsafe.Add(a, uint32(aa)+24)) = adF
		adG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025])))
		*(*int64)(unsafe.Add(a, uint32(aa)+16)) = adG
		adH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027])))
		*(*int64)(unsafe.Add(a, uint32(aa))) = adH
		adI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028])))
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = adI
		Lf = Fn2655(m, aa+16, aa)
		a = m.M
		eH = Lf
		goto bo
	}
jS:
	if kJ != kI {
		eH = 0
		goto bo
	}
	aKi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025])))
	aKj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027])))
	eH = base.B2i32(base.I32_trunc_sat_f64_u(aKi) == base.I32_trunc_sat_f64_u(aKj))
	goto bo
cZ:
	adN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = adO
	Fn420(m, b+22352, b+14816)
	a = m.M
	Li = m.ExcPending
	if Li != 0 {
		goto a
	}
	adP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = adQ
	goto T
jo:
	if sY == 0 {
		goto U
	}
	adL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = adM
	Lh = Fn2548(m, b+14832)
	a = m.M
	if Lh == 0 {
		goto U
	}
	goto cZ
i6:
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if 1 < uint64(tb+-1) {
		goto jT
	}
	Gr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	Gs = float64(0)
	if base.F64_gt(Gr, Gs)|base.F64_lt(Gr, Gs) == 1 {
		goto c2
	}
	goto Y
i5:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[962])))
	kL = base.I32_wrap_i64(s5)
	if kL&-129 != 67 {
		goto jU
	}
	if kK&-129 == 67 {
		adY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960])))
		*(*int64)(unsafe.Add(a, uint32(ab)+24)) = adY
		adZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959])))
		*(*int64)(unsafe.Add(a, uint32(ab)+16)) = adZ
		ad0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961])))
		*(*int64)(unsafe.Add(a, uint32(ab))) = ad0
		ad1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962])))
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ad1
		Lm = Fn2655(m, ab+16, ab)
		a = m.M
		eI = Lm
		goto bi
	}
jU:
	if kL != kK {
		eI = 0
		goto bi
	}
	aKm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[959])))
	aKn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[961])))
	eI = base.B2i32(base.I32_trunc_sat_f64_u(aKm) == base.I32_trunc_sat_f64_u(aKn))
	goto bi
i8:
	aej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = aej
	aek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = aek
	Fn538(m, b+22352, b+14416)
	a = m.M
	Ls = m.ExcPending
	if Ls != 0 {
		goto a
	}
	s9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = s9
	ta = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = ta
	ael = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aem = *(*int64)(unsafe.Add(a, uint32(l3)))
	aen = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = aeo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = ta
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = aep
	aeq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = aeq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = aem
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = ael
	aer = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = aer
	aes = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = aes
	Fn89(m, b+22352, l1, b+14400, b+14384, b+14368, b+14352, b+14336)
	a = m.M
	Lt = m.ExcPending
	if Lt != 0 {
		goto a
	}
	aet = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aet
	aeu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aeu
	goto m
i7:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
	kN = base.I32_wrap_i64(s8)
	if kN&-129 != 67 {
		goto jV
	}
	if kM&-129 == 67 {
		ad7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968])))
		*(*int64)(unsafe.Add(a, uint32(ac)+24)) = ad7
		ad8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = ad8
		ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
		*(*int64)(unsafe.Add(a, uint32(ac))) = ad9
		aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aea
		Lp = Fn2655(m, ac+16, ac)
		a = m.M
		eJ = Lp
		goto bj
	}
jV:
	if kN != kM {
		eJ = 0
		goto bj
	}
	aKq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
	aKr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
	eJ = base.B2i32(base.I32_trunc_sat_f64_u(aKq) == base.I32_trunc_sat_f64_u(aKr))
	goto bj
c2:
	aex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aex
	aey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = aez
	aeA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = aeA
	Fn2673(m, b+22352, b+14256, 87816, 1379600)
	a = m.M
	Lv = m.ExcPending
	if Lv != 0 {
		goto a
	}
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = td
	aeB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = aeB
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = aeC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = td
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = tc
	Lw = m.G0
	ad = Lw - 32
	m.G0 = ad
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068])))
	if te != 1 {
		goto jW
	}
	aeD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070])))
	aKs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067])))
	aKt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069])))
	eK = base.B2i32(aeD == 1) & base.F64_eq(aKs, aKt)
bp:
	m.G0 = ad + 32
	if eK != 0 {
		goto jX
	}
	aeI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = aeI
	aeJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = aeJ
	Fn420(m, b+22352, b+14112)
	a = m.M
	Ly = m.ExcPending
	if Ly != 0 {
		goto a
	}
	aeK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = aeL
	Fn538(m, b+22352, b+14096)
	a = m.M
	Lz = m.ExcPending
	if Lz != 0 {
		goto a
	}
	aeM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = aeM
	aeN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = aeN
	aeO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = aeO
	aeP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = aeP
	Fn92(m, b+22352, l1, b+14080, b+14064)
	a = m.M
	LA = m.ExcPending
	if LA != 0 {
		goto a
	}
	aeQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aeR
jY:
	ae2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ae3
	goto m
jT:
	if tb == 0 {
		goto Y
	}
	aev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = aev
	aew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = aew
	Lu = Fn2548(m, b+14272)
	a = m.M
	if Lu == 0 {
		goto Y
	}
	goto c2
jX:
	aeS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = aeS
	aeT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = aeT
	Fn538(m, b+22352, b+14208)
	a = m.M
	LB = m.ExcPending
	if LB != 0 {
		goto a
	}
	LC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if LC == 0 {
		goto hg
	}
	tf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = tf
	tg = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = tg
	aeU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = aeU
	aeV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = aeV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = tg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = tf
	Fn1266(m, b+20096, b+14192, b+14176, -1554927784)
	a = m.M
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
	aeW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if aeW == 1 {
		kQ = b + 20096
		goto jZ
	}
	aeX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = aeX
	aeY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = aeY
	Fn1125(m, b+22336, b+14160)
	a = m.M
	LE = m.ExcPending
	if LE != 0 {
		goto a
	}
	kQ = b + 22336
jZ:
	cz = *(*float64)(unsafe.Add(a, uint32(kQ)))
	if base.F64_lt(base.F64_abs(cz), float64(9.223372036854776e+18)) == 0 {
		goto j0
	}
	kS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
j1:
	th = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = th
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = base.F64_convert_i32_s(kS & -16777217)
	aeZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = aeZ
	ae0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = ae0
	ae1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = ae1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = th
	Fn1576(m, b+22352, b+14144, 32888, b+14128, 1379672, 1)
	a = m.M
	LF = m.ExcPending
	if LF != 0 {
		goto a
	}
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ti
	goto jY
jW:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1070])))
	kP = base.I32_wrap_i64(te)
	if kP&-129 != 67 {
		goto j2
	}
	if kO&-129 == 67 {
		aeE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068])))
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = aeE
		aeF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067])))
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = aeF
		aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069])))
		*(*int64)(unsafe.Add(a, uint32(ad))) = aeG
		aeH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070])))
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aeH
		Lx = Fn2655(m, ad+16, ad)
		a = m.M
		eK = Lx
		goto bp
	}
j2:
	if kP != kO {
		eK = 0
		goto bp
	}
	aKu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067])))
	aKv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069])))
	eK = base.B2i32(base.I32_trunc_sat_f64_u(aKu) == base.I32_trunc_sat_f64_u(aKv))
	goto bp
j0:
	if 9218868437227405311 < base.I64_reinterpret_f64(cz)&9223372036854775807 {
		kR = 0
		goto j3
	}
	Gt = float64(4.294967296e+09)
	i1 = base.F64_copysign(base.F64_sub(cz, base.F64_mul(base.F64_trunc(base.F64_mul(cz, float64(2.3283064365386963e-10))), Gt)), cz)
	if base.F64_lt(i1, float64(0)) != 0 {
		goto j4
	}
	Gu = i1
j5:
	kR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Gu))
j3:
	kS = kR
	goto j1
j4:
	Gu = base.F64_add(i1, Gt)
	goto j5
bg:
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(tv+-1) {
		goto j6
	}
	Gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	Gy = float64(0)
	if base.F64_gt(Gx, Gy)|base.F64_lt(Gx, Gy) != 1 {
		goto bq
	}
	goto cv
i0:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[942])))
	kV = base.I32_wrap_i64(tr)
	if kV&-129 != 67 {
		goto j7
	}
	if kU&-129 == 67 {
		afc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940])))
		*(*int64)(unsafe.Add(a, uint32(ae)+24)) = afc
		afd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939])))
		*(*int64)(unsafe.Add(a, uint32(ae)+16)) = afd
		afe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941])))
		*(*int64)(unsafe.Add(a, uint32(ae))) = afe
		aff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942])))
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = aff
		LK = Fn2655(m, ae+16, ae)
		a = m.M
		eM = LK
		goto bf
	}
j7:
	if kV != kU {
		eM = 0
		goto bf
	}
	aKz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[939])))
	aKA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[941])))
	eM = base.B2i32(base.I32_trunc_sat_f64_u(aKz) == base.I32_trunc_sat_f64_u(aKA))
	goto bf
i2:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[950])))
	kX = base.I32_wrap_i64(tu)
	if kX&-129 != 67 {
		goto j8
	}
	if kW&-129 == 67 {
		afo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948])))
		*(*int64)(unsafe.Add(a, uint32(af)+24)) = afo
		afp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947])))
		*(*int64)(unsafe.Add(a, uint32(af)+16)) = afp
		afq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949])))
		*(*int64)(unsafe.Add(a, uint32(af))) = afq
		afr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950])))
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = afr
		LO = Fn2655(m, af+16, af)
		a = m.M
		di = LO
		goto bh
	}
j8:
	if kX != kW {
		di = 0
		goto bh
	}
	aKE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[947])))
	aKF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[949])))
	di = base.B2i32(base.I32_trunc_sat_f64_u(aKE) == base.I32_trunc_sat_f64_u(aKF))
	goto bh
i3:
	Gw = float64(0)
	goto i4
bq:
	afw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = afx
	Fn2673(m, b+22352, b+13424, 87736, 1380104)
	a = m.M
	LR = m.ExcPending
	if LR != 0 {
		goto a
	}
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tx
	ty = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = ty
	tz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = ty
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = tw
	LS = m.G0
	ag = LS - 32
	m.G0 = ag
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102])))
	if tA != 1 {
		goto j9
	}
	afy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104])))
	aKG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101])))
	aKH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103])))
	eN = base.B2i32(afy == 1) & base.F64_eq(aKG, aKH)
br:
	m.G0 = ag + 32
	if eN != 0 {
		goto g8
	}
	afD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = afE
	Fn538(m, b+22352, b+13216)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto a
	}
	LV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if LV == 0 {
		goto g7
	}
	tB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = tB
	tC = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = tC
	afF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = afG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = tB
	Fn1266(m, b+20096, b+13200, b+13184, 1568779969)
	a = m.M
	LW = m.ExcPending
	if LW != 0 {
		goto a
	}
	afH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if afH == 1 {
		k0 = b + 20096
		goto ka
	}
	afI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = afJ
	Fn1125(m, b+22336, b+13168)
	a = m.M
	LX = m.ExcPending
	if LX != 0 {
		goto a
	}
	k0 = b + 22336
ka:
	cA = *(*float64)(unsafe.Add(a, uint32(k0)))
	if base.F64_lt(base.F64_abs(cA), float64(9.223372036854776e+18)) == 0 {
		goto kb
	}
	k2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cA))
kc:
	tD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = tD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = base.F64_convert_i32_s(k2 & -33554433)
	afK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = afK
	afL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = afL
	afM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = afM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = tD
	Fn1576(m, b+22352, b+13152, 87888, b+13136, 1380176, 1)
	a = m.M
	LY = m.ExcPending
	if LY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j6:
	if tv == 0 {
		goto bq
	}
	afu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = afu
	afv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = afv
	LQ = Fn2548(m, b+13696)
	a = m.M
	if LQ != 0 {
		goto cv
	}
	goto bq
j9:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1104])))
	kZ = base.I32_wrap_i64(tA)
	if kZ&-129 != 67 {
		goto kd
	}
	if kY&-129 == 67 {
		afz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102])))
		*(*int64)(unsafe.Add(a, uint32(ag)+24)) = afz
		afA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101])))
		*(*int64)(unsafe.Add(a, uint32(ag)+16)) = afA
		afB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103])))
		*(*int64)(unsafe.Add(a, uint32(ag))) = afB
		afC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104])))
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = afC
		LT = Fn2655(m, ag+16, ag)
		a = m.M
		eN = LT
		goto br
	}
kd:
	if kZ != kY {
		eN = 0
		goto br
	}
	aKI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101])))
	aKJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103])))
	eN = base.B2i32(base.I32_trunc_sat_f64_u(aKI) == base.I32_trunc_sat_f64_u(aKJ))
	goto br
kb:
	if 9218868437227405311 < base.I64_reinterpret_f64(cA)&9223372036854775807 {
		k1 = 0
		goto ke
	}
	Gz = float64(4.294967296e+09)
	i2 = base.F64_copysign(base.F64_sub(cA, base.F64_mul(base.F64_trunc(base.F64_mul(cA, float64(2.3283064365386963e-10))), Gz)), cA)
	if base.F64_lt(i2, float64(0)) != 0 {
		goto kf
	}
	GA = i2
kg:
	k1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(GA))
ke:
	k2 = k1
	goto kc
kf:
	GA = base.F64_add(i2, Gz)
	goto kg
bd:
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(tM+-1) {
		goto kh
	}
	GC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	GD = float64(0)
	if base.F64_gt(GC, GD)|base.F64_lt(GC, GD) != 1 {
		goto bs
	}
	goto cy
iV:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[920])))
	k4 = base.I32_wrap_i64(tI)
	if k4&-129 != 67 {
		goto ki
	}
	if k3&-129 == 67 {
		afU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918])))
		*(*int64)(unsafe.Add(a, uint32(ah)+24)) = afU
		afV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917])))
		*(*int64)(unsafe.Add(a, uint32(ah)+16)) = afV
		afW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
		*(*int64)(unsafe.Add(a, uint32(ah))) = afW
		afX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920])))
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = afX
		L3 = Fn2655(m, ah+16, ah)
		a = m.M
		eO = L3
		goto bc
	}
ki:
	if k4 != k3 {
		eO = 0
		goto bc
	}
	aKM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[917])))
	aKN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
	eO = base.B2i32(base.I32_trunc_sat_f64_u(aKM) == base.I32_trunc_sat_f64_u(aKN))
	goto bc
iX:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[928])))
	k6 = base.I32_wrap_i64(tL)
	if k6&-129 != 67 {
		goto kj
	}
	if k5&-129 == 67 {
		af6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926])))
		*(*int64)(unsafe.Add(a, uint32(ai)+24)) = af6
		af7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925])))
		*(*int64)(unsafe.Add(a, uint32(ai)+16)) = af7
		af8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927])))
		*(*int64)(unsafe.Add(a, uint32(ai))) = af8
		af9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928])))
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = af9
		L8 = Fn2655(m, ai+16, ai)
		a = m.M
		dj = L8
		goto be
	}
kj:
	if k6 != k5 {
		dj = 0
		goto be
	}
	aKR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[925])))
	aKS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[927])))
	dj = base.B2i32(base.I32_trunc_sat_f64_u(aKR) == base.I32_trunc_sat_f64_u(aKS))
	goto be
iY:
	GB = float64(0)
	goto iZ
bs:
	age = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = age
	agf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = agf
	Fn2673(m, b+22352, b+10096, 87736, 1382408)
	a = m.M
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tO
	tP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = tP
	tQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129]))) = tO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130]))) = tN
	Md = m.G0
	aj = Md - 32
	m.G0 = aj
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128])))
	if tR != 1 {
		goto kk
	}
	agg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130])))
	aKT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127])))
	aKU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129])))
	eP = base.B2i32(agg == 1) & base.F64_eq(aKT, aKU)
bt:
	m.G0 = aj + 32
	if eP != 0 {
		goto gZ
	}
	agl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131]))) = agl
	agm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132]))) = agm
	Fn538(m, b+22352, b+9888)
	a = m.M
	Mf = m.ExcPending
	if Mf != 0 {
		goto a
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Mg == 0 {
		goto gY
	}
	tS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = tS
	tT = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = tT
	agn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135]))) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136]))) = ago
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137]))) = tT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138]))) = tS
	Fn1266(m, b+20096, b+9872, b+9856, 1568779969)
	a = m.M
	Mh = m.ExcPending
	if Mh != 0 {
		goto a
	}
	agp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if agp == 1 {
		k9 = b + 20096
		goto kl
	}
	agq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139]))) = agq
	agr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140]))) = agr
	Fn1125(m, b+22336, b+9840)
	a = m.M
	Mi = m.ExcPending
	if Mi != 0 {
		goto a
	}
	k9 = b + 22336
kl:
	cB = *(*float64)(unsafe.Add(a, uint32(k9)))
	if base.F64_lt(base.F64_abs(cB), float64(9.223372036854776e+18)) == 0 {
		goto km
	}
	lb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
kn:
	tU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141]))) = tU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142]))) = base.F64_convert_i32_s(lb & -33554433)
	ags = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143]))) = ags
	agt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144]))) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = agu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146]))) = tU
	Fn1576(m, b+22352, b+9824, 87888, b+9808, 1382480, 1)
	a = m.M
	Mj = m.ExcPending
	if Mj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
kh:
	if tM == 0 {
		goto bs
	}
	agc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = agd
	Mb = Fn2548(m, b+12944)
	a = m.M
	if Mb != 0 {
		goto cy
	}
	goto bs
kk:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1130])))
	k8 = base.I32_wrap_i64(tR)
	if k8&-129 != 67 {
		goto ko
	}
	if k7&-129 == 67 {
		agh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128])))
		*(*int64)(unsafe.Add(a, uint32(aj)+24)) = agh
		agi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127])))
		*(*int64)(unsafe.Add(a, uint32(aj)+16)) = agi
		agj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129])))
		*(*int64)(unsafe.Add(a, uint32(aj))) = agj
		agk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130])))
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = agk
		Me = Fn2655(m, aj+16, aj)
		a = m.M
		eP = Me
		goto bt
	}
ko:
	if k8 != k7 {
		eP = 0
		goto bt
	}
	aKV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127])))
	aKW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129])))
	eP = base.B2i32(base.I32_trunc_sat_f64_u(aKV) == base.I32_trunc_sat_f64_u(aKW))
	goto bt
km:
	if 9218868437227405311 < base.I64_reinterpret_f64(cB)&9223372036854775807 {
		la = 0
		goto kp
	}
	GE = float64(4.294967296e+09)
	i3 = base.F64_copysign(base.F64_sub(cB, base.F64_mul(base.F64_trunc(base.F64_mul(cB, float64(2.3283064365386963e-10))), GE)), cB)
	if base.F64_lt(i3, float64(0)) != 0 {
		goto kq
	}
	GF = i3
kr:
	la = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(GF))
kp:
	lb = la
	goto kn
kq:
	GF = base.F64_add(i3, GE)
	goto kr
cX:
	agx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = agy
	Fn2673(m, b+22352, b+9744, 87736, 1386008)
	a = m.M
	Ml = m.ExcPending
	if Ml != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hK
	agz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = agz
	if hK == 0 {
		goto l
	}
	if hK != 7 {
		goto ks
	}
	aKX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(aKX) == 0 {
		goto l
	}
ks:
	agA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = agA
	agB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = agB
	Fn2673(m, b+22352, b+9728, 87856, 1386080)
	a = m.M
	Mm = m.ExcPending
	if Mm != 0 {
		goto a
	}
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153]))) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154]))) = tW
	agC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = agC
	agD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = agD
	Mn = m.G0
	ak = Mn - 32
	m.G0 = ak
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154])))
	if tY != 1 {
		goto kt
	}
	agE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156])))
	aKY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	aKZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155])))
	dk = base.B2i32(agE == 1) & base.F64_eq(aKY, aKZ)
bu:
	m.G0 = ak + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if dk != 0 {
		goto ku
	}
	GI = float64(1)
kv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = GI
	if dk != 0 {
		goto k
	}
	agJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = agJ
	agK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = agK
	Fn420(m, b+22352, b+9680)
	a = m.M
	Mp = m.ExcPending
	if Mp != 0 {
		goto a
	}
	goto k
iU:
	if tV == 0 {
		goto l
	}
	agv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = agw
	Mk = Fn2548(m, b+9760)
	a = m.M
	if Mk == 0 {
		goto l
	}
	goto cX
kt:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1156])))
	ld = base.I32_wrap_i64(tY)
	if ld&-129 != 67 {
		goto kw
	}
	if lc&-129 == 67 {
		agF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154])))
		*(*int64)(unsafe.Add(a, uint32(ak)+24)) = agF
		agG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
		*(*int64)(unsafe.Add(a, uint32(ak)+16)) = agG
		agH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155])))
		*(*int64)(unsafe.Add(a, uint32(ak))) = agH
		agI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156])))
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = agI
		Mo = Fn2655(m, ak+16, ak)
		a = m.M
		dk = Mo
		goto bu
	}
kw:
	if ld != lc {
		dk = 0
		goto bu
	}
	aK0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	aK1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155])))
	dk = base.B2i32(base.I32_trunc_sat_f64_u(aK0) == base.I32_trunc_sat_f64_u(aK1))
	goto bu
ku:
	GI = float64(0)
	goto kv
cV:
	aiT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = aiT
	aiU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = aiU
	Fn538(m, b+22352, b+7536)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
iM:
	le = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[888])))
	lf = base.I32_wrap_i64(t3)
	if lf&-129 != 67 {
		goto kx
	}
	if le&-129 == 67 {
		agQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885])))
		*(*int64)(unsafe.Add(a, uint32(al)+24)) = agQ
		agR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886])))
		*(*int64)(unsafe.Add(a, uint32(al)+16)) = agR
		agS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887])))
		*(*int64)(unsafe.Add(a, uint32(al))) = agS
		agT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888])))
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = agT
		Ms = Fn2655(m, al+16, al)
		a = m.M
		eQ = Ms
		goto a8
	}
kx:
	if lf != le {
		eQ = 0
		goto a8
	}
	aK4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[886])))
	aK5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[887])))
	eQ = base.B2i32(base.I32_trunc_sat_f64_u(aK4) == base.I32_trunc_sat_f64_u(aK5))
	goto a8
iO:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[896])))
	lh = base.I32_wrap_i64(t8)
	if lh&-129 != 67 {
		goto ky
	}
	if lg&-129 == 67 {
		agX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894])))
		*(*int64)(unsafe.Add(a, uint32(am)+24)) = agX
		agY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893])))
		*(*int64)(unsafe.Add(a, uint32(am)+16)) = agY
		agZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895])))
		*(*int64)(unsafe.Add(a, uint32(am))) = agZ
		ag0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896])))
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = ag0
		Mv = Fn2655(m, am+16, am)
		a = m.M
		eR = Mv
		goto a9
	}
ky:
	if lh != lg {
		eR = 0
		goto a9
	}
	aK8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[893])))
	aK9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[895])))
	eR = base.B2i32(base.I32_trunc_sat_f64_u(aK8) == base.I32_trunc_sat_f64_u(aK9))
	goto a9
q:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l2))) = cE
	GW = float64(0)
	if base.F64_gt(cE, GW)|base.F64_lt(cE, GW) != 0 {
		goto kz
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if M4 != 9 {
		goto kA
	}
	air = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = air
	ais = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = ais
	Fn1082(m, b+22352, b+7504)
	a = m.M
	M5 = m.ExcPending
	if M5 != 0 {
		goto a
	}
	ait = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ait
	aiu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aiu
kB:
	aiz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if aiz == 1 {
		lB = b + 20240
		goto kC
	}
	aiA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = aiB
	Fn1125(m, b+22352, b+7488)
	a = m.M
	M7 = m.ExcPending
	if M7 != 0 {
		goto a
	}
	lB = b + 22352
kC:
	cF = *(*float64)(unsafe.Add(a, uint32(lB)))
	if base.F64_lt(base.F64_abs(cF), float64(9.223372036854776e+18)) == 0 {
		goto kD
	}
	lD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
kE:
	if lD&256 == 0 {
		goto kF
	}
	aiC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = aiC
	aiD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = aiD
	Fn411(m, b+22352, l1, b+7472)
	a = m.M
	M8 = m.ExcPending
	if M8 != 0 {
		goto a
	}
	aiE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aiE
	aiF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiF
	goto b
iQ:
	Fn659(m, l4, l1)
	a = m.M
	MV = m.ExcPending
	if MV != 0 {
		goto a
	}
	uw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = uw
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172]))) = uw
	ah3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173]))) = ah3
	ah4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174]))) = ah4
	MW = m.G0
	aq = MW - 32
	m.G0 = aq
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172])))
	if uy != 1 {
		goto kG
	}
	ah5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174])))
	aLn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171])))
	aLo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173])))
	dl = base.B2i32(ah5 == 1) & base.F64_eq(aLn, aLo)
bv:
	m.G0 = aq + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if dl != 0 {
		goto kH
	}
	GR = float64(1)
kI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = GR
	if dl != 0 {
		goto kJ
	}
	aia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175]))) = aia
	aib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176]))) = aib
	Fn2673(m, b+22352, b+8528, 87816, 1387448)
	a = m.M
	MY = m.ExcPending
	if MY != 0 {
		goto a
	}
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uA
	uB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177]))) = uB
	uC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1178]))) = uC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179]))) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180]))) = uC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181]))) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182]))) = uz
	MZ = m.G0
	ar = MZ - 32
	m.G0 = ar
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180])))
	if uD != 1 {
		goto kK
	}
	aic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182])))
	aLr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179])))
	aLs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181])))
	eV = base.B2i32(aic == 1) & base.F64_eq(aLr, aLs)
bw:
	m.G0 = ar + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if eV != 0 {
		goto kL
	}
	GS = float64(1)
kM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = GS
kJ:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hM
	aih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aih
	if 1 < uint64(hM+-1) {
		goto kN
	}
	GT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	GU = float64(0)
	if base.F64_gt(GT, GU)|base.F64_lt(GT, GU) == 1 {
		goto c3
	}
kO:
	cE = float64(1)
	goto q
iP:
	li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	lj = base.I32_wrap_i64(ub)
	if lj&-129 != 67 {
		goto kP
	}
	if li&-129 == 67 {
		ag8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902])))
		*(*int64)(unsafe.Add(a, uint32(an)+24)) = ag8
		ag9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901])))
		*(*int64)(unsafe.Add(a, uint32(an)+16)) = ag9
		aha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
		*(*int64)(unsafe.Add(a, uint32(an))) = aha
		ahb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = ahb
		My = Fn2655(m, an+16, an)
		a = m.M
		eS = My
		goto ba
	}
kP:
	if lj != li {
		eS = 0
		goto ba
	}
	aLc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[901])))
	aLd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	eS = base.B2i32(base.I32_trunc_sat_f64_u(aLc) == base.I32_trunc_sat_f64_u(aLd))
	goto ba
c4:
	ah1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183]))) = ah1
	ah2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1184]))) = ah2
	Fn538(m, b+22352, b+7760)
	a = m.M
	MU = m.ExcPending
	if MU != 0 {
		goto a
	}
	cE = float64(0)
	goto q
iS:
	Fn407(m, b+22352, l1)
	a = m.M
	MJ = m.ExcPending
	if MJ != 0 {
		goto a
	}
	MK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if MK != 9 {
		goto kQ
	}
	ahE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185]))) = ahE
	ahF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186]))) = ahF
	Fn1082(m, b+22352, b+7904)
	a = m.M
	ML = m.ExcPending
	if ML != 0 {
		goto a
	}
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ahG
	ahH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ahH
kR:
	ahM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if ahM == 1 {
		lp = b + 20240
		goto kS
	}
	ahN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187]))) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1188]))) = ahO
	Fn1125(m, b+22352, b+7888)
	a = m.M
	MN = m.ExcPending
	if MN != 0 {
		goto a
	}
	lp = b + 22352
kS:
	cC = *(*float64)(unsafe.Add(a, uint32(lp)))
	if base.F64_lt(base.F64_abs(cC), float64(9.223372036854776e+18)) == 0 {
		goto kT
	}
	lr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
kU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	ls = int32(uint32(lr) >> 7)
	lt = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u((ls ^ -1) & lt)
	if ls&lt != 0 {
		goto kV
	}
	MO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if MO == 0 {
		goto gX
	}
	uo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1189]))) = uo
	up = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1190]))) = up
	ahP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ahQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1191]))) = up
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192]))) = uo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193]))) = ahQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194]))) = ahP
	Fn1576(m, b+22352, b+7872, 87816, b+7856, 1387304, 1)
	a = m.M
	MP = m.ExcPending
	if MP != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uq
kV:
	MQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if MQ == 0 {
		goto gW
	}
	us = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1195]))) = us
	ut = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1196]))) = ut
	ahR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1197]))) = ahR
	ahS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1198]))) = ahS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1199]))) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1200]))) = ut
	Fn1266(m, b+22352, b+7840, b+7824, -1554927784)
	a = m.M
	MR = m.ExcPending
	if MR != 0 {
		goto a
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uu
	ahT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ahT
	if uu == 1 {
		lu = b + 20080
		goto kW
	}
	ahU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1201]))) = ahU
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1202]))) = ahV
	Fn1125(m, b+22336, b+7808)
	a = m.M
	MS = m.ExcPending
	if MS != 0 {
		goto a
	}
	lu = b + 22336
kW:
	cD = *(*float64)(unsafe.Add(a, uint32(lu)))
	if base.F64_lt(base.F64_abs(cD), float64(9.223372036854776e+18)) == 0 {
		goto kX
	}
	lw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
kY:
	uv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1203]))) = uv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1204]))) = base.F64_convert_i32_s(lw | 4)
	ahW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1205]))) = ahW
	ahX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1206]))) = ahX
	ahY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1207]))) = ahY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1208]))) = uv
	Fn1576(m, b+22352, b+7792, 32888, b+7776, 1387376, 1)
	a = m.M
	MT = m.ExcPending
	if MT != 0 {
		goto a
	}
	ahZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ahZ
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ah0
	goto c4
iR:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[910])))
	ll = base.I32_wrap_i64(ue)
	if ll&-129 != 67 {
		goto kZ
	}
	if lk&-129 == 67 {
		ahf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908])))
		*(*int64)(unsafe.Add(a, uint32(ao)+24)) = ahf
		ahg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907])))
		*(*int64)(unsafe.Add(a, uint32(ao)+16)) = ahg
		ahh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909])))
		*(*int64)(unsafe.Add(a, uint32(ao))) = ahh
		ahi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910])))
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = ahi
		MA = Fn2655(m, ao+16, ao)
		a = m.M
		eT = MA
		goto bb
	}
kZ:
	if ll != lk {
		eT = 0
		goto bb
	}
	aLg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[907])))
	aLh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[909])))
	eT = base.B2i32(base.I32_trunc_sat_f64_u(aLg) == base.I32_trunc_sat_f64_u(aLh))
	goto bb
cW:
	ahl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1209]))) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1210]))) = ahm
	Fn2673(m, b+22352, b+8368, 87816, 1387088)
	a = m.M
	MC = m.ExcPending
	if MC != 0 {
		goto a
	}
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uh
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ug
	*(*int64)(unsafe.Add(a, uint32(l2))) = uh
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1211]))) = ui
	uj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1212]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214]))) = ui
	ahn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215]))) = ahn
	aho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216]))) = aho
	MD = m.G0
	ap = MD - 32
	m.G0 = ap
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213])))
	if uk != 1 {
		goto k0
	}
	ahp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216])))
	aLi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214])))
	aLj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215])))
	eU = base.B2i32(ahp == 1) & base.F64_eq(aLi, aLj)
bx:
	m.G0 = ap + 32
	if eU != 0 {
		goto k1
	}
	ahu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1217]))) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218]))) = ahv
	Fn2673(m, b+22352, b+8320, 93936, 1387160)
	a = m.M
	MF = m.ExcPending
	if MF != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ul
k2:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hL
	ahw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ahw
	if 1 < uint64(hL+-1) {
		goto k3
	}
	GL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	GM = float64(0)
	if base.F64_gt(GL, GM)|base.F64_lt(GL, GM) == 1 {
		goto c5
	}
	goto ar
iT:
	if uf == 0 {
		goto ap
	}
	ahj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1219]))) = ahj
	ahk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1220]))) = ahk
	MB = Fn2548(m, b+8384)
	a = m.M
	if MB == 0 {
		goto ap
	}
	goto cW
k1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	goto k2
k0:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1216])))
	ln = base.I32_wrap_i64(uk)
	if ln&-129 != 67 {
		goto k4
	}
	if lm&-129 == 67 {
		ahq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213])))
		*(*int64)(unsafe.Add(a, uint32(ap)+24)) = ahq
		ahr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214])))
		*(*int64)(unsafe.Add(a, uint32(ap)+16)) = ahr
		ahs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215])))
		*(*int64)(unsafe.Add(a, uint32(ap))) = ahs
		aht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216])))
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aht
		ME = Fn2655(m, ap+16, ap)
		a = m.M
		eU = ME
		goto bx
	}
k4:
	if ln != lm {
		eU = 0
		goto bx
	}
	aLk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214])))
	aLl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215])))
	eU = base.B2i32(base.I32_trunc_sat_f64_u(aLk) == base.I32_trunc_sat_f64_u(aLl))
	goto bx
c5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l1)
	MH = *(*int32)(unsafe.Add(a, _consts[155]))
	lo = MH + l1
	un = int64(*(*uint8)(unsafe.Add(a, uint32(lo)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = un
	aLm = *(*float64)(unsafe.Add(a, uint32(lo)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aLm
	ahz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1221]))) = ahz
	ahA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1222]))) = ahA
	ahB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1223]))) = ahB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1224]))) = un
	ahC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1225]))) = ahC
	ahD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1226]))) = ahD
	Fn1731(m, b+22352, b+8288, b+8272, b+8256)
	a = m.M
	MI = m.ExcPending
	if MI != 0 {
		goto a
	}
	goto c4
k3:
	if hL == 0 {
		goto ar
	}
	ahx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1227]))) = ahx
	ahy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1228]))) = ahy
	MG = Fn2548(m, b+8304)
	a = m.M
	if MG == 0 {
		goto ar
	}
	goto c5
kQ:
	ahI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1229]))) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1230]))) = ahJ
	Fn2673(m, b+22352, b+7920, 32888, 1387232)
	a = m.M
	MM = m.ExcPending
	if MM != 0 {
		goto a
	}
	ahK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ahK
	ahL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ahL
	goto kR
kT:
	if 9218868437227405311 < base.I64_reinterpret_f64(cC)&9223372036854775807 {
		lq = 0
		goto k5
	}
	GN = float64(4.294967296e+09)
	i4 = base.F64_copysign(base.F64_sub(cC, base.F64_mul(base.F64_trunc(base.F64_mul(cC, float64(2.3283064365386963e-10))), GN)), cC)
	if base.F64_lt(i4, float64(0)) != 0 {
		goto k6
	}
	GO = i4
k7:
	lq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(GO))
k5:
	lr = lq
	goto kU
k6:
	GO = base.F64_add(i4, GN)
	goto k7
kX:
	if 9218868437227405311 < base.I64_reinterpret_f64(cD)&9223372036854775807 {
		lv = 0
		goto k8
	}
	GP = float64(4.294967296e+09)
	i5 = base.F64_copysign(base.F64_sub(cD, base.F64_mul(base.F64_trunc(base.F64_mul(cD, float64(2.3283064365386963e-10))), GP)), cD)
	if base.F64_lt(i5, float64(0)) != 0 {
		goto k9
	}
	GQ = i5
la:
	lv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(GQ))
k8:
	lw = lv
	goto kY
k9:
	GQ = base.F64_add(i5, GP)
	goto la
kG:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1174])))
	ly = base.I32_wrap_i64(uy)
	if ly&-129 != 67 {
		goto lb
	}
	if lx&-129 == 67 {
		ah6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172])))
		*(*int64)(unsafe.Add(a, uint32(aq)+24)) = ah6
		ah7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171])))
		*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ah7
		ah8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173])))
		*(*int64)(unsafe.Add(a, uint32(aq))) = ah8
		ah9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174])))
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ah9
		MX = Fn2655(m, aq+16, aq)
		a = m.M
		dl = MX
		goto bv
	}
lb:
	if ly != lx {
		dl = 0
		goto bv
	}
	aLp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171])))
	aLq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173])))
	dl = base.B2i32(base.I32_trunc_sat_f64_u(aLp) == base.I32_trunc_sat_f64_u(aLq))
	goto bv
kH:
	GR = float64(0)
	goto kI
kK:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1182])))
	lA = base.I32_wrap_i64(uD)
	if lA&-129 != 67 {
		goto lc
	}
	if lz&-129 == 67 {
		aid = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180])))
		*(*int64)(unsafe.Add(a, uint32(ar)+24)) = aid
		aie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179])))
		*(*int64)(unsafe.Add(a, uint32(ar)+16)) = aie
		aif = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181])))
		*(*int64)(unsafe.Add(a, uint32(ar))) = aif
		aig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182])))
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = aig
		M0 = Fn2655(m, ar+16, ar)
		a = m.M
		eV = M0
		goto bw
	}
lc:
	if lA != lz {
		eV = 0
		goto bw
	}
	aLt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179])))
	aLu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181])))
	eV = base.B2i32(base.I32_trunc_sat_f64_u(aLt) == base.I32_trunc_sat_f64_u(aLu))
	goto bw
kL:
	GS = float64(0)
	goto kM
c3:
	aik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1231]))) = aik
	ail = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1232]))) = ail
	Fn2673(m, b+22352, b+8464, 87816, 1387520)
	a = m.M
	M2 = m.ExcPending
	if M2 != 0 {
		goto a
	}
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uE
	aim = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aim
	if base.I32_wrap_i64(uE) == 0 {
		goto gV
	}
	ain = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1233]))) = ain
	aio = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1234]))) = aio
	aip = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1235]))) = aip
	aiq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1236]))) = aiq
	Fn1576(m, b+22352, b+8448, 101616, b+8432, 1387592, 1)
	a = m.M
	M3 = m.ExcPending
	if M3 != 0 {
		goto a
	}
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uF
	goto kO
kN:
	GV = float64(1)
	if hM == 0 {
		cE = GV
		goto q
	}
	aii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1237]))) = aii
	aij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1238]))) = aij
	M1 = Fn2548(m, b+8480)
	a = m.M
	if M1 == 0 {
		cE = GV
		goto q
	}
	goto c3
kz:
	Na = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Na != 9 {
		goto ld
	}
	aiI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1239]))) = aiI
	aiJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1240]))) = aiJ
	Fn1082(m, b+22352, b+7728)
	a = m.M
	Nb = m.ExcPending
	if Nb != 0 {
		goto a
	}
	aiK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aiL
le:
	aiQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if aiQ == 1 {
		lE = b + 20240
		goto lf
	}
	aiR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1241]))) = aiR
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1242]))) = aiS
	Fn1125(m, b+22352, b+7712)
	a = m.M
	Nd = m.ExcPending
	if Nd != 0 {
		goto a
	}
	lE = b + 22352
lf:
	cG = *(*float64)(unsafe.Add(a, uint32(lE)))
	if base.F64_lt(base.F64_abs(cG), float64(9.223372036854776e+18)) == 0 {
		goto lg
	}
	lG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
lh:
	if lG&128 != 0 {
		goto gN
	}
	goto cV
kA:
	aiv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1243]))) = aiv
	aiw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1244]))) = aiw
	Fn2673(m, b+22352, b+7520, 32888, 1387664)
	a = m.M
	M6 = m.ExcPending
	if M6 != 0 {
		goto a
	}
	aix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aix
	aiy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aiy
	goto kB
kD:
	if 9218868437227405311 < base.I64_reinterpret_f64(cF)&9223372036854775807 {
		lC = 0
		goto li
	}
	GX = float64(4.294967296e+09)
	i6 = base.F64_copysign(base.F64_sub(cF, base.F64_mul(base.F64_trunc(base.F64_mul(cF, float64(2.3283064365386963e-10))), GX)), cF)
	if base.F64_lt(i6, float64(0)) != 0 {
		goto lj
	}
	GY = i6
lk:
	lC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(GY))
li:
	lD = lC
	goto kE
lj:
	GY = base.F64_add(i6, GX)
	goto lk
kF:
	aiG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1245]))) = aiG
	aiH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246]))) = aiH
	Fn411(m, b+22352, l1, b+7456)
	a = m.M
	M9 = m.ExcPending
	if M9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ld:
	aiM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1247]))) = aiM
	aiN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1248]))) = aiN
	Fn2673(m, b+22352, b+7744, 32888, 1387736)
	a = m.M
	Nc = m.ExcPending
	if Nc != 0 {
		goto a
	}
	aiO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aiO
	aiP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aiP
	goto le
lg:
	if 9218868437227405311 < base.I64_reinterpret_f64(cG)&9223372036854775807 {
		lF = 0
		goto ll
	}
	GZ = float64(4.294967296e+09)
	i7 = base.F64_copysign(base.F64_sub(cG, base.F64_mul(base.F64_trunc(base.F64_mul(cG, float64(2.3283064365386963e-10))), GZ)), cG)
	if base.F64_lt(i7, float64(0)) != 0 {
		goto lm
	}
	G1 = i7
ln:
	lF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G1))
ll:
	lG = lF
	goto lh
lm:
	G1 = base.F64_add(i7, GZ)
	goto ln
a3:
	ak4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1249]))) = ak4
	ak5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1250]))) = ak5
	Fn411(m, b+22352, l1, b+6336)
	a = m.M
	N6 = m.ExcPending
	if N6 != 0 {
		goto a
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N7 != 9 {
		goto lo
	}
	ak6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1251]))) = ak6
	ak7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1252]))) = ak7
	Fn1082(m, b+22352, b+6304)
	a = m.M
	N8 = m.ExcPending
	if N8 != 0 {
		goto a
	}
	ak8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ak8
	ak9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak9
lp:
	ale = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if ale == 1 {
		mg = b + 20240
		goto lq
	}
	alf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1253]))) = alf
	alg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1254]))) = alg
	Fn1125(m, b+22352, b+6288)
	a = m.M
	Oa = m.ExcPending
	if Oa != 0 {
		goto a
	}
	mg = b + 22352
lq:
	cL = *(*float64)(unsafe.Add(a, uint32(mg)))
	if base.F64_lt(base.F64_abs(cL), float64(9.223372036854776e+18)) == 0 {
		goto lr
	}
	mi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
ls:
	if mi&128 == 0 {
		goto lt
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Ob == 0 {
		goto gJ
	}
	alh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1255]))) = alh
	ali = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256]))) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1257]))) = alj
	alk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1258]))) = alk
	Fn1576(m, b+22352, b+6272, 87920, b+6256, 1388888, 1)
	a = m.M
	Oc = m.ExcPending
	if Oc != 0 {
		goto a
	}
	all = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = all
	alm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alm
	goto b
iD:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	lI = base.I32_wrap_i64(uL)
	if lI&-129 != 67 {
		goto lu
	}
	if lH&-129 == 67 {
		ai0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
		*(*int64)(unsafe.Add(a, uint32(as)+24)) = ai0
		ai1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
		*(*int64)(unsafe.Add(a, uint32(as)+16)) = ai1
		ai2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
		*(*int64)(unsafe.Add(a, uint32(as))) = ai2
		ai3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = ai3
		Nh = Fn2655(m, as+16, as)
		a = m.M
		eW = Nh
		goto a1
	}
lu:
	if lI != lH {
		eW = 0
		goto a1
	}
	aLx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	aLy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	eW = base.B2i32(base.I32_trunc_sat_f64_u(aLx) == base.I32_trunc_sat_f64_u(aLy))
	goto a1
iF:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[848])))
	lK = base.I32_wrap_i64(uQ)
	if lK&-129 != 67 {
		goto lv
	}
	if lJ&-129 == 67 {
		ai7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846])))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = ai7
		ai8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845])))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = ai8
		ai9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847])))
		*(*int64)(unsafe.Add(a, uint32(at))) = ai9
		aja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848])))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = aja
		Nk = Fn2655(m, at+16, at)
		a = m.M
		eX = Nk
		goto a2
	}
lv:
	if lK != lJ {
		eX = 0
		goto a2
	}
	aLB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[845])))
	aLC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[847])))
	eX = base.B2i32(base.I32_trunc_sat_f64_u(aLB) == base.I32_trunc_sat_f64_u(aLC))
	goto a2
iG:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[858])))
	lM = base.I32_wrap_i64(uX)
	if lM&-129 != 67 {
		goto lw
	}
	if lL&-129 == 67 {
		aje = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856])))
		*(*int64)(unsafe.Add(a, uint32(au)+24)) = aje
		ajf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
		*(*int64)(unsafe.Add(a, uint32(au)+16)) = ajf
		ajg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
		*(*int64)(unsafe.Add(a, uint32(au))) = ajg
		ajh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858])))
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = ajh
		No = Fn2655(m, au+16, au)
		a = m.M
		eY = No
		goto a4
	}
lw:
	if lM != lL {
		eY = 0
		goto a4
	}
	aLF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	aLG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
	eY = base.B2i32(base.I32_trunc_sat_f64_u(aLF) == base.I32_trunc_sat_f64_u(aLG))
	goto a4
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	Hf = float64(0)
	if base.F64_gt(cJ, Hf)|base.F64_lt(cJ, Hf) != 0 {
		goto a3
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N0 != 9 {
		goto lx
	}
	akN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1259]))) = akN
	akO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1260]))) = akO
	Fn1082(m, b+22352, b+5312)
	a = m.M
	N1 = m.ExcPending
	if N1 != 0 {
		goto a
	}
	akP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = akP
	akQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = akQ
ly:
	akV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if akV == 1 {
		md = b + 20240
		goto lz
	}
	akW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1261]))) = akW
	akX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1262]))) = akX
	Fn1125(m, b+22352, b+5296)
	a = m.M
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	md = b + 22352
lz:
	cK = *(*float64)(unsafe.Add(a, uint32(md)))
	if base.F64_lt(base.F64_abs(cK), float64(9.223372036854776e+18)) == 0 {
		goto lA
	}
	mf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
lB:
	if mf&256 == 0 {
		goto lC
	}
	akY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1263]))) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1264]))) = akZ
	Fn411(m, b+22352, l1, b+5280)
	a = m.M
	N4 = m.ExcPending
	if N4 != 0 {
		goto a
	}
	ak0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak0
	ak1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak1
	goto b
cT:
	Fn659(m, b+22352, l1)
	a = m.M
	NR = m.ExcPending
	if NR != 0 {
		goto a
	}
	akn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = akn
	ako = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ako
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1265]))) = vo
	vp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1266]))) = vp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268]))) = vp
	akp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269]))) = akp
	akq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270]))) = akq
	NS = m.G0
	az = NS - 32
	m.G0 = az
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268])))
	if vq != 1 {
		goto lD
	}
	akr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270])))
	aLY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267])))
	aLZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269])))
	dm = base.B2i32(akr == 1) & base.F64_eq(aLY, aLZ)
by:
	m.G0 = az + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if dm != 0 {
		goto lE
	}
	Ha = float64(1)
lF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Ha
	if dm != 0 {
		goto lG
	}
	akw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1271]))) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1272]))) = akx
	Fn2673(m, b+22352, b+7120, 87816, 1388528)
	a = m.M
	NU = m.ExcPending
	if NU != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vs
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1273]))) = vt
	vu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1274]))) = vu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276]))) = vu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277]))) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278]))) = vr
	NV = m.G0
	aA = NV - 32
	m.G0 = aA
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276])))
	if vv != 1 {
		goto lH
	}
	aky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278])))
	aL2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275])))
	aL3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277])))
	e3 = base.B2i32(aky == 1) & base.F64_eq(aL2, aL3)
bz:
	m.G0 = aA + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if e3 != 0 {
		goto lI
	}
	Hb = float64(1)
lJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Hb
lG:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hQ
	akD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = akD
	if 1 < uint64(hQ+-1) {
		goto lK
	}
	Hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Hd = float64(0)
	if base.F64_gt(Hc, Hd)|base.F64_lt(Hc, Hd) == 1 {
		goto c6
	}
lL:
	cJ = float64(1)
	goto r
iH:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
	lO = base.I32_wrap_i64(u0)
	if lO&-129 != 67 {
		goto lM
	}
	if lN&-129 == 67 {
		ajn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864])))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = ajn
		ajo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = ajo
		ajp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
		*(*int64)(unsafe.Add(a, uint32(av))) = ajp
		ajq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866])))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = ajq
		Nr = Fn2655(m, av+16, av)
		a = m.M
		eZ = Nr
		goto a5
	}
lM:
	if lO != lN {
		eZ = 0
		goto a5
	}
	aLJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[863])))
	aLK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[865])))
	eZ = base.B2i32(base.I32_trunc_sat_f64_u(aLJ) == base.I32_trunc_sat_f64_u(aLK))
	goto a5
iI:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[874])))
	lQ = base.I32_wrap_i64(u5)
	if lQ&-129 != 67 {
		goto lN
	}
	if lP&-129 == 67 {
		aju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872])))
		*(*int64)(unsafe.Add(a, uint32(aw)+24)) = aju
		ajv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871])))
		*(*int64)(unsafe.Add(a, uint32(aw)+16)) = ajv
		ajw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873])))
		*(*int64)(unsafe.Add(a, uint32(aw))) = ajw
		ajx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874])))
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = ajx
		Nu = Fn2655(m, aw+16, aw)
		a = m.M
		e0 = Nu
		goto a6
	}
lN:
	if lQ != lP {
		e0 = 0
		goto a6
	}
	aLN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[871])))
	aLO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[873])))
	e0 = base.B2i32(base.I32_trunc_sat_f64_u(aLN) == base.I32_trunc_sat_f64_u(aLO))
	goto a6
c7:
	akl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1279]))) = akl
	akm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1280]))) = akm
	Fn538(m, b+22352, b+6352)
	a = m.M
	NQ = m.ExcPending
	if NQ != 0 {
		goto a
	}
	cJ = float64(0)
	goto r
iK:
	Fn407(m, b+22352, l1)
	a = m.M
	NF = m.ExcPending
	if NF != 0 {
		goto a
	}
	NG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if NG != 9 {
		goto lO
	}
	ajY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1281]))) = ajY
	ajZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1282]))) = ajZ
	Fn1082(m, b+22352, b+6496)
	a = m.M
	NH = m.ExcPending
	if NH != 0 {
		goto a
	}
	aj0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj0
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aj1
lP:
	aj6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if aj6 == 1 {
		lW = b + 20240
		goto lQ
	}
	aj7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1283]))) = aj7
	aj8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1284]))) = aj8
	Fn1125(m, b+22352, b+6480)
	a = m.M
	NJ = m.ExcPending
	if NJ != 0 {
		goto a
	}
	lW = b + 22352
lQ:
	cH = *(*float64)(unsafe.Add(a, uint32(lW)))
	if base.F64_lt(base.F64_abs(cH), float64(9.223372036854776e+18)) == 0 {
		goto lR
	}
	lY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
lS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	lZ = int32(uint32(lY) >> 7)
	l5 = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u((lZ ^ -1) & l5)
	if lZ&l5 != 0 {
		goto lT
	}
	NK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if NK == 0 {
		goto gM
	}
	vg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1285]))) = vg
	vh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1286]))) = vh
	aj9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1287]))) = vh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1288]))) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1289]))) = aka
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1290]))) = aj9
	Fn1576(m, b+22352, b+6464, 87816, b+6448, 1388384, 1)
	a = m.M
	NL = m.ExcPending
	if NL != 0 {
		goto a
	}
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vi
lT:
	NM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if NM == 0 {
		goto gL
	}
	vk = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1291]))) = vk
	vl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1292]))) = vl
	akb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1293]))) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1294]))) = akc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1295]))) = vk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1296]))) = vl
	Fn1266(m, b+22352, b+6432, b+6416, -1554927784)
	a = m.M
	NN = m.ExcPending
	if NN != 0 {
		goto a
	}
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vm
	akd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = akd
	if vm == 1 {
		l6 = b + 20080
		goto lU
	}
	ake = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1297]))) = ake
	akf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1298]))) = akf
	Fn1125(m, b+22336, b+6400)
	a = m.M
	NO = m.ExcPending
	if NO != 0 {
		goto a
	}
	l6 = b + 22336
lU:
	cI = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_lt(base.F64_abs(cI), float64(9.223372036854776e+18)) == 0 {
		goto lV
	}
	l8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
lW:
	vn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1299]))) = vn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1300]))) = base.F64_convert_i32_s(l8 | 4)
	akg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1301]))) = akg
	akh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1302]))) = akh
	aki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1300])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1303]))) = aki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1304]))) = vn
	Fn1576(m, b+22352, b+6384, 32888, b+6368, 1388456, 1)
	a = m.M
	NP = m.ExcPending
	if NP != 0 {
		goto a
	}
	akj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = akj
	akk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = akk
	goto c7
iJ:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[880])))
	lS = base.I32_wrap_i64(u8)
	if lS&-129 != 67 {
		goto lX
	}
	if lR&-129 == 67 {
		ajB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878])))
		*(*int64)(unsafe.Add(a, uint32(ax)+24)) = ajB
		ajC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877])))
		*(*int64)(unsafe.Add(a, uint32(ax)+16)) = ajC
		ajD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879])))
		*(*int64)(unsafe.Add(a, uint32(ax))) = ajD
		ajE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880])))
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = ajE
		Nw = Fn2655(m, ax+16, ax)
		a = m.M
		e1 = Nw
		goto a7
	}
lX:
	if lS != lR {
		e1 = 0
		goto a7
	}
	aLR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[877])))
	aLS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[879])))
	e1 = base.B2i32(base.I32_trunc_sat_f64_u(aLR) == base.I32_trunc_sat_f64_u(aLS))
	goto a7
cU:
	ajH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1305]))) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1306]))) = ajI
	Fn2673(m, b+22352, b+6960, 87816, 1388168)
	a = m.M
	Ny = m.ExcPending
	if Ny != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hO
	va = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1307]))) = va
	vb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1308]))) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309]))) = va
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310]))) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312]))) = hN
	Nz = m.G0
	ay = Nz - 32
	m.G0 = ay
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310])))
	if vc != 1 {
		goto lY
	}
	ajJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312])))
	aLT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309])))
	aLU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311])))
	e2 = base.B2i32(ajJ == 1) & base.F64_eq(aLT, aLU)
bA:
	m.G0 = ay + 32
	if e2 != 0 {
		goto lZ
	}
	ajO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1313]))) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314]))) = ajP
	Fn2673(m, b+22352, b+6912, 93936, 1388240)
	a = m.M
	NB = m.ExcPending
	if NB != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vd
l0:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hP
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ajQ
	if 1 < uint64(hP+-1) {
		goto l1
	}
	G4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	G5 = float64(0)
	if base.F64_gt(G4, G5)|base.F64_lt(G4, G5) == 1 {
		goto c8
	}
	goto av
iL:
	if u9 == 0 {
		goto at
	}
	ajF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1315]))) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1316]))) = ajG
	Nx = Fn2548(m, b+6976)
	a = m.M
	if Nx == 0 {
		goto at
	}
	goto cU
lZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	goto l0
lY:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1312])))
	lU = base.I32_wrap_i64(vc)
	if lU&-129 != 67 {
		goto l2
	}
	if lT&-129 == 67 {
		ajK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310])))
		*(*int64)(unsafe.Add(a, uint32(ay)+24)) = ajK
		ajL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309])))
		*(*int64)(unsafe.Add(a, uint32(ay)+16)) = ajL
		ajM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311])))
		*(*int64)(unsafe.Add(a, uint32(ay))) = ajM
		ajN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312])))
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = ajN
		NA = Fn2655(m, ay+16, ay)
		a = m.M
		e2 = NA
		goto bA
	}
l2:
	if lU != lT {
		e2 = 0
		goto bA
	}
	aLV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309])))
	aLW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311])))
	e2 = base.B2i32(base.I32_trunc_sat_f64_u(aLV) == base.I32_trunc_sat_f64_u(aLW))
	goto bA
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l1)
	ND = *(*int32)(unsafe.Add(a, _consts[155]))
	lV = ND + l1
	vf = int64(*(*uint8)(unsafe.Add(a, uint32(lV)+688)))
	aLX = *(*float64)(unsafe.Add(a, uint32(lV)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aLX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vf
	ajT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1317]))) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1318]))) = ajU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1319]))) = vf
	ajV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1320]))) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = ajW
	ajX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = ajX
	Fn1731(m, b+22352, b+6880, b+6864, b+6848)
	a = m.M
	NE = m.ExcPending
	if NE != 0 {
		goto a
	}
	goto c7
l1:
	if hP == 0 {
		goto av
	}
	ajR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1323]))) = ajR
	ajS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324]))) = ajS
	NC = Fn2548(m, b+6896)
	a = m.M
	if NC == 0 {
		goto av
	}
	goto c8
lO:
	aj2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1325]))) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1326]))) = aj3
	Fn2673(m, b+22352, b+6512, 32888, 1388312)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto a
	}
	aj4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj4
	aj5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aj5
	goto lP
lR:
	if 9218868437227405311 < base.I64_reinterpret_f64(cH)&9223372036854775807 {
		lX = 0
		goto l3
	}
	G6 = float64(4.294967296e+09)
	i8 = base.F64_copysign(base.F64_sub(cH, base.F64_mul(base.F64_trunc(base.F64_mul(cH, float64(2.3283064365386963e-10))), G6)), cH)
	if base.F64_lt(i8, float64(0)) != 0 {
		goto l4
	}
	G7 = i8
l5:
	lX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G7))
l3:
	lY = lX
	goto lS
l4:
	G7 = base.F64_add(i8, G6)
	goto l5
lV:
	if 9218868437227405311 < base.I64_reinterpret_f64(cI)&9223372036854775807 {
		l7 = 0
		goto l6
	}
	G8 = float64(4.294967296e+09)
	i9 = base.F64_copysign(base.F64_sub(cI, base.F64_mul(base.F64_trunc(base.F64_mul(cI, float64(2.3283064365386963e-10))), G8)), cI)
	if base.F64_lt(i9, float64(0)) != 0 {
		goto l7
	}
	G9 = i9
l8:
	l7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G9))
l6:
	l8 = l7
	goto lW
l7:
	G9 = base.F64_add(i9, G8)
	goto l8
lD:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1270])))
	ma = base.I32_wrap_i64(vq)
	if ma&-129 != 67 {
		goto l9
	}
	if l9&-129 == 67 {
		aks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268])))
		*(*int64)(unsafe.Add(a, uint32(az)+24)) = aks
		akt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267])))
		*(*int64)(unsafe.Add(a, uint32(az)+16)) = akt
		aku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269])))
		*(*int64)(unsafe.Add(a, uint32(az))) = aku
		akv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270])))
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = akv
		NT = Fn2655(m, az+16, az)
		a = m.M
		dm = NT
		goto by
	}
l9:
	if ma != l9 {
		dm = 0
		goto by
	}
	aL0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267])))
	aL1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269])))
	dm = base.B2i32(base.I32_trunc_sat_f64_u(aL0) == base.I32_trunc_sat_f64_u(aL1))
	goto by
lE:
	Ha = float64(0)
	goto lF
lH:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1278])))
	mc = base.I32_wrap_i64(vv)
	if mc&-129 != 67 {
		goto ma
	}
	if mb&-129 == 67 {
		akz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276])))
		*(*int64)(unsafe.Add(a, uint32(aA)+24)) = akz
		akA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275])))
		*(*int64)(unsafe.Add(a, uint32(aA)+16)) = akA
		akB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277])))
		*(*int64)(unsafe.Add(a, uint32(aA))) = akB
		akC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278])))
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = akC
		NW = Fn2655(m, aA+16, aA)
		a = m.M
		e3 = NW
		goto bz
	}
ma:
	if mc != mb {
		e3 = 0
		goto bz
	}
	aL4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275])))
	aL5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277])))
	e3 = base.B2i32(base.I32_trunc_sat_f64_u(aL4) == base.I32_trunc_sat_f64_u(aL5))
	goto bz
lI:
	Hb = float64(0)
	goto lJ
c6:
	akG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1327]))) = akG
	akH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1328]))) = akH
	Fn2673(m, b+22352, b+7056, 87816, 1388600)
	a = m.M
	NY = m.ExcPending
	if NY != 0 {
		goto a
	}
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vw
	akI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = akI
	if base.I32_wrap_i64(vw) == 0 {
		goto gK
	}
	akJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = akJ
	akK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = akK
	akL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1331]))) = akL
	akM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1332]))) = akM
	Fn1576(m, b+22352, b+7040, 101616, b+7024, 1388672, 1)
	a = m.M
	NZ = m.ExcPending
	if NZ != 0 {
		goto a
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vx
	goto lL
lK:
	He = float64(1)
	if hQ == 0 {
		cJ = He
		goto r
	}
	akE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1333]))) = akE
	akF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1334]))) = akF
	NX = Fn2548(m, b+7072)
	a = m.M
	if NX == 0 {
		cJ = He
		goto r
	}
	goto c6
lx:
	akR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1335]))) = akR
	akS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1336]))) = akS
	Fn2673(m, b+22352, b+5328, 32888, 1388744)
	a = m.M
	N2 = m.ExcPending
	if N2 != 0 {
		goto a
	}
	akT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = akT
	akU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = akU
	goto ly
lA:
	if 9218868437227405311 < base.I64_reinterpret_f64(cK)&9223372036854775807 {
		me = 0
		goto mb
	}
	Hg = float64(4.294967296e+09)
	ja = base.F64_copysign(base.F64_sub(cK, base.F64_mul(base.F64_trunc(base.F64_mul(cK, float64(2.3283064365386963e-10))), Hg)), cK)
	if base.F64_lt(ja, float64(0)) != 0 {
		goto mc
	}
	Hh = ja
md:
	me = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Hh))
mb:
	mf = me
	goto lB
mc:
	Hh = base.F64_add(ja, Hg)
	goto md
lC:
	ak2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = ak3
	Fn411(m, b+22352, l1, b+5264)
	a = m.M
	N5 = m.ExcPending
	if N5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
lo:
	ala = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1339]))) = ala
	alb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1340]))) = alb
	Fn2673(m, b+22352, b+6320, 32888, 1388816)
	a = m.M
	N9 = m.ExcPending
	if N9 != 0 {
		goto a
	}
	alc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = alc
	ald = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ald
	goto lp
lr:
	if 9218868437227405311 < base.I64_reinterpret_f64(cL)&9223372036854775807 {
		mh = 0
		goto me
	}
	Hi = float64(4.294967296e+09)
	jb = base.F64_copysign(base.F64_sub(cL, base.F64_mul(base.F64_trunc(base.F64_mul(cL, float64(2.3283064365386963e-10))), Hi)), cL)
	if base.F64_lt(jb, float64(0)) != 0 {
		goto mf
	}
	Hj = jb
mg:
	mh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Hj))
me:
	mi = mh
	goto ls
mf:
	Hj = base.F64_add(jb, Hi)
	goto mg
lt:
	vz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1341]))) = vz
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1342]))) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343]))) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344]))) = vz
	aln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = aln
	alo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = alo
	Od = m.G0
	aB = Od - 32
	m.G0 = aB
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344])))
	if vB != 1 {
		goto mh
	}
	alp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346])))
	aL6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343])))
	aL7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345])))
	e4 = base.B2i32(alp == 1) & base.F64_eq(aL6, aL7)
bB:
	m.G0 = aB + 32
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	if e4 != 0 {
		goto mi
	}
	Hk = float64(1)
mj:
	*(*float64)(unsafe.Add(a, uint32(l4))) = Hk
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1347]))) = vC
	vD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1348]))) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349]))) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350]))) = vC
	alu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351]))) = alu
	alv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352]))) = alv
	Of = m.G0
	aC = Of - 32
	m.G0 = aC
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349])))
	if vE != 1 {
		goto mk
	}
	alw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352])))
	aMa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350])))
	aMb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351])))
	dn = base.B2i32(alw == 1) & base.F64_eq(aMa, aMb)
bC:
	m.G0 = aC + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if dn != 0 {
		goto ml
	}
	Hl = float64(1)
mm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Hl
	if dn != 0 {
		goto mn
	}
	alB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353]))) = alB
	alC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354]))) = alC
	Fn2673(m, b+22352, b+6176, 87816, 1388960)
	a = m.M
	Oh = m.ExcPending
	if Oh != 0 {
		goto a
	}
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vG
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1355]))) = vH
	vI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1356]))) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357]))) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358]))) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359]))) = vG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360]))) = vF
	Oi = m.G0
	aD = Oi - 32
	m.G0 = aD
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358])))
	if vJ != 1 {
		goto mo
	}
	alD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
	aMe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357])))
	aMf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359])))
	e5 = base.B2i32(alD == 1) & base.F64_eq(aMe, aMf)
bD:
	m.G0 = aD + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if e5 != 0 {
		goto mp
	}
	Hm = float64(1)
mq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Hm
mn:
	alI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = alI
	alJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = alJ
	alK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = alK
	alL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = alL
	aMi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_eq(aMi, float64(0)) != 0 {
		goto c9
	}
	alM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361]))) = alM
	alN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362]))) = alN
	Fn2673(m, b+22352, b+6128, 87720, 1389032)
	a = m.M
	Ok = m.ExcPending
	if Ok != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1363]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1364]))) = hR
	Fn2673(m, b+22352, b+6112, 87704, 1389104)
	a = m.M
	Ol = m.ExcPending
	if Ol != 0 {
		goto a
	}
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vL
	vM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365]))) = vM
	vN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367]))) = vM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369]))) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370]))) = vK
	Om = m.G0
	aE = Om - 32
	m.G0 = aE
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368])))
	if vO != 1 {
		goto mr
	}
	alO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370])))
	aMj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
	aMk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369])))
	do = base.B2i32(alO == 1) & base.F64_eq(aMj, aMk)
bE:
	m.G0 = aE + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if do != 0 {
		goto ms
	}
	Hn = float64(1)
mt:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Hn
	if do != 0 {
		goto mu
	}
	alT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1371]))) = alT
	alU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1372]))) = alU
	Fn2673(m, b+22352, b+6064, 87704, 1389176)
	a = m.M
	Oo = m.ExcPending
	if Oo != 0 {
		goto a
	}
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1373]))) = vQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374]))) = vP
	Fn2673(m, b+22352, b+6048, 87816, 1389248)
	a = m.M
	Op = m.ExcPending
	if Op != 0 {
		goto a
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vS
	vT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = vT
	vU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = vU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377]))) = vT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378]))) = vU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379]))) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380]))) = vR
	Oq = m.G0
	aF = Oq - 32
	m.G0 = aF
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378])))
	if vV != 1 {
		goto mv
	}
	alV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380])))
	aMn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377])))
	aMo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379])))
	e6 = base.B2i32(alV == 1) & base.F64_eq(aMn, aMo)
bF:
	m.G0 = aF + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	if e6 != 0 {
		goto mw
	}
	Ho = float64(1)
mx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ho
mu:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hT
	al0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = al0
	if 1 < uint64(hT+-1) {
		goto my
	}
	Hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	Hq = float64(0)
	if base.F64_gt(Hp, Hq)|base.F64_lt(Hp, Hq) == 1 {
		goto da
	}
bG:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hU
	ama = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ama
	if 1 < uint64(hU+-1) {
		goto mz
	}
	Hs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	Ht = float64(0)
	if base.F64_gt(Hs, Ht)|base.F64_lt(Hs, Ht) == 1 {
		goto db
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
	amh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381]))) = amh
	ami = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382]))) = ami
	Fn2673(m, b+22352, b+5824, 87816, 1389824)
	a = m.M
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = wc
	wd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383]))) = wd
	we = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384]))) = we
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385]))) = wd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386]))) = we
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387]))) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388]))) = wb
	OE = m.G0
	aH = OE - 32
	m.G0 = aH
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386])))
	if wf != 1 {
		goto mA
	}
	amj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
	aMv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385])))
	aMw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387])))
	dp = base.B2i32(amj == 1) & base.F64_eq(aMv, aMw)
bI:
	m.G0 = aH + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if dp != 0 {
		goto mB
	}
	Hu = float64(1)
mC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Hu
	if dp != 0 {
		goto mD
	}
	amo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389]))) = amo
	amp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390]))) = amp
	Fn2673(m, b+22352, b+5776, 87816, 1389896)
	a = m.M
	OG = m.ExcPending
	if OG != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391]))) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392]))) = wg
	Fn2673(m, b+22352, b+5760, 99432, 1389968)
	a = m.M
	OH = m.ExcPending
	if OH != 0 {
		goto a
	}
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wj
	wk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1393]))) = wk
	wl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1394]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395]))) = wk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = wj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = wi
	OI = m.G0
	aI = OI - 32
	m.G0 = aI
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396])))
	if wm != 1 {
		goto mE
	}
	amq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398])))
	aMz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395])))
	aMA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397])))
	e8 = base.B2i32(amq == 1) & base.F64_eq(aMz, aMA)
bJ:
	m.G0 = aI + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if e8 != 0 {
		goto mF
	}
	Hv = float64(1)
mG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Hv
mD:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hV
	amv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = amv
	if 1 < uint64(hV+-1) {
		goto mH
	}
	Hw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Hx = float64(0)
	if base.F64_gt(Hw, Hx)|base.F64_lt(Hw, Hx) == 1 {
		goto dc
	}
bK:
	amC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399]))) = amC
	amD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400]))) = amD
	amE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401]))) = amE
	amF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402]))) = amF
	OO = m.G0
	aJ = OO - 32
	m.G0 = aJ
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399])))
	if wr != 1 {
		goto mI
	}
	amG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402])))
	aMD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400])))
	aME = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401])))
	dq = base.B2i32(amG == 1) & base.F64_eq(aMD, aME)
bL:
	m.G0 = aJ + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	if dq != 0 {
		goto mJ
	}
	Hy = float64(1)
mK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Hy
	if dq != 0 {
		goto c9
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if OQ == 0 {
		goto gI
	}
	ws = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1403]))) = ws
	amL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1404]))) = amL
	amM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1405]))) = amM
	wt = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1406]))) = wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1407]))) = wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1408]))) = ws
	Fn1266(m, b+19984, b+5616, b+5600, -1554927784)
	a = m.M
	OR = m.ExcPending
	if OR != 0 {
		goto a
	}
	amN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if amN == 1 {
		mB = b + 19984
		goto mL
	}
	amO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1409]))) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1410]))) = amP
	Fn1125(m, b+22336, b+5584)
	a = m.M
	OS = m.ExcPending
	if OS != 0 {
		goto a
	}
	mB = b + 22336
mL:
	cM = *(*float64)(unsafe.Add(a, uint32(mB)))
	if base.F64_lt(base.F64_abs(cM), float64(9.223372036854776e+18)) == 0 {
		goto mM
	}
	mD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
mN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411]))) = base.F64_convert_i32_s(mD | 2048)
	wu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412]))) = wu
	amQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413]))) = amQ
	amR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414]))) = amR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1415]))) = wu
	amS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1416]))) = amS
	Fn1576(m, b+22352, b+5568, 32888, b+5552, 1390256, 1)
	a = m.M
	OT = m.ExcPending
	if OT != 0 {
		goto a
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ww
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ww
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wv
c9:
	amT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417]))) = amT
	amU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418]))) = amU
	amV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419]))) = amV
	amW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420]))) = amW
	OU = m.G0
	aK = OU - 32
	m.G0 = aK
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417])))
	if wx != 1 {
		goto mO
	}
	amX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420])))
	aMH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418])))
	aMI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419])))
	dr = base.B2i32(amX == 1) & base.F64_eq(aMH, aMI)
bM:
	m.G0 = aK + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if dr != 0 {
		goto mP
	}
	HB = float64(1)
mQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = HB
	if dr != 0 {
		goto mR
	}
	am2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = am2
	am3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am3
mR:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hW
	am4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = am4
	if 1 < uint64(hW+-1) {
		goto mS
	}
	HC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	HD = float64(0)
	if base.F64_gt(HC, HD)|base.F64_lt(HC, HD) == 1 {
		goto dd
	}
bN:
	ank = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ank
	anl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = anl
	anm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1421]))) = anm
	ann = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1422]))) = ann
	Fn2673(m, b+22352, b+5392, 87840, 1390760)
	a = m.M
	O1 = m.ExcPending
	if O1 != 0 {
		goto a
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wE
	ano = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1423]))) = ano
	anp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1424]))) = anp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1425]))) = wE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1426]))) = wD
	Fn462(m, b+22352, l1, b+5376, b+5360)
	a = m.M
	O2 = m.ExcPending
	if O2 != 0 {
		goto a
	}
	anq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1427]))) = anq
	anr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1428]))) = anr
	Fn538(m, b+22352, b+5344)
	a = m.M
	O3 = m.ExcPending
	if O3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
mh:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1346])))
	mk = base.I32_wrap_i64(vB)
	if mk&-129 != 67 {
		goto mT
	}
	if mj&-129 == 67 {
		alq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344])))
		*(*int64)(unsafe.Add(a, uint32(aB)+24)) = alq
		alr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343])))
		*(*int64)(unsafe.Add(a, uint32(aB)+16)) = alr
		als = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345])))
		*(*int64)(unsafe.Add(a, uint32(aB))) = als
		alt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346])))
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = alt
		Oe = Fn2655(m, aB+16, aB)
		a = m.M
		e4 = Oe
		goto bB
	}
mT:
	if mk != mj {
		e4 = 0
		goto bB
	}
	aL8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343])))
	aL9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345])))
	e4 = base.B2i32(base.I32_trunc_sat_f64_u(aL8) == base.I32_trunc_sat_f64_u(aL9))
	goto bB
mi:
	Hk = float64(0)
	goto mj
mk:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1352])))
	mm = base.I32_wrap_i64(vE)
	if mm&-129 != 67 {
		goto mU
	}
	if ml&-129 == 67 {
		alx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349])))
		*(*int64)(unsafe.Add(a, uint32(aC)+24)) = alx
		aly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350])))
		*(*int64)(unsafe.Add(a, uint32(aC)+16)) = aly
		alz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351])))
		*(*int64)(unsafe.Add(a, uint32(aC))) = alz
		alA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352])))
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = alA
		Og = Fn2655(m, aC+16, aC)
		a = m.M
		dn = Og
		goto bC
	}
mU:
	if mm != ml {
		dn = 0
		goto bC
	}
	aMc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350])))
	aMd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351])))
	dn = base.B2i32(base.I32_trunc_sat_f64_u(aMc) == base.I32_trunc_sat_f64_u(aMd))
	goto bC
ml:
	Hl = float64(0)
	goto mm
mo:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
	mo = base.I32_wrap_i64(vJ)
	if mo&-129 != 67 {
		goto mV
	}
	if mn&-129 == 67 {
		alE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358])))
		*(*int64)(unsafe.Add(a, uint32(aD)+24)) = alE
		alF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357])))
		*(*int64)(unsafe.Add(a, uint32(aD)+16)) = alF
		alG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359])))
		*(*int64)(unsafe.Add(a, uint32(aD))) = alG
		alH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360])))
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = alH
		Oj = Fn2655(m, aD+16, aD)
		a = m.M
		e5 = Oj
		goto bD
	}
mV:
	if mo != mn {
		e5 = 0
		goto bD
	}
	aMg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357])))
	aMh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359])))
	e5 = base.B2i32(base.I32_trunc_sat_f64_u(aMg) == base.I32_trunc_sat_f64_u(aMh))
	goto bD
mp:
	Hm = float64(0)
	goto mq
mr:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1370])))
	mq = base.I32_wrap_i64(vO)
	if mq&-129 != 67 {
		goto mW
	}
	if mp&-129 == 67 {
		alP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368])))
		*(*int64)(unsafe.Add(a, uint32(aE)+24)) = alP
		alQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
		*(*int64)(unsafe.Add(a, uint32(aE)+16)) = alQ
		alR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369])))
		*(*int64)(unsafe.Add(a, uint32(aE))) = alR
		alS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370])))
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = alS
		On = Fn2655(m, aE+16, aE)
		a = m.M
		do = On
		goto bE
	}
mW:
	if mq != mp {
		do = 0
		goto bE
	}
	aMl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367])))
	aMm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369])))
	do = base.B2i32(base.I32_trunc_sat_f64_u(aMl) == base.I32_trunc_sat_f64_u(aMm))
	goto bE
ms:
	Hn = float64(0)
	goto mt
mv:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1380])))
	ms = base.I32_wrap_i64(vV)
	if ms&-129 != 67 {
		goto mX
	}
	if mr&-129 == 67 {
		alW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378])))
		*(*int64)(unsafe.Add(a, uint32(aF)+24)) = alW
		alX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377])))
		*(*int64)(unsafe.Add(a, uint32(aF)+16)) = alX
		alY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379])))
		*(*int64)(unsafe.Add(a, uint32(aF))) = alY
		alZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380])))
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = alZ
		Or = Fn2655(m, aF+16, aF)
		a = m.M
		e6 = Or
		goto bF
	}
mX:
	if ms != mr {
		e6 = 0
		goto bF
	}
	aMp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377])))
	aMq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379])))
	e6 = base.B2i32(base.I32_trunc_sat_f64_u(aMp) == base.I32_trunc_sat_f64_u(aMq))
	goto bF
mw:
	Ho = float64(0)
	goto mx
da:
	al3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1429]))) = al3
	al4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1430]))) = al4
	Fn2673(m, b+22352, b+5984, 87704, 1389320)
	a = m.M
	Ot = m.ExcPending
	if Ot != 0 {
		goto a
	}
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1431]))) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1432]))) = vW
	Fn2673(m, b+22352, b+5968, 87816, 1389392)
	a = m.M
	Ou = m.ExcPending
	if Ou != 0 {
		goto a
	}
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1433]))) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1434]))) = vY
	Fn2673(m, b+22352, b+5952, 99432, 1389464)
	a = m.M
	Ov = m.ExcPending
	if Ov != 0 {
		goto a
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = v1
	v2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1435]))) = v2
	v3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1436]))) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437]))) = v2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438]))) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439]))) = v1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440]))) = v0
	Ow = m.G0
	aG = Ow - 32
	m.G0 = aG
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438])))
	if v4 != 1 {
		goto mY
	}
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440])))
	aMr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437])))
	aMs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439])))
	e7 = base.B2i32(al5 == 1) & base.F64_eq(aMr, aMs)
bO:
	m.G0 = aG + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if e7 != 0 {
		goto mZ
	}
	Hr = float64(1)
m0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Hr
	goto bG
my:
	if hT == 0 {
		goto bG
	}
	al1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1441]))) = al1
	al2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1442]))) = al2
	Os = Fn2548(m, b+6000)
	a = m.M
	if Os == 0 {
		goto bG
	}
	goto da
mY:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1440])))
	mu = base.I32_wrap_i64(v4)
	if mu&-129 != 67 {
		goto m1
	}
	if mt&-129 == 67 {
		al6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438])))
		*(*int64)(unsafe.Add(a, uint32(aG)+24)) = al6
		al7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437])))
		*(*int64)(unsafe.Add(a, uint32(aG)+16)) = al7
		al8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439])))
		*(*int64)(unsafe.Add(a, uint32(aG))) = al8
		al9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440])))
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = al9
		Ox = Fn2655(m, aG+16, aG)
		a = m.M
		e7 = Ox
		goto bO
	}
m1:
	if mu != mt {
		e7 = 0
		goto bO
	}
	aMt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437])))
	aMu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439])))
	e7 = base.B2i32(base.I32_trunc_sat_f64_u(aMt) == base.I32_trunc_sat_f64_u(aMu))
	goto bO
mZ:
	Hr = float64(0)
	goto m0
db:
	amd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1443]))) = amd
	ame = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1444]))) = ame
	Fn2673(m, b+22352, b+5888, 87704, 1389536)
	a = m.M
	Oz = m.ExcPending
	if Oz != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1445]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1446]))) = v5
	Fn2673(m, b+22352, b+5872, 87816, 1389608)
	a = m.M
	OA = m.ExcPending
	if OA != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1447]))) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1448]))) = v7
	Fn2673(m, b+20048, b+5856, 99432, 1389680)
	a = m.M
	OB = m.ExcPending
	if OB != 0 {
		goto a
	}
	amf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1449]))) = amf
	amg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1450]))) = amg
	Fn2673(m, b+20032, b+5840, 99448, 1389752)
	a = m.M
	OC = m.ExcPending
	if OC != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = v9
	goto bH
mz:
	if hU == 0 {
		goto bH
	}
	amb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1451]))) = amb
	amc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1452]))) = amc
	Oy = Fn2548(m, b+5904)
	a = m.M
	if Oy == 0 {
		goto bH
	}
	goto db
mA:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
	mw = base.I32_wrap_i64(wf)
	if mw&-129 != 67 {
		goto m2
	}
	if mv&-129 == 67 {
		amk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386])))
		*(*int64)(unsafe.Add(a, uint32(aH)+24)) = amk
		aml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385])))
		*(*int64)(unsafe.Add(a, uint32(aH)+16)) = aml
		amm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387])))
		*(*int64)(unsafe.Add(a, uint32(aH))) = amm
		amn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388])))
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = amn
		OF = Fn2655(m, aH+16, aH)
		a = m.M
		dp = OF
		goto bI
	}
m2:
	if mw != mv {
		dp = 0
		goto bI
	}
	aMx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385])))
	aMy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387])))
	dp = base.B2i32(base.I32_trunc_sat_f64_u(aMx) == base.I32_trunc_sat_f64_u(aMy))
	goto bI
mB:
	Hu = float64(0)
	goto mC
mE:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1398])))
	my = base.I32_wrap_i64(wm)
	if my&-129 != 67 {
		goto m3
	}
	if mx&-129 == 67 {
		amr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396])))
		*(*int64)(unsafe.Add(a, uint32(aI)+24)) = amr
		ams = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395])))
		*(*int64)(unsafe.Add(a, uint32(aI)+16)) = ams
		amt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397])))
		*(*int64)(unsafe.Add(a, uint32(aI))) = amt
		amu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398])))
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = amu
		OJ = Fn2655(m, aI+16, aI)
		a = m.M
		e8 = OJ
		goto bJ
	}
m3:
	if my != mx {
		e8 = 0
		goto bJ
	}
	aMB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395])))
	aMC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397])))
	e8 = base.B2i32(base.I32_trunc_sat_f64_u(aMB) == base.I32_trunc_sat_f64_u(aMC))
	goto bJ
mF:
	Hv = float64(0)
	goto mG
dc:
	amy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1453]))) = amy
	amz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454]))) = amz
	Fn2673(m, b+22352, b+5696, 87816, 1390040)
	a = m.M
	OL = m.ExcPending
	if OL != 0 {
		goto a
	}
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1455]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1456]))) = wn
	Fn2673(m, b+20016, b+5680, 99432, 1390112)
	a = m.M
	OM = m.ExcPending
	if OM != 0 {
		goto a
	}
	amA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457]))) = amA
	amB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1458]))) = amB
	Fn2673(m, b+20000, b+5664, 99448, 1390184)
	a = m.M
	ON = m.ExcPending
	if ON != 0 {
		goto a
	}
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = wq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wp
	goto bK
mH:
	if hV == 0 {
		goto bK
	}
	amw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1459]))) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1460]))) = amx
	OK = Fn2548(m, b+5712)
	a = m.M
	if OK == 0 {
		goto bK
	}
	goto dc
mI:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1402])))
	mA = base.I32_wrap_i64(wr)
	if mA&-129 != 67 {
		goto m4
	}
	if mz&-129 == 67 {
		amH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399])))
		*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = amH
		amI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400])))
		*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = amI
		amJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401])))
		*(*int64)(unsafe.Add(a, uint32(aJ))) = amJ
		amK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402])))
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = amK
		OP = Fn2655(m, aJ+16, aJ)
		a = m.M
		dq = OP
		goto bL
	}
m4:
	if mA != mz {
		dq = 0
		goto bL
	}
	aMF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400])))
	aMG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401])))
	dq = base.B2i32(base.I32_trunc_sat_f64_u(aMF) == base.I32_trunc_sat_f64_u(aMG))
	goto bL
mJ:
	Hy = float64(0)
	goto mK
mM:
	if 9218868437227405311 < base.I64_reinterpret_f64(cM)&9223372036854775807 {
		mC = 0
		goto m5
	}
	Hz = float64(4.294967296e+09)
	jc = base.F64_copysign(base.F64_sub(cM, base.F64_mul(base.F64_trunc(base.F64_mul(cM, float64(2.3283064365386963e-10))), Hz)), cM)
	if base.F64_lt(jc, float64(0)) != 0 {
		goto m6
	}
	HA = jc
m7:
	mC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HA))
m5:
	mD = mC
	goto mN
m6:
	HA = base.F64_add(jc, Hz)
	goto m7
mO:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1420])))
	mF = base.I32_wrap_i64(wx)
	if mF&-129 != 67 {
		goto m8
	}
	if mE&-129 == 67 {
		amY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417])))
		*(*int64)(unsafe.Add(a, uint32(aK)+24)) = amY
		amZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418])))
		*(*int64)(unsafe.Add(a, uint32(aK)+16)) = amZ
		am0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419])))
		*(*int64)(unsafe.Add(a, uint32(aK))) = am0
		am1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420])))
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = am1
		OV = Fn2655(m, aK+16, aK)
		a = m.M
		dr = OV
		goto bM
	}
m8:
	if mF != mE {
		dr = 0
		goto bM
	}
	aMJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418])))
	aMK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419])))
	dr = base.B2i32(base.I32_trunc_sat_f64_u(aMJ) == base.I32_trunc_sat_f64_u(aMK))
	goto bM
mP:
	HB = float64(0)
	goto mQ
dd:
	am7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1461]))) = am7
	am8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1462]))) = am8
	Fn2673(m, b+22352, b+5488, 87720, 1390328)
	a = m.M
	OX = m.ExcPending
	if OX != 0 {
		goto a
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wy
	am9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = am9
	if base.I32_wrap_i64(wy) == 0 {
		goto gH
	}
	wz = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1463]))) = wz
	wA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1464]))) = wA
	ana = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1465]))) = ana
	anb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1466]))) = anb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1467]))) = wz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1468]))) = wA
	Fn1266(m, b+22352, b+5472, b+5456, -1554927784)
	a = m.M
	OY = m.ExcPending
	if OY != 0 {
		goto a
	}
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = wB
	anc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = anc
	if wB == 1 {
		mG = b + 19984
		goto m9
	}
	and = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1469]))) = and
	ane = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1470]))) = ane
	Fn1125(m, b+22336, b+5440)
	a = m.M
	OZ = m.ExcPending
	if OZ != 0 {
		goto a
	}
	mG = b + 22336
m9:
	cN = *(*float64)(unsafe.Add(a, uint32(mG)))
	if base.F64_lt(base.F64_abs(cN), float64(9.223372036854776e+18)) == 0 {
		goto na
	}
	mI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cN))
nb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1471]))) = base.F64_convert_i32_s(mI | 8192)
	wC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1472]))) = wC
	anf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1473]))) = anf
	ang = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1474]))) = ang
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1475]))) = wC
	anh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1471])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1476]))) = anh
	Fn1576(m, b+22352, b+5424, 32888, b+5408, 1390400, 1)
	a = m.M
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	ani = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = anj
	goto bN
mS:
	if hW == 0 {
		goto bN
	}
	am5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1477]))) = am5
	am6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1478]))) = am6
	OW = Fn2548(m, b+5504)
	a = m.M
	if OW == 0 {
		goto bN
	}
	goto dd
na:
	if 9218868437227405311 < base.I64_reinterpret_f64(cN)&9223372036854775807 {
		mH = 0
		goto nc
	}
	HE = float64(4.294967296e+09)
	jd = base.F64_copysign(base.F64_sub(cN, base.F64_mul(base.F64_trunc(base.F64_mul(cN, float64(2.3283064365386963e-10))), HE)), cN)
	if base.F64_lt(jd, float64(0)) != 0 {
		goto nd
	}
	HF = jd
ne:
	mH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HF))
nc:
	mI = mH
	goto nb
nd:
	HF = base.F64_add(jd, HE)
	goto ne
iy:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	mK = base.I32_wrap_i64(wH)
	if mK&-129 != 67 {
		goto nf
	}
	if mJ&-129 == 67 {
		anv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
		*(*int64)(unsafe.Add(a, uint32(aL)+24)) = anv
		anw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
		*(*int64)(unsafe.Add(a, uint32(aL)+16)) = anw
		anx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
		*(*int64)(unsafe.Add(a, uint32(aL))) = anx
		anz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = anz
		O6 = Fn2655(m, aL+16, aL)
		a = m.M
		ds = O6
		goto a0
	}
nf:
	if mK != mJ {
		ds = 0
		goto a0
	}
	aMN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	aMO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	ds = base.B2i32(base.I32_trunc_sat_f64_u(aMN) == base.I32_trunc_sat_f64_u(aMO))
	goto a0
iB:
	if 9218868437227405311 < base.I64_reinterpret_f64(cO)&9223372036854775807 {
		mM = 0
		goto ng
	}
	HG = float64(4.294967296e+09)
	je = base.F64_copysign(base.F64_sub(cO, base.F64_mul(base.F64_trunc(base.F64_mul(cO, float64(2.3283064365386963e-10))), HG)), cO)
	if base.F64_lt(je, float64(0)) != 0 {
		goto nh
	}
	HH = je
ni:
	mM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HH))
ng:
	mN = mM
	goto iC
nh:
	HH = base.F64_add(je, HG)
	goto ni
ix:
	Pn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Pn != 9 {
		goto nj
	}
	an5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1479]))) = an5
	an6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1480]))) = an6
	Fn1082(m, b+22352, b+4832)
	a = m.M
	Po = m.ExcPending
	if Po != 0 {
		goto a
	}
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = an7
	an8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = an8
nk:
	aod = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if aod == 1 {
		mQ = b + 20240
		goto nl
	}
	aoe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1481]))) = aoe
	aof = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1482]))) = aof
	Fn1125(m, b+22352, b+4816)
	a = m.M
	Pq = m.ExcPending
	if Pq != 0 {
		goto a
	}
	mQ = b + 22352
nl:
	cP = *(*float64)(unsafe.Add(a, uint32(mQ)))
	if base.F64_lt(base.F64_abs(cP), float64(9.223372036854776e+18)) == 0 {
		goto nm
	}
	mS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
nn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	mT = int32(uint32(mS)>>7) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(mT)
	aog = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1483]))) = aog
	aoh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1484]))) = aoh
	Fn2673(m, b+22352, b+4800, 109616, 1391264)
	a = m.M
	Pr = m.ExcPending
	if Pr != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h0
	wU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1485]))) = wU
	wV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1486]))) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487]))) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488]))) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490]))) = hZ
	Ps = m.G0
	aN = Ps - 32
	m.G0 = aN
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488])))
	if wW != 1 {
		goto no
	}
	aoi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490])))
	aMT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487])))
	aMU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489])))
	fa = base.B2i32(aoi == 1) & base.F64_eq(aMT, aMU)
bP:
	m.G0 = aN + 32
	if fa == 0 {
		goto np
	}
	if mT == 0 {
		goto nq
	}
	wX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1491]))) = wX
	wY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1492]))) = wY
	aon = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1493]))) = aon
	aoo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1494]))) = aoo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1495]))) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1496]))) = wX
	Fn258(m, b+22352, l1, b+4752, b+4736)
	a = m.M
	Pu = m.ExcPending
	if Pu != 0 {
		goto a
	}
	goto g
iw:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[796])))
	mP = base.I32_wrap_i64(wT)
	if mP&-129 != 67 {
		goto nr
	}
	if mO&-129 == 67 {
		anZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794])))
		*(*int64)(unsafe.Add(a, uint32(aM)+24)) = anZ
		an0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793])))
		*(*int64)(unsafe.Add(a, uint32(aM)+16)) = an0
		an1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795])))
		*(*int64)(unsafe.Add(a, uint32(aM))) = an1
		an2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796])))
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = an2
		Pl = Fn2655(m, aM+16, aM)
		a = m.M
		e9 = Pl
		goto aZ
	}
nr:
	if mP != mO {
		e9 = 0
		goto aZ
	}
	aMR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[793])))
	aMS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[795])))
	e9 = base.B2i32(base.I32_trunc_sat_f64_u(aMR) == base.I32_trunc_sat_f64_u(aMS))
	goto aZ
nj:
	an9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1497]))) = an9
	aoa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1498]))) = aoa
	Fn2673(m, b+22352, b+4848, 32888, 1391192)
	a = m.M
	Pp = m.ExcPending
	if Pp != 0 {
		goto a
	}
	aob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aob
	aoc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aoc
	goto nk
nm:
	if 9218868437227405311 < base.I64_reinterpret_f64(cP)&9223372036854775807 {
		mR = 0
		goto ns
	}
	HI = float64(4.294967296e+09)
	jf = base.F64_copysign(base.F64_sub(cP, base.F64_mul(base.F64_trunc(base.F64_mul(cP, float64(2.3283064365386963e-10))), HI)), cP)
	if base.F64_lt(jf, float64(0)) != 0 {
		goto nt
	}
	HJ = jf
nu:
	mR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HJ))
ns:
	mS = mR
	goto nn
nt:
	HJ = base.F64_add(jf, HI)
	goto nu
np:
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if 1 < uint64(xX+-1) {
		goto nv
	}
	HY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	HZ = float64(0)
	if base.F64_gt(HY, HZ)|base.F64_lt(HY, HZ) != 1 {
		goto bQ
	}
e:
	asA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = asA
	asB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = asB
	Fn2673(m, b+22352, b+2896, 109944, 1398392)
	a = m.M
	Q8 = m.ExcPending
	if Q8 != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ib
	asC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = asC
	if 1 < uint64(ib+-1) {
		goto nw
	}
	Iq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Ir = float64(0)
	if base.F64_gt(Iq, Ir)|base.F64_lt(Iq, Ir) == 1 {
		goto de
	}
	goto aC
no:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1490])))
	mV = base.I32_wrap_i64(wW)
	if mV&-129 != 67 {
		goto nx
	}
	if mU&-129 == 67 {
		aoj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488])))
		*(*int64)(unsafe.Add(a, uint32(aN)+24)) = aoj
		aok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487])))
		*(*int64)(unsafe.Add(a, uint32(aN)+16)) = aok
		aol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489])))
		*(*int64)(unsafe.Add(a, uint32(aN))) = aol
		aom = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490])))
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aom
		Pt = Fn2655(m, aN+16, aN)
		a = m.M
		fa = Pt
		goto bP
	}
nx:
	if mV != mU {
		fa = 0
		goto bP
	}
	aMV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487])))
	aMW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489])))
	fa = base.B2i32(base.I32_trunc_sat_f64_u(aMV) == base.I32_trunc_sat_f64_u(aMW))
	goto bP
nq:
	eh = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	mW = *(*int32)(unsafe.Add(a, _consts[155]))
	aO = mW + l1
	aMX = *(*float64)(unsafe.Add(a, uint32(aO)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1499]))) = aMX
	wZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1500]))) = wZ
	h1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1501]))) = h1
	w0 = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502]))) = wZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503]))) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504]))) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1505]))) = w0
	aop = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506]))) = aop
	Pv = m.G0
	aP = Pv - 32
	m.G0 = aP
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503])))
	if w1 != h1 {
		goto ny
	}
	aoq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504])))
	aMY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502])))
	aMZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506])))
	fb = base.B2i32(aoq == 1) & base.F64_eq(aMY, aMZ)
bR:
	m.G0 = aP + 32
	if fb == 0 {
		goto nz
	}
	w2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1507]))) = w2
	w3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1508]))) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509]))) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510]))) = w2
	aov = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511]))) = aov
	aow = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512]))) = aow
	Px = m.G0
	aQ = Px - 32
	m.G0 = aQ
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510])))
	if w4 != 1 {
		goto nA
	}
	aox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512])))
	aM2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509])))
	aM3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511])))
	fc = base.B2i32(aox == 1) & base.F64_eq(aM2, aM3)
bS:
	m.G0 = aQ + 32
	if fc != 0 {
		goto s
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Pz != 9 {
		goto nB
	}
	aoC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1513]))) = aoC
	aoD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1514]))) = aoD
	Fn1082(m, b+22352, b+4640)
	a = m.M
	PA = m.ExcPending
	if PA != 0 {
		goto a
	}
	aoE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aoE
	aoF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aoF
nC:
	aoK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if aoK == 1 {
		m1 = b + 20224
		goto nD
	}
	aoL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1515]))) = aoL
	aoM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1516]))) = aoM
	Fn1125(m, b+22352, b+4624)
	a = m.M
	PC = m.ExcPending
	if PC != 0 {
		goto a
	}
	m1 = b + 22352
nD:
	cQ = *(*float64)(unsafe.Add(a, uint32(m1)))
	if base.F64_lt(base.F64_abs(cQ), float64(9.223372036854776e+18)) == 0 {
		goto nE
	}
	m3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
nF:
	if m3&128 == 0 {
		goto s
	}
nz:
	aoN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1517]))) = aoN
	aoO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1518]))) = aoO
	Fn2673(m, b+22352, b+4608, 87720, 1392416)
	a = m.M
	PD = m.ExcPending
	if PD != 0 {
		goto a
	}
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w6
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = w5
	*(*int64)(unsafe.Add(a, uint32(l2))) = w6
	w7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1519]))) = w7
	w8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520]))) = w8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521]))) = w8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522]))) = w7
	aoP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523]))) = aoP
	aoQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524]))) = aoQ
	PE = m.G0
	aR = PE - 32
	m.G0 = aR
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521])))
	if w9 != 1 {
		goto nG
	}
	aoR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524])))
	aM6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522])))
	aM7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523])))
	fd = base.B2i32(aoR == 1) & base.F64_eq(aM6, aM7)
bT:
	m.G0 = aR + 32
	if fd != 0 {
		goto s
	}
nH:
	aoW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1525]))) = aoW
	aoX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1526]))) = aoX
	Fn37(m, b+22352, l1, b+4560)
	a = m.M
	PG = m.ExcPending
	if PG != 0 {
		goto a
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = xb
	xc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1527]))) = xc
	xd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1528]))) = xd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529]))) = xc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530]))) = xd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531]))) = xb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532]))) = xa
	PH = m.G0
	aS = PH - 32
	m.G0 = aS
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530])))
	if xe != 1 {
		goto nI
	}
	aoY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532])))
	aNa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529])))
	aNb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531])))
	fe = base.B2i32(aoY == 1) & base.F64_eq(aNa, aNb)
bU:
	m.G0 = aS + 32
	if fe != 0 {
		goto nJ
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if PJ == 0 {
		goto gF
	}
	xf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1533]))) = xf
	xg = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1534]))) = xg
	ao3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1535]))) = ao3
	ao4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1536]))) = ao4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1537]))) = xg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1538]))) = xf
	Fn1266(m, b+19984, b+4192, b+4176, -1554927784)
	a = m.M
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	ao5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if ao5 == 1 {
		m8 = b + 19984
		goto nK
	}
	ao6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1539]))) = ao6
	ao7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1540]))) = ao7
	Fn1125(m, b+22336, b+4160)
	a = m.M
	PL = m.ExcPending
	if PL != 0 {
		goto a
	}
	m8 = b + 22336
nK:
	cR = *(*float64)(unsafe.Add(a, uint32(m8)))
	if base.F64_lt(base.F64_abs(cR), float64(9.223372036854776e+18)) == 0 {
		goto nL
	}
	na = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
nM:
	xh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1541]))) = xh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1542]))) = base.F64_convert_i32_s(na | 128)
	ao8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1543]))) = ao8
	ao9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1544]))) = ao9
	apa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1542])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1545]))) = apa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1546]))) = xh
	Fn1576(m, b+22352, b+4144, 32888, b+4128, 1394288, 1)
	a = m.M
	PM = m.ExcPending
	if PM != 0 {
		goto a
	}
	apb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = apb
	apc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = apc
	xi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1547]))) = xi
	xj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1548]))) = xj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1549]))) = xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1550]))) = xj
	apd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1551]))) = apd
	ape = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1552]))) = ape
	Fn258(m, b+22352, l1, b+4112, b+4096)
	a = m.M
	PN = m.ExcPending
	if PN != 0 {
		goto a
	}
	apf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = apf
	apg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = apg
	Fn2673(m, b+22352, b+4080, 87840, 1394360)
	a = m.M
	PO = m.ExcPending
	if PO != 0 {
		goto a
	}
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xl
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = xk
	*(*int64)(unsafe.Add(a, uint32(l2))) = xl
	PP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if PP == 0 {
		goto gE
	}
	aph = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = aph
	api = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = api
	apj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = apj
	apk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = apk
	Fn1576(m, b+22352, b+4064, 87840, b+4048, 1394432, 1)
	a = m.M
	PQ = m.ExcPending
	if PQ != 0 {
		goto a
	}
	apl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = apl
	apm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = apm
	apn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = apn
	apo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = apo
	app = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = app
	apq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = apq
	Fn462(m, b+22352, l1, b+4032, b+4016)
	a = m.M
	PR = m.ExcPending
	if PR != 0 {
		goto a
	}
	PS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if PS == 0 {
		goto gD
	}
	xm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1553]))) = xm
	xn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554]))) = xn
	apr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = apr
	aps = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aps
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = xm
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = xn
	Fn1576(m, b+22352, b+4000, 87888, b+3984, 1394504, 1)
	a = m.M
	PT = m.ExcPending
	if PT != 0 {
		goto a
	}
	apt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = apt
	apu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = apu
	apv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = apv
	apw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = apw
	apx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = apx
	apy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = apy
	Fn2673(m, b+22352, b+3968, 87720, 1394576)
	a = m.M
	PU = m.ExcPending
	if PU != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xp
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = xo
	*(*int64)(unsafe.Add(a, uint32(l4))) = xp
	xq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1555]))) = xq
	xr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1556]))) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = xq
	apz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = apz
	apA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = apA
	dt = b + 3952
	b8 = b + 3936
	PV = m.G0
	aT = PV - 32
	m.G0 = aT
	xs = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	if xs != 1 {
		goto nN
	}
	apB = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	aNe = *(*float64)(unsafe.Add(a, uint32(dt)))
	aNf = *(*float64)(unsafe.Add(a, uint32(b8)))
	ff = base.B2i32(apB == 1) & base.F64_eq(aNe, aNf)
bV:
	m.G0 = aT + 32
	if ff != 0 {
		goto nO
	}
nP:
	apG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = apG
	apH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = apH
	apI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = apI
	apJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = apJ
	Fn247(m, b+22352, b+3920, b+3904)
	a = m.M
	PX = m.ExcPending
	if PX != 0 {
		goto a
	}
	apK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = apK
	apL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = apL
	Fn2673(m, b+22352, b+3888, 87688, 1396880)
	a = m.M
	PY = m.ExcPending
	if PY != 0 {
		goto a
	}
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xu
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = xt
	*(*int64)(unsafe.Add(a, uint32(l4))) = xu
	xv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1555]))) = xv
	xw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1556]))) = xw
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = xw
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = xv
	apM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = apM
	apN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = apN
	du = b + 3872
	b9 = b + 3856
	PZ = m.G0
	aU = PZ - 32
	m.G0 = aU
	xx = *(*int64)(unsafe.Add(a, uint32(du)+8))
	if xx != 1 {
		goto nQ
	}
	apO = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	aNi = *(*float64)(unsafe.Add(a, uint32(du)))
	aNj = *(*float64)(unsafe.Add(a, uint32(b9)))
	fg = base.B2i32(apO == 1) & base.F64_eq(aNi, aNj)
bW:
	m.G0 = aU + 32
	if fg == 0 {
		goto nP
	}
nO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eh
	apT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = apT
	apU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = apU
	xy = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+2672)))
	aNm = *(*float64)(unsafe.Add(a, uint32(aO)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aNm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xy
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = xy
	apV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = apV
	Fn2673(m, b+22352, b+3840, 69896, 1397168)
	a = m.M
	P1 = m.ExcPending
	if P1 != 0 {
		goto a
	}
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xz
	apW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = apW
	if xz == 1 {
		nf = b + 20176
		goto nR
	}
	apX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = apX
	apY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = apY
	Fn1125(m, b+22352, b+3824)
	a = m.M
	P2 = m.ExcPending
	if P2 != 0 {
		goto a
	}
	nf = b + 22352
nR:
	cS = *(*float64)(unsafe.Add(a, uint32(nf)))
	if base.F64_lt(base.F64_abs(cS), float64(9.223372036854776e+18)) == 0 {
		goto nS
	}
	nh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cS))
nT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(nh&1 | 2)
	xA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = xA
	apZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = apZ
	ap0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ap0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = xA
	ap1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ap1
	Fn412(m, b+22352, l1, b+3808, b+3792)
	a = m.M
	P3 = m.ExcPending
	if P3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eh
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2048)))
	aNn = *(*float64)(unsafe.Add(a, uint32(aO)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aNn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.I64_extend_i32_u(gI) & 255
	if 1 < uint32((gI+-1)&255) {
		goto nU
	}
	HQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	HR = float64(0)
	if base.F64_gt(HQ, HR)|base.F64_lt(HQ, HR) == 1 {
		goto df
	}
bX:
	aqa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aqa
	aqb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aqb
	Fn2673(m, b+22352, b+3712, 87720, 1397312)
	a = m.M
	P7 = m.ExcPending
	if P7 != 0 {
		goto a
	}
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xE
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xD
	*(*int64)(unsafe.Add(a, uint32(l0))) = xE
	goto b
s:
	aql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1557]))) = aql
	aqm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1558]))) = aqm
	Fn2673(m, b+22352, b+4464, 109632, 1397456)
	a = m.M
	Qb = m.ExcPending
	if Qb != 0 {
		goto a
	}
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = xL
	xM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1559]))) = xM
	xN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1560]))) = xN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561]))) = xM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562]))) = xN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563]))) = xL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564]))) = xK
	Qc = m.G0
	aW = Qc - 32
	m.G0 = aW
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562])))
	if xO != 1 {
		goto nV
	}
	aqn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564])))
	aNs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561])))
	aNt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563])))
	dv = base.B2i32(aqn == 1) & base.F64_eq(aNs, aNt)
bY:
	m.G0 = aW + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	if dv != 0 {
		goto nW
	}
	HS = float64(1)
nX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = HS
	if dv != 0 {
		goto nY
	}
	xP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eh
	xQ = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+2336)))
	aNw = *(*float64)(unsafe.Add(a, uint32(aO)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aNw
	gn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1565]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1566]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1567]))) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1568]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1569]))) = gn
	aqs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1570]))) = aqs
	Fn1739(m, b+16512, b+4416, b+4400)
	a = m.M
	Qe = m.ExcPending
	if Qe != 0 {
		goto a
	}
	aNx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	nm = mW + base.I32_trunc_sat_f64_u(aNx)
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+3552)))
	HT = *(*float64)(unsafe.Add(a, uint32(nm)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = HT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.I64_extend_i32_u(nn) & 255
	aqt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1571])))
	if aqt != 1 {
		goto dg
	}
	if nn&255 != 1 {
		goto dg
	}
	aNy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1572])))
	no = base.F64_gt(aNy, HT)
nZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(no)
nY:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h2
	aqy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aqy
	if 1 < uint64(h2+-1) {
		goto n0
	}
	HU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	HV = float64(0)
	if base.F64_gt(HU, HV)|base.F64_lt(HU, HV) == 1 {
		goto dh
	}
	goto g
ny:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1504])))
	mY = base.I32_wrap_i64(w1)
	if mY&-129 != 67 {
		goto n1
	}
	if mX&-129 == 67 {
		aor = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503])))
		*(*int64)(unsafe.Add(a, uint32(aP)+24)) = aor
		aos = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502])))
		*(*int64)(unsafe.Add(a, uint32(aP)+16)) = aos
		aot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506])))
		*(*int64)(unsafe.Add(a, uint32(aP))) = aot
		aou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504])))
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = aou
		Pw = Fn2655(m, aP+16, aP)
		a = m.M
		fb = Pw
		goto bR
	}
n1:
	if mY != mX {
		fb = 0
		goto bR
	}
	aM0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502])))
	aM1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506])))
	fb = base.B2i32(base.I32_trunc_sat_f64_u(aM0) == base.I32_trunc_sat_f64_u(aM1))
	goto bR
nA:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1512])))
	m0 = base.I32_wrap_i64(w4)
	if m0&-129 != 67 {
		goto n2
	}
	if mZ&-129 == 67 {
		aoy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510])))
		*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = aoy
		aoz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509])))
		*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = aoz
		aoA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511])))
		*(*int64)(unsafe.Add(a, uint32(aQ))) = aoA
		aoB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512])))
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = aoB
		Py = Fn2655(m, aQ+16, aQ)
		a = m.M
		fc = Py
		goto bS
	}
n2:
	if m0 != mZ {
		fc = 0
		goto bS
	}
	aM4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509])))
	aM5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511])))
	fc = base.B2i32(base.I32_trunc_sat_f64_u(aM4) == base.I32_trunc_sat_f64_u(aM5))
	goto bS
nB:
	aoG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1573]))) = aoG
	aoH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1574]))) = aoH
	Fn2673(m, b+22352, b+4656, 32888, 1392344)
	a = m.M
	PB = m.ExcPending
	if PB != 0 {
		goto a
	}
	aoI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aoI
	aoJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aoJ
	goto nC
nE:
	if 9218868437227405311 < base.I64_reinterpret_f64(cQ)&9223372036854775807 {
		m2 = 0
		goto n3
	}
	HK = float64(4.294967296e+09)
	jg = base.F64_copysign(base.F64_sub(cQ, base.F64_mul(base.F64_trunc(base.F64_mul(cQ, float64(2.3283064365386963e-10))), HK)), cQ)
	if base.F64_lt(jg, float64(0)) != 0 {
		goto n4
	}
	HL = jg
n5:
	m2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HL))
n3:
	m3 = m2
	goto nF
n4:
	HL = base.F64_add(jg, HK)
	goto n5
nG:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1524])))
	m5 = base.I32_wrap_i64(w9)
	if m5&-129 != 67 {
		goto n6
	}
	if m4&-129 == 67 {
		aoS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521])))
		*(*int64)(unsafe.Add(a, uint32(aR)+24)) = aoS
		aoT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522])))
		*(*int64)(unsafe.Add(a, uint32(aR)+16)) = aoT
		aoU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523])))
		*(*int64)(unsafe.Add(a, uint32(aR))) = aoU
		aoV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524])))
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = aoV
		PF = Fn2655(m, aR+16, aR)
		a = m.M
		fd = PF
		goto bT
	}
n6:
	if m5 != m4 {
		fd = 0
		goto bT
	}
	aM8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522])))
	aM9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523])))
	fd = base.B2i32(base.I32_trunc_sat_f64_u(aM8) == base.I32_trunc_sat_f64_u(aM9))
	goto bT
nJ:
	aqc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1575]))) = aqc
	aqd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1576]))) = aqd
	Fn2673(m, b+22352, b+4512, 87688, 1397384)
	a = m.M
	P8 = m.ExcPending
	if P8 != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xG
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = xF
	*(*int64)(unsafe.Add(a, uint32(l2))) = xG
	xH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1519]))) = xH
	xI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520]))) = xI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577]))) = xI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578]))) = xH
	aqe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579]))) = aqe
	aqf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1580]))) = aqf
	P9 = m.G0
	aV = P9 - 32
	m.G0 = aV
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577])))
	if xJ != 1 {
		goto n7
	}
	aqg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1580])))
	aNo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578])))
	aNp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579])))
	fh = base.B2i32(aqg == 1) & base.F64_eq(aNo, aNp)
bZ:
	m.G0 = aV + 32
	if fh == 0 {
		goto nH
	}
	goto s
nI:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1532])))
	m7 = base.I32_wrap_i64(xe)
	if m7&-129 != 67 {
		goto n8
	}
	if m6&-129 == 67 {
		aoZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530])))
		*(*int64)(unsafe.Add(a, uint32(aS)+24)) = aoZ
		ao0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529])))
		*(*int64)(unsafe.Add(a, uint32(aS)+16)) = ao0
		ao1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531])))
		*(*int64)(unsafe.Add(a, uint32(aS))) = ao1
		ao2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532])))
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ao2
		PI = Fn2655(m, aS+16, aS)
		a = m.M
		fe = PI
		goto bU
	}
n8:
	if m7 != m6 {
		fe = 0
		goto bU
	}
	aNc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529])))
	aNd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531])))
	fe = base.B2i32(base.I32_trunc_sat_f64_u(aNc) == base.I32_trunc_sat_f64_u(aNd))
	goto bU
nL:
	if 9218868437227405311 < base.I64_reinterpret_f64(cR)&9223372036854775807 {
		m9 = 0
		goto n9
	}
	HM = float64(4.294967296e+09)
	jh = base.F64_copysign(base.F64_sub(cR, base.F64_mul(base.F64_trunc(base.F64_mul(cR, float64(2.3283064365386963e-10))), HM)), cR)
	if base.F64_lt(jh, float64(0)) != 0 {
		goto oa
	}
	HN = jh
ob:
	m9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HN))
n9:
	na = m9
	goto nM
oa:
	HN = base.F64_add(jh, HM)
	goto ob
nN:
	nb = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	nc = base.I32_wrap_i64(xs)
	if nc&-129 != 67 {
		goto oc
	}
	if nb&-129 == 67 {
		apC = *(*int64)(unsafe.Add(a, uint32(dt)+8))
		*(*int64)(unsafe.Add(a, uint32(aT)+24)) = apC
		apD = *(*int64)(unsafe.Add(a, uint32(dt)))
		*(*int64)(unsafe.Add(a, uint32(aT)+16)) = apD
		apE = *(*int64)(unsafe.Add(a, uint32(b8)))
		*(*int64)(unsafe.Add(a, uint32(aT))) = apE
		apF = *(*int64)(unsafe.Add(a, uint32(b8)+8))
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = apF
		PW = Fn2655(m, aT+16, aT)
		a = m.M
		ff = PW
		goto bV
	}
oc:
	if nc != nb {
		ff = 0
		goto bV
	}
	aNg = *(*float64)(unsafe.Add(a, uint32(dt)))
	aNh = *(*float64)(unsafe.Add(a, uint32(b8)))
	ff = base.B2i32(base.I32_trunc_sat_f64_u(aNg) == base.I32_trunc_sat_f64_u(aNh))
	goto bV
nQ:
	nd = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ne = base.I32_wrap_i64(xx)
	if ne&-129 != 67 {
		goto od
	}
	if nd&-129 == 67 {
		apP = *(*int64)(unsafe.Add(a, uint32(du)+8))
		*(*int64)(unsafe.Add(a, uint32(aU)+24)) = apP
		apQ = *(*int64)(unsafe.Add(a, uint32(du)))
		*(*int64)(unsafe.Add(a, uint32(aU)+16)) = apQ
		apR = *(*int64)(unsafe.Add(a, uint32(b9)))
		*(*int64)(unsafe.Add(a, uint32(aU))) = apR
		apS = *(*int64)(unsafe.Add(a, uint32(b9)+8))
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = apS
		P0 = Fn2655(m, aU+16, aU)
		a = m.M
		fg = P0
		goto bW
	}
od:
	if ne != nd {
		fg = 0
		goto bW
	}
	aNk = *(*float64)(unsafe.Add(a, uint32(du)))
	aNl = *(*float64)(unsafe.Add(a, uint32(b9)))
	fg = base.B2i32(base.I32_trunc_sat_f64_u(aNk) == base.I32_trunc_sat_f64_u(aNl))
	goto bW
nS:
	if 9218868437227405311 < base.I64_reinterpret_f64(cS)&9223372036854775807 {
		ng = 0
		goto oe
	}
	HO = float64(4.294967296e+09)
	ji = base.F64_copysign(base.F64_sub(cS, base.F64_mul(base.F64_trunc(base.F64_mul(cS, float64(2.3283064365386963e-10))), HO)), cS)
	if base.F64_lt(ji, float64(0)) != 0 {
		goto of
	}
	HP = ji
og:
	ng = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HP))
oe:
	nh = ng
	goto nT
of:
	HP = base.F64_add(ji, HO)
	goto og
df:
	ap4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ap4
	ap5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap5
	ap6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ap6
	ap7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ap7
	Fn2673(m, b+22352, b+3760, 109896, 1397240)
	a = m.M
	P5 = m.ExcPending
	if P5 != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = xC
	ap8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ap8
	ap9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ap9
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = xC
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = xB
	Fn528(m, b+22352, l1, b+3744, b+3728)
	a = m.M
	P6 = m.ExcPending
	if P6 != 0 {
		goto a
	}
	goto bX
nU:
	if gI&255 == 0 {
		goto bX
	}
	ap2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ap2
	ap3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ap3
	P4 = Fn2548(m, b+3776)
	a = m.M
	if P4 == 0 {
		goto bX
	}
	goto df
n7:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1580])))
	nj = base.I32_wrap_i64(xJ)
	if nj&-129 != 67 {
		goto oh
	}
	if ni&-129 == 67 {
		aqh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577])))
		*(*int64)(unsafe.Add(a, uint32(aV)+24)) = aqh
		aqi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578])))
		*(*int64)(unsafe.Add(a, uint32(aV)+16)) = aqi
		aqj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579])))
		*(*int64)(unsafe.Add(a, uint32(aV))) = aqj
		aqk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1580])))
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = aqk
		Qa = Fn2655(m, aV+16, aV)
		a = m.M
		fh = Qa
		goto bZ
	}
oh:
	if nj != ni {
		fh = 0
		goto bZ
	}
	aNq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578])))
	aNr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579])))
	fh = base.B2i32(base.I32_trunc_sat_f64_u(aNq) == base.I32_trunc_sat_f64_u(aNr))
	goto bZ
nV:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1564])))
	nl = base.I32_wrap_i64(xO)
	if nl&-129 != 67 {
		goto oi
	}
	if nk&-129 == 67 {
		aqo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562])))
		*(*int64)(unsafe.Add(a, uint32(aW)+24)) = aqo
		aqp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561])))
		*(*int64)(unsafe.Add(a, uint32(aW)+16)) = aqp
		aqq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563])))
		*(*int64)(unsafe.Add(a, uint32(aW))) = aqq
		aqr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564])))
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = aqr
		Qd = Fn2655(m, aW+16, aW)
		a = m.M
		dv = Qd
		goto bY
	}
oi:
	if nl != nk {
		dv = 0
		goto bY
	}
	aNu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561])))
	aNv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563])))
	dv = base.B2i32(base.I32_trunc_sat_f64_u(aNu) == base.I32_trunc_sat_f64_u(aNv))
	goto bY
nW:
	HS = float64(0)
	goto nX
dg:
	aqu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1571])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1581]))) = aqu
	aqv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1572])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1582]))) = aqv
	aqw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1583]))) = aqw
	aqx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1584]))) = aqx
	Qf = Fn2667(m, b+4384, b+4368)
	a = m.M
	Qg = m.ExcPending
	if Qg != 0 {
		goto a
	}
	no = base.B2i32(Qf == 1)
	goto nZ
dh:
	Qi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Qi == 0 {
		goto gC
	}
	xR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1585]))) = xR
	xS = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1586]))) = xS
	aqB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1587]))) = aqB
	aqC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1588]))) = aqC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1589]))) = xS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1590]))) = xR
	Fn1266(m, b+19984, b+4336, b+4320, -1554927784)
	a = m.M
	Qj = m.ExcPending
	if Qj != 0 {
		goto a
	}
	aqD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if aqD == 1 {
		np = b + 19984
		goto oj
	}
	aqE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1591]))) = aqE
	aqF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1592]))) = aqF
	Fn1125(m, b+22336, b+4304)
	a = m.M
	Qk = m.ExcPending
	if Qk != 0 {
		goto a
	}
	np = b + 22336
oj:
	cT = *(*float64)(unsafe.Add(a, uint32(np)))
	if base.F64_lt(base.F64_abs(cT), float64(9.223372036854776e+18)) == 0 {
		goto ok
	}
	nr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
ol:
	xT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1593]))) = xT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1594]))) = base.F64_convert_i32_s(nr | 128)
	aqG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1595]))) = aqG
	aqH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1596]))) = aqH
	aqI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1594])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1597]))) = aqI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1598]))) = xT
	Fn1576(m, b+22352, b+4288, 32888, b+4272, 1397528, 1)
	a = m.M
	Ql = m.ExcPending
	if Ql != 0 {
		goto a
	}
	aqJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aqJ
	aqK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aqK
	h3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	xU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1599]))) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1600]))) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1601]))) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1602]))) = h3
	aqL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1603]))) = aqL
	aqM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1604]))) = aqM
	Fn258(m, b+22352, l1, b+4256, b+4240)
	a = m.M
	Qm = m.ExcPending
	if Qm != 0 {
		goto a
	}
	Qn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Qn == 0 {
		goto gB
	}
	xV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1605]))) = xV
	xW = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1606]))) = xW
	aqN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aqO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1607]))) = xW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1608]))) = xV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1609]))) = aqO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1610]))) = aqN
	Fn1576(m, b+22352, b+4224, 87920, b+4208, 1397600, 1)
	a = m.M
	Qo = m.ExcPending
	if Qo != 0 {
		goto a
	}
	aqP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aqP
	aqQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aqQ
	goto g
n0:
	if h2 == 0 {
		goto g
	}
	aqz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1611]))) = aqz
	aqA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1612]))) = aqA
	Qh = Fn2548(m, b+4352)
	a = m.M
	if Qh == 0 {
		goto g
	}
	goto dh
ok:
	if 9218868437227405311 < base.I64_reinterpret_f64(cT)&9223372036854775807 {
		nq = 0
		goto om
	}
	HW = float64(4.294967296e+09)
	jj = base.F64_copysign(base.F64_sub(cT, base.F64_mul(base.F64_trunc(base.F64_mul(cT, float64(2.3283064365386963e-10))), HW)), cT)
	if base.F64_lt(jj, float64(0)) != 0 {
		goto on
	}
	HX = jj
oo:
	nq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(HX))
om:
	nr = nq
	goto ol
on:
	HX = base.F64_add(jj, HW)
	goto oo
bQ:
	aqT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aqT
	aqU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aqU
	Fn37(m, b+22352, l1, b+3680)
	a = m.M
	Qq = m.ExcPending
	if Qq != 0 {
		goto a
	}
	aqV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aqV
	aqW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aqW
	xY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1613]))) = xY
	xZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1614]))) = xZ
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = xZ
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = xY
	aqX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aqX
	aqY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aqY
	dw = b + 3664
	ca = b + 3648
	Qr = m.G0
	aX = Qr - 32
	m.G0 = aX
	x0 = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	if x0 != 1 {
		goto op
	}
	aqZ = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	aNz = *(*float64)(unsafe.Add(a, uint32(dw)))
	aNA = *(*float64)(unsafe.Add(a, uint32(ca)))
	fi = base.B2i32(aqZ == 1) & base.F64_eq(aNz, aNA)
b0:
	m.G0 = aX + 32
	if fi != 0 {
		goto oq
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Qt == 0 {
		goto gA
	}
	x1 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1615]))) = x1
	x2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1616]))) = x2
	aq4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aq4
	aq5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aq5
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = x2
	Fn1266(m, b+22352, b+3328, b+3312, -1554927784)
	a = m.M
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = x3
	aq6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq6
	if x3 == 1 {
		nu = b + 19984
		goto or
	}
	aq7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aq7
	aq8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aq8
	Fn1125(m, b+22336, b+3296)
	a = m.M
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	nu = b + 22336
or:
	cU = *(*float64)(unsafe.Add(a, uint32(nu)))
	if base.F64_lt(base.F64_abs(cU), float64(9.223372036854776e+18)) == 0 {
		goto os
	}
	nw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
ot:
	x4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1617]))) = x4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1618]))) = base.F64_convert_i32_s(nw | 128)
	aq9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aq9
	ara = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ara
	arb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1618])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = arb
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = x4
	Fn1576(m, b+22352, b+3280, 32888, b+3264, 1397672, 1)
	a = m.M
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	arc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = arc
	ard = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ard
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	are = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = are
	arf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = arf
	Fn2673(m, b+22352, b+3248, 87840, 1397744)
	a = m.M
	Qx = m.ExcPending
	if Qx != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x6
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = x5
	*(*int64)(unsafe.Add(a, uint32(l2))) = x6
	Qy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Qy == 0 {
		goto gz
	}
	arg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = arg
	arh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = arh
	ari = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ari
	arj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = arj
	Fn1576(m, b+22352, b+3232, 87840, b+3216, 1397816, 1)
	a = m.M
	Qz = m.ExcPending
	if Qz != 0 {
		goto a
	}
	ark = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ark
	arl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = arl
	arm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = arm
	arn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = arn
	aro = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aro
	arp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = arp
	Fn462(m, b+22352, l1, b+3200, b+3184)
	a = m.M
	QA = m.ExcPending
	if QA != 0 {
		goto a
	}
	x7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1619]))) = x7
	x8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1620]))) = x8
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = x7
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = x8
	arq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = arq
	arr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = arr
	Fn258(m, b+22352, l1, b+3168, b+3152)
	a = m.M
	QB = m.ExcPending
	if QB != 0 {
		goto a
	}
	ars = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ars
	art = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = art
	Fn2673(m, b+22352, b+3136, 109632, 1397888)
	a = m.M
	QC = m.ExcPending
	if QC != 0 {
		goto a
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ya
	yb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1621]))) = yb
	yc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1622]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = yb
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ya
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = x9
	dx = b + 3120
	cb = b + 3104
	QD = m.G0
	aY = QD - 32
	m.G0 = aY
	yd = *(*int64)(unsafe.Add(a, uint32(dx)+8))
	if yd != 1 {
		goto ou
	}
	aru = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	aND = *(*float64)(unsafe.Add(a, uint32(dx)))
	aNE = *(*float64)(unsafe.Add(a, uint32(cb)))
	dy = base.B2i32(aru == 1) & base.F64_eq(aND, aNE)
b1:
	m.G0 = aY + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_s(dy)
	if dy == 0 {
		goto ov
	}
	arz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = arz
	arA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = arA
	Fn2673(m, b+22352, b+3088, 109800, 1397960)
	a = m.M
	QF = m.ExcPending
	if QF != 0 {
		goto a
	}
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = yf
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = yf
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ye
	QG = Fn2654(m, b+3072, 109816, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if QG != 0 {
		goto ow
	}
	H2 = float64(1)
ox:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = H2
ov:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h4
	arB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = arB
	if 1 < uint64(h4+-1) {
		goto oy
	}
	H3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	H4 = float64(0)
	if base.F64_gt(H3, H4)|base.F64_lt(H3, H4) == 1 {
		goto di
	}
b2:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h5
	arG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = arG
	if 1 < uint64(h5+-1) {
		goto oz
	}
	H6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	H7 = float64(0)
	if base.F64_gt(H6, H7)|base.F64_lt(H6, H7) == 1 {
		goto dj
	}
b3:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h7
	arO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = arO
	if 1 < uint64(h7+-1) {
		goto oA
	}
	Ia = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	Ib = float64(0)
	if base.F64_gt(Ia, Ib)|base.F64_lt(Ia, Ib) == 1 {
		goto dk
	}
b4:
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if 1 < uint64(yi+-1) {
		goto oB
	}
	Id = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Ie = float64(0)
	if base.F64_gt(Id, Ie)|base.F64_lt(Id, Ie) == 1 {
		goto dl
	}
	goto e
nv:
	if xX == 0 {
		goto bQ
	}
	aqR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aqR
	aqS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aqS
	Qp = Fn2548(m, b+3696)
	a = m.M
	if Qp != 0 {
		goto e
	}
	goto bQ
oq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	If = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = If
	QS = *(*int32)(unsafe.Add(a, _consts[155]))
	fj = QS + l1
	yj = int64(*(*uint8)(unsafe.Add(a, uint32(fj)+2336)))
	aNH = *(*float64)(unsafe.Add(a, uint32(fj)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aNH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yj
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1623]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1624]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = yj
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = gp
	arX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = arX
	Fn1739(m, b+22352, b+3632, b+3616)
	a = m.M
	QT = m.ExcPending
	if QT != 0 {
		goto a
	}
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = yk
	arY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = arY
	if yk == 1 {
		nB = b + 20208
		goto oC
	}
	arZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = arZ
	ar0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ar0
	Fn1125(m, b+22352, b+3600)
	a = m.M
	QU = m.ExcPending
	if QU != 0 {
		goto a
	}
	nB = b + 22352
oC:
	Ig = *(*float64)(unsafe.Add(a, uint32(nB)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_add(Ig, Ig)
	ar1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ar1
	ar2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ar2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	Fn2673(m, b+22352, b+3584, 109920, 1398176)
	a = m.M
	QV = m.ExcPending
	if QV != 0 {
		goto a
	}
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yl
	ar3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = If
	aNI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if yl == 1 {
		nC = b + 20176
		goto oD
	}
	ar4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ar4
	ar5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ar5
	Fn1125(m, b+16320, b+3568)
	a = m.M
	QW = m.ExcPending
	if QW != 0 {
		goto a
	}
	nC = b + 16320
oD:
	Ih = *(*float64)(unsafe.Add(a, uint32(fj)+3544))
	ym = int64(*(*uint8)(unsafe.Add(a, uint32(fj)+3552)))
	aNJ = *(*float64)(unsafe.Add(a, uint32(nC)))
	Ii = base.F64_sub(aNI, aNJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1625]))) = Ii
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ym
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Ih
	yn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1626]))) = yn
	if ym != yn {
		goto oE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	nD = base.F64_gt(Ii, Ih)
	if nD != 0 {
		goto oF
	}
	Ij = float64(0)
oG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ij
	if nD != 0 {
		goto dm
	}
dn:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h9
	ash = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ash
	if 1 < uint64(h9+-1) {
		goto oH
	}
	Im = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	In = float64(0)
	if base.F64_gt(Im, In)|base.F64_lt(Im, In) == 1 {
		goto do
	}
	goto e
op:
	ns = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	nt = base.I32_wrap_i64(x0)
	if nt&-129 != 67 {
		goto oI
	}
	if ns&-129 == 67 {
		aq0 = *(*int64)(unsafe.Add(a, uint32(dw)+8))
		*(*int64)(unsafe.Add(a, uint32(aX)+24)) = aq0
		aq1 = *(*int64)(unsafe.Add(a, uint32(dw)))
		*(*int64)(unsafe.Add(a, uint32(aX)+16)) = aq1
		aq2 = *(*int64)(unsafe.Add(a, uint32(ca)))
		*(*int64)(unsafe.Add(a, uint32(aX))) = aq2
		aq3 = *(*int64)(unsafe.Add(a, uint32(ca)+8))
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = aq3
		Qs = Fn2655(m, aX+16, aX)
		a = m.M
		fi = Qs
		goto b0
	}
oI:
	if nt != ns {
		fi = 0
		goto b0
	}
	aNB = *(*float64)(unsafe.Add(a, uint32(dw)))
	aNC = *(*float64)(unsafe.Add(a, uint32(ca)))
	fi = base.B2i32(base.I32_trunc_sat_f64_u(aNB) == base.I32_trunc_sat_f64_u(aNC))
	goto b0
os:
	if 9218868437227405311 < base.I64_reinterpret_f64(cU)&9223372036854775807 {
		nv = 0
		goto oJ
	}
	H0 = float64(4.294967296e+09)
	jk = base.F64_copysign(base.F64_sub(cU, base.F64_mul(base.F64_trunc(base.F64_mul(cU, float64(2.3283064365386963e-10))), H0)), cU)
	if base.F64_lt(jk, float64(0)) != 0 {
		goto oK
	}
	H1 = jk
oL:
	nv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H1))
oJ:
	nw = nv
	goto ot
oK:
	H1 = base.F64_add(jk, H0)
	goto oL
ou:
	nx = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ny = base.I32_wrap_i64(yd)
	if ny&-129 != 67 {
		goto oM
	}
	if nx&-129 == 67 {
		arv = *(*int64)(unsafe.Add(a, uint32(dx)+8))
		*(*int64)(unsafe.Add(a, uint32(aY)+24)) = arv
		arw = *(*int64)(unsafe.Add(a, uint32(dx)))
		*(*int64)(unsafe.Add(a, uint32(aY)+16)) = arw
		arx = *(*int64)(unsafe.Add(a, uint32(cb)))
		*(*int64)(unsafe.Add(a, uint32(aY))) = arx
		ary = *(*int64)(unsafe.Add(a, uint32(cb)+8))
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = ary
		QE = Fn2655(m, aY+16, aY)
		a = m.M
		dy = QE
		goto b1
	}
oM:
	if ny != nx {
		dy = 0
		goto b1
	}
	aNF = *(*float64)(unsafe.Add(a, uint32(dx)))
	aNG = *(*float64)(unsafe.Add(a, uint32(cb)))
	dy = base.B2i32(base.I32_trunc_sat_f64_u(aNF) == base.I32_trunc_sat_f64_u(aNG))
	goto b1
ow:
	H2 = float64(0)
	goto ox
di:
	arE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = arE
	arF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = arF
	Fn2673(m, b+22352, b+3040, 109800, 1398032)
	a = m.M
	QI = m.ExcPending
	if QI != 0 {
		goto a
	}
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = yh
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = yh
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = yg
	QJ = Fn2654(m, b+3024, 107840, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	if QJ != 0 {
		goto oN
	}
	H5 = float64(1)
oO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = H5
	goto b2
oy:
	if h4 == 0 {
		goto b2
	}
	arC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = arC
	arD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = arD
	QH = Fn2548(m, b+3056)
	a = m.M
	if QH == 0 {
		goto b2
	}
	goto di
oN:
	H5 = float64(0)
	goto oO
dj:
	arJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = arJ
	arK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = arK
	Fn2673(m, b+22352, b+2992, 87704, 1398104)
	a = m.M
	QL = m.ExcPending
	if QL != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h6
	arL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = arL
	if 1 < uint64(h6+-1) {
		goto oP
	}
	H8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	H9 = float64(0)
	gJ = base.F64_gt(H8, H9) | base.F64_lt(H8, H9) ^ 1
dp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(gJ)
	goto b3
oz:
	if h5 == 0 {
		goto b3
	}
	arH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = arH
	arI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = arI
	QK = Fn2548(m, b+3008)
	a = m.M
	if QK == 0 {
		goto b3
	}
	goto dj
oP:
	if base.B2i32(h6 == 0) != 0 {
		gJ = 1
		goto dp
	}
	arM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = arM
	arN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = arN
	QM = Fn2548(m, b+2976)
	a = m.M
	gJ = base.B2i32(QM == 0)
	goto dp
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(l1)
	QO = *(*int32)(unsafe.Add(a, _consts[155]))
	nz = QO + l1
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(nz)+2048)))
	jl = *(*float64)(unsafe.Add(a, uint32(nz)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.I64_extend_i32_u(gK) & 255
	nA = 1
	if uint32(nA) < uint32((gK+-1)&255) {
		goto oQ
	}
	Ic = float64(0)
	gL = base.F64_gt(jl, Ic) | base.F64_lt(jl, Ic) ^ 1
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(gL)
	goto b4
oA:
	if h7 == 0 {
		goto b4
	}
	arP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = arP
	arQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = arQ
	QN = Fn2548(m, b+2960)
	a = m.M
	if QN == 0 {
		goto b4
	}
	goto dk
oQ:
	if gK&255 == 0 {
		gL = nA
		goto dq
	}
	arR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = arR
	arS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = arS
	QP = Fn2548(m, b+2944)
	a = m.M
	gL = base.B2i32(QP == 0)
	goto dq
dl:
	arV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = arV
	arW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = arW
	Fn538(m, b+22352, b+2912)
	a = m.M
	QR = m.ExcPending
	if QR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
oB:
	if yi == 0 {
		goto e
	}
	arT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = arT
	arU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = arU
	QQ = Fn2548(m, b+2928)
	a = m.M
	if QQ == 0 {
		goto e
	}
	goto dl
dm:
	h8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1627]))) = h8
	yo = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1628]))) = yo
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = yo
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = h8
	asa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = asa
	asb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = asb
	dz = b + 3520
	cc = b + 3504
	QY = m.G0
	aZ = QY - 32
	m.G0 = aZ
	yp = *(*int64)(unsafe.Add(a, uint32(dz)+8))
	if yp != h8 {
		goto oR
	}
	asc = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	aNK = *(*float64)(unsafe.Add(a, uint32(dz)))
	aNL = *(*float64)(unsafe.Add(a, uint32(cc)))
	fk = base.B2i32(asc == 1) & base.F64_eq(aNK, aNL)
b5:
	m.G0 = aZ + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if fk != 0 {
		goto oS
	}
	Il = float64(1)
oT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Il
	goto dn
oE:
	ar6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1626])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ar6
	ar7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1625])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ar7
	ar8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ar8
	ar9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar9
	nE = Fn2667(m, b+3552, b+3536)
	a = m.M
	QX = m.ExcPending
	if QX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if nE == 1 {
		goto oU
	}
	Ik = float64(0)
oV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ik
	if nE != 1 {
		goto dn
	}
	goto dm
oF:
	Ij = float64(1)
	goto oG
oU:
	Ik = float64(1)
	goto oV
oR:
	nF = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	nG = base.I32_wrap_i64(yp)
	if nG&-129 != 67 {
		goto oW
	}
	if nF&-129 == 67 {
		asd = *(*int64)(unsafe.Add(a, uint32(dz)+8))
		*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = asd
		ase = *(*int64)(unsafe.Add(a, uint32(dz)))
		*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = ase
		asf = *(*int64)(unsafe.Add(a, uint32(cc)))
		*(*int64)(unsafe.Add(a, uint32(aZ))) = asf
		asg = *(*int64)(unsafe.Add(a, uint32(cc)+8))
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = asg
		QZ = Fn2655(m, aZ+16, aZ)
		a = m.M
		fk = QZ
		goto b5
	}
oW:
	if nG != nF {
		fk = 0
		goto b5
	}
	aNM = *(*float64)(unsafe.Add(a, uint32(dz)))
	aNN = *(*float64)(unsafe.Add(a, uint32(cc)))
	fk = base.B2i32(base.I32_trunc_sat_f64_u(aNM) == base.I32_trunc_sat_f64_u(aNN))
	goto b5
oS:
	Il = float64(0)
	goto oT
do:
	Q1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q1 == 0 {
		goto gy
	}
	yq = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1629]))) = yq
	yr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1630]))) = yr
	ask = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ask
	asl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = asl
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = yq
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = yr
	Fn1266(m, b+22352, b+3472, b+3456, -1554927784)
	a = m.M
	Q2 = m.ExcPending
	if Q2 != 0 {
		goto a
	}
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ys
	asm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = asm
	if ys == 1 {
		nH = b + 19984
		goto oX
	}
	asn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = asn
	aso = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aso
	Fn1125(m, b+22336, b+3440)
	a = m.M
	Q3 = m.ExcPending
	if Q3 != 0 {
		goto a
	}
	nH = b + 22336
oX:
	cV = *(*float64)(unsafe.Add(a, uint32(nH)))
	if base.F64_lt(base.F64_abs(cV), float64(9.223372036854776e+18)) == 0 {
		goto oY
	}
	nJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
oZ:
	yt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1631]))) = yt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1632]))) = base.F64_convert_i32_s(nJ | 128)
	asp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = asp
	asq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = asq
	asr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1632])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = asr
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = yt
	Fn1576(m, b+22352, b+3424, 32888, b+3408, 1398248, 1)
	a = m.M
	Q4 = m.ExcPending
	if Q4 != 0 {
		goto a
	}
	ass = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ass
	ast = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ast
	ia = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	yu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1633]))) = yu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1634]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = yu
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ia
	asu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = asu
	asv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = asv
	Fn258(m, b+22352, l1, b+3392, b+3376)
	a = m.M
	Q5 = m.ExcPending
	if Q5 != 0 {
		goto a
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q6 == 0 {
		goto gx
	}
	yv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1635]))) = yv
	yw = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1636]))) = yw
	asw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	asx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = yw
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = yv
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = asx
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = asw
	Fn1576(m, b+22352, b+3360, 87920, b+3344, 1398320, 1)
	a = m.M
	Q7 = m.ExcPending
	if Q7 != 0 {
		goto a
	}
	asy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = asy
	asz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = asz
	goto e
oH:
	if h9 == 0 {
		goto e
	}
	asi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = asi
	asj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = asj
	Q0 = Fn2548(m, b+3488)
	a = m.M
	if Q0 == 0 {
		goto e
	}
	goto do
oY:
	if 9218868437227405311 < base.I64_reinterpret_f64(cV)&9223372036854775807 {
		nI = 0
		goto o0
	}
	Io = float64(4.294967296e+09)
	jm = base.F64_copysign(base.F64_sub(cV, base.F64_mul(base.F64_trunc(base.F64_mul(cV, float64(2.3283064365386963e-10))), Io)), cV)
	if base.F64_lt(jm, float64(0)) != 0 {
		goto o1
	}
	Ip = jm
o2:
	nI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Ip))
o0:
	nJ = nI
	goto oZ
o1:
	Ip = base.F64_add(jm, Io)
	goto o2
de:
	asF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = asF
	asG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = asG
	asH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = asH
	asI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = asI
	Fn2673(m, b+22352, b+2864, 87720, 1398464)
	a = m.M
	Ra = m.ExcPending
	if Ra != 0 {
		goto a
	}
	asJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = asJ
	asK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = asK
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if Rb == 0 {
		goto gw
	}
	asL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = asL
	asM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = asM
	asN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = asN
	asO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = asO
	Fn1576(m, b+22352, b+2848, 87688, b+2832, 1398536, 1)
	a = m.M
	Rc = m.ExcPending
	if Rc != 0 {
		goto a
	}
	asP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = asP
	asQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = asQ
	Rd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Rd == 0 {
		goto gv
	}
	asR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = asR
	asS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = asS
	asT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = asT
	asU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = asU
	Fn1576(m, b+22352, b+2816, 87720, b+2800, 1398608, 1)
	a = m.M
	Re = m.ExcPending
	if Re != 0 {
		goto a
	}
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = yy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yx
	goto g
nw:
	if ib == 0 {
		goto aC
	}
	asD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = asD
	asE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = asE
	Q9 = Fn2548(m, b+2880)
	a = m.M
	if Q9 == 0 {
		goto aC
	}
	goto de
hz:
	nK = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	nL = base.I32_wrap_i64(yD)
	if nL&-129 != 67 {
		goto o3
	}
	if nK&-129 == 67 {
		as0 = *(*int64)(unsafe.Add(a, uint32(dA)+8))
		*(*int64)(unsafe.Add(a, uint32(a0)+24)) = as0
		as1 = *(*int64)(unsafe.Add(a, uint32(dA)))
		*(*int64)(unsafe.Add(a, uint32(a0)+16)) = as1
		as2 = *(*int64)(unsafe.Add(a, uint32(cd)))
		*(*int64)(unsafe.Add(a, uint32(a0))) = as2
		as3 = *(*int64)(unsafe.Add(a, uint32(cd)+8))
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = as3
		Rj = Fn2655(m, a0+16, a0)
		a = m.M
		fl = Rj
		goto aJ
	}
o3:
	if nL != nK {
		fl = 0
		goto aJ
	}
	aNQ = *(*float64)(unsafe.Add(a, uint32(dA)))
	aNR = *(*float64)(unsafe.Add(a, uint32(cd)))
	fl = base.B2i32(base.I32_trunc_sat_f64_u(aNQ) == base.I32_trunc_sat_f64_u(aNR))
	goto aJ
hA:
	Is = float64(0)
	goto hB
hD:
	aty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aty
	atz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = atz
	nW = b + 20208
	aN4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_eq(aN4, float64(0)) != 0 {
		dF = nW
		goto aN
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Rv == 0 {
		goto gt
	}
	yU = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1637]))) = yU
	yV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1638]))) = yV
	atA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = atA
	atB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = atB
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = yU
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = yV
	Fn1266(m, b+22352, b+1744, b+1728, -1554927784)
	a = m.M
	Rw = m.ExcPending
	if Rw != 0 {
		goto a
	}
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = yW
	atC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = atC
	if yW == 1 {
		nX = b + 19984
		goto o4
	}
	atD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = atD
	atE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = atE
	Fn1125(m, b+22336, b+1712)
	a = m.M
	Rx = m.ExcPending
	if Rx != 0 {
		goto a
	}
	nX = b + 22336
o4:
	cX = *(*float64)(unsafe.Add(a, uint32(nX)))
	if base.F64_lt(base.F64_abs(cX), float64(9.223372036854776e+18)) == 0 {
		goto o5
	}
	nZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
o6:
	yX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1639]))) = yX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1640]))) = base.F64_convert_i32_s(nZ | 8192)
	atF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = atF
	atG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = atG
	atH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1640])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = atH
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = yX
	Fn1576(m, b+22352, b+1696, 32888, b+1680, 1400120, 1)
	a = m.M
	Ry = m.ExcPending
	if Ry != 0 {
		goto a
	}
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = yY
	dF = nW
	goto aN
hC:
	nM = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	nN = base.I32_wrap_i64(yG)
	if nN&-129 != 67 {
		goto o7
	}
	if nM&-129 == 67 {
		as7 = *(*int64)(unsafe.Add(a, uint32(dB)+8))
		*(*int64)(unsafe.Add(a, uint32(a1)+24)) = as7
		as8 = *(*int64)(unsafe.Add(a, uint32(dB)))
		*(*int64)(unsafe.Add(a, uint32(a1)+16)) = as8
		as9 = *(*int64)(unsafe.Add(a, uint32(ce)))
		*(*int64)(unsafe.Add(a, uint32(a1))) = as9
		ata = *(*int64)(unsafe.Add(a, uint32(ce)+8))
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = ata
		Rl = Fn2655(m, a1+16, a1)
		a = m.M
		fm = Rl
		goto aK
	}
o7:
	if nN != nM {
		fm = 0
		goto aK
	}
	aNU = *(*float64)(unsafe.Add(a, uint32(dB)))
	aNV = *(*float64)(unsafe.Add(a, uint32(ce)))
	fm = base.B2i32(base.I32_trunc_sat_f64_u(aNU) == base.I32_trunc_sat_f64_u(aNV))
	goto aK
hE:
	nO = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	nP = base.I32_wrap_i64(yL)
	if nP&-129 != 67 {
		goto o8
	}
	if nO&-129 == 67 {
		ate = *(*int64)(unsafe.Add(a, uint32(dC)+8))
		*(*int64)(unsafe.Add(a, uint32(a2)+24)) = ate
		atf = *(*int64)(unsafe.Add(a, uint32(dC)))
		*(*int64)(unsafe.Add(a, uint32(a2)+16)) = atf
		atg = *(*int64)(unsafe.Add(a, uint32(cf)))
		*(*int64)(unsafe.Add(a, uint32(a2))) = atg
		ath = *(*int64)(unsafe.Add(a, uint32(cf)+8))
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = ath
		Ro = Fn2655(m, a2+16, a2)
		a = m.M
		fn = Ro
		goto aL
	}
o8:
	if nP != nO {
		fn = 0
		goto aL
	}
	aNY = *(*float64)(unsafe.Add(a, uint32(dC)))
	aNZ = *(*float64)(unsafe.Add(a, uint32(cf)))
	fn = base.B2i32(base.I32_trunc_sat_f64_u(aNY) == base.I32_trunc_sat_f64_u(aNZ))
	goto aL
hF:
	It = float64(0)
	goto hG
hH:
	nQ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	nR = base.I32_wrap_i64(yN)
	if nR&-129 != 67 {
		goto o9
	}
	if nQ&-129 == 67 {
		atm = *(*int64)(unsafe.Add(a, uint32(dD)+8))
		*(*int64)(unsafe.Add(a, uint32(a3)+24)) = atm
		atn = *(*int64)(unsafe.Add(a, uint32(dD)))
		*(*int64)(unsafe.Add(a, uint32(a3)+16)) = atn
		ato = *(*int64)(unsafe.Add(a, uint32(cg)))
		*(*int64)(unsafe.Add(a, uint32(a3))) = ato
		atp = *(*int64)(unsafe.Add(a, uint32(cg)+8))
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = atp
		Rq = Fn2655(m, a3+16, a3)
		a = m.M
		dE = Rq
		goto aM
	}
o9:
	if nR != nQ {
		dE = 0
		goto aM
	}
	aN2 = *(*float64)(unsafe.Add(a, uint32(dD)))
	aN3 = *(*float64)(unsafe.Add(a, uint32(cg)))
	dE = base.B2i32(base.I32_trunc_sat_f64_u(aN2) == base.I32_trunc_sat_f64_u(aN3))
	goto aM
hI:
	Iu = float64(0)
	goto hJ
hL:
	if 9218868437227405311 < base.I64_reinterpret_f64(cW)&9223372036854775807 {
		nU = 0
		goto pa
	}
	Iv = float64(4.294967296e+09)
	jn = base.F64_copysign(base.F64_sub(cW, base.F64_mul(base.F64_trunc(base.F64_mul(cW, float64(2.3283064365386963e-10))), Iv)), cW)
	if base.F64_lt(jn, float64(0)) != 0 {
		goto pb
	}
	Iw = jn
pc:
	nU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Iw))
pa:
	nV = nU
	goto hM
pb:
	Iw = base.F64_add(jn, Iv)
	goto pc
o5:
	if 9218868437227405311 < base.I64_reinterpret_f64(cX)&9223372036854775807 {
		nY = 0
		goto pd
	}
	Ix = float64(4.294967296e+09)
	jo = base.F64_copysign(base.F64_sub(cX, base.F64_mul(base.F64_trunc(base.F64_mul(cX, float64(2.3283064365386963e-10))), Ix)), cX)
	if base.F64_lt(jo, float64(0)) != 0 {
		goto pe
	}
	Iy = jo
pf:
	nY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Iy))
pd:
	nZ = nY
	goto o6
pe:
	Iy = base.F64_add(jo, Ix)
	goto pf
hN:
	auk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = auk
	aul = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aul
	Fn538(m, b+22352, b+1504)
	a = m.M
	RM = m.ExcPending
	if RM != 0 {
		goto a
	}
	aum = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aum
	aun = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aun
	goto hY
hP:
	if 9218868437227405311 < base.I64_reinterpret_f64(cY)&9223372036854775807 {
		n1 = 0
		goto pg
	}
	Iz = float64(4.294967296e+09)
	jp = base.F64_copysign(base.F64_sub(cY, base.F64_mul(base.F64_trunc(base.F64_mul(cY, float64(2.3283064365386963e-10))), Iz)), cY)
	if base.F64_lt(jp, float64(0)) != 0 {
		goto ph
	}
	IA = jp
pi:
	n1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(IA))
pg:
	n2 = n1
	goto hQ
ph:
	IA = base.F64_add(jp, Iz)
	goto pi
hS:
	atR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = atR
	atS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = atS
	Fn2673(m, b+22352, b+1472, 32888, 1400192)
	a = m.M
	RC = m.ExcPending
	if RC != 0 {
		goto a
	}
	atT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = atT
	atU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = atU
	goto hT
hV:
	if 9218868437227405311 < base.I64_reinterpret_f64(cZ)&9223372036854775807 {
		n5 = 0
		goto pj
	}
	IB = float64(4.294967296e+09)
	jq = base.F64_copysign(base.F64_sub(cZ, base.F64_mul(base.F64_trunc(base.F64_mul(cZ, float64(2.3283064365386963e-10))), IB)), cZ)
	if base.F64_lt(jq, float64(0)) != 0 {
		goto pk
	}
	IC = jq
pl:
	n5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(IC))
pj:
	n6 = n5
	goto hW
pk:
	IC = base.F64_add(jq, IB)
	goto pl
cP:
	at1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = at1
	at2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = at2
	Fn538(m, b+22352, b+1408)
	a = m.M
	RF = m.ExcPending
	if RF != 0 {
		goto a
	}
	at3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = at3
	at4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = at4
	Fn2673(m, b+22352, b+1392, 87888, 1400264)
	a = m.M
	RG = m.ExcPending
	if RG != 0 {
		goto a
	}
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = y0
	at5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = at5
	if y0 == 1 {
		n7 = b + 20160
		goto pm
	}
	at6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at6
	at7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = at7
	Fn1125(m, b+22352, b+1376)
	a = m.M
	RH = m.ExcPending
	if RH != 0 {
		goto a
	}
	n7 = b + 22352
pm:
	c0 = *(*float64)(unsafe.Add(a, uint32(n7)))
	if base.F64_lt(base.F64_abs(c0), float64(9.223372036854776e+18)) == 0 {
		goto pn
	}
	n9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
po:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	oa = n9 & 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(oa)
	if oa == 0 {
		goto pp
	}
	RI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if RI == 0 {
		goto gs
	}
	y1 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1641]))) = y1
	y2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1642]))) = y2
	at8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = at8
	at9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = at9
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = y1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = y2
	Fn1266(m, b+22352, b+1360, b+1344, -1554927784)
	a = m.M
	RJ = m.ExcPending
	if RJ != 0 {
		goto a
	}
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = y3
	aua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aua
	if y3 == 1 {
		ob = b + 19984
		goto pq
	}
	aub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aub
	auc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = auc
	Fn1125(m, b+22336, b+1328)
	a = m.M
	RK = m.ExcPending
	if RK != 0 {
		goto a
	}
	ob = b + 22336
pq:
	c1 = *(*float64)(unsafe.Add(a, uint32(ob)))
	if base.F64_lt(base.F64_abs(c1), float64(9.223372036854776e+18)) == 0 {
		goto pr
	}
	od = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
ps:
	y4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1643]))) = y4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1644]))) = base.F64_convert_i32_s(od | 8192)
	aud = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aud
	aue = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aue
	auf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1644])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = auf
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = y4
	Fn1576(m, b+22352, b+1312, 32888, b+1296, 1400336, 1)
	a = m.M
	RL = m.ExcPending
	if RL != 0 {
		goto a
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = y6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = y5
pp:
	aug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aug
	auh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = auh
	goto aO
hX:
	if ic == 0 {
		goto aO
	}
	atZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = atZ
	at0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = at0
	RE = Fn2548(m, b+1424)
	a = m.M
	if RE == 0 {
		goto aO
	}
	goto cP
pn:
	if 9218868437227405311 < base.I64_reinterpret_f64(c0)&9223372036854775807 {
		n8 = 0
		goto pt
	}
	IF = float64(4.294967296e+09)
	jr = base.F64_copysign(base.F64_sub(c0, base.F64_mul(base.F64_trunc(base.F64_mul(c0, float64(2.3283064365386963e-10))), IF)), c0)
	if base.F64_lt(jr, float64(0)) != 0 {
		goto pu
	}
	IG = jr
pv:
	n8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(IG))
pt:
	n9 = n8
	goto po
pu:
	IG = base.F64_add(jr, IF)
	goto pv
pr:
	if 9218868437227405311 < base.I64_reinterpret_f64(c1)&9223372036854775807 {
		oc = 0
		goto pw
	}
	IH = float64(4.294967296e+09)
	js = base.F64_copysign(base.F64_sub(c1, base.F64_mul(base.F64_trunc(base.F64_mul(c1, float64(2.3283064365386963e-10))), IH)), c1)
	if base.F64_lt(js, float64(0)) != 0 {
		goto px
	}
	II = js
py:
	oc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(II))
pw:
	od = oc
	goto ps
px:
	II = base.F64_add(js, IH)
	goto py
hZ:
	oe = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	of = base.I32_wrap_i64(zb)
	if of&-129 != 67 {
		goto pz
	}
	if oe&-129 == 67 {
		aut = *(*int64)(unsafe.Add(a, uint32(dG)+8))
		*(*int64)(unsafe.Add(a, uint32(a4)+24)) = aut
		auu = *(*int64)(unsafe.Add(a, uint32(dG)))
		*(*int64)(unsafe.Add(a, uint32(a4)+16)) = auu
		auv = *(*int64)(unsafe.Add(a, uint32(ch)))
		*(*int64)(unsafe.Add(a, uint32(a4))) = auv
		auw = *(*int64)(unsafe.Add(a, uint32(ch)+8))
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = auw
		RP = Fn2655(m, a4+16, a4)
		a = m.M
		dH = RP
		goto aP
	}
pz:
	if of != oe {
		dH = 0
		goto aP
	}
	aN8 = *(*float64)(unsafe.Add(a, uint32(dG)))
	aN9 = *(*float64)(unsafe.Add(a, uint32(ch)))
	dH = base.B2i32(base.I32_trunc_sat_f64_u(aN8) == base.I32_trunc_sat_f64_u(aN9))
	goto aP
h0:
	IJ = float64(0)
	goto h1
h3:
	og = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	oh = base.I32_wrap_i64(ze)
	if oh&-129 != 67 {
		goto pA
	}
	if og&-129 == 67 {
		auI = *(*int64)(unsafe.Add(a, uint32(dI)+8))
		*(*int64)(unsafe.Add(a, uint32(a5)+24)) = auI
		auJ = *(*int64)(unsafe.Add(a, uint32(dI)))
		*(*int64)(unsafe.Add(a, uint32(a5)+16)) = auJ
		auK = *(*int64)(unsafe.Add(a, uint32(ci)))
		*(*int64)(unsafe.Add(a, uint32(a5))) = auK
		auL = *(*int64)(unsafe.Add(a, uint32(ci)+8))
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = auL
		RT = Fn2655(m, a5+16, a5)
		a = m.M
		dJ = RT
		goto aQ
	}
pA:
	if oh != og {
		dJ = 0
		goto aQ
	}
	aOc = *(*float64)(unsafe.Add(a, uint32(dI)))
	aOd = *(*float64)(unsafe.Add(a, uint32(ci)))
	dJ = base.B2i32(base.I32_trunc_sat_f64_u(aOc) == base.I32_trunc_sat_f64_u(aOd))
	goto aQ
h4:
	IK = float64(0)
	goto h5
h7:
	oi = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	oj = base.I32_wrap_i64(zj)
	if oj&-129 != 67 {
		goto pB
	}
	if oi&-129 == 67 {
		auP = *(*int64)(unsafe.Add(a, uint32(dK)+8))
		*(*int64)(unsafe.Add(a, uint32(a6)+24)) = auP
		auQ = *(*int64)(unsafe.Add(a, uint32(dK)))
		*(*int64)(unsafe.Add(a, uint32(a6)+16)) = auQ
		auR = *(*int64)(unsafe.Add(a, uint32(cj)))
		*(*int64)(unsafe.Add(a, uint32(a6))) = auR
		auS = *(*int64)(unsafe.Add(a, uint32(cj)+8))
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = auS
		RW = Fn2655(m, a6+16, a6)
		a = m.M
		fo = RW
		goto aR
	}
pB:
	if oj != oi {
		fo = 0
		goto aR
	}
	aOg = *(*float64)(unsafe.Add(a, uint32(dK)))
	aOh = *(*float64)(unsafe.Add(a, uint32(cj)))
	fo = base.B2i32(base.I32_trunc_sat_f64_u(aOg) == base.I32_trunc_sat_f64_u(aOh))
	goto aR
h8:
	IL = float64(0)
	goto h9
cQ:
	auW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = auW
	auX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = auX
	Fn2673(m, b+22352, b+1088, 87816, 1400624)
	a = m.M
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = zl
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = zl
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = zk
	Fn2673(m, b+22352, b+1072, 99432, 1400696)
	a = m.M
	RZ = m.ExcPending
	if RZ != 0 {
		goto a
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = zn
	zo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1645]))) = zo
	zp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1646]))) = zp
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = zo
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = zp
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = zn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = zm
	dL = b + 1056
	ck = b + 1040
	R0 = m.G0
	a7 = R0 - 32
	m.G0 = a7
	zq = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	if zq != 1 {
		goto pC
	}
	auY = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	aOi = *(*float64)(unsafe.Add(a, uint32(dL)))
	aOj = *(*float64)(unsafe.Add(a, uint32(ck)))
	fp = base.B2i32(auY == 1) & base.F64_eq(aOi, aOj)
b6:
	m.G0 = a7 + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	if fp != 0 {
		goto pD
	}
	IO = float64(1)
pE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = IO
	goto aS
ia:
	if ig == 0 {
		goto aS
	}
	auU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = auU
	auV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = auV
	RX = Fn2548(m, b+1104)
	a = m.M
	if RX == 0 {
		goto aS
	}
	goto cQ
pC:
	ok = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	ol = base.I32_wrap_i64(zq)
	if ol&-129 != 67 {
		goto pF
	}
	if ok&-129 == 67 {
		auZ = *(*int64)(unsafe.Add(a, uint32(dL)+8))
		*(*int64)(unsafe.Add(a, uint32(a7)+24)) = auZ
		au0 = *(*int64)(unsafe.Add(a, uint32(dL)))
		*(*int64)(unsafe.Add(a, uint32(a7)+16)) = au0
		au1 = *(*int64)(unsafe.Add(a, uint32(ck)))
		*(*int64)(unsafe.Add(a, uint32(a7))) = au1
		au2 = *(*int64)(unsafe.Add(a, uint32(ck)+8))
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = au2
		R1 = Fn2655(m, a7+16, a7)
		a = m.M
		fp = R1
		goto b6
	}
pF:
	if ol != ok {
		fp = 0
		goto b6
	}
	aOk = *(*float64)(unsafe.Add(a, uint32(dL)))
	aOl = *(*float64)(unsafe.Add(a, uint32(ck)))
	fp = base.B2i32(base.I32_trunc_sat_f64_u(aOk) == base.I32_trunc_sat_f64_u(aOl))
	goto b6
pD:
	IO = float64(0)
	goto pE
cR:
	au6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = au6
	au7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = au7
	Fn2673(m, b+22352, b+1008, 87816, 1400768)
	a = m.M
	R3 = m.ExcPending
	if R3 != 0 {
		goto a
	}
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = zr
	Fn2673(m, b+22352, b+992, 99432, 1400840)
	a = m.M
	R4 = m.ExcPending
	if R4 != 0 {
		goto a
	}
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zu
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = zu
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = zt
	Fn2673(m, b+20016, b+976, 99448, 1400912)
	a = m.M
	R5 = m.ExcPending
	if R5 != 0 {
		goto a
	}
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = zw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = zw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = zv
	goto aT
ib:
	if ih == 0 {
		goto aT
	}
	au4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au4
	au5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au5
	R2 = Fn2548(m, b+1024)
	a = m.M
	if R2 == 0 {
		goto aT
	}
	goto cR
ic:
	om = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	on = base.I32_wrap_i64(zB)
	if on&-129 != 67 {
		goto pG
	}
	if om&-129 == 67 {
		avb = *(*int64)(unsafe.Add(a, uint32(dM)+8))
		*(*int64)(unsafe.Add(a, uint32(a8)+24)) = avb
		avc = *(*int64)(unsafe.Add(a, uint32(dM)))
		*(*int64)(unsafe.Add(a, uint32(a8)+16)) = avc
		avd = *(*int64)(unsafe.Add(a, uint32(cl)))
		*(*int64)(unsafe.Add(a, uint32(a8))) = avd
		ave = *(*int64)(unsafe.Add(a, uint32(cl)+8))
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ave
		R8 = Fn2655(m, a8+16, a8)
		a = m.M
		dN = R8
		goto aU
	}
pG:
	if on != om {
		dN = 0
		goto aU
	}
	aOo = *(*float64)(unsafe.Add(a, uint32(dM)))
	aOp = *(*float64)(unsafe.Add(a, uint32(cl)))
	dN = base.B2i32(base.I32_trunc_sat_f64_u(aOo) == base.I32_trunc_sat_f64_u(aOp))
	goto aU
id:
	IR = float64(0)
	goto ie
ih:
	oo = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	op = base.I32_wrap_i64(zG)
	if op&-129 != 67 {
		goto pH
	}
	if oo&-129 == 67 {
		avk = *(*int64)(unsafe.Add(a, uint32(dO)+8))
		*(*int64)(unsafe.Add(a, uint32(a9)+24)) = avk
		avl = *(*int64)(unsafe.Add(a, uint32(dO)))
		*(*int64)(unsafe.Add(a, uint32(a9)+16)) = avl
		avm = *(*int64)(unsafe.Add(a, uint32(cm)))
		*(*int64)(unsafe.Add(a, uint32(a9))) = avm
		avn = *(*int64)(unsafe.Add(a, uint32(cm)+8))
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = avn
		Sc = Fn2655(m, a9+16, a9)
		a = m.M
		fq = Sc
		goto aV
	}
pH:
	if op != oo {
		fq = 0
		goto aV
	}
	aOs = *(*float64)(unsafe.Add(a, uint32(dO)))
	aOt = *(*float64)(unsafe.Add(a, uint32(cm)))
	fq = base.B2i32(base.I32_trunc_sat_f64_u(aOs) == base.I32_trunc_sat_f64_u(aOt))
	goto aV
ii:
	IS = float64(0)
	goto ij
cS:
	avr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = avr
	avs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = avs
	Fn2673(m, b+22352, b+832, 87816, 1401200)
	a = m.M
	Se = m.ExcPending
	if Se != 0 {
		goto a
	}
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = zI
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = zI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = zH
	Fn2673(m, b+22352, b+816, 99432, 1401272)
	a = m.M
	Sf = m.ExcPending
	if Sf != 0 {
		goto a
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = zJ
	Fn2673(m, b+22352, b+800, 99448, 1401344)
	a = m.M
	Sg = m.ExcPending
	if Sg != 0 {
		goto a
	}
	aOu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aOu
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = zL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = zL
	avt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = avt
	goto aW
ik:
	if ii == 0 {
		goto aW
	}
	avp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = avp
	avq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = avq
	Sd = Fn2548(m, b+848)
	a = m.M
	if Sd == 0 {
		goto aW
	}
	goto cS
il:
	oq = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	or = base.I32_wrap_i64(zM)
	if or&-129 != 67 {
		goto pI
	}
	if oq&-129 == 67 {
		avz = *(*int64)(unsafe.Add(a, uint32(dP)+8))
		*(*int64)(unsafe.Add(a, uint32(ba)+24)) = avz
		avA = *(*int64)(unsafe.Add(a, uint32(dP)))
		*(*int64)(unsafe.Add(a, uint32(ba)+16)) = avA
		avB = *(*int64)(unsafe.Add(a, uint32(cn)))
		*(*int64)(unsafe.Add(a, uint32(ba))) = avB
		avC = *(*int64)(unsafe.Add(a, uint32(cn)+8))
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = avC
		Si = Fn2655(m, ba+16, ba)
		a = m.M
		dQ = Si
		goto aX
	}
pI:
	if or != oq {
		dQ = 0
		goto aX
	}
	aOx = *(*float64)(unsafe.Add(a, uint32(dP)))
	aOy = *(*float64)(unsafe.Add(a, uint32(cn)))
	dQ = base.B2i32(base.I32_trunc_sat_f64_u(aOx) == base.I32_trunc_sat_f64_u(aOy))
	goto aX
im:
	IV = float64(0)
	goto in
iq:
	if 9218868437227405311 < base.I64_reinterpret_f64(c2)&9223372036854775807 {
		ot = 0
		goto pJ
	}
	IW = float64(4.294967296e+09)
	jt = base.F64_copysign(base.F64_sub(c2, base.F64_mul(base.F64_trunc(base.F64_mul(c2, float64(2.3283064365386963e-10))), IW)), c2)
	if base.F64_lt(jt, float64(0)) != 0 {
		goto pK
	}
	IX = jt
pL:
	ot = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(IX))
pJ:
	ou = ot
	goto ir
pK:
	IX = base.F64_add(jt, IW)
	goto pL
is:
	ov = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ow = base.I32_wrap_i64(zU)
	if ow&-129 != 67 {
		goto pM
	}
	if ov&-129 == 67 {
		avO = *(*int64)(unsafe.Add(a, uint32(dR)+8))
		*(*int64)(unsafe.Add(a, uint32(bb)+24)) = avO
		avP = *(*int64)(unsafe.Add(a, uint32(dR)))
		*(*int64)(unsafe.Add(a, uint32(bb)+16)) = avP
		avQ = *(*int64)(unsafe.Add(a, uint32(co)))
		*(*int64)(unsafe.Add(a, uint32(bb))) = avQ
		avR = *(*int64)(unsafe.Add(a, uint32(co)+8))
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = avR
		So = Fn2655(m, bb+16, bb)
		a = m.M
		dS = So
		goto aY
	}
pM:
	if ow != ov {
		dS = 0
		goto aY
	}
	aOB = *(*float64)(unsafe.Add(a, uint32(dR)))
	aOC = *(*float64)(unsafe.Add(a, uint32(co)))
	dS = base.B2i32(base.I32_trunc_sat_f64_u(aOB) == base.I32_trunc_sat_f64_u(aOC))
	goto aY
it:
	IY = float64(0)
	goto iu
ho:
	oy = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	oz = base.I32_wrap_i64(zW)
	if oz&-129 != 67 {
		goto pN
	}
	if oy&-129 == 67 {
		avW = *(*int64)(unsafe.Add(a, uint32(dT)+8))
		*(*int64)(unsafe.Add(a, uint32(bc)+24)) = avW
		avX = *(*int64)(unsafe.Add(a, uint32(dT)))
		*(*int64)(unsafe.Add(a, uint32(bc)+16)) = avX
		avY = *(*int64)(unsafe.Add(a, uint32(cp)))
		*(*int64)(unsafe.Add(a, uint32(bc))) = avY
		avZ = *(*int64)(unsafe.Add(a, uint32(cp)+8))
		*(*int64)(unsafe.Add(a, uint32(bc)+8)) = avZ
		Ss = Fn2655(m, bc+16, bc)
		a = m.M
		dU = Ss
		goto aH
	}
pN:
	if oz != oy {
		dU = 0
		goto aH
	}
	aOG = *(*float64)(unsafe.Add(a, uint32(dT)))
	aOH = *(*float64)(unsafe.Add(a, uint32(cp)))
	dU = base.B2i32(base.I32_trunc_sat_f64_u(aOG) == base.I32_trunc_sat_f64_u(aOH))
	goto aH
hp:
	IZ = float64(0)
	goto hq
hs:
	oA = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	oB = base.I32_wrap_i64(z3)
	if oB&-129 != 67 {
		goto pO
	}
	if oA&-129 == 67 {
		av7 = *(*int64)(unsafe.Add(a, uint32(dV)+8))
		*(*int64)(unsafe.Add(a, uint32(bd)+24)) = av7
		av8 = *(*int64)(unsafe.Add(a, uint32(dV)))
		*(*int64)(unsafe.Add(a, uint32(bd)+16)) = av8
		av9 = *(*int64)(unsafe.Add(a, uint32(cq)))
		*(*int64)(unsafe.Add(a, uint32(bd))) = av9
		awa = *(*int64)(unsafe.Add(a, uint32(cq)+8))
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = awa
		Sy = Fn2655(m, bd+16, bd)
		a = m.M
		dW = Sy
		goto aI
	}
pO:
	if oB != oA {
		dW = 0
		goto aI
	}
	aOK = *(*float64)(unsafe.Add(a, uint32(dV)))
	aOL = *(*float64)(unsafe.Add(a, uint32(cq)))
	dW = base.B2i32(base.I32_trunc_sat_f64_u(aOK) == base.I32_trunc_sat_f64_u(aOL))
	goto aI
ht:
	I0 = float64(0)
	goto hu
hx:
	if 9218868437227405311 < base.I64_reinterpret_f64(c3)&9223372036854775807 {
		oD = 0
		goto pP
	}
	I1 = float64(4.294967296e+09)
	ju = base.F64_copysign(base.F64_sub(c3, base.F64_mul(base.F64_trunc(base.F64_mul(c3, float64(2.3283064365386963e-10))), I1)), c3)
	if base.F64_lt(ju, float64(0)) != 0 {
		goto pQ
	}
	I2 = ju
pR:
	oD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I2))
pP:
	oE = oD
	goto hy
pQ:
	I2 = base.F64_add(ju, I1)
	goto pR
hm:
	if 9218868437227405311 < base.I64_reinterpret_f64(c4)&9223372036854775807 {
		oH = 0
		goto pS
	}
	I3 = float64(4.294967296e+09)
	jv = base.F64_copysign(base.F64_sub(c4, base.F64_mul(base.F64_trunc(base.F64_mul(c4, float64(2.3283064365386963e-10))), I3)), c4)
	if base.F64_lt(jv, float64(0)) != 0 {
		goto pT
	}
	I4 = jv
pU:
	oH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I4))
pS:
	oI = oH
	goto hn
pT:
	I4 = base.F64_add(jv, I3)
	goto pU
g9:
	SS = Fn2564(m, oL, oJ)
	a = m.M
	dX = SS
	goto ha
aG:
	gq = Af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto cO
hb:
	if base.F64_ge(r, float64(0)) == 0 {
		goto pV
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto aG
	}
pV:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto dr
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto dr
	}
	oO = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
pW:
	gq = base.I64_extend_i32_u(oO) | -2212217395085312
	goto cO
hc:
	Ai = 9221120237041090560
	goto hd
dr:
	ST = 0
	oM = Fn2542(m, ST, 4)
	a = m.M
	SU = *(*int32)(unsafe.Add(a, _consts[155]))
	gN = oM + SU
	Aj = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(gN)+8)) = Aj
	*(*int32)(unsafe.Add(a, uint32(gN))) = base.F64_lt(r, float64(0))
	if uint64(Aj) < 4294967296 {
		goto pX
	}
	oN = 2
pY:
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = oN
	oO = oM
	goto pW
pX:
	oN = 1
	goto pY
he:
	Ak = -2243003720663040
	goto hf
g0:
	S4 = Fn2564(m, oS, oQ)
	a = m.M
	dY = S4
	goto g1
aF:
	gr = As<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto cN
g2:
	if base.F64_ge(s, float64(0)) == 0 {
		goto pZ
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto aF
	}
pZ:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ds
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ds
	}
	oV = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
p0:
	gr = base.I64_extend_i32_u(oV) | -2212217395085312
	goto cN
g3:
	Av = 9221120237041090560
	goto g4
ds:
	S5 = 0
	oT = Fn2542(m, S5, 4)
	a = m.M
	S6 = *(*int32)(unsafe.Add(a, _consts[155]))
	gP = oT + S6
	Aw = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = Aw
	*(*int32)(unsafe.Add(a, uint32(gP))) = base.F64_lt(s, float64(0))
	if uint64(Aw) < 4294967296 {
		goto p1
	}
	oU = 2
p2:
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = oU
	oV = oT
	goto p0
p1:
	oU = 1
	goto p2
g5:
	Ax = -2243003720663040
	goto g6
gO:
	Tj = Fn2564(m, oZ, oX)
	a = m.M
	dZ = Tj
	goto gP
aE:
	gs = AF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto cM
gQ:
	if base.F64_ge(t, float64(0)) == 0 {
		goto p3
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto aE
	}
p3:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto dt
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto dt
	}
	o2 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
p4:
	gs = base.I64_extend_i32_u(o2) | -2212217395085312
	goto cM
gR:
	AI = 9221120237041090560
	goto gS
dt:
	Tk = 0
	o0 = Fn2542(m, Tk, 4)
	a = m.M
	Tl = *(*int32)(unsafe.Add(a, _consts[155]))
	gR = o0 + Tl
	AJ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(gR)+8)) = AJ
	*(*int32)(unsafe.Add(a, uint32(gR))) = base.F64_lt(t, float64(0))
	if uint64(AJ) < 4294967296 {
		goto p5
	}
	o1 = 2
p6:
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = o1
	o2 = o0
	goto p4
p5:
	o1 = 1
	goto p6
gT:
	AK = -2243003720663040
	goto gU
gm:
	TU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if TU == 0 {
		goto gc
	}
	awY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = awY
	awZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = awZ
	aw0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aw0
	aw1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aw1
	Fn1576(m, b+22352, b+2736, 87720, b+2720, 1398824, 1)
	a = m.M
	TV = m.ExcPending
	if TV != 0 {
		goto a
	}
	aw2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aw2
	aw3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aw3
	goto gn
gl:
	o4 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	o5 = base.I32_wrap_i64(AU)
	if o5&-129 != 67 {
		goto p7
	}
	if o4&-129 == 67 {
		awO = *(*int64)(unsafe.Add(a, uint32(d0)+8))
		*(*int64)(unsafe.Add(a, uint32(be)+24)) = awO
		awP = *(*int64)(unsafe.Add(a, uint32(d0)))
		*(*int64)(unsafe.Add(a, uint32(be)+16)) = awP
		awQ = *(*int64)(unsafe.Add(a, uint32(cr)))
		*(*int64)(unsafe.Add(a, uint32(be))) = awQ
		awR = *(*int64)(unsafe.Add(a, uint32(cr)+8))
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = awR
		TR = Fn2655(m, be+16, be)
		a = m.M
		fx = TR
		goto aD
	}
p7:
	if o5 != o4 {
		fx = 0
		goto aD
	}
	aOP = *(*float64)(unsafe.Add(a, uint32(d0)))
	aOQ = *(*float64)(unsafe.Add(a, uint32(cr)))
	fx = base.B2i32(base.I32_trunc_sat_f64_u(aOP) == base.I32_trunc_sat_f64_u(aOQ))
	goto aD
gf:
	ayf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ayf
	ayg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ayg
	Fn538(m, b+22352, b+2592)
	a = m.M
	Uo = m.ExcPending
	if Uo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ge:
	o6 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	o7 = base.I32_wrap_i64(A1)
	if o7&-129 != 67 {
		goto p8
	}
	if o6&-129 == 67 {
		axd = *(*int64)(unsafe.Add(a, uint32(d1)+8))
		*(*int64)(unsafe.Add(a, uint32(bf)+24)) = axd
		axe = *(*int64)(unsafe.Add(a, uint32(d1)))
		*(*int64)(unsafe.Add(a, uint32(bf)+16)) = axe
		axf = *(*int64)(unsafe.Add(a, uint32(cs)))
		*(*int64)(unsafe.Add(a, uint32(bf))) = axf
		axg = *(*int64)(unsafe.Add(a, uint32(cs)+8))
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = axg
		T0 = Fn2655(m, bf+16, bf)
		a = m.M
		fy = T0
		goto az
	}
p8:
	if o7 != o6 {
		fy = 0
		goto az
	}
	aOT = *(*float64)(unsafe.Add(a, uint32(d1)))
	aOU = *(*float64)(unsafe.Add(a, uint32(cs)))
	fy = base.B2i32(base.I32_trunc_sat_f64_u(aOT) == base.I32_trunc_sat_f64_u(aOU))
	goto az
gg:
	o8 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	o9 = base.I32_wrap_i64(A4)
	if o9&-129 != 67 {
		goto p9
	}
	if o8&-129 == 67 {
		axm = *(*int64)(unsafe.Add(a, uint32(d2)+8))
		*(*int64)(unsafe.Add(a, uint32(bg)+24)) = axm
		axn = *(*int64)(unsafe.Add(a, uint32(d2)))
		*(*int64)(unsafe.Add(a, uint32(bg)+16)) = axn
		axo = *(*int64)(unsafe.Add(a, uint32(ct)))
		*(*int64)(unsafe.Add(a, uint32(bg))) = axo
		axp = *(*int64)(unsafe.Add(a, uint32(ct)+8))
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = axp
		T3 = Fn2655(m, bg+16, bg)
		a = m.M
		fz = T3
		goto aA
	}
p9:
	if o9 != o8 {
		fz = 0
		goto aA
	}
	aOX = *(*float64)(unsafe.Add(a, uint32(d2)))
	aOY = *(*float64)(unsafe.Add(a, uint32(ct)))
	fz = base.B2i32(base.I32_trunc_sat_f64_u(aOX) == base.I32_trunc_sat_f64_u(aOY))
	goto aA
qa:
	jw = I5
	goto cK
gj:
	axx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = axx
	axy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = axy
	Fn2673(m, b+22352, b+2480, 87688, 1399184)
	a = m.M
	T7 = m.ExcPending
	if T7 != 0 {
		goto a
	}
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Bb
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Ba
	*(*int64)(unsafe.Add(a, uint32(l4))) = Bb
	Bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = Bc
	Bd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = Bd
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Bd
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Bc
	axz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = axz
	axA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = axA
	d4 = b + 2464
	cv = b + 2448
	T8 = m.G0
	bi = T8 - 32
	m.G0 = bi
	Be = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	if Be != 1 {
		goto qb
	}
	axB = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	aO3 = *(*float64)(unsafe.Add(a, uint32(d4)))
	aO4 = *(*float64)(unsafe.Add(a, uint32(cv)))
	fB = base.B2i32(axB == 1) & base.F64_eq(aO3, aO4)
b7:
	m.G0 = bi + 32
	if fB == 0 {
		goto gh
	}
	goto qa
gi:
	pa = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	pb = base.I32_wrap_i64(A9)
	if pb&-129 != 67 {
		goto qc
	}
	if pa&-129 == 67 {
		axt = *(*int64)(unsafe.Add(a, uint32(d3)+8))
		*(*int64)(unsafe.Add(a, uint32(bh)+24)) = axt
		axu = *(*int64)(unsafe.Add(a, uint32(d3)))
		*(*int64)(unsafe.Add(a, uint32(bh)+16)) = axu
		axv = *(*int64)(unsafe.Add(a, uint32(cu)))
		*(*int64)(unsafe.Add(a, uint32(bh))) = axv
		axw = *(*int64)(unsafe.Add(a, uint32(cu)+8))
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = axw
		T6 = Fn2655(m, bh+16, bh)
		a = m.M
		fA = T6
		goto aB
	}
qc:
	if pb != pa {
		fA = 0
		goto aB
	}
	aO1 = *(*float64)(unsafe.Add(a, uint32(d3)))
	aO2 = *(*float64)(unsafe.Add(a, uint32(cu)))
	fA = base.B2i32(base.I32_trunc_sat_f64_u(aO1) == base.I32_trunc_sat_f64_u(aO2))
	goto aB
qb:
	pc = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	pd = base.I32_wrap_i64(Be)
	if pd&-129 != 67 {
		goto qd
	}
	if pc&-129 == 67 {
		axC = *(*int64)(unsafe.Add(a, uint32(d4)+8))
		*(*int64)(unsafe.Add(a, uint32(bi)+24)) = axC
		axD = *(*int64)(unsafe.Add(a, uint32(d4)))
		*(*int64)(unsafe.Add(a, uint32(bi)+16)) = axD
		axE = *(*int64)(unsafe.Add(a, uint32(cv)))
		*(*int64)(unsafe.Add(a, uint32(bi))) = axE
		axF = *(*int64)(unsafe.Add(a, uint32(cv)+8))
		*(*int64)(unsafe.Add(a, uint32(bi)+8)) = axF
		T9 = Fn2655(m, bi+16, bi)
		a = m.M
		fB = T9
		goto b7
	}
qd:
	if pd != pc {
		fB = 0
		goto b7
	}
	aO5 = *(*float64)(unsafe.Add(a, uint32(d4)))
	aO6 = *(*float64)(unsafe.Add(a, uint32(cv)))
	fB = base.B2i32(base.I32_trunc_sat_f64_u(aO5) == base.I32_trunc_sat_f64_u(aO6))
	goto b7
cL:
	ayc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if ayc == 1 {
		pe = b + 20128
		goto qe
	}
	ayd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ayd
	aye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aye
	Fn1125(m, b+22352, b+2224)
	a = m.M
	Un = m.ExcPending
	if Un != 0 {
		goto a
	}
	pe = b + 22352
qe:
	c5 = *(*float64)(unsafe.Add(a, uint32(pe)))
	if base.F64_lt(base.F64_abs(c5), float64(9.223372036854776e+18)) == 0 {
		goto qf
	}
	pg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
qg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(pg&1 | 2)
	goto cH
gk:
	if Bl == 0 {
		goto ay
	}
	aya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aya
	ayb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ayb
	Um = Fn2548(m, b+2240)
	a = m.M
	if Um == 0 {
		goto ay
	}
	goto cL
qf:
	if 9218868437227405311 < base.I64_reinterpret_f64(c5)&9223372036854775807 {
		pf = 0
		goto qh
	}
	I8 = float64(4.294967296e+09)
	jx = base.F64_copysign(base.F64_sub(c5, base.F64_mul(base.F64_trunc(base.F64_mul(c5, float64(2.3283064365386963e-10))), I8)), c5)
	if base.F64_lt(jx, float64(0)) != 0 {
		goto qi
	}
	I9 = jx
qj:
	pf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I9))
qh:
	pg = pf
	goto qg
qi:
	I9 = base.F64_add(jx, I8)
	goto qj
f5:
	if 9218868437227405311 < base.I64_reinterpret_f64(c6)&9223372036854775807 {
		pi = 0
		goto qk
	}
	Ja = float64(4.294967296e+09)
	jy = base.F64_copysign(base.F64_sub(c6, base.F64_mul(base.F64_trunc(base.F64_mul(c6, float64(2.3283064365386963e-10))), Ja)), c6)
	if base.F64_lt(jy, float64(0)) != 0 {
		goto ql
	}
	Jb = jy
qm:
	pi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Jb))
qk:
	pj = pi
	goto f6
ql:
	Jb = base.F64_add(jy, Ja)
	goto qm
b8:
	ayA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ayA
	ayB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ayB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bW
	Br = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2688)))
	aO9 = *(*float64)(unsafe.Add(a, uint32(d)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aO9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Br
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Br
	ayC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ayC
	ayD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ayD
	ayE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ayE
	Fn112(m, b+22352, l1, b+2096, b+2080)
	a = m.M
	UE = m.ExcPending
	if UE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bW
	Bs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2672)))
	aPa = *(*float64)(unsafe.Add(a, uint32(d)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aPa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Bs
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Bs
	ayF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ayF
	ayG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ayG
	ayH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ayH
	Fn112(m, b+22352, l1, b+2064, b+2048)
	a = m.M
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	aPb = *(*float64)(unsafe.Add(a, uint32(d)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1647]))) = aPb
	Bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1648]))) = Bt
	Bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1649]))) = Bu
	Bv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Bv
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Bt
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = Bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1650]))) = Bv
	ayI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1647])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ayI
	d5 = b + 2032
	cw = b + 2016
	UG = m.G0
	bj = UG - 32
	m.G0 = bj
	Bw = *(*int64)(unsafe.Add(a, uint32(d5)+8))
	if Bw != 1 {
		goto qn
	}
	ayJ = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	aPc = *(*float64)(unsafe.Add(a, uint32(d5)))
	aPd = *(*float64)(unsafe.Add(a, uint32(cw)))
	d6 = base.B2i32(ayJ == 1) & base.F64_eq(aPc, aPd)
b9:
	m.G0 = bj + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_s(d6)
	if d6 == 0 {
		goto qo
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bW
	aPg = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+2696)) = aPg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	ayO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+2704)) = uint8(ayO)
	UI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(UI) < 3 {
		goto ca
	}
	UJ = 0
	pm = *(*int32)(unsafe.Add(a, _consts[1651]))
	if pm == UJ {
		goto ca
	}
	if uint32(l1) < uint32(pm) {
		goto qp
	}
	UK = *(*int32)(unsafe.Add(a, _consts[1652]))
	pn = int32(uint32(l1) >> 5)
	po = UK + pn&134217472 + pn&224
	ayP = *(*int64)(unsafe.Add(a, uint32(po)))
	ayQ = *(*int64)(unsafe.Add(a, uint32(po)+16))
	if ayP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ayQ^-1) == 0 {
		goto ca
	}
qp:
	UL = *(*int32)(unsafe.Add(a, _consts[1653]))
	UM = 1
	*(*uint8)(unsafe.Add(a, uint32(UL+int32(uint32(l1)>>9)))) = uint8(UM)
ca:
	ayR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ayR
	ayS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ayS
qo:
	ayT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ayT
	ayU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ayU
	goto f2
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bW
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	jz = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.I64_extend_i32_u(gS) & 255
	if 1 < uint32((gS+-1)&255) {
		goto qq
	}
	Je = float64(0)
	if base.F64_gt(jz, Je)|base.F64_lt(jz, Je) == 1 {
		goto i
	}
	goto b8
f1:
	if Bq == 0 {
		goto i
	}
	ayq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ayq
	ayr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ayr
	UB = Fn2548(m, b+2128)
	a = m.M
	if UB == 0 {
		goto i
	}
	goto cI
qq:
	if gS&255 == 0 {
		goto b8
	}
	ays = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ays
	ayt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ayt
	UC = Fn2548(m, b+2112)
	a = m.M
	if UC == 0 {
		goto b8
	}
	goto i
qn:
	pk = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	pl = base.I32_wrap_i64(Bw)
	if pl&-129 != 67 {
		goto qr
	}
	if pk&-129 == 67 {
		ayK = *(*int64)(unsafe.Add(a, uint32(d5)+8))
		*(*int64)(unsafe.Add(a, uint32(bj)+24)) = ayK
		ayL = *(*int64)(unsafe.Add(a, uint32(d5)))
		*(*int64)(unsafe.Add(a, uint32(bj)+16)) = ayL
		ayM = *(*int64)(unsafe.Add(a, uint32(cw)))
		*(*int64)(unsafe.Add(a, uint32(bj))) = ayM
		ayN = *(*int64)(unsafe.Add(a, uint32(cw)+8))
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = ayN
		UH = Fn2655(m, bj+16, bj)
		a = m.M
		d6 = UH
		goto b9
	}
qr:
	if pl != pk {
		d6 = 0
		goto b9
	}
	aPe = *(*float64)(unsafe.Add(a, uint32(d5)))
	aPf = *(*float64)(unsafe.Add(a, uint32(cw)))
	d6 = base.B2i32(base.I32_trunc_sat_f64_u(aPe) == base.I32_trunc_sat_f64_u(aPf))
	goto b9
cJ:
	ayX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ayX
	ayY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ayY
	ayZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ayZ
	ay0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ay0
	Fn2673(m, b+22352, b+1952, 109896, 1399832)
	a = m.M
	UO = m.ExcPending
	if UO != 0 {
		goto a
	}
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = By
	ay1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ay1
	ay2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ay2
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = By
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Bx
	Fn528(m, b+22352, l1, b+1936, b+1920)
	a = m.M
	UP = m.ExcPending
	if UP != 0 {
		goto a
	}
	goto ax
f3:
	if gT&255 == 0 {
		goto ax
	}
	ayV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ayV
	ayW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ayW
	UN = Fn2548(m, b+1968)
	a = m.M
	if UN == 0 {
		goto ax
	}
	goto cJ
fU:
	UT = Fn2564(m, pr, pp)
	a = m.M
	d7 = UT
	goto fV
aw:
	gu = BB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto cG
fW:
	if base.F64_ge(u, float64(0)) == 0 {
		goto qs
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto aw
	}
qs:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto du
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto du
	}
	pu = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
qt:
	gu = base.I64_extend_i32_u(pu) | -2212217395085312
	goto cG
fX:
	BE = 9221120237041090560
	goto fY
du:
	UU = 0
	ps = Fn2542(m, UU, 4)
	a = m.M
	UV = *(*int32)(unsafe.Add(a, _consts[155]))
	gV = ps + UV
	BF = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(gV)+8)) = BF
	*(*int32)(unsafe.Add(a, uint32(gV))) = base.F64_lt(u, float64(0))
	if uint64(BF) < 4294967296 {
		goto qu
	}
	pt = 2
qv:
	*(*int32)(unsafe.Add(a, uint32(gV)+4)) = pt
	pu = ps
	goto qt
qu:
	pt = 1
	goto qv
fZ:
	BG = -2243003720663040
	goto f0
fN:
	U4 = Fn2564(m, py, pw)
	a = m.M
	d8 = U4
	goto fO
au:
	gv = BO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto cF
fP:
	if base.F64_ge(v, float64(0)) == 0 {
		goto qw
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto au
	}
qw:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto dv
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto dv
	}
	pB = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
qx:
	gv = base.I64_extend_i32_u(pB) | -2212217395085312
	goto cF
fQ:
	BR = 9221120237041090560
	goto fR
dv:
	U5 = 0
	pz = Fn2542(m, U5, 4)
	a = m.M
	U6 = *(*int32)(unsafe.Add(a, _consts[155]))
	gX = pz + U6
	BS = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = BS
	*(*int32)(unsafe.Add(a, uint32(gX))) = base.F64_lt(v, float64(0))
	if uint64(BS) < 4294967296 {
		goto qy
	}
	pA = 2
qz:
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = pA
	pB = pz
	goto qx
qy:
	pA = 1
	goto qz
fS:
	BT = -2243003720663040
	goto fT
fG:
	Vf = Fn2564(m, pF, pD)
	a = m.M
	d9 = Vf
	goto fH
as:
	gw = B1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto cE
fI:
	if base.F64_ge(w, float64(0)) == 0 {
		goto qA
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto as
	}
qA:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto dw
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto dw
	}
	pI = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
qB:
	gw = base.I64_extend_i32_u(pI) | -2212217395085312
	goto cE
fJ:
	B4 = 9221120237041090560
	goto fK
dw:
	Vg = 0
	pG = Fn2542(m, Vg, 4)
	a = m.M
	Vh = *(*int32)(unsafe.Add(a, _consts[155]))
	gZ = pG + Vh
	B5 = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = B5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = base.F64_lt(w, float64(0))
	if uint64(B5) < 4294967296 {
		goto qC
	}
	pH = 2
qD:
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = pH
	pI = pG
	goto qB
qC:
	pH = 1
	goto qD
fL:
	B6 = -2243003720663040
	goto fM
fz:
	Vq = Fn2564(m, pM, pK)
	a = m.M
	ea = Vq
	goto fA
aq:
	gx = Ce<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto cD
fB:
	if base.F64_ge(x, float64(0)) == 0 {
		goto qE
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto aq
	}
qE:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto dx
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto dx
	}
	pP = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
qF:
	gx = base.I64_extend_i32_u(pP) | -2212217395085312
	goto cD
fC:
	Ch = 9221120237041090560
	goto fD
dx:
	Vr = 0
	pN = Fn2542(m, Vr, 4)
	a = m.M
	Vs = *(*int32)(unsafe.Add(a, _consts[155]))
	g1 = pN + Vs
	Ci = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(g1)+8)) = Ci
	*(*int32)(unsafe.Add(a, uint32(g1))) = base.F64_lt(x, float64(0))
	if uint64(Ci) < 4294967296 {
		goto qG
	}
	pO = 2
qH:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = pO
	pP = pN
	goto qF
qG:
	pO = 1
	goto qH
fE:
	Cj = -2243003720663040
	goto fF
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	gC = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gC
	p0 = *(*int32)(unsafe.Add(a, _consts[155]))
	bl = p0 + l1
	CH = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+400)))
	aPm = *(*float64)(unsafe.Add(a, uint32(bl)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aPm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1654]))) = CH
	azs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1655]))) = azs
	Fn2673(m, b+22352, b+9456, 69896, 1386224)
	a = m.M
	VM = m.ExcPending
	if VM != 0 {
		goto a
	}
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = CJ
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = CI
	*(*int64)(unsafe.Add(a, uint32(l2))) = CJ
	azt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1656]))) = azt
	azu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1657]))) = azu
	Fn823(m, b+18208, l1, b+9440)
	a = m.M
	VN = m.ExcPending
	if VN != 0 {
		goto a
	}
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1658])))
	if 1 < uint64(CK+-1) {
		goto qI
	}
	Jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1659])))
	Ji = float64(0)
	if base.F64_gt(Jh, Ji)|base.F64_lt(Jh, Ji) == 1 {
		goto dy
	}
dz:
	aAA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1660]))) = aAA
	aAB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1661]))) = aAB
	Fn422(m, b+22352, b+8912)
	a = m.M
	Wm = m.ExcPending
	if Wm != 0 {
		goto a
	}
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1662]))) = Dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1663]))) = Ds
	Fn2673(m, b+22352, b+8896, 103288, 1386800)
	a = m.M
	Wn = m.ExcPending
	if Wn != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1664]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1665]))) = iw
	aAC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1666]))) = aAC
	aAD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1667]))) = aAD
	aAE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1668]))) = aAE
	aAF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1669]))) = aAF
	Fn1728(m, b+22352, b+8880, b+8864, b+8848)
	a = m.M
	Wo = m.ExcPending
	if Wo != 0 {
		goto a
	}
	aAG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aAG
	aAH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aAH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gC
	Du = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Du
	aPN = *(*float64)(unsafe.Add(a, uint32(bl)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aPN
	aAI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1670]))) = aAI
	aAJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1671]))) = aAJ
	aAK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1672]))) = aAK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1673]))) = Du
	aAL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1674]))) = aAL
	aAM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1675]))) = aAM
	Fn1731(m, b+22352, b+8832, b+8816, b+8800)
	a = m.M
	Wp = m.ExcPending
	if Wp != 0 {
		goto a
	}
	Wq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Wq == 0 {
		goto fq
	}
	aAN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1676]))) = aAN
	aAO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1677]))) = aAO
	aAP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1678]))) = aAP
	aAQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1679]))) = aAQ
	Fn1576(m, b+22352, b+8784, 87736, b+8768, 1386872, 1)
	a = m.M
	Wr = m.ExcPending
	if Wr != 0 {
		goto a
	}
	aAR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aAR
	aAS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aAS
	goto k
fr:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	pS = base.I32_wrap_i64(Ct)
	if pS&-129 != 67 {
		goto qJ
	}
	if pR&-129 == 67 {
		azl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
		*(*int64)(unsafe.Add(a, uint32(bk)+24)) = azl
		azm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427])))
		*(*int64)(unsafe.Add(a, uint32(bk)+16)) = azm
		azn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
		*(*int64)(unsafe.Add(a, uint32(bk))) = azn
		azo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = azo
		VA = Fn2655(m, bk+16, bk)
		a = m.M
		fK = VA
		goto an
	}
qJ:
	if pS != pR {
		fK = 0
		goto an
	}
	aPk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[427])))
	aPl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	fK = base.B2i32(base.I32_trunc_sat_f64_u(aPk) == base.I32_trunc_sat_f64_u(aPl))
	goto an
fs:
	VE = Fn2564(m, pV, pT)
	a = m.M
	eb = VE
	goto ft
ao:
	gy = Cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto cC
fu:
	if base.F64_ge(y, float64(0)) == 0 {
		goto qK
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto ao
	}
qK:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto dA
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto dA
	}
	pY = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
qL:
	gy = base.I64_extend_i32_u(pY) | -2212217395085312
	goto cC
fv:
	Cz = 9221120237041090560
	goto fw
dA:
	VF = 0
	pW = Fn2542(m, VF, 4)
	a = m.M
	VG = *(*int32)(unsafe.Add(a, _consts[155]))
	g3 = pW + VG
	CA = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(g3)+8)) = CA
	*(*int32)(unsafe.Add(a, uint32(g3))) = base.F64_lt(y, float64(0))
	if uint64(CA) < 4294967296 {
		goto qM
	}
	pX = 2
qN:
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = pX
	pY = pW
	goto qL
qM:
	pX = 1
	goto qN
fx:
	CB = -2243003720663040
	goto fy
dy:
	azx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1680]))) = azx
	azy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1681]))) = azy
	Fn2673(m, b+22352, b+9408, 87736, 1386296)
	a = m.M
	VP = m.ExcPending
	if VP != 0 {
		goto a
	}
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CM
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = CL
	*(*int64)(unsafe.Add(a, uint32(l2))) = CM
	azz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1682]))) = azz
	azA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1683]))) = azA
	Fn2673(m, b+22352, b+9392, 87856, 1386368)
	a = m.M
	VQ = m.ExcPending
	if VQ != 0 {
		goto a
	}
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CO
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = CN
	*(*int64)(unsafe.Add(a, uint32(l4))) = CO
	ip = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ip
	iq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gC
	CP = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = CP
	aPn = *(*float64)(unsafe.Add(a, uint32(bl)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aPn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1684]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1685]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1686]))) = CP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1687]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1688]))) = iq
	azB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1689]))) = azB
	VR = m.G0
	bm = VR - 32
	m.G0 = bm
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1685])))
	if CQ != 1 {
		goto qO
	}
	azC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1686])))
	aPo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1684])))
	aPp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1689])))
	fN = base.B2i32(azC == 1) & base.F64_eq(aPo, aPp)
cb:
	m.G0 = bm + 32
	if fN != 0 {
		goto dB
	}
	azH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1690]))) = azH
	azI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1691]))) = azI
	Fn2673(m, b+22352, b+9344, 87664, 1386440)
	a = m.M
	VT = m.ExcPending
	if VT != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = is
	CR = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1692]))) = CR
	it = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1693]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1694]))) = CR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1695]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = is
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696]))) = is
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1697]))) = ir
	VU = m.G0
	bn = VU - 32
	m.G0 = bn
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1697])))
	if CS != it {
		goto qP
	}
	azJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1695])))
	aPs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696])))
	aPt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1694])))
	fO = base.B2i32(azJ == 1) & base.F64_eq(aPs, aPt)
cc:
	m.G0 = bn + 32
	if fO != 0 {
		goto qQ
	}
	iu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1698]))) = iu
	azO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1699]))) = azO
	azP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1700]))) = azP
	CT = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1701]))) = CT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1702]))) = CT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1703]))) = iu
	VW = m.G0
	bo = VW - 32
	m.G0 = bo
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1700])))
	if CU != iu {
		goto qR
	}
	azQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1703])))
	aPw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1699])))
	aPx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1702])))
	fP = base.B2i32(azQ == 1) & base.F64_eq(aPw, aPx)
cd:
	m.G0 = bo + 32
	if fP == 0 {
		goto dB
	}
qQ:
	azV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1704]))) = azV
	azW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1705]))) = azW
	Fn2673(m, b+22352, b+9264, 87856, 1386512)
	a = m.M
	VY = m.ExcPending
	if VY != 0 {
		goto a
	}
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = CW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = CW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = CV
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gC
	CX = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CX
	aPA = *(*float64)(unsafe.Add(a, uint32(bl)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aPA
	azX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1706]))) = azX
	azY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1707]))) = azY
	azZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1708]))) = azZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1709]))) = CX
	az0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1710]))) = az0
	az1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1711]))) = az1
	Fn1731(m, b+22352, b+9248, b+9232, b+9216)
	a = m.M
	VZ = m.ExcPending
	if VZ != 0 {
		goto a
	}
	az2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1712]))) = az2
	az3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1713]))) = az3
	Fn2673(m, b+22352, b+9200, 93216, 1386584)
	a = m.M
	V0 = m.ExcPending
	if V0 != 0 {
		goto a
	}
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1714]))) = CZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1715]))) = CY
	az4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1716]))) = az4
	az5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1717]))) = az5
	gD = float64(1)
	V1 = m.G0
	bp = V1 - 32
	m.G0 = bp
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1715])))
	if C0 != 1 {
		goto qS
	}
	az6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1717])))
	aPB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1714])))
	aPC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1716])))
	fQ = base.B2i32(az6 == 1) & base.F64_eq(aPB, aPC)
ce:
	m.G0 = bp + 32
	if fQ != 0 {
		bZ = gD
		goto t
	}
	C1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1718]))) = C1
	C2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1719]))) = C2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1720]))) = C2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1721]))) = C1
	aAb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1722]))) = aAb
	aAc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1723]))) = aAc
	V3 = m.G0
	bq = V3 - 32
	m.G0 = bq
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1721])))
	if C3 != 1 {
		goto qT
	}
	aAd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1723])))
	aPF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1720])))
	aPG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1722])))
	fR = base.B2i32(aAd == 1) & base.F64_eq(aPF, aPG)
cf:
	m.G0 = bq + 32
	if fR != 0 {
		goto qU
	}
	aAi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1724]))) = aAi
	aAj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1725]))) = aAj
	Fn2673(m, b+22352, b+9120, 92872, 1386656)
	a = m.M
	V5 = m.ExcPending
	if V5 != 0 {
		goto a
	}
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = C5
	C6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1726]))) = C6
	C7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1727]))) = C7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1728]))) = C6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1729]))) = C7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1730]))) = C5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1731]))) = C4
	V6 = m.G0
	br = V6 - 32
	m.G0 = br
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1729])))
	if C8 != 1 {
		goto qV
	}
	aAk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1731])))
	aPJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1728])))
	aPK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1730])))
	fS = base.B2i32(aAk == 1) & base.F64_eq(aPJ, aPK)
cg:
	m.G0 = br + 32
	if fS != 0 {
		bZ = gD
		goto t
	}
qU:
	aAp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1732]))) = aAp
	aAq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1733]))) = aAq
	Fn2673(m, b+22352, b+9072, 93216, 1386728)
	a = m.M
	V8 = m.ExcPending
	if V8 != 0 {
		goto a
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1734]))) = Da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1735]))) = C9
	aAr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1736]))) = aAr
	aAs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1737]))) = aAs
	Fn405(m, b+22352, l1, b+9056, b+9040)
	a = m.M
	V9 = m.ExcPending
	if V9 != 0 {
		goto a
	}
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(Db+-1) {
		goto qW
	}
	Jj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	Jk = float64(0)
	if base.F64_gt(Jj, Jk)|base.F64_lt(Jj, Jk) != 1 {
		goto ch
	}
	bZ = gD
t:
	iv = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = iv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bZ
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Dc
	Jl = float64(0)
	if base.F64_gt(bZ, Jl)|base.F64_lt(bZ, Jl) != 0 {
		goto k
	}
	qd = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	qe = 72
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(qd<<1)+uint32(_consts[157]))))
	g4 = qd * 12
	fT = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[158])))
	Wb = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[159])))
	if uint32(Wb) <= uint32(fT) {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[158]))) = fT + qf
	Wc = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(Wc+int32(uint32(fT)>>4)))) = uint8(qe)
	cx = fT
qY:
	fU = p0 + cx
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = cx + 16
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	aAv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1738]))) = aAv
	aAw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1739]))) = aAw
	z = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1739])))
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1738])))
	De = Dd + -1
	if 3 < uint64(De) {
		goto ci
	}
	switch base.I32_wrap_i64(De) {
	default:
	case 1, 2:
		goto ci
	case 3:
		goto qZ
	}
	Df = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(Df) {
		goto q0
	}
	Dg = Df
q1:
	gz = Dg
dC:
	Wg = 0
	Wh = *(*int32)(unsafe.Add(a, _consts[155]))
	qj = Wh + cx
	*(*int32)(unsafe.Add(a, uint32(qj))) = 1
	if gz == 0 {
		goto q2
	}
	Di = gz
q3:
	*(*int64)(unsafe.Add(a, uint32(qj+Wg)+16)) = Di
	Dj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1740]))) = Dj
	Dk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1741]))) = Dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1742]))) = Dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1743]))) = Dj
	A = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1742])))
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1743])))
	Dm = Dl + -1
	if 3 < uint64(Dm) {
		goto cj
	}
	switch base.I32_wrap_i64(Dm) {
	default:
	case 1, 2:
		goto cj
	case 3:
		goto q4
	}
	Dn = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(Dn) {
		goto q5
	}
	Do = Dn
q6:
	gA = Do
dD:
	Wk = *(*int32)(unsafe.Add(a, _consts[155]))
	qn = Wk + cx
	*(*int32)(unsafe.Add(a, uint32(qn))) = 2
	if gA == 0 {
		goto q7
	}
	Dq = gA
q8:
	*(*int64)(unsafe.Add(a, uint32(qn+8)+16)) = Dq
	*(*int32)(unsafe.Add(a, uint32(fU))) = 2
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1744]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1745]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1746]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1747]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1748]))) = base.F64_convert_i32_u(cx)
	Dr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1749]))) = Dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1750]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1751]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1752]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1753]))) = bV
	aAx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aAy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1754]))) = Dr
	aAz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1748])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1755]))) = aAz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1756]))) = aAy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1757]))) = aAx
	Fn744(m, b+22352, l1, b+8976, b+8960, b+8944, b+8928)
	a = m.M
	Wl = m.ExcPending
	if Wl != 0 {
		goto a
	}
	goto k
qI:
	if CK == 0 {
		goto dz
	}
	azv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1658])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1758]))) = azv
	azw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1659])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1759]))) = azw
	VO = Fn2548(m, b+9424)
	a = m.M
	if VO == 0 {
		goto dz
	}
	goto dy
qO:
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1686])))
	p2 = base.I32_wrap_i64(CQ)
	if p2&-129 != 67 {
		goto q9
	}
	if p1&-129 == 67 {
		azD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1685])))
		*(*int64)(unsafe.Add(a, uint32(bm)+24)) = azD
		azE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1684])))
		*(*int64)(unsafe.Add(a, uint32(bm)+16)) = azE
		azF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1689])))
		*(*int64)(unsafe.Add(a, uint32(bm))) = azF
		azG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1686])))
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = azG
		VS = Fn2655(m, bm+16, bm)
		a = m.M
		fN = VS
		goto cb
	}
q9:
	if p2 != p1 {
		fN = 0
		goto cb
	}
	aPq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1684])))
	aPr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1689])))
	fN = base.B2i32(base.I32_trunc_sat_f64_u(aPq) == base.I32_trunc_sat_f64_u(aPr))
	goto cb
qP:
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1695])))
	p4 = base.I32_wrap_i64(CS)
	if p4&-129 != 67 {
		goto ra
	}
	if p3&-129 == 67 {
		azK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1697])))
		*(*int64)(unsafe.Add(a, uint32(bn)+24)) = azK
		azL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696])))
		*(*int64)(unsafe.Add(a, uint32(bn)+16)) = azL
		azM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1694])))
		*(*int64)(unsafe.Add(a, uint32(bn))) = azM
		azN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1695])))
		*(*int64)(unsafe.Add(a, uint32(bn)+8)) = azN
		VV = Fn2655(m, bn+16, bn)
		a = m.M
		fO = VV
		goto cc
	}
ra:
	if p4 != p3 {
		fO = 0
		goto cc
	}
	aPu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696])))
	aPv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1694])))
	fO = base.B2i32(base.I32_trunc_sat_f64_u(aPu) == base.I32_trunc_sat_f64_u(aPv))
	goto cc
qR:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1703])))
	p6 = base.I32_wrap_i64(CU)
	if p6&-129 != 67 {
		goto rb
	}
	if p5&-129 == 67 {
		azR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1700])))
		*(*int64)(unsafe.Add(a, uint32(bo)+24)) = azR
		azS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1699])))
		*(*int64)(unsafe.Add(a, uint32(bo)+16)) = azS
		azT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1702])))
		*(*int64)(unsafe.Add(a, uint32(bo))) = azT
		azU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1703])))
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = azU
		VX = Fn2655(m, bo+16, bo)
		a = m.M
		fP = VX
		goto cd
	}
rb:
	if p6 != p5 {
		fP = 0
		goto cd
	}
	aPy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1699])))
	aPz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1702])))
	fP = base.B2i32(base.I32_trunc_sat_f64_u(aPy) == base.I32_trunc_sat_f64_u(aPz))
	goto cd
qS:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1717])))
	p8 = base.I32_wrap_i64(C0)
	if p8&-129 != 67 {
		goto rc
	}
	if p7&-129 == 67 {
		az7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1715])))
		*(*int64)(unsafe.Add(a, uint32(bp)+24)) = az7
		az8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1714])))
		*(*int64)(unsafe.Add(a, uint32(bp)+16)) = az8
		az9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1716])))
		*(*int64)(unsafe.Add(a, uint32(bp))) = az9
		aAa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1717])))
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = aAa
		V2 = Fn2655(m, bp+16, bp)
		a = m.M
		fQ = V2
		goto ce
	}
rc:
	if p8 != p7 {
		fQ = 0
		goto ce
	}
	aPD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1714])))
	aPE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1716])))
	fQ = base.B2i32(base.I32_trunc_sat_f64_u(aPD) == base.I32_trunc_sat_f64_u(aPE))
	goto ce
qT:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1723])))
	qa = base.I32_wrap_i64(C3)
	if qa&-129 != 67 {
		goto rd
	}
	if p9&-129 == 67 {
		aAe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1721])))
		*(*int64)(unsafe.Add(a, uint32(bq)+24)) = aAe
		aAf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1720])))
		*(*int64)(unsafe.Add(a, uint32(bq)+16)) = aAf
		aAg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1722])))
		*(*int64)(unsafe.Add(a, uint32(bq))) = aAg
		aAh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1723])))
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = aAh
		V4 = Fn2655(m, bq+16, bq)
		a = m.M
		fR = V4
		goto cf
	}
rd:
	if qa != p9 {
		fR = 0
		goto cf
	}
	aPH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1720])))
	aPI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1722])))
	fR = base.B2i32(base.I32_trunc_sat_f64_u(aPH) == base.I32_trunc_sat_f64_u(aPI))
	goto cf
qV:
	qb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1731])))
	qc = base.I32_wrap_i64(C8)
	if qc&-129 != 67 {
		goto re
	}
	if qb&-129 == 67 {
		aAl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1729])))
		*(*int64)(unsafe.Add(a, uint32(br)+24)) = aAl
		aAm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1728])))
		*(*int64)(unsafe.Add(a, uint32(br)+16)) = aAm
		aAn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1730])))
		*(*int64)(unsafe.Add(a, uint32(br))) = aAn
		aAo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1731])))
		*(*int64)(unsafe.Add(a, uint32(br)+8)) = aAo
		V7 = Fn2655(m, br+16, br)
		a = m.M
		fS = V7
		goto cg
	}
re:
	if qc != qb {
		fS = 0
		goto cg
	}
	aPL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1728])))
	aPM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1730])))
	fS = base.B2i32(base.I32_trunc_sat_f64_u(aPL) == base.I32_trunc_sat_f64_u(aPM))
	goto cg
ch:
	bZ = float64(0)
	goto t
qW:
	if Db == 0 {
		goto ch
	}
	aAt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1760]))) = aAt
	aAu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1761]))) = aAu
	Wa = Fn2548(m, b+9024)
	a = m.M
	if Wa != 0 {
		bZ = gD
		goto t
	}
	goto ch
qX:
	Wd = Fn2564(m, qf, qe)
	a = m.M
	cx = Wd
	goto qY
ci:
	gz = Dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto dC
qZ:
	if base.F64_ge(z, float64(0)) == 0 {
		goto rf
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto ci
	}
rf:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto dE
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto dE
	}
	qi = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
rg:
	gz = base.I64_extend_i32_u(qi) | -2212217395085312
	goto dC
q0:
	Dg = 9221120237041090560
	goto q1
dE:
	We = 0
	qg = Fn2542(m, We, 4)
	a = m.M
	Wf = *(*int32)(unsafe.Add(a, _consts[155]))
	g5 = qg + Wf
	Dh = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(g5)+8)) = Dh
	*(*int32)(unsafe.Add(a, uint32(g5))) = base.F64_lt(z, float64(0))
	if uint64(Dh) < 4294967296 {
		goto rh
	}
	qh = 2
ri:
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = qh
	qi = qg
	goto rg
rh:
	qh = 1
	goto ri
q2:
	Di = -2243003720663040
	goto q3
cj:
	gA = Dl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto dD
q4:
	if base.F64_ge(A, float64(0)) == 0 {
		goto rj
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto cj
	}
rj:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto dF
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto dF
	}
	qm = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
rk:
	gA = base.I64_extend_i32_u(qm) | -2212217395085312
	goto dD
q5:
	Do = 9221120237041090560
	goto q6
dF:
	Wi = 0
	qk = Fn2542(m, Wi, 4)
	a = m.M
	Wj = *(*int32)(unsafe.Add(a, _consts[155]))
	g6 = qk + Wj
	Dp = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(g6)+8)) = Dp
	*(*int32)(unsafe.Add(a, uint32(g6))) = base.F64_lt(A, float64(0))
	if uint64(Dp) < 4294967296 {
		goto rl
	}
	ql = 2
rm:
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = ql
	qm = qk
	goto rk
rl:
	ql = 1
	goto rm
q7:
	Dq = -2243003720663040
	goto q8
cz:
	aA0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1762]))) = aA0
	aA1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1763]))) = aA1
	Fn404(m, b+22352, l1, b+12880)
	a = m.M
	Wx = m.ExcPending
	if Wx != 0 {
		goto a
	}
	goto j
e0:
	if Dy == 0 {
		goto cA
	}
	aAY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1764]))) = aAY
	aAZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1765]))) = aAZ
	Ww = Fn2548(m, b+12896)
	a = m.M
	if Ww == 0 {
		goto cA
	}
	goto cz
u:
	aGd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1766]))) = aGd
	aGe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1767]))) = aGe
	Fn2673(m, b+22352, b+10400, 92240, 1385648)
	a = m.M
	Zb = m.ExcPending
	if Zb != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iY
	aGf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aGf
	if 1 < uint64(iY+-1) {
		goto rn
	}
	Js = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Jt = float64(0)
	b0 = base.F64_convert_i32_s(base.F64_gt(Js, Jt) | base.F64_lt(Js, Jt))
	goto p
ro:
	Fn2562(m, 42, 67664)
	a = m.M
	Za = m.ExcPending
	if Za != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	XT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	switch XT + -11 {
	case 0:
		goto rp
	case 1:
		goto rq
	default:
	}
	aDh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1768]))) = aDh
	aDi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1769]))) = aDi
	Fn2673(m, b+22352, b+12064, 92432, 1383704)
	a = m.M
	XW = m.ExcPending
	if XW != 0 {
		goto a
	}
	aDj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aDj
	aDk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aDk
dG:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iP
	aDl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aDl
	if 1 < uint64(iP+-1) {
		goto rr
	}
	Jq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Jr = float64(0)
	if base.F64_gt(Jq, Jr)|base.F64_lt(Jq, Jr) == 1 {
		goto dH
	}
cl:
	aDI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aDI
	aDJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aDJ
	goto f
rs:
	Fn2562(m, 42, 67664)
	a = m.M
	XS = m.ExcPending
	if XS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
rt:
	Fn2562(m, 42, 67664)
	a = m.M
	XR = m.ExcPending
	if XR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = EC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1770]))) = EC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1771]))) = EB
	Fn2673(m, b+22352, b+12800, 109656, 1382696)
	a = m.M
	XP = m.ExcPending
	if XP != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iO
	ED = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1772]))) = ED
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1773]))) = ED
	EE = 4681451680477216768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1774]))) = EE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1775]))) = EE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1776]))) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1777]))) = iN
	aC5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1778]))) = aC5
	aC6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1779]))) = aC6
	aC7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1780]))) = aC7
	aC8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1781]))) = aC8
	Fn1735(m, b+20128, b+12784, b+12768, b+12752, b+12736)
	a = m.M
	XQ = m.ExcPending
	if XQ != 0 {
		goto a
	}
	goto f
e1:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	qp = base.I32_wrap_i64(DD)
	if qp&-129 != 67 {
		goto ru
	}
	if qo&-129 == 67 {
		aA6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
		*(*int64)(unsafe.Add(a, uint32(bt)+24)) = aA6
		aA7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
		*(*int64)(unsafe.Add(a, uint32(bt)+16)) = aA7
		aA8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
		*(*int64)(unsafe.Add(a, uint32(bt))) = aA8
		aA9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
		*(*int64)(unsafe.Add(a, uint32(bt)+8)) = aA9
		WB = Fn2655(m, bt+16, bt)
		a = m.M
		fV = WB
		goto ab
	}
ru:
	if qp != qo {
		fV = 0
		goto ab
	}
	aPS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	aPT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	fV = base.B2i32(base.I32_trunc_sat_f64_u(aPS) == base.I32_trunc_sat_f64_u(aPT))
	goto ab
e4:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if fX|128 != 195 {
		goto h
	}
	aPY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	bY = bX + base.I32_trunc_sat_f64_u(aPY)
	WG = *(*int32)(unsafe.Add(a, uint32(bY)))
	switch WG + -3 {
	case 0:
		goto rv
	case 1:
		goto rw
	default:
	case 3:
		goto rx
	}
h:
	aCv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1782]))) = aCv
	aCw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1783]))) = aCw
	Fn2673(m, b+22352, b+11728, 93160, 1383920)
	a = m.M
	Xs = m.ExcPending
	if Xs != 0 {
		goto a
	}
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Et
	aCx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aCx
	aCy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aCy
	aCz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aCz
	if Et&4294967167 != 67 {
		goto ry
	}
	aCA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1784]))) = aCA
	aCB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1785]))) = aCB
	Fn2673(m, b+22352, b+11648, 69840, 1383992)
	a = m.M
	Xt = m.ExcPending
	if Xt != 0 {
		goto a
	}
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Eu
	aCC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1786]))) = aCC
	aCD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1787]))) = aCD
	Fn2673(m, b+22352, b+11632, 93160, 1384064)
	a = m.M
	Xu = m.ExcPending
	if Xu != 0 {
		goto a
	}
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ew
	Xv = 2
	qE = int32(*(*uint8)(unsafe.Add(a, _consts[1788])))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(qE<<1)+uint32(_consts[157]))))
	hd = qE * 12
	f2 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[158])))
	Xw = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[159])))
	if uint32(Xw) <= uint32(f2) {
		goto rz
	}
	*(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[158]))) = f2 + qF
	Xx = *(*int32)(unsafe.Add(a, _consts[160]))
	Xy = 7
	*(*uint8)(unsafe.Add(a, uint32(Xx+int32(uint32(f2)>>4)))) = uint8(Xy)
	f3 = f2
rA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(f3)
	XA = 0
	XB = *(*int32)(unsafe.Add(a, _consts[155]))
	f4 = XB + f3
	*(*uint16)(unsafe.Add(a, uint32(f4)+2)) = uint16(Xv)
	*(*uint16)(unsafe.Add(a, uint32(f4))) = uint16(XA)
	*(*int64)(unsafe.Add(a, uint32(f4)+4)) = 65536
	qG = f3 + 16
	qH = 2147483647
	if uint32(qG) < uint32(qH) {
		goto rB
	}
	qI = qH
rC:
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = qI
	aCE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aCE
	aCF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aCF
	aP1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	f5 = bX + base.I32_trunc_sat_f64_u(aP1)
	aP2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(f5)+24)) = aP2
	aCG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(f5)+16)) = uint8(aCG)
	XC = 1
	*(*uint16)(unsafe.Add(a, uint32(f5))) = uint16(XC)
	qJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1789])))
	if qJ != 0 {
		goto rD
	}
	XD = 0
	XE = m.G0
	bw = XE - 32
	m.G0 = bw
	XF = *(*int32)(unsafe.Add(a, _consts[155]))
	ed = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[1790])))
	he = Fn2633(m, ed, ed)
	a = m.M
	qK = ed << 3
	if qK == XD {
		goto rE
	}
	hf = *(*int32)(unsafe.Add(a, _consts[155]))
	XG = *(*int32)(unsafe.Add(a, uint32(hf+he)+4))
	base.MemoryCopy(m, hf+XG, hf+109792, qK)
rE:
	if ed < 1 {
		goto rF
	}
	XH = 0
	XI = *(*int32)(unsafe.Add(a, _consts[155]))
	hg = 109792
	hh = XH
	hi = XI
rG:
	Ey = *(*int64)(unsafe.Add(a, uint32(hi+hg)))
	if Ey&-8796093022208 != -1618481116086272 {
		qL = hi
		goto rH
	}
	XJ = Fn2642(m, base.I32_wrap_i64(Ey))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bw)+16)) = base.F64_convert_i32_u(XJ)
	Ez = 72
	*(*int64)(unsafe.Add(a, uint32(bw)+24)) = Ez
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = Ez
	aCH = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	*(*int64)(unsafe.Add(a, uint32(bw))) = aCH
	Fn2639(m, he, hh, bw)
	a = m.M
	XK = *(*int32)(unsafe.Add(a, _consts[155]))
	qL = XK
rH:
	qM = hh + 1
	if ed != qM {
		hg = hg + 8
		hh = qM
		hi = qL
		goto rG
	}
rF:
	m.G0 = bw + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1791]))) = base.F64_convert_i32_u(he)
	EA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1792]))) = EA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1793]))) = EA
	aCI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1794]))) = aCI
	aCJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1795]))) = aCJ
	aCK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1791])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1796]))) = aCK
	Fn1500(m, b+22352, b+11616, 1071584, b+11600)
	a = m.M
	XL = m.ExcPending
	if XL != 0 {
		goto a
	}
rI:
	aCL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1797]))) = aCL
	aCM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1798]))) = aCM
	aCN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1799]))) = aCN
	aCO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1800]))) = aCO
	aCP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1801]))) = aCP
	aCQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1802]))) = aCQ
	aCR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1803]))) = aCR
	aCS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1804]))) = aCS
	Fn1735(m, b+22352, b+11584, b+11568, b+11552, b+11536)
	a = m.M
	XM = m.ExcPending
	if XM != 0 {
		goto a
	}
	aCT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aCT
	aCU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aCU
rJ:
	aC3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aC3
	aC4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC4
	goto f
e3:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	qr = base.I32_wrap_i64(DF)
	if qr&-129 != 67 {
		goto rK
	}
	if qq&-129 == 67 {
		aBd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
		*(*int64)(unsafe.Add(a, uint32(bu)+24)) = aBd
		aBe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
		*(*int64)(unsafe.Add(a, uint32(bu)+16)) = aBe
		aBf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
		*(*int64)(unsafe.Add(a, uint32(bu))) = aBf
		aBg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = aBg
		WD = Fn2655(m, bu+16, bu)
		a = m.M
		fW = WD
		goto ac
	}
rK:
	if qr != qq {
		fW = 0
		goto ac
	}
	aPW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	aPX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	fW = base.B2i32(base.I32_trunc_sat_f64_u(aPW) == base.I32_trunc_sat_f64_u(aPX))
	goto ac
rx:
	if fX != 195 {
		goto rL
	}
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	qu = WR
rM:
	if qu != 115 {
		goto h
	}
	DW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1805]))) = DW
	aBD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1806]))) = aBD
	aBE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1807]))) = aBE
	DX = 4679671571151847424
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1808]))) = DX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1809]))) = DX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1810]))) = DW
	WT = Fn2655(m, b+12608, b+12592)
	a = m.M
	if WT != 0 {
		goto rN
	}
	DY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1811]))) = DY
	aBF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1812]))) = aBF
	aBG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1813]))) = aBG
	DZ = 4680873887116820480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1814]))) = DZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1815]))) = DZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1816]))) = DY
	WU = Fn2655(m, b+12400, b+12384)
	a = m.M
	if WU == 0 {
		goto h
	}
	aBH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1817]))) = aBH
	aBI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1818]))) = aBI
	Fn2673(m, b+22352, b+12368, 93160, 1383272)
	a = m.M
	WV = m.ExcPending
	if WV != 0 {
		goto a
	}
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = D0
	aBJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aBJ
	aBK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aBK
	aBL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aBL
	if D0&4294967167 != 67 {
		goto rO
	}
	aBM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1819]))) = aBM
	aBN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1820]))) = aBN
	Fn2673(m, b+22352, b+12288, 69840, 1383344)
	a = m.M
	WW = m.ExcPending
	if WW != 0 {
		goto a
	}
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = D2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = D2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = D1
	aBO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1821]))) = aBO
	aBP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1822]))) = aBP
	Fn2673(m, b+22352, b+12272, 93160, 1383416)
	a = m.M
	WX = m.ExcPending
	if WX != 0 {
		goto a
	}
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D3
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = D4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = D4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = D3
	WY = 2
	qv = int32(*(*uint8)(unsafe.Add(a, _consts[1788])))
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(qv<<1)+uint32(_consts[157]))))
	g7 = qv * 12
	fY = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[158])))
	WZ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[159])))
	if uint32(WZ) <= uint32(fY) {
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[158]))) = fY + qw
	W0 = *(*int32)(unsafe.Add(a, _consts[160]))
	W1 = 7
	*(*uint8)(unsafe.Add(a, uint32(W0+int32(uint32(fY)>>4)))) = uint8(W1)
	fZ = fY
rQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(fZ)
	W3 = 0
	W4 = *(*int32)(unsafe.Add(a, _consts[155]))
	f0 = W4 + fZ
	*(*uint16)(unsafe.Add(a, uint32(f0)+2)) = uint16(WY)
	*(*uint16)(unsafe.Add(a, uint32(f0))) = uint16(W3)
	*(*int64)(unsafe.Add(a, uint32(f0)+4)) = 65536
	qx = fZ + 16
	qy = 2147483647
	if uint32(qx) < uint32(qy) {
		goto rR
	}
	qz = qy
rS:
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = qz
	aPZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	f1 = bX + base.I32_trunc_sat_f64_u(aPZ)
	aP0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(f1)+24)) = aP0
	aBQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(f1)+16)) = uint8(aBQ)
	W5 = 1
	*(*uint16)(unsafe.Add(a, uint32(f1))) = uint16(W5)
	qA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1823])))
	if qA != 0 {
		goto rT
	}
	W6 = 0
	W7 = m.G0
	bv = W7 - 32
	m.G0 = bv
	W8 = *(*int32)(unsafe.Add(a, _consts[155]))
	ec = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[1824])))
	g8 = Fn2633(m, ec, ec)
	a = m.M
	qB = ec << 3
	if qB == W6 {
		goto rU
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[155]))
	W9 = *(*int32)(unsafe.Add(a, uint32(g9+g8)+4))
	base.MemoryCopy(m, g9+W9, g9+109768, qB)
rU:
	if ec < 1 {
		goto rV
	}
	Xa = 0
	Xb = *(*int32)(unsafe.Add(a, _consts[155]))
	ha = 109768
	hb = Xa
	hc = Xb
rW:
	D5 = *(*int64)(unsafe.Add(a, uint32(hc+ha)))
	if D5&-8796093022208 != -1618481116086272 {
		qC = hc
		goto rX
	}
	Xc = Fn2642(m, base.I32_wrap_i64(D5))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(bv)+16)) = base.F64_convert_i32_u(Xc)
	D6 = 72
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = D6
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = D6
	aBR = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bv))) = aBR
	Fn2639(m, g8, hb, bv)
	a = m.M
	Xd = *(*int32)(unsafe.Add(a, _consts[155]))
	qC = Xd
rX:
	qD = hb + 1
	if ec != qD {
		ha = ha + 8
		hb = qD
		hc = qC
		goto rW
	}
rV:
	m.G0 = bv + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1825]))) = base.F64_convert_i32_u(g8)
	D7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1826]))) = D7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1827]))) = D7
	aBS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1828]))) = aBS
	aBT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1829]))) = aBT
	aBU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1825])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1830]))) = aBU
	Fn1500(m, b+22352, b+12256, 1071512, b+12240)
	a = m.M
	Xe = m.ExcPending
	if Xe != 0 {
		goto a
	}
rY:
	El = 4680873887116820480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1831]))) = El
	Em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1832]))) = Em
	aB8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1833]))) = aB8
	aB9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1834]))) = aB9
	aCa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1835]))) = aCa
	aCb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1836]))) = aCb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1837]))) = El
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1838]))) = Em
	aCc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1839]))) = aCc
	aCd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1840]))) = aCd
	Fn1735(m, b+22352, b+12224, b+12208, b+12192, b+12176)
	a = m.M
	Xl = m.ExcPending
	if Xl != 0 {
		goto a
	}
	aCe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aCe
	aCf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aCf
rZ:
	aCm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aCm
	aCn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aCn
	aCo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1841]))) = aCo
	aCp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1842]))) = aCp
	Fn2673(m, b+22352, b+12160, 92048, 1383560)
	a = m.M
	Xo = m.ExcPending
	if Xo != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iK
	aCq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aCq
	if 1 < uint64(iK+-1) {
		goto r0
	}
	Jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Jp = float64(0)
	if base.F64_gt(Jo, Jp)|base.F64_lt(Jo, Jp) == 1 {
		goto dI
	}
	goto ck
rw:
	if fX != 195 {
		goto r1
	}
	WM = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	qt = WM
r2:
	if qt != 109 {
		goto h
	}
	DQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1843]))) = DQ
	aBv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1844]))) = aBv
	aBw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1845]))) = aBw
	DR = 4682276314198048768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1846]))) = DR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1847]))) = DR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1848]))) = DQ
	WO = Fn2655(m, b+11952, b+11936)
	a = m.M
	if WO == 0 {
		goto h
	}
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = DT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1849]))) = DT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1850]))) = DS
	Fn2673(m, b+22352, b+11920, 109656, 1382912)
	a = m.M
	WP = m.ExcPending
	if WP != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iE
	DU = 4682273565418979328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1851]))) = DU
	DV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1852]))) = DV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1853]))) = DV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1854]))) = DU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1855]))) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1856]))) = iE
	aBx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1857]))) = aBx
	aBy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1858]))) = aBy
	aBz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1859]))) = aBz
	aBA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1860]))) = aBA
	Fn1735(m, b+22352, b+11904, b+11888, b+11872, b+11856)
	a = m.M
	WQ = m.ExcPending
	if WQ != 0 {
		goto a
	}
	aBB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aBB
	aBC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aBC
	goto f
rv:
	if fX != 195 {
		goto r3
	}
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	qs = WH
r4:
	if qs != 115 {
		goto h
	}
	DK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1861]))) = DK
	aBn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1862]))) = aBn
	aBo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1863]))) = aBo
	DL = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1864]))) = DL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1865]))) = DL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1866]))) = DK
	WJ = Fn2655(m, b+11840, b+11824)
	a = m.M
	if WJ == 0 {
		goto h
	}
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = DN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1867]))) = DN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1868]))) = DM
	Fn2673(m, b+22352, b+11808, 109656, 1382840)
	a = m.M
	WK = m.ExcPending
	if WK != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iC
	DO = 4681451680477216768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1869]))) = DO
	DP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1870]))) = DP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1871]))) = DP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1872]))) = DO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1873]))) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1874]))) = iC
	aBp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1875]))) = aBp
	aBq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1876]))) = aBq
	aBr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1877]))) = aBr
	aBs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1878]))) = aBs
	Fn1735(m, b+22352, b+11792, b+11776, b+11760, b+11744)
	a = m.M
	WL = m.ExcPending
	if WL != 0 {
		goto a
	}
	aBt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aBt
	aBu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aBu
	goto f
r3:
	WI = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+4)))
	qs = WI
	goto r4
r1:
	WN = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+4)))
	qt = WN
	goto r2
rL:
	WS = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+4)))
	qu = WS
	goto rM
rO:
	aCg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1879]))) = aCg
	aCh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1880]))) = aCh
	Fn2673(m, b+22352, b+12352, 69840, 1383488)
	a = m.M
	Xm = m.ExcPending
	if Xm != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iI
	En = 4680873887116820480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1881]))) = En
	Eo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1882]))) = Eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1883]))) = Eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1884]))) = En
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1885]))) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1886]))) = iI
	aCi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1887]))) = aCi
	aCj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1888]))) = aCj
	Fn1728(m, b+22352, b+12336, b+12320, b+12304)
	a = m.M
	Xn = m.ExcPending
	if Xn != 0 {
		goto a
	}
	aCk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aCk
	aCl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aCl
	goto rZ
rT:
	*(*uint16)(unsafe.Add(a, uint32(f1)+6)) = uint16(qA)
	goto rY
rN:
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = D9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1889]))) = D9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1890]))) = D8
	Fn2673(m, b+22352, b+12576, 69840, 1382984)
	a = m.M
	Xf = m.ExcPending
	if Xf != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iG
	Ea = 4680651236012195840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1891]))) = Ea
	Eb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1892]))) = Eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1893]))) = Ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1894]))) = Eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1895]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1896]))) = iG
	aBV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1897]))) = aBV
	aBW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1898]))) = aBW
	Fn1728(m, b+22352, b+12560, b+12544, b+12528)
	a = m.M
	Xg = m.ExcPending
	if Xg != 0 {
		goto a
	}
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Ec
	aBX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aBX
	if base.I32_wrap_i64(Ec) == 0 {
		goto rt
	}
	Ed = 4682276863953862656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1899]))) = Ed
	Ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1900]))) = Ee
	aBY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1901]))) = aBY
	aBZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1902]))) = aBZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1903]))) = Ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1904]))) = Ee
	Fn1576(m, b+22352, b+12512, 92224, b+12496, 1383056, 1)
	a = m.M
	Xh = m.ExcPending
	if Xh != 0 {
		goto a
	}
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1905]))) = Ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1906]))) = Eg
	Fn2673(m, b+22352, b+12480, 91648, 1383128)
	a = m.M
	Xi = m.ExcPending
	if Xi != 0 {
		goto a
	}
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Eh
	aB0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1907]))) = aB0
	aB1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1908]))) = aB1
	Fn2673(m, b+22352, b+12464, 93184, 1383200)
	a = m.M
	Xj = m.ExcPending
	if Xj != 0 {
		goto a
	}
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ek
	aB2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1909]))) = aB2
	aB3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1910]))) = aB3
	aB4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1911]))) = aB4
	aB5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1912]))) = aB5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1913]))) = Ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1914]))) = Ej
	Fn1728(m, b+22352, b+12448, b+12432, b+12416)
	a = m.M
	Xk = m.ExcPending
	if Xk != 0 {
		goto a
	}
	aB6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aB6
	aB7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB7
	goto f
rP:
	W2 = Fn2564(m, qw, 7)
	a = m.M
	fZ = W2
	goto rQ
rR:
	qz = qx
	goto rS
dI:
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if Xq == 0 {
		goto rs
	}
	Ep = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1915]))) = Ep
	Eq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1916]))) = Eq
	aCt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1917]))) = aCt
	aCu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1918]))) = aCu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1919]))) = Ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1920]))) = Eq
	Fn1576(m, b+22352, b+12128, 92048, b+12112, 1383632, 1)
	a = m.M
	Xr = m.ExcPending
	if Xr != 0 {
		goto a
	}
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Er
	goto f
r0:
	if iK == 0 {
		goto ck
	}
	aCr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1921]))) = aCr
	aCs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1922]))) = aCs
	Xp = Fn2548(m, b+12144)
	a = m.M
	if Xp == 0 {
		goto ck
	}
	goto dI
ry:
	aCV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1923]))) = aCV
	aCW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1924]))) = aCW
	Fn2673(m, b+22352, b+11712, 69840, 1384136)
	a = m.M
	XN = m.ExcPending
	if XN != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1925]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1926]))) = iL
	aCX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1927]))) = aCX
	aCY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1928]))) = aCY
	aCZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1929]))) = aCZ
	aC0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1930]))) = aC0
	Fn1728(m, b+22352, b+11696, b+11680, b+11664)
	a = m.M
	XO = m.ExcPending
	if XO != 0 {
		goto a
	}
	aC1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aC1
	aC2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC2
	goto rJ
rz:
	Xz = Fn2564(m, qF, 7)
	a = m.M
	f3 = Xz
	goto rA
rB:
	qI = qG
	goto rC
rD:
	*(*uint16)(unsafe.Add(a, uint32(f5)+6)) = uint16(qJ)
	goto rI
rp:
	aDd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1931]))) = aDd
	aDe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1932]))) = aDe
	Fn1669(m, b+22352, b+12096)
	a = m.M
	XV = m.ExcPending
	if XV != 0 {
		goto a
	}
	aDf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aDf
	aDg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aDg
	goto dG
rq:
	aC9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1933]))) = aC9
	aDa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1934]))) = aDa
	Fn1519(m, b+22352, b+12080)
	a = m.M
	XU = m.ExcPending
	if XU != 0 {
		goto a
	}
	aDb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aDb
	aDc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aDc
	goto dG
dH:
	aDo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aDo
	aDp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aDp
	XY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	switch XY + -11 {
	case 0:
		goto r5
	case 1:
		goto r6
	default:
	}
	aDy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1935]))) = aDy
	aDz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1936]))) = aDz
	Fn2673(m, b+22352, b+12000, 92432, 1383776)
	a = m.M
	X1 = m.ExcPending
	if X1 != 0 {
		goto a
	}
	aDA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aDA
	aDB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aDB
dJ:
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if X2 == 0 {
		goto ro
	}
	aDC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1937]))) = aDC
	aDD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1938]))) = aDD
	aDE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1939]))) = aDE
	aDF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1940]))) = aDF
	Fn1576(m, b+20096, b+11984, 92432, b+11968, 1383848, 1)
	a = m.M
	X3 = m.ExcPending
	if X3 != 0 {
		goto a
	}
	aDG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aDG
	aDH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aDH
	goto cl
rr:
	if iP == 0 {
		goto cl
	}
	aDm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1941]))) = aDm
	aDn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1942]))) = aDn
	XX = Fn2548(m, b+12048)
	a = m.M
	if XX == 0 {
		goto cl
	}
	goto dH
r5:
	aDu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1943]))) = aDu
	aDv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1944]))) = aDv
	Fn1669(m, b+22352, b+12032)
	a = m.M
	X0 = m.ExcPending
	if X0 != 0 {
		goto a
	}
	aDw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aDw
	aDx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aDx
	goto dJ
r6:
	aDq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1945]))) = aDq
	aDr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1946]))) = aDr
	Fn1519(m, b+22352, b+12016)
	a = m.M
	XZ = m.ExcPending
	if XZ != 0 {
		goto a
	}
	aDs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aDs
	aDt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aDt
	goto dJ
fl:
	Fn2562(m, 42, 67664)
	a = m.M
	Y9 = m.ExcPending
	if Y9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	Fn2562(m, 42, 67664)
	a = m.M
	Y8 = m.ExcPending
	if Y8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	qO = base.I32_wrap_i64(EJ)
	if qO&-129 != 67 {
		goto r7
	}
	if qN&-129 == 67 {
		aDX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
		*(*int64)(unsafe.Add(a, uint32(bx)+24)) = aDX
		aDY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
		*(*int64)(unsafe.Add(a, uint32(bx)+16)) = aDY
		aDZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
		*(*int64)(unsafe.Add(a, uint32(bx))) = aDZ
		aD0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = aD0
		X8 = Fn2655(m, bx+16, bx)
		a = m.M
		f6 = X8
		goto ad
	}
r7:
	if qO != qN {
		f6 = 0
		goto ad
	}
	aP7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	aP8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	f6 = base.B2i32(base.I32_trunc_sat_f64_u(aP7) == base.I32_trunc_sat_f64_u(aP8))
	goto ad
fa:
	aEl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1947]))) = aEl
	aEm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1948]))) = aEm
	Fn2673(m, b+22352, b+11200, 87664, 1384568)
	a = m.M
	Yi = m.ExcPending
	if Yi != 0 {
		goto a
	}
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = EZ
	E0 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1949]))) = E0
	iU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1950]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1951]))) = E0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1952]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1953]))) = EZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1954]))) = EY
	Yj = m.G0
	bA = Yj - 32
	m.G0 = bA
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1952])))
	if E1 != iU {
		goto r8
	}
	aEn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1954])))
	aQh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1951])))
	aQi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1953])))
	f9 = base.B2i32(aEn == 1) & base.F64_eq(aQh, aQi)
cm:
	m.G0 = bA + 32
	if f9 != 0 {
		goto ag
	}
	aEs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1955]))) = aEs
	aEt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1956]))) = aEt
	Fn2673(m, b+22352, b+11152, 87664, 1384640)
	a = m.M
	Yl = m.ExcPending
	if Yl != 0 {
		goto a
	}
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E3
	E4 = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1957]))) = E4
	iV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1958]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1959]))) = E4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1960]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1961]))) = E3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1962]))) = E2
	Ym = m.G0
	bB = Ym - 32
	m.G0 = bB
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1960])))
	if E5 != iV {
		goto r9
	}
	aEu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1962])))
	aQl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1959])))
	aQm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1961])))
	ga = base.B2i32(aEu == 1) & base.F64_eq(aQl, aQm)
cn:
	m.G0 = bB + 32
	if ga != 0 {
		goto ag
	}
	aEz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1963]))) = aEz
	aEA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1964]))) = aEA
	Fn2673(m, b+22352, b+11104, 87720, 1384712)
	a = m.M
	Yo = m.ExcPending
	if Yo != 0 {
		goto a
	}
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = E7
	E8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1965]))) = E8
	E9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1966]))) = E9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1967]))) = E8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1968]))) = E9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1969]))) = E7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1970]))) = E6
	Yp = m.G0
	bC = Yp - 32
	m.G0 = bC
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1968])))
	if Fa != 1 {
		goto sa
	}
	aEB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1970])))
	aQp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1967])))
	aQq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1969])))
	gb = base.B2i32(aEB == 1) & base.F64_eq(aQp, aQq)
co:
	m.G0 = bC + 32
	if gb != 0 {
		goto ag
	}
	aEG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1971]))) = aEG
	aEH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1972]))) = aEH
	Fn2673(m, b+22352, b+10736, 87720, 1384784)
	a = m.M
	Yr = m.ExcPending
	if Yr != 0 {
		goto a
	}
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Fb
	aEI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aEI
	if base.I32_wrap_i64(Fb) == 0 {
		goto sb
	}
	aEJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1973]))) = aEJ
	aEK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1974]))) = aEK
	aEL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1975]))) = aEL
	aEM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1976]))) = aEM
	Fn1576(m, b+22352, b+10720, 4488, b+10704, 1384856, 1)
	a = m.M
	Ys = m.ExcPending
	if Ys != 0 {
		goto a
	}
	aEN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aEN
	aEO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aEO
	aEP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1977]))) = aEP
	aEQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1978]))) = aEQ
	Fn2673(m, b+22352, b+10688, 87720, 1384928)
	a = m.M
	Yt = m.ExcPending
	if Yt != 0 {
		goto a
	}
	aER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aER
	aES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aES
	hj = b + 20208
	goto fj
e7:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	qQ = base.I32_wrap_i64(EN)
	if qQ&-129 != 67 {
		goto sc
	}
	if qP&-129 == 67 {
		aD4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
		*(*int64)(unsafe.Add(a, uint32(by)+24)) = aD4
		aD5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
		*(*int64)(unsafe.Add(a, uint32(by)+16)) = aD5
		aD6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
		*(*int64)(unsafe.Add(a, uint32(by))) = aD6
		aD7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
		*(*int64)(unsafe.Add(a, uint32(by)+8)) = aD7
		Yb = Fn2655(m, by+16, by)
		a = m.M
		f7 = Yb
		goto ae
	}
sc:
	if qQ != qP {
		f7 = 0
		goto ae
	}
	aQb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	aQc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	f7 = base.B2i32(base.I32_trunc_sat_f64_u(aQb) == base.I32_trunc_sat_f64_u(aQc))
	goto ae
e9:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	qS = base.I32_wrap_i64(ER)
	if qS&-129 != 67 {
		goto sd
	}
	if qR&-129 == 67 {
		aEb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
		*(*int64)(unsafe.Add(a, uint32(bz)+24)) = aEb
		aEc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
		*(*int64)(unsafe.Add(a, uint32(bz)+16)) = aEc
		aEd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
		*(*int64)(unsafe.Add(a, uint32(bz))) = aEd
		aEe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
		*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aEe
		Ye = Fn2655(m, bz+16, bz)
		a = m.M
		f8 = Ye
		goto af
	}
sd:
	if qS != qR {
		f8 = 0
		goto af
	}
	aQf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	aQg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	f8 = base.B2i32(base.I32_trunc_sat_f64_u(aQf) == base.I32_trunc_sat_f64_u(aQg))
	goto af
r8:
	qT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1954])))
	qU = base.I32_wrap_i64(E1)
	if qU&-129 != 67 {
		goto se
	}
	if qT&-129 == 67 {
		aEo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1952])))
		*(*int64)(unsafe.Add(a, uint32(bA)+24)) = aEo
		aEp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1951])))
		*(*int64)(unsafe.Add(a, uint32(bA)+16)) = aEp
		aEq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1953])))
		*(*int64)(unsafe.Add(a, uint32(bA))) = aEq
		aEr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1954])))
		*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aEr
		Yk = Fn2655(m, bA+16, bA)
		a = m.M
		f9 = Yk
		goto cm
	}
se:
	if qU != qT {
		f9 = 0
		goto cm
	}
	aQj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1951])))
	aQk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1953])))
	f9 = base.B2i32(base.I32_trunc_sat_f64_u(aQj) == base.I32_trunc_sat_f64_u(aQk))
	goto cm
r9:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1962])))
	qW = base.I32_wrap_i64(E5)
	if qW&-129 != 67 {
		goto sf
	}
	if qV&-129 == 67 {
		aEv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1960])))
		*(*int64)(unsafe.Add(a, uint32(bB)+24)) = aEv
		aEw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1959])))
		*(*int64)(unsafe.Add(a, uint32(bB)+16)) = aEw
		aEx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1961])))
		*(*int64)(unsafe.Add(a, uint32(bB))) = aEx
		aEy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1962])))
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = aEy
		Yn = Fn2655(m, bB+16, bB)
		a = m.M
		ga = Yn
		goto cn
	}
sf:
	if qW != qV {
		ga = 0
		goto cn
	}
	aQn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1959])))
	aQo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1961])))
	ga = base.B2i32(base.I32_trunc_sat_f64_u(aQn) == base.I32_trunc_sat_f64_u(aQo))
	goto cn
sa:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1970])))
	qY = base.I32_wrap_i64(Fa)
	if qY&-129 != 67 {
		goto sg
	}
	if qX&-129 == 67 {
		aEC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1968])))
		*(*int64)(unsafe.Add(a, uint32(bC)+24)) = aEC
		aED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1967])))
		*(*int64)(unsafe.Add(a, uint32(bC)+16)) = aED
		aEE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1969])))
		*(*int64)(unsafe.Add(a, uint32(bC))) = aEE
		aEF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1970])))
		*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aEF
		Yq = Fn2655(m, bC+16, bC)
		a = m.M
		gb = Yq
		goto co
	}
sg:
	if qY != qX {
		gb = 0
		goto co
	}
	aQr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1967])))
	aQs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1969])))
	gb = base.B2i32(base.I32_trunc_sat_f64_u(aQr) == base.I32_trunc_sat_f64_u(aQs))
	goto co
sb:
	Fn2562(m, 42, 67664)
	a = m.M
	Yu = m.ExcPending
	if Yu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	q0 = base.I32_wrap_i64(Fc)
	if q0&-129 != 67 {
		goto sh
	}
	if qZ&-129 == 67 {
		aEY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
		*(*int64)(unsafe.Add(a, uint32(bD)+24)) = aEY
		aEZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
		*(*int64)(unsafe.Add(a, uint32(bD)+16)) = aEZ
		aE0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
		*(*int64)(unsafe.Add(a, uint32(bD))) = aE0
		aE1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
		*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aE1
		Yw = Fn2655(m, bD+16, bD)
		a = m.M
		gc = Yw
		goto ah
	}
sh:
	if q0 != qZ {
		gc = 0
		goto ah
	}
	aQv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	aQw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	gc = base.B2i32(base.I32_trunc_sat_f64_u(aQv) == base.I32_trunc_sat_f64_u(aQw))
	goto ah
fc:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
	q2 = base.I32_wrap_i64(Fh)
	if q2&-129 != 67 {
		goto si
	}
	if q1&-129 == 67 {
		aE5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370])))
		*(*int64)(unsafe.Add(a, uint32(bE)+24)) = aE5
		aE6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369])))
		*(*int64)(unsafe.Add(a, uint32(bE)+16)) = aE6
		aE7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
		*(*int64)(unsafe.Add(a, uint32(bE))) = aE7
		aE8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372])))
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE8
		Yz = Fn2655(m, bE+16, bE)
		a = m.M
		gd = Yz
		goto ai
	}
si:
	if q2 != q1 {
		gd = 0
		goto ai
	}
	aQz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[369])))
	aQA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
	gd = base.B2i32(base.I32_trunc_sat_f64_u(aQz) == base.I32_trunc_sat_f64_u(aQA))
	goto ai
ff:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
	q4 = base.I32_wrap_i64(Fm)
	if q4&-129 != 67 {
		goto sj
	}
	if q3&-129 == 67 {
		aFc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
		*(*int64)(unsafe.Add(a, uint32(bF)+24)) = aFc
		aFd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
		*(*int64)(unsafe.Add(a, uint32(bF)+16)) = aFd
		aFe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
		*(*int64)(unsafe.Add(a, uint32(bF))) = aFe
		aFf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380])))
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = aFf
		YC = Fn2655(m, bF+16, bF)
		a = m.M
		ge = YC
		goto aj
	}
sj:
	if q4 != q3 {
		ge = 0
		goto aj
	}
	aQD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	aQE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	ge = base.B2i32(base.I32_trunc_sat_f64_u(aQD) == base.I32_trunc_sat_f64_u(aQE))
	goto aj
fg:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[386])))
	q6 = base.I32_wrap_i64(Fp)
	if q6&-129 != 67 {
		goto sk
	}
	if q5&-129 == 67 {
		aFl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384])))
		*(*int64)(unsafe.Add(a, uint32(bG)+24)) = aFl
		aFm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
		*(*int64)(unsafe.Add(a, uint32(bG)+16)) = aFm
		aFn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
		*(*int64)(unsafe.Add(a, uint32(bG))) = aFn
		aFo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386])))
		*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aFo
		YF = Fn2655(m, bG+16, bG)
		a = m.M
		gf = YF
		goto ak
	}
sk:
	if q6 != q5 {
		gf = 0
		goto ak
	}
	aQH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[383])))
	aQI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[385])))
	gf = base.B2i32(base.I32_trunc_sat_f64_u(aQH) == base.I32_trunc_sat_f64_u(aQI))
	goto ak
fh:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	q8 = base.I32_wrap_i64(Fu)
	if q8&-129 != 67 {
		goto sl
	}
	if q7&-129 == 67 {
		aFs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
		*(*int64)(unsafe.Add(a, uint32(bH)+24)) = aFs
		aFt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
		*(*int64)(unsafe.Add(a, uint32(bH)+16)) = aFt
		aFu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
		*(*int64)(unsafe.Add(a, uint32(bH))) = aFu
		aFv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
		*(*int64)(unsafe.Add(a, uint32(bH)+8)) = aFv
		YJ = Fn2655(m, bH+16, bH)
		a = m.M
		gg = YJ
		goto al
	}
sl:
	if q8 != q7 {
		gg = 0
		goto al
	}
	aQL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	aQM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	gg = base.B2i32(base.I32_trunc_sat_f64_u(aQL) == base.I32_trunc_sat_f64_u(aQM))
	goto al
fk:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
	ra = base.I32_wrap_i64(FB)
	if ra&-129 != 67 {
		goto sm
	}
	if q9&-129 == 67 {
		aFN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
		*(*int64)(unsafe.Add(a, uint32(bI)+24)) = aFN
		aFO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
		*(*int64)(unsafe.Add(a, uint32(bI)+16)) = aFO
		aFP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
		*(*int64)(unsafe.Add(a, uint32(bI))) = aFP
		aFQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408])))
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = aFQ
		YQ = Fn2655(m, bI+16, bI)
		a = m.M
		gh = YQ
		goto am
	}
sm:
	if ra != q9 {
		gh = 0
		goto am
	}
	aQP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	aQQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	gh = base.B2i32(base.I32_trunc_sat_f64_u(aQP) == base.I32_trunc_sat_f64_u(aQQ))
	goto am
sn:
	FK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1979]))) = FK
	aGb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1980]))) = aGb
	aGc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1981]))) = aGc
	FL = 4680430234175012864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1982]))) = FL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1983]))) = FL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1984]))) = FK
	Y7 = Fn2655(m, b+10432, b+10416)
	a = m.M
	if Y7 != 0 {
		goto u
	}
	goto d
so:
	FI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1985]))) = FI
	aF9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1986]))) = aF9
	aGa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1987]))) = aGa
	FJ = 4680873887116820480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1988]))) = FJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1989]))) = FJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1990]))) = FI
	Y6 = Fn2655(m, b+10464, b+10448)
	a = m.M
	if Y6 == 0 {
		goto d
	}
	goto u
fm:
	if ee != 195 {
		goto sp
	}
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	re = Y3
sq:
	if re != 105 {
		goto d
	}
	FG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1991]))) = FG
	aF7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1992]))) = aF7
	aF8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1993]))) = aF8
	FH = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1994]))) = FH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1995]))) = FH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1996]))) = FG
	Y5 = Fn2655(m, b+10560, b+10544)
	a = m.M
	if Y5 == 0 {
		goto d
	}
	b0 = float64(1)
	goto p
fp:
	if ee != 195 {
		goto sr
	}
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	rd = Y0
ss:
	if rd != 116 {
		goto d
	}
	FE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1997]))) = FE
	aF5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1998]))) = aF5
	aF6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1999]))) = aF6
	FF = 4681138869419114496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2000]))) = FF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2001]))) = FF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2002]))) = FE
	Y2 = Fn2655(m, b+10528, b+10512)
	a = m.M
	if Y2 != 0 {
		goto u
	}
	goto d
fn:
	if ee != 195 {
		goto st
	}
	YX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	rc = YX
su:
	if rc != 105 {
		goto d
	}
	FC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2003]))) = FC
	aF3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2004]))) = aF3
	aF4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2005]))) = aF4
	FD = 4674239433954820096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2006]))) = FD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2007]))) = FD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2008]))) = FC
	YZ = Fn2655(m, b+10496, b+10480)
	a = m.M
	if YZ != 0 {
		goto u
	}
	goto d
fo:
	if ee != 195 {
		goto sv
	}
	YV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	rb = YV
sw:
	switch rb&65535 + -98 {
	case 0:
		goto sn
	default:
		goto d
	case 17:
		goto so
	}
sv:
	YW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	rb = YW
	goto sw
st:
	YY = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	rc = YY
	goto su
sr:
	Y1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	rd = Y1
	goto ss
sp:
	Y4 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	re = Y4
	goto sq
rn:
	if base.B2i32(iY == 0) != 0 {
		b0 = base.F64_convert_i32_s(int32(0))
		goto p
	}
	aGg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2009]))) = aGg
	aGh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2010]))) = aGh
	Zc = Fn2548(m, b+10384)
	a = m.M
	b0 = base.F64_convert_i32_s(Zc)
	goto p
eT:
	Fn2562(m, 42, 67664)
	a = m.M
	Zp = m.ExcPending
	if Zp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	if 9218868437227405311 < base.I64_reinterpret_f64(c7)&9223372036854775807 {
		rg = 0
		goto sx
	}
	Jv = float64(4.294967296e+09)
	jA = base.F64_copysign(base.F64_sub(c7, base.F64_mul(base.F64_trunc(base.F64_mul(c7, float64(2.3283064365386963e-10))), Jv)), c7)
	if base.F64_lt(jA, float64(0)) != 0 {
		goto sy
	}
	Jw = jA
sz:
	rg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Jw))
sx:
	rh = rg
	goto eW
sy:
	Jw = base.F64_add(jA, Jv)
	goto sz
eY:
	aGG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2011]))) = aGG
	aGH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2012]))) = aGH
	Fn2673(m, b+22352, b+10208, 87856, 1385864)
	a = m.M
	Zm = m.ExcPending
	if Zm != 0 {
		goto a
	}
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = FX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = FX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = FW
	goto eZ
eX:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	rj = base.I32_wrap_i64(FV)
	if rj&-129 != 67 {
		goto sA
	}
	if ri&-129 == 67 {
		aGC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
		*(*int64)(unsafe.Add(a, uint32(bJ)+24)) = aGC
		aGD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
		*(*int64)(unsafe.Add(a, uint32(bJ)+16)) = aGD
		aGE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
		*(*int64)(unsafe.Add(a, uint32(bJ))) = aGE
		aGF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
		*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = aGF
		Zl = Fn2655(m, bJ+16, bJ)
		a = m.M
		gi = Zl
		goto aa
	}
sA:
	if rj != ri {
		gi = 0
		goto aa
	}
	aQU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	aQV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	gi = base.B2i32(base.I32_trunc_sat_f64_u(aQU) == base.I32_trunc_sat_f64_u(aQV))
	goto aa
cw:
	aGZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2013]))) = aGZ
	aG0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2014]))) = aG0
	Fn404(m, b+22352, l1, b+13632)
	a = m.M
	Zt = m.ExcPending
	if Zt != 0 {
		goto a
	}
	aG1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aG1
	aG2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aG2
	goto n
eS:
	if F3 == 0 {
		goto cx
	}
	aGX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2015]))) = aGX
	aGY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2016]))) = aGY
	Zs = Fn2548(m, b+13648)
	a = m.M
	if Zs == 0 {
		goto cx
	}
	goto cw
eQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(c8)&9223372036854775807 {
		rl = 0
		goto sB
	}
	Jz = float64(4.294967296e+09)
	jB = base.F64_copysign(base.F64_sub(c8, base.F64_mul(base.F64_trunc(base.F64_mul(c8, float64(2.3283064365386963e-10))), Jz)), c8)
	if base.F64_lt(jB, float64(0)) != 0 {
		goto sC
	}
	JA = jB
sD:
	rl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(JA))
sB:
	rm = rl
	goto eR
sC:
	JA = base.F64_add(jB, Jz)
	goto sD
eJ:
	rn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	ro = base.I32_wrap_i64(F9)
	if ro&-129 != 67 {
		goto sE
	}
	if rn&-129 == 67 {
		aHC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
		*(*int64)(unsafe.Add(a, uint32(bK)+24)) = aHC
		aHD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
		*(*int64)(unsafe.Add(a, uint32(bK)+16)) = aHD
		aHE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
		*(*int64)(unsafe.Add(a, uint32(bK))) = aHE
		aHF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = aHF
		ZH = Fn2655(m, bK+16, bK)
		a = m.M
		ef = ZH
		goto Z
	}
sE:
	if ro != rn {
		ef = 0
		goto Z
	}
	aQZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	aQ0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	ef = base.B2i32(base.I32_trunc_sat_f64_u(aQZ) == base.I32_trunc_sat_f64_u(aQ0))
	goto Z
eK:
	JB = float64(0)
	goto eL
eF:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	rq = base.I32_wrap_i64(Gc)
	if rq&-129 != 67 {
		goto sF
	}
	if rp&-129 == 67 {
		aH1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
		*(*int64)(unsafe.Add(a, uint32(bL)+24)) = aH1
		aH2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
		*(*int64)(unsafe.Add(a, uint32(bL)+16)) = aH2
		aH3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
		*(*int64)(unsafe.Add(a, uint32(bL))) = aH3
		aH4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
		*(*int64)(unsafe.Add(a, uint32(bL)+8)) = aH4
		ZM = Fn2655(m, bL+16, bL)
		a = m.M
		gj = ZM
		goto V
	}
sF:
	if rq != rp {
		gj = 0
		goto V
	}
	aQ3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	aQ4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	gj = base.B2i32(base.I32_trunc_sat_f64_u(aQ3) == base.I32_trunc_sat_f64_u(aQ4))
	goto V
ct:
	ZQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ZQ != 9 {
		goto sG
	}
	aH9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2017]))) = aH9
	aIa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2018]))) = aIa
	Fn1082(m, b+22352, b+14704)
	a = m.M
	ZR = m.ExcPending
	if ZR != 0 {
		goto a
	}
	aIb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aIb
	aIc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aIc
sH:
	aIh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if aIh == 1 {
		rr = b + 20160
		goto sI
	}
	aIi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2019]))) = aIi
	aIj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2020]))) = aIj
	Fn1125(m, b+22352, b+14688)
	a = m.M
	ZT = m.ExcPending
	if ZT != 0 {
		goto a
	}
	rr = b + 22352
sI:
	c9 = *(*float64)(unsafe.Add(a, uint32(rr)))
	if base.F64_lt(base.F64_abs(c9), float64(9.223372036854776e+18)) == 0 {
		goto sJ
	}
	rt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
sK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(int32(uint32(rt^-1)>>8) & 1)
	goto W
eH:
	if gB == 0 {
		goto W
	}
	aH7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2021]))) = aH7
	aH8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2022]))) = aH8
	ZP = Fn2548(m, b+14736)
	a = m.M
	if ZP == 0 {
		goto W
	}
	goto ct
sG:
	aId = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2023]))) = aId
	aIe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2024]))) = aIe
	Fn2673(m, b+22352, b+14720, 32888, 1377368)
	a = m.M
	ZS = m.ExcPending
	if ZS != 0 {
		goto a
	}
	aIf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aIf
	aIg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aIg
	goto sH
sJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(c9)&9223372036854775807 {
		rs = 0
		goto sL
	}
	JF = float64(4.294967296e+09)
	jD = base.F64_copysign(base.F64_sub(c9, base.F64_mul(base.F64_trunc(base.F64_mul(c9, float64(2.3283064365386963e-10))), JF)), c9)
	if base.F64_lt(jD, float64(0)) != 0 {
		goto sM
	}
	JG = jD
sN:
	rs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(JG))
sL:
	rt = rs
	goto sK
sM:
	JG = base.F64_add(jD, JF)
	goto sN
X:
	ZV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ZV == 0 {
		goto eE
	}
	Gg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2025]))) = Gg
	Gh = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2026]))) = Gh
	aIp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2027]))) = aIp
	aIq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2028]))) = aIq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2029]))) = Gh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2030]))) = Gg
	Fn1266(m, b+20096, b+14656, b+14640, -1554927784)
	a = m.M
	ZW = m.ExcPending
	if ZW != 0 {
		goto a
	}
	aIr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if aIr == 1 {
		ru = b + 20096
		goto sO
	}
	aIs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2031]))) = aIs
	aIt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2032]))) = aIt
	Fn1125(m, b+22336, b+14624)
	a = m.M
	ZX = m.ExcPending
	if ZX != 0 {
		goto a
	}
	ru = b + 22336
sO:
	da = *(*float64)(unsafe.Add(a, uint32(ru)))
	if base.F64_lt(base.F64_abs(da), float64(9.223372036854776e+18)) == 0 {
		goto sP
	}
	rw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
sQ:
	Gi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2033]))) = Gi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2034]))) = base.F64_convert_i32_s(rw | 1024)
	aIu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2035]))) = aIu
	aIv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2036]))) = aIv
	aIw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2034])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2037]))) = aIw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2038]))) = Gi
	Fn1576(m, b+22352, b+14608, 32888, b+14592, 1377440, 1)
	a = m.M
	ZY = m.ExcPending
	if ZY != 0 {
		goto a
	}
	aIx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aIx
	aIy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aIy
	Fn659(m, b+22352, l1)
	a = m.M
	ZZ = m.ExcPending
	if ZZ != 0 {
		goto a
	}
	aIz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aIz
	aIA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aIA
	goto cu
eI:
	if iZ == 0 {
		goto X
	}
	aIn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2039]))) = aIn
	aIo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2040]))) = aIo
	ZU = Fn2548(m, b+14672)
	a = m.M
	if ZU != 0 {
		goto cu
	}
	goto X
sP:
	if 9218868437227405311 < base.I64_reinterpret_f64(da)&9223372036854775807 {
		rv = 0
		goto sR
	}
	JJ = float64(4.294967296e+09)
	jE = base.F64_copysign(base.F64_sub(da, base.F64_mul(base.F64_trunc(base.F64_mul(da, float64(2.3283064365386963e-10))), JJ)), da)
	if base.F64_lt(jE, float64(0)) != 0 {
		goto sS
	}
	JK = jE
sT:
	rv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(JK))
sR:
	rw = rv
	goto sQ
sS:
	JK = base.F64_add(jE, JJ)
	goto sT
}
