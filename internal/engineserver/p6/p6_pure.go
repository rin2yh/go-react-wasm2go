package p6

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p5"
	"unsafe"
)

func Fn20(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Ae, b, Af, Ag, cv, cw, bb, T, Ah, Ai, Aj, Ak, c, Al, U, cx int32
	var cy, Am, cz, An, cA, bc, Ao, Ap, cB, Aq, cC, e, cD, Ar, cE, As int32
	var g, d, At, cF, Au, cG, cH, Av, Aw, cI, cJ, Ax, cK, Ay, Az, cL int32
	var AA, cM, cN, AB, AC, cO, cP, AD, cQ, AE, AF, cR, AG, cS, cT, AH int32
	var AI, cU, cV, AJ, cW, AK, AL, cX, AM, cY, cZ, AN, AO, AP, c0, AQ int32
	var c1, AR, AS, c2, AT, c3, c4, AU, AV, AW, c5, AX, c6, AY, AZ, c7 int32
	var A0, c8, c9, A1, A2, da, db, A3, dc, A4, A5, dd, A6, de, df, A7 int32
	var A8, dg, dh, A9, di, Ba, Bb, dj, Bc, dk, dl, Bd, Be, dm, dn, Bf int32
	var do, Bg, Bh, dp, Bi, dq, dr, Bj, Bk, Bl, ds, Bm, dt, Bn, Bo, du int32
	var Bp, dv, dw, Bq, Br, Bs, dx, Bt, dy, Bu, Bv, dz, Bw, dA, dB, Bx int32
	var By, Bz, dC, BA, dD, BB, BC, dE, BD, dF, dG, BE, BF, BG, dH, BH int32
	var dI, BI, BJ, dJ, BK, dK, dL, BL, BM, BN, dM, BO, dN, BP, BQ, dO int32
	var BR, dP, dQ, BS, BT, BU, dR, BV, dS, BW, BX, dT, BY, dU, dV, BZ int32
	var B0, B1, dW, B2, dX, B3, B4, dY, B5, dZ, d0, B6, B7, d1, d2, B8 int32
	var d3, B9, Ca, d4, Cb, d5, d6, Cc, Cd, d7, d8, Ce, d9, Cf, Cg, ea int32
	var Ch, eb, ec, Ci, Cj, Ck, ed, Cl, ee, Cm, Cn, ef, Co, eg, eh, Cp int32
	var Cq, Cr, ei, Cs, ej, Ct, Cu, ek, Cv, el, em, Cw, Cx, Cy, en, Cz int32
	var eo, CA, CB, ep, CC, eq, er, CD, CE, CF, es, CG, et, CH, CI, eu int32
	var CJ, ev, ew, CK, CL, CM, ex, CN, ey, CO, CP, ez, CQ, eA, eB, CR int32
	var CS, CT, eC, CU, eD, CV, CW, eE, CX, eF, eG, CY, CZ, eH, eI, C0 int32
	var eJ, C1, C2, eK, C3, eL, eM, C4, C5, eN, eO, C6, eP, C7, C8, eQ int32
	var C9, eR, eS, Da, Db, Dc, eT, Dd, eU, De, Df, eV, Dg, eW, eX, Dh int32
	var Di, Dj, eY, Dk, eZ, Dl, Dm, e0, Dn, e1, e2, Do, Dp, Dq, e3, Dr int32
	var e4, Ds, Dt, e5, Du, e6, e7, Dv, Dw, Dx, e8, Dy, e9, Dz, DA, fa int32
	var DB, fb, fc, DC, DD, DE, fd, DF, fe, DG, DH, ff, DI, fg, fh, DJ int32
	var DK, DL, fi, DM, fj, DN, DO, fk, DP, fl, fm, DQ, DR, DS, fn, DT int32
	var fo, DU, DV, fp, DW, fq, fr, DX, DY, DZ, fs, D0, ft, D1, D2, fu int32
	var D3, fv, fw, D4, D5, D6, fx, D7, fy, D8, D9, fz, Ea, fA, fB, Eb int32
	var Ec, Ed, fC, Ee, fD, Ef, Eg, fE, Eh, fF, fG, Ei, Ej, Ek, fH, El int32
	var fI, Em, En, fJ, Eo, fK, fL, Ep, Eq, Er, fM, Es, fN, Et, Eu, fO int32
	var Ev, fP, fQ, Ew, Ex, Ey, fR, Ez, fS, EA, EB, fT, EC, fU, fV, ED int32
	var EE, EF, fW, EG, fX, EH, EI, fY, EJ, fZ, f0, EK, EL, EM, f1, EN int32
	var f2, EO, EP, f3, EQ, f4, f5, ER, ES, ET, f6, EU, f7, EV, EW, f8 int32
	var EX, f9, ga, EY, EZ, E0, gb, E1, gc, E2, E3, gd, E4, ge, gf, E5 int32
	var E6, E7, gg, E8, gh, E9, Fa, gi, Fb, gj, gk, Fc, Fd, Fe, gl, Ff int32
	var gm, Fg, Fh, gn, Fi, gp, gq, Fj, Fk, Fl, gr, Fm, gs, Fn, Fo, gt int32
	var Fp, gu, gv, Fq, Fr, gw, gx, Fs, Ft, gy, Fu, gz, gA, Fv, Fw, gB int32
	var gC, Fx, Fy, Fz, gD, FA, gE, gF, FB, FC, FD, FE, gG, FF, gH, gI int32
	var FG, FH, FI, FJ, gJ, FK, gK, gL, FL, FM, FN, FO, gM, FP, gN, gO int32
	var FQ, FR, FS, FT, gP, FU, gQ, gR, FV, FW, FX, FY, gS, FZ, gT, gU int32
	var F0, F1, F2, F3, gV, F4, gW, gX, F5, F6, F7, F8, gY, F9, gZ, g0 int32
	var Ga, Gb, Gc, Gd, g1, Ge, g2, g3, Gf, Gg, Gh, Gi, g4, Gj, g5, g6 int32
	var Gk, Gl, Gm, Gn, g7, Go, g8, g9, Gp, Gq, Gr, Gs, ha, Gt, hb, hc int32
	var Gu, Gv, Gw, Gx, hd, Gy, he, hf, Gz, GA, GB, GC, hg, GD, hh, hi int32
	var GE, GF, GG, GH, hj, GI, hk, hl, GJ, GK, GL, GM, hm, GN, hn, ho int32
	var GO, GP, GQ, GR, hp, GS, hq, hr, GT, GU, GV, GW, hs, GX, ht, hu int32
	var GY, GZ, G1, hv, G2, hw, hx, G3, G4, G5, G6, hy, G7, hz, hA, G8 int32
	var G9, Ha, Hb, hB, Hc, hC, hD, Hd, He, Hf, Hg, Hh, hE, Hi, hF, Hj int32
	var hG, hH, Hk, Hl, Hm, Hn, j, hI, Ho, hJ, bd, Hp, Hq, Hr, Hs, Ht int32
	var Hu, Hv, Hw, Hx, V, Hy, hK, hL, be, W, Hz, HA, HB, HC, X, HD int32
	var HE, Y, hM, hN, hO, HF, HG, HH, HI, hP, HJ, hQ, hR, HK, HL, hS int32
	var hT, bf, Z, HM, HN, HO, HP, G, HQ, hU, aa, hV, hW, HR, hX, HS int32
	var hY, hZ, HT, HU, HV, HW, h0, HX, h1, HY, HZ, H0, H1, H2, ab, H3 int32
	var H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id, Ie, If, h2, Ig, h3, h4 int32
	var Ih, Ii, Ij, Ik, Il, Im, In, h5, Io, h6, h7, Ip, Iq, Ir, Is, It int32
	var h8, Iu, Iv, i, h9, bg, Iw, Ix, Iy, ia, ib, ic, bh, Iz, bi, bj int32
	var IA, IB, H, IC, id, ID, ie, IE, IF, IG, ig, IH, ih, ii, II, IJ int32
	var IK, IL, ij, IM, ik, il, IN, IO, IP, IQ, IR, k, im, IS, in, bk int32
	var IT, IU, IV, IW, IX, IY, IZ, I0, I1, ac, I2, io, ip, bl, ad, I3 int32
	var I4, I5, I6, ae, I7, I8, af, iq, ir, is, I9, Ja, Jb, Jc, it, Jd int32
	var iu, iv, Je, Jf, Jg, Jh, iw, Ji, ix, iy, Jj, Jk, Jl, Jm, iz, Jn int32
	var iA, iB, Jo, Jp, Jq, iC, iD, bm, ag, Jr, Js, Jt, Ju, ah, Jv, Jw int32
	var ai, iE, iF, iG, Jx, iH, Jy, iI, iJ, Jz, JA, JB, iK, iL, bn, aj int32
	var JC, JD, JE, JF, ak, JG, JH, al, iM, iN, iO, JI, iP, JJ, iQ, iR int32
	var JK, JL, JM, JN, JO, iS, JP, iT, iU, JQ, JR, JS, JT, p, JU, I int32
	var bo, iV, bp, JV, JW, JX, bq, br, bs, JY, JZ, iW, iX, J0, J1, iY int32
	var J2, iZ, i0, J3, J4, J5, J6, i1, J7, i2, i3, J8, J9, Ka, Kb, i4 int32
	var Kc, i5, i6, Kd, Ke, Kf, Kg, i7, Kh, i8, i9, Ki, Kj, Kk, Kl, ja int32
	var Km, jb, jc, Kn, Ko, Kp, Kq, jd, Kr, je, jf, Ks, Kt, Ku, Kv, jg int32
	var jh, bt, am, Kw, Kx, Ky, Kz, an, KA, KB, ao, ji, jj, jk, KC, bu int32
	var jl, KD, jm, KE, KF, q, KG, J, bv, jn, bw, KH, KI, KJ, bx, by int32
	var bz, KK, KL, jo, jp, KM, KN, jq, KO, jr, js, KP, KQ, KR, KS, jt int32
	var KT, ju, jv, KU, KV, KW, KX, KY, jw, KZ, jx, K0, jy, K1, jz, K2 int32
	var jA, K3, jB, K4, jC, K5, jD, K6, jE, K7, jF, K8, jG, K9, jH, La int32
	var jI, Lb, jJ, Lc, jK, jL, bA, ap, Ld, Le, Lf, Lg, aq, Lh, Li, ar int32
	var jM, jN, jO, l, Lj, Lk, Ll, jP, Lm, Ln, r, Lo, K, bB, jQ, bC int32
	var Lp, Lq, Lr, bD, bE, bF, Ls, Lt, jR, jS, Lu, Lv, Lw, jT, jU, bG int32
	var as, Lx, Ly, Lz, LA, L, LB, jV, at, jW, jX, LC, jY, LD, jZ, j0 int32
	var LE, LF, LG, LH, j1, LI, j2, j3, LJ, LK, LL, LM, LN, LO, LP, j4 int32
	var LQ, j5, j6, LR, LS, LT, LU, LV, j7, LW, j8, j9, LX, LY, LZ, L0 int32
	var L2, ka, L3, kb, kc, L5, L6, L8, L9, Ma, kd, Mb, ke, kf, Mc, Md int32
	var Me, Mf, Mg, kg, Mh, kh, ki, Mi, Mj, Mk, Ml, Mm, kj, Mn, kk, kl int32
	var Mo, Mp, Mq, Mr, Ms, km, Mt, kn, ko, Mu, Mv, Mw, Mx, My, kp, Mz int32
	var kq, kr, MA, MB, MC, MD, ME, ks, MF, kt, ku, MG, MH, MI, MJ, kv int32
	var MK, kw, kx, ML, MM, MN, MO, MP, ky, MQ, kz, kA, MR, MS, MT, MU int32
	var MV, kB, MW, kC, kD, MX, MY, MZ, M0, M1, kE, M2, kF, kG, M3, M4 int32
	var M5, M6, kH, M7, kI, kJ, M8, M9, Na, Nb, Nc, kK, Nd, kL, kM, Ne int32
	var Nf, Ng, Nh, Ni, kN, Nj, kO, kP, Nk, Nl, Nm, Nn, No, kQ, Np, kR int32
	var kS, Nq, Nr, Ns, Nt, Nu, kT, Nv, kU, kV, Nw, Nx, Ny, Nz, NA, kW int32
	var NB, kX, kY, NC, ND, NE, NF, NG, kZ, NH, k0, k1, NI, NJ, NK, NL int32
	var NM, k2, NN, k3, k4, NO, NP, NQ, NR, NS, NT, k5, NU, k6, k7, NV int32
	var NW, NX, NY, NZ, k8, N0, k9, la, N1, N2, N3, N4, N5, lb, N6, lc int32
	var ld, N7, N8, N9, Oa, Ob, le, Oc, lf, lg, Od, Oe, Of, Og, Oh, lh int32
	var Oi, li, lj, Oj, Ok, Ol, Om, On, lk, Oo, ll, lm, Op, Oq, Or, Os int32
	var Ot, ln, Ou, lo, lp, Ov, Ow, Ox, Oy, Oz, lq, OA, lr, ls, OB, OC int32
	var OD, OE, lt, OF, lu, lv, OG, OH, OI, OJ, OK, lw, OL, lx, ly, OM int32
	var ON, OO, OP, OQ, lz, OR, lA, lB, OS, OT, OU, OV, OW, lC, OX, lD int32
	var lE, OY, OZ, O0, O1, O2, lF, O3, lG, lH, O4, O5, O6, O7, lI, O8 int32
	var lJ, lK, O9, Pa, Pb, Pc, lL, Pd, lM, lN, Pe, Pf, Pg, Ph, Pi, lO int32
	var Pj, lP, lQ, Pk, Pl, Pm, Pn, lR, Po, lS, lT, Pp, Pq, Pr, Ps, Pt int32
	var lU, Pu, lV, lW, Pv, Pw, Px, Py, Pz, lX, PA, lY, lZ, PB, PC, PD int32
	var PE, PF, l4, PG, l5, l6, PH, PI, PJ, PK, PL, l7, PM, l8, l9, PN int32
	var PO, PP, PQ, PR, ma, PS, mb, mc, PT, PU, PV, PW, PX, md, PY, me int32
	var mf, PZ, P0, P1, P2, P3, mg, P4, mh, mi, P5, P6, P7, P8, P9, mj int32
	var Qa, mk, ml, Qb, Qc, Qd, Qe, Qf, mm, Qg, mn, mo, Qh, Qi, Qj, Qk int32
	var Ql, mp, Qm, mq, mr, Qn, Qo, Qp, Qq, Qr, ms, Qs, mt, mu, Qt, Qu int32
	var Qv, Qw, Qx, mv, Qy, mw, mx, Qz, QA, QB, QC, QD, my, QE, mz, mA int32
	var QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, mB, QQ, mC, mD, QR int32
	var QS, QT, QU, QV, mE, QW, mF, mG, QX, QY, QZ, Q0, Q1, mH, Q2, mI int32
	var mJ, Q3, Q4, Q5, Q6, Q7, mK, Q8, mL, mM, Q9, Ra, Rb, Rc, Rd, mN int32
	var Re, mO, mP, Rf, Rg, Rh, Ri, Rj, mQ, Rk, mR, mS, Rl, Rm, Rn, Ro int32
	var Rp, mT, Rq, mU, mV, Rr, Rs, Rt, Ru, Rv, mW, Rw, mX, mY, Rx, Ry int32
	var Rz, RA, RB, mZ, RC, m0, m1, RD, RE, RF, RG, RH, m2, RI, m3, m4 int32
	var RJ, RK, RL, RM, RN, m5, RO, m6, m7, RP, RQ, RR, RS, RT, m8, RU int32
	var m9, na, RV, RW, RX, RY, RZ, nb, R0, nc, nd, R1, R2, R3, R4, R5 int32
	var ne, R6, nf, ng, R7, R8, R9, Sa, Sb, nh, Sc, ni, nj, Sd, Se, Sf int32
	var Sg, Sh, nk, Si, nl, nm, Sj, Sk, Sl, Sm, Sn, nn, So, no, np, Sp int32
	var Sq, Sr, Ss, St, nq, Su, nr, ns, Sv, Sw, Sx, Sy, Sz, nt, SA, nu int32
	var nv, SB, SC, SD, SE, SF, nw, SG, nx, ny, SH, SI, SJ, SK, SL, nz int32
	var SM, nA, nB, SN, SO, SP, SQ, SR, nC, SS, nD, nE, ST, SU, SV, SW int32
	var SX, nF, SY, nG, nH, SZ, S0, S1, S2, S3, nI, S4, nJ, nK, S5, S6 int32
	var S7, S8, S9, nL, Ta, nM, nN, Tb, Tc, Td, Te, Tf, nO, Tg, nP, nQ int32
	var Th, Ti, Tj, Tk, Tl, Tm, Tn, To, Tp, nR, Tq, nS, nT, Tr, Ts, Tt int32
	var Tu, Tv, nU, Tw, nV, nW, Tx, Ty, Tz, TA, TB, nX, TC, nY, nZ, TD int32
	var TE, TF, TG, TH, n0, TI, n1, n2, TJ, TK, TL, TM, TN, n3, TO, n4 int32
	var n5, TP, TQ, TR, TS, TT, n6, TU, n7, n8, TV, TW, TX, TY, TZ, n9 int32
	var T0, oa, ob, T1, T2, T3, T4, T5, oc, T6, od, oe, T7, T8, T9, Ua int32
	var Ub, of, Uc, og, oh, Ud, Ue, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um, Un int32
	var Uo, Up, oi, Uq, oj, ok, Ur, Us, Ut, Uu, Uv, ol, Uw, om, on, Ux int32
	var Uy, Uz, UA, UB, oo, UC, op, oq, UD, UE, UF, UG, UH, or, UI, os int32
	var ot, UJ, UK, UL, UM, UN, ou, UO, ov, ow, UP, UQ, UR, US, UT, ox int32
	var UU, oy, oz, UV, UW, UX, UY, UZ, oA, U0, oB, oC, U1, U2, U3, U4 int32
	var U5, U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, oD, Vf, oE, oF, Vg, Vh int32
	var Vi, Vj, oG, Vk, oH, oI, Vl, Vm, Vn, Vo, Vp, oJ, Vq, oK, oL, Vr int32
	var Vs, Vt, Vu, Vv, oM, Vw, oN, oO, Vx, Vy, Vz, VA, VB, oP, VC, oQ int32
	var oR, VD, VE, VF, VG, VH, oS, VI, oT, oU, VJ, VK, oV, oW, oX, bH int32
	var au, VL, VM, VN, VO, N, VP, oY, av, oZ, o0, VQ, o1, VR, o2, o3 int32
	var VS, VT, VU, VV, VW, o4, VX, o5, o6, VY, VZ, V0, V1, V2, o7, V3 int32
	var o8, o9, V4, V5, V6, V7, V8, pa, V9, pb, pc, Wa, Wb, Wc, Wd, We int32
	var pd, Wf, pe, pf, Wg, Wh, Wi, Wj, Wk, pg, Wl, ph, pi, Wm, Wn, Wo int32
	var Wp, Wq, Wr, Ws, Wt, Wu, pj, Wv, pk, pl, Ww, Wx, Wy, Wz, WA, pm int32
	var WB, pn, po, WC, WD, WE, WF, WG, pp, WH, pq, pr, WI, WJ, WK, WL int32
	var WM, ps, WN, pt, pu, WO, WP, WQ, WR, WS, pv, WT, pw, px, WU, WV int32
	var WW, WX, py, WY, pz, pA, WZ, W0, W1, W2, pB, W3, pC, pD, W4, W5 int32
	var W6, W7, pE, W8, pF, pG, W9, Xa, Xb, Xc, pH, Xd, pI, pJ, Xe, Xf int32
	var Xg, pK, pL, bI, aw, Xh, Xi, Xj, Xk, ax, Xl, Xm, ay, pM, pN, pO int32
	var Xn, pP, Xo, pQ, pR, Xp, Xq, Xr, Xs, pS, Xt, pT, pU, Xu, Xv, pV int32
	var pW, Xw, pX, pY, pZ, Xx, p0, p1, p2, Xy, p3, Xz, p4, p5, bJ, az int32
	var XA, XB, XC, XD, aA, XE, XF, aB, p6, p7, p8, x, XG, XH, p9, XI int32
	var XJ, s, XK, O, bK, qa, bL, XL, XM, XN, bM, bN, bO, XO, XP, qb int32
	var qc, XQ, XR, qd, XS, qe, qf, XT, XU, XV, qg, qh, bP, aC, XW, XX int32
	var XY, XZ, aD, X0, X1, aE, qi, qj, qk, ql, X2, qm, X3, X4, qn, X5 int32
	var X6, t, X7, P, bQ, qo, bR, X8, X9, Ya, bS, bT, bU, Yb, Yc, qp int32
	var qq, Yd, Ye, qr, Yf, qs, qt, Yg, Yh, bV, Yi, Yj, Yk, aF, Yl, qu int32
	var Ym, qv, Yn, Yo, qw, Yp, qx, qy, Yq, Yr, Ys, Yt, qz, Yu, qA, qB int32
	var Yv, Yw, qC, qD, qE, qF, bW, aG, Yx, Yy, Yz, aH, aI, YA, YB, YC int32
	var qG, YD, qH, qI, YE, YF, YG, YH, qJ, YI, qK, qL, YJ, YK, qM, qN int32
	var qO, bX, YL, bY, bZ, YM, YN, Q, qP, qQ, YO, qR, YP, YQ, qS, YR int32
	var qT, qU, YS, YT, YU, YV, qV, YW, qW, qX, YX, YY, YZ, Y0, qY, Y1 int32
	var qZ, q0, Y2, Y3, Y4, Y5, q1, Y6, q2, q3, Y7, Y8, Y9, Za, q4, Zb int32
	var q5, q6, Zc, Zd, Ze, Zf, q7, Zg, q8, q9, Zh, Zi, Zj, Zk, ra, Zl int32
	var rb, rc, Zm, Zn, aJ, rd, Zo, Zp, re, Zq, rf, rg, Zr, Zs, Zt, Zu int32
	var rh, Zv, ri, rj, Zw, Zx, Zy, rk, rl, Zz, rm, ZA, rn, ZB, ro, ZC int32
	var rp, ZD, rq, rr, ZE, ZF, rs, ZG, rt, ZH, ru, ZI, rv, b0, ZJ, rw int32
	var ZK, rx, aK, ZL, ry, ZM, rz, ZN, rA, ZO, rB, ZP, rC, ZQ, rD, ZR int32
	var rE, ZS, rF, ZT, rG, ZU, rH, ZV, rI, ZW, rJ, ZX, rK, ZY, rL, ZZ int32
	var rM, Z0, rN, Z1, rO, Z2, rP, Z3, rQ, Z4, rR, Z5, rS, rT, b1, aL int32
	var Z6, Z7, Z8, Z9, aM, aaa, aab, aN, rU, rV, rW, f, aO, aP, aac, rX int32
	var aad, aae, u, aaf, R, b2, rY, b3, aag, aah, aai, b4, b5, b6, aaj, aak int32
	var rZ, r0, aal, aam, r1, aan, r2, r3, aao, aap, aaq, aar, r4, aas, r5, r6 int32
	var aat, aau, aav, r7, aaw, r8, aax, r9, aay, sa, aaz, sb, sc, b7, aQ, aaA int32
	var aaB, aaC, aaD, aR, aaE, aaF, aS, sd, se, sf, B, aaG, aaH, sg, aaI, aaJ int32
	var v, aaK, S, b8, sh, b9, aaL, aaM, aaN, ca, cb, cc, aaO, aaP, si, sj int32
	var aaQ, aaR, sk, aaS, sl, sm, aaT, aaU, aaV, aaW, aaX, sn, aaY, so, sp, aaZ int32
	var aa0, aa1, sq, aa2, aa3, aa4, sr, aa5, ss, aa6, aa7, aa8, st, aa9, su, aba int32
	var abb, abc, sv, abd, sw, abe, abf, abg, sx, abh, sy, abi, abj, abk, abl, abm int32
	var abn, abo, abp, abq, abr, abs, abt int32
	var h, sz, abu, abv, abw, abx, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH int64
	var abI, abJ, abK, abL, abM, abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX int64
	var abY, abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, acc, acd int64
	var ace, acf, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr, acs, act int64
	var acu, acv, acw, acx, acy, acz, acA, acB, acC, acD, acE, acF, acG, acH, acI, acJ int64
	var acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, acW, acX, sA, aT int64
	var acY, sB, acZ, ac0, sC, aU, ac1, sD, sE, sF, ac2, ac3, sG, sH, sI, ac4 int64
	var ac5, sJ, sK, sL, ac6, ac7, sM, sN, sO, ac8, ac9, sP, sQ, sR, ada, adb int64
	var sS, sT, sU, adc, add, sV, sW, sX, ade, adf, sY, sZ, s0, adg, adh, s1 int64
	var s2, s3, adi, adj, s4, s5, s6, adk, adl, s7, s8, s9, adm, adn, ta, tb int64
	var tc, ado, adp, td, te, tf, adq, adr, tg, th, ti, ads, adt, tj, tk, tl int64
	var adu, adv, tm, tn, to, adw, adx, tp, tq, tr, ady, adz, ts, tt, tu, adA int64
	var adB, tv, adC, adD, tw, tx, ty, adE, adF, adG, adH, tz, adI, tA, adJ, adK int64
	var adL, adM, tB, tC, tD, y, tE, tF, tG, tH, adN, adO, cd, adP, adQ, adR int64
	var adS, adT, adU, tI, tJ, adV, adW, tK, adX, adY, adZ, ad0, ad1, ad2, tL, tM int64
	var ad3, ad4, ad5, ad6, ad7, ad8, tN, ad9, aea, ce, tO, tP, aeb, aec, tQ, tR int64
	var tS, aed, aee, aef, aeg, aeh, aei, aej, aek, ael, tT, tU, tV, aem, aen, aeo int64
	var aep, aeq, aer, aes, tW, tX, tY, tZ, t0, aet, aeu, aev, aew, aex, t1, aey int64
	var aez, aeA, aeB, t2, aeC, t3, aeD, aeE, aeF, t4, z, t5, t6, aeG, aeH, aeI int64
	var aeJ, aeK, aeL, aeM, t7, aeN, aeO, aeP, aeQ, t8, t9, cf, aeR, aeS, aeT, aeU int64
	var aeV, aeW, aeX, ua, ub, uc, A, ud, ue, uf, ug, aeY, aeZ, cg, ae0, ae1 int64
	var ae2, ae3, uh, ui, ae4, ae5, uj, uk, ae6, ae7, ul, ae8, ae9, afa, afb, n int64
	var um, un, uo, afc, afd, ch, afe, aff, afg, ci, afh, afi, afj, aV, up, uq int64
	var aW, ur, us, ut, uu, uv, uw, ux, afk, afl, uy, uz, afm, uA, uB, uC int64
	var uD, uE, afn, uF, afo, afp, uG, aX, uH, uI, afq, afr, uJ, aY, uK, uL int64
	var afs, aft, uM, aZ, uN, uO, afu, afv, uP, a0, uQ, uR, afw, afx, afy, afz int64
	var cj, afA, afB, afC, afD, afE, uS, uT, afF, afG, a1, uU, uV, afH, uW, afI int64
	var afJ, afK, uX, afL, afM, afN, afO, a2, uY, afP, afQ, afR, afS, afT, afU, uZ int64
	var u0, afV, afW, u1, afX, afY, u2, u3, afZ, u4, af0, af1, af2, af3, af4, af5 int64
	var af6, af7, af8, af9, aga, u5, agb, agc, agd, age, agf, agg, agh, u6, agi, agj int64
	var agk, agl, agm, agn, ago, u7, agp, agq, u8, agr, ags, agt, agu, agv, agw, agx int64
	var u9, agy, agz, va, agA, agB, agC, agD, agE, agF, agG, vb, agH, agI, vc, agJ int64
	var agK, agL, agM, agN, agO, agP, vd, agQ, agR, ve, agS, agT, agU, agV, agW, agX int64
	var agY, vf, agZ, ag0, vg, ag1, ag2, ag3, ag4, ag5, ag6, ag7, vh, ag8, ag9, vi int64
	var aha, ahb, ahc, ahd, ahe, ahf, ahg, vj, ahh, ahi, vk, ahj, ahk, ahl, ahm, ahn int64
	var aho, ahp, vl, ahq, ahr, vm, ahs, aht, ahu, ahv, ahw, ahx, ahy, vn, ahz, ahA int64
	var vo, a3, vp, vq, ahB, ahC, vr, ahD, ahE, ahF, ahG, ahH, ahI, ahJ, vs, ahK int64
	var ahL, vt, ahM, ahN, ahO, ahP, ahQ, ahR, ahS, vu, ahT, ahU, vv, ahV, ahW, ahX int64
	var ahY, ahZ, ah0, ah1, vw, ah2, ah3, vx, vy, C, vz, vA, ah4, ah5, vB, ah6 int64
	var ah7, ah8, ah9, aia, aib, aic, vC, aid, aie, vD, aif, aig, aih, aii, aij, aik int64
	var ail, vE, aim, ain, vF, aio, aip, aiq, air, ais, ait, aiu, vG, aiv, aiw, vH int64
	var aix, aiy, aiz, aiA, aiB, aiC, aiD, vI, aiE, aiF, vJ, aiG, aiH, aiI, aiJ, aiK int64
	var aiL, aiM, vK, aiN, aiO, vL, aiP, aiQ, aiR, aiS, aiT, aiU, aiV, vM, aiW, aiX int64
	var vN, aiY, aiZ, ai0, ai1, ai2, ai3, ai4, vO, ai5, ai6, vP, vQ, vR, vS, vT int64
	var ai7, ai8, ai9, aja, ajb, ajc, ajd, vU, aje, ajf, vV, ajg, ajh, aji, ajj, ajk int64
	var ajl, ajm, vW, ajn, ajo, vX, ajp, ajq, ajr, ajs, ajt, aju, ajv, vY, ajw, ajx int64
	var vZ, ajy, ajz, ajA, ajB, ajC, ajD, ajE, v0, ajF, ajG, v1, ajH, ajI, ajJ, ajK int64
	var ajL, ajM, ajN, v2, ajO, ajP, v3, ajQ, ajR, ajS, ajT, ajU, ajV, ajW, v4, ajX int64
	var ajY, v5, ajZ, aj0, aj1, aj2, aj3, aj4, aj5, v6, aj6, aj7, v7, aj8, aj9, aka int64
	var akb, akc, akd, ake, v8, akf, akg, v9, a4, wa, wb, akh, aki, wc, akj, akk int64
	var akl, akm, akn, ako, akp, wd, akq, akr, we, aks, akt, aku, akv, akw, akx, aky int64
	var wf, akz, akA, wg, akB, akC, akD, akE, akF, akG, akH, wh, akI, akJ, wi, akK int64
	var akL, akM, akN, akO, akP, akQ, wj, akR, akS, wk, a5, wl, wm, akT, akU, wn int64
	var wo, D, wp, wq, akV, akW, wr, akX, akY, akZ, ak0, ak1, ak2, ak3, ws, ak4 int64
	var ak5, wt, wu, E, wv, ww, ak6, ak7, wx, ak8, ak9, ala, alb, alc, ald, ale int64
	var wy, alf, alg, wz, alh, ali, alj, alk, all, alm, aln, wA, alo, alp, wB, alq int64
	var alr, als, alt, alu, alv, alw, wC, alx, aly, wD, alz, alA, alB, alC, alD, alE int64
	var alF, wE, alG, alH, wF, alI, alJ, alK, alL, alM, alN, alO, wG, alP, alQ, wH int64
	var alR, alS, alT, alU, alV, alW, alX, wI, alY, alZ, wJ, al0, al1, al2, al3, al4 int64
	var al5, al6, wK, al7, al8, wL, al9, ama, amb, amc, amd, ame, amf, wM, amg, amh int64
	var wN, ami, amj, amk, aml, amm, amn, amo, wO, amp, amq, wP, amr, ams, amt, amu int64
	var amv, amw, amx, wQ, amy, amz, wR, amA, amB, amC, amD, amE, amF, amG, wS, amH int64
	var amI, wT, amJ, amK, amL, amM, amN, amO, amP, wU, amQ, amR, wV, amS, amT, amU int64
	var amV, amW, amX, amY, wW, amZ, am0, wX, am1, am2, am3, am4, am5, am6, am7, wY int64
	var am8, am9, ana, anb, anc, and, ane, wZ, anf, ang, anh, ani, anj, ank, anl, w0 int64
	var anm, ann, ano, anp, anq, anr, ans, w1, ant, anu, w2, anv, anw, anx, anz, anA int64
	var anB, anC, w3, anD, anE, w4, anF, anG, anH, anI, anJ, anK, anL, w5, anM, anN int64
	var w6, anO, anP, anQ, anR, anS, anT, anU, w7, anV, anW, w8, anX, anY, anZ, an0 int64
	var an1, an2, an3, w9, an4, an5, xa, an6, an7, an8, an9, aoa, aob, aoc, xb, aod int64
	var aoe, xc, aof, aog, aoh, aoi, aoj, aok, aol, xd, aom, aon, xe, aoo, aop, aoq int64
	var aor, aos, aot, aou, xf, aov, aow, xg, aox, aoy, aoz, aoA, aoB, aoC, aoD, xh int64
	var aoE, aoF, xi, aoG, aoH, aoI, aoJ, aoK, aoL, aoM, xj, aoN, aoO, xk, aoP, aoQ int64
	var aoR, aoS, aoT, aoU, aoV, xl, aoW, aoX, xm, aoY, aoZ, ao0, ao1, ao2, ao3, ao4 int64
	var xn, ao5, ao6, xo, ao7, ao8, ao9, apa, apb, apc, apd, xp, ape, apf, xq, apg int64
	var aph, api, apj, apk, apl, apm, xr, apn, apo, xs, app, apq, apr, aps, apt, apu int64
	var apv, xt, apw, apx, xu, apy, apz, apA, apB, apC, apD, apE, xv, apF, apG, xw int64
	var apH, apI, apJ, apK, apL, apM, apN, xx, apO, apP, xy, apQ, apR, apS, apT, apU int64
	var apV, apW, xz, apX, apY, xA, apZ, ap0, ap1, ap2, ap3, ap4, ap5, xB, ap6, ap7 int64
	var xC, ap8, ap9, aqa, aqb, aqc, aqd, aqe, xD, aqf, aqg, xE, aqh, aqi, aqj, aqk int64
	var aql, aqm, aqn, xF, aqo, aqp, xG, aqq, aqr, aqs, aqt, aqu, aqv, aqw, xH, aqx int64
	var aqy, xI, aqz, aqA, aqB, aqC, aqD, aqE, aqF, xJ, aqG, aqH, xK, aqI, aqJ, aqK int64
	var aqL, aqM, aqN, aqO, xL, aqP, aqQ, xM, aqR, aqS, aqT, aqU, aqV, aqW, aqX, xN int64
	var aqY, aqZ, xO, aq0, aq1, aq2, aq3, aq4, aq5, aq6, xP, aq7, aq8, xQ, aq9, ara int64
	var arb, arc, ard, are, arf, xR, arg, arh, ari, arj, ark, arl, arm, xS, arn, aro int64
	var arp, arq, arr, ars, art, xT, aru, arv, xU, arw, arx, ary, arz, arA, arB, arC int64
	var xV, arD, arE, xW, arF, arG, arH, arI, arJ, arK, arL, xX, arM, arN, xY, arO int64
	var arP, arQ, arR, arS, arT, arU, xZ, arV, arW, x0, arX, arY, arZ, ar0, ar1, ar2 int64
	var ar3, x1, ar4, ar5, x2, ar6, ar7, ar8, ar9, asa, asb, asc, x3, asd, ase, x4 int64
	var asf, asg, ash, asi, asj, ask, asl, x5, asm, asn, x6, aso, asp, asq, asr, ass int64
	var ast, asu, x7, asv, asw, x8, asx, asy, asz, asA, asB, asC, asD, x9, asE, asF int64
	var ya, asG, asH, asI, asJ, asK, asL, asM, yb, asN, asO, asP, asQ, asR, asS, asT int64
	var yc, asU, asV, asW, asX, asY, asZ, as0, yd, as1, as2, as3, as4, as5, as6, as7 int64
	var ye, as8, as9, ata, atb, atc, atd, ate, yf, atf, atg, yg, ath, ati, atj, atk int64
	var atl, atm, atn, yh, ato, atp, yi, atq, atr, ats, att, atu, atv, atw, yj, atx int64
	var aty, yk, atz, atA, atB, atC, atD, atE, atF, yl, atG, atH, ym, atI, atJ, atK int64
	var atL, atM, atN, atO, yn, atP, atQ, yo, atR, atS, atT, atU, atV, atW, atX, yp int64
	var atY, atZ, yq, at0, at1, at2, at3, at4, at5, at6, yr, at7, at8, ys, at9, aua int64
	var aub, auc, aud, aue, auf, yt, aug, auh, aui, auj, auk, aul, aum, yu, aun, auo int64
	var aup, auq, aur, aus, aut, yv, auu, auv, auw, aux, auy, auz, auA, yw, auB, auC int64
	var auD, auE, auF, auG, auH, yx, a6, yy, yz, auI, auJ, yA, a7, yB, yC, auK int64
	var auL, yD, auM, auN, auO, auP, auQ, auR, auS, yE, auT, auU, yF, auV, auW, auX int64
	var auY, auZ, au0, au1, yG, au2, au3, yH, au4, au5, au6, au7, au8, au9, ava, yI int64
	var avb, avc, yJ, avd, ave, avf, avg, avh, avi, avj, yK, avk, avl, avm, avn, yL int64
	var avo, avp, avq, avr, avs, avt, avu, yM, avv, avw, yN, avx, avy, avz, avA, avB int64
	var avC, avD, yO, avE, avF, yP, avG, avH, avI, avJ, avK, avL, avM, yQ, avN, avO int64
	var yR, avP, avQ, avR, avS, avT, avU, avV, yS, avW, avX, yT, avY, avZ, av0, av1 int64
	var av2, av3, av4, yU, av5, av6, yV, av7, av8, av9, awa, awb, awc, awd, yW, awe int64
	var awf, awg, awh, awi, awj, awk, yX, awl, awm, awn, awo, awp, awq, awr, yY, aws int64
	var awt, yZ, awu, awv, aww, awx, awy, awz, awA, y0, awB, awC, y1, awD, awE, awF int64
	var awG, awH, awI, awJ, y2, awK, awL, y3, awM, awN, awO, awP, awQ, awR, awS, y4 int64
	var awT, awU, y5, awV, awW, awX, awY, awZ, aw0, aw1, y6, aw2, aw3, y7, a8, y8 int64
	var y9, aw4, aw5, za, a9, zb, zc, aw6, aw7, aw8, aw9, zd, ze, zf, axa, axb int64
	var ck, axc, axd, axe, axf, axg, axh, axi, axj, zg, zh, axk, zi, axl, axm, axn int64
	var zj, axo, axp, axq, axr, zk, zl, axs, zm, axt, axu, axv, zn, axw, axx, zo int64
	var zp, cl, axy, axz, axA, axB, cm, w, zq, zr, axC, zs, zt, o, zu, axD int64
	var axE, axF, axG, zv, zw, zx, axH, axI, axJ, axK, axL, axM, axN, axO, axP, axQ int64
	var axR, axS, axT, axU, axV, axW, axX, axY, F, axZ, ax0, ax1, ax2, ax3, zy, zz int64
	var ax4, zA, ax5, ax6, ax7, zB, ax8, ax9, aya, ayb, ayc, ayd, aye, zC, zD, ayf int64
	var zE, ayg, ayh, ayi, zF, ayj, ayk, zG, ayl, aym, cn, ayn, ayo, ayp, ayq, ayr int64
	var ays, ayt, ayu, ayv, ayw, ayx, ayy, ayz, ayA, ayB, ayC, ayD, ayE, ayF, ayG, ayH int64
	var ayI, ayJ, ayK, ayL, ayM, ayN, ayO, ayP, ayQ, ayR, ayS, zH, zI, ayT, ayU, zJ int64
	var ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2, ay3, ay4, ay5, ay6, ay7, ay8, ay9, aza float64
	var azb, azc, azd, aze, azf, azg, azh, azi, azj, azk, zK, zL, zM, zN, co, azl float64
	var zO, zP, zQ, zR, cp, azm, zS, azn, azo, azp, zT, azq, azr, azs, zU, zV float64
	var zW, zX, cq, azt, azu, azv, azw, azx, azy, azz, azA, azB, azC, azD, azE, azF float64
	var azG, azH, azI, azJ, azK, azL, azM, azN, azO, azP, zY, zZ, azQ, azR, azS, azT float64
	var azU, azV, azW, azX, azY, azZ, az0, az1, az2, az3, az4, az5, az6, az7, az8, az9 float64
	var aAa, aAb, aAc, aAd, aAe, aAf, aAg, aAh, aAi, aAj, aAk, aAl, aAm, aAn, aAo, aAp float64
	var aAq, aAr, aAs, aAt, aAu, aAv, aAw, aAx, aAy, aAz, aAA, aAB, aAC, aAD, aAE, aAF float64
	var aAG, aAH, aAI, aAJ, aAK, aAL, aAM, aAN, aAO, aAP, aAQ, aAR, aAS, aAT, aAU, aAV float64
	var aAW, aAX, aAY, aAZ, aA0, aA1, aA2, aA3, aA4, aA5, aA6, aA7, aA8, aA9, aBa, aBb float64
	var aBc, aBd, aBe, aBf, aBg, aBh, aBi, aBj, aBk, aBl, aBm, aBn, aBo, aBp, aBq, aBr float64
	var aBs, aBt, aBu, aBv, aBw, aBx, aBy, aBz, aBA, aBB, aBC, aBD, aBE, aBF, aBG, aBH float64
	var aBI, aBJ, aBK, aBL, aBM, aBN, aBO, aBP, aBQ, aBR, aBS, aBT, aBU, aBV, aBW, aBX float64
	var aBY, aBZ, aB0, aB1, aB2, aB3, aB4, aB5, aB6, aB7, aB8, aB9, aCa, aCb, aCc, aCd float64
	var aCe, aCf, aCg, aCh, aCi, aCj, aCk, aCl, aCm, aCn, aCo, aCp, aCq, aCr, aCs, aCt float64
	var aCu, aCv, aCw, aCx, aCy, aCz, aCA, aCB, aCC, aCD, aCE, aCF, aCG, aCH, aCI, aCJ float64
	var aCK, aCL, aCM, aCN, aCO, aCP, aCQ, aCR, aCS, aCT, aCU, aCV, aCW, aCX, aCY, aCZ float64
	var aC0, aC1, aC2, aC3, aC4, aC5, aC6, aC7, aC8, aC9, aDa, aDb, aDc, aDd, aDe, aDf float64
	var aDg, aDh, aDi, aDj, aDk, aDl, aDm, aDn, aDo, aDp, aDq, aDr, aDs, aDt, aDu, aDv float64
	var aDw, aDx, aDy, aDz, aDA, z0, z1, z2, aDB, aDC, aDD, aDE, aDF, aDG, z3, z4 float64
	var cr, cs, aDH, aDI, ct, z5, z6, z7, aDJ, z8, cu, ba, aDK, aDL, z9, aDM float64
	var Aa, Ab, Ac, Ad, aDN float64
	Ae = m.G0
	b = Ae - 13664
	m.G0 = b
	if 33030144 <= uint32(b+11568) {
		goto b1
	}
	Af = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(Af-(b+11568)) < 131073 {
		goto b1
	}
	Fn474(m, b+11568)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
b1:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = h
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[29]))))
	bb = cv * 12
	T = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	Ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	if uint32(Ah) <= uint32(T) {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30]))) = T + cw
	Ai = *(*int32)(unsafe.Add(a, _consts[32]))
	Aj = 37
	*(*uint8)(unsafe.Add(a, uint32(Ai+int32(uint32(T)>>4)))) = uint8(Aj)
	c = T
dl:
	Al = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(Al+c))) = l1
	U = c + 32
	cx = 0
dm:
	cy = 0
	Am = *(*int32)(unsafe.Add(a, _consts[33]))
	cz = Am + U
	*(*uint8)(unsafe.Add(a, uint32(cz+-16))) = uint8(cy)
	sz = 0
	*(*int64)(unsafe.Add(a, uint32(cz+-24))) = sz
	An = *(*int32)(unsafe.Add(a, _consts[33]))
	cA = An + U
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(cA+-8))) = sz
	bc = cx + 2
	if 242 != bc {
		U = U + 32
		cx = bc
		goto dm
	}
	Ao = 0
	Ap = *(*int32)(unsafe.Add(a, _consts[33]))
	cB = Ap + c + bc<<4
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cB)+16)) = uint8(Ao)
	Aq = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(Aq+c)+4)) = 243
	cC = 0
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	cD = Fn1981(m, cC, 6)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, _consts[33]))
	cE = cD + Ar
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE))) = e + 99
	As = 0
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	d = c + g
	At = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(At)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(cD)
	cF = *(*int32)(unsafe.Add(a, _consts[35]))
	if cF == As {
		goto b2
	}
	if uint32(c) < uint32(cF) {
		goto dn
	}
	Au = *(*int32)(unsafe.Add(a, _consts[37]))
	cG = int32(uint32(c) >> 5)
	cH = Au + cG&134217472 + cG&224
	abu = *(*int64)(unsafe.Add(a, uint32(cH)))
	abv = *(*int64)(unsafe.Add(a, uint32(cH)+16))
	if abu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abv^-1) == 0 {
		goto b2
	}
dn:
	Av = *(*int32)(unsafe.Add(a, _consts[36]))
	Aw = 1
	*(*uint8)(unsafe.Add(a, uint32(Av+int32(uint32(c)>>9)))) = uint8(Aw)
b2:
	cI = 0
	cJ = Fn1981(m, cI, 6)
	a = m.M
	Ax = *(*int32)(unsafe.Add(a, _consts[33]))
	cK = cJ + Ax
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cK))) = e + 104
	Ay = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(Ay)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(cJ)
	Az = 0
	cL = *(*int32)(unsafe.Add(a, _consts[35]))
	if cL == Az {
		goto b3
	}
	if uint32(c) < uint32(cL) {
		goto do
	}
	AA = *(*int32)(unsafe.Add(a, _consts[37]))
	cM = int32(uint32(c) >> 5)
	cN = AA + cM&134217472 + cM&224
	abw = *(*int64)(unsafe.Add(a, uint32(cN)))
	abx = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if abw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abx^-1) == 0 {
		goto b3
	}
do:
	AB = *(*int32)(unsafe.Add(a, _consts[36]))
	AC = 1
	*(*uint8)(unsafe.Add(a, uint32(AB+int32(uint32(c)>>9)))) = uint8(AC)
b3:
	cO = 0
	cP = Fn1981(m, cO, 6)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, _consts[33]))
	cQ = cP + AD
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e + 112
	AE = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3232)) = uint8(AE)
	*(*float64)(unsafe.Add(a, uint32(d)+3224)) = base.F64_convert_i32_u(cP)
	AF = 0
	cR = *(*int32)(unsafe.Add(a, _consts[35]))
	if cR == AF {
		goto b4
	}
	if uint32(c) < uint32(cR) {
		goto dp
	}
	AG = *(*int32)(unsafe.Add(a, _consts[37]))
	cS = int32(uint32(c) >> 5)
	cT = AG + cS&134217472 + cS&224
	aby = *(*int64)(unsafe.Add(a, uint32(cT)))
	abz = *(*int64)(unsafe.Add(a, uint32(cT)+16))
	if aby&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abz^-1) == 0 {
		goto b4
	}
dp:
	AH = *(*int32)(unsafe.Add(a, _consts[36]))
	AI = 1
	*(*uint8)(unsafe.Add(a, uint32(AH+int32(uint32(c)>>9)))) = uint8(AI)
b4:
	cU = 0
	cV = Fn1981(m, cU, 6)
	a = m.M
	AJ = *(*int32)(unsafe.Add(a, _consts[33]))
	cW = cV + AJ
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(cW))) = e + 117
	AK = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(AK)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = base.F64_convert_i32_u(cV)
	AL = 0
	cX = *(*int32)(unsafe.Add(a, _consts[35]))
	if cX == AL {
		goto b5
	}
	if uint32(c) < uint32(cX) {
		goto dq
	}
	AM = *(*int32)(unsafe.Add(a, _consts[37]))
	cY = int32(uint32(c) >> 5)
	cZ = AM + cY&134217472 + cY&224
	abA = *(*int64)(unsafe.Add(a, uint32(cZ)))
	abB = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if abA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abB^-1) == 0 {
		goto b5
	}
dq:
	AN = *(*int32)(unsafe.Add(a, _consts[36]))
	AO = 1
	*(*uint8)(unsafe.Add(a, uint32(AN+int32(uint32(c)>>9)))) = uint8(AO)
b5:
	AP = 0
	c0 = Fn1981(m, AP, 6)
	a = m.M
	AQ = *(*int32)(unsafe.Add(a, _consts[33]))
	c1 = c0 + AQ
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c1))) = e + 134
	AR = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+704)) = uint8(AR)
	*(*float64)(unsafe.Add(a, uint32(d)+696)) = base.F64_convert_i32_u(c0)
	AS = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if c2 == AS {
		goto b6
	}
	if uint32(c) < uint32(c2) {
		goto dr
	}
	AT = *(*int32)(unsafe.Add(a, _consts[37]))
	c3 = int32(uint32(c) >> 5)
	c4 = AT + c3&134217472 + c3&224
	abC = *(*int64)(unsafe.Add(a, uint32(c4)))
	abD = *(*int64)(unsafe.Add(a, uint32(c4)+16))
	if abC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abD^-1) == 0 {
		goto b6
	}
dr:
	AU = *(*int32)(unsafe.Add(a, _consts[36]))
	AV = 1
	*(*uint8)(unsafe.Add(a, uint32(AU+int32(uint32(c)>>9)))) = uint8(AV)
b6:
	AW = 0
	c5 = Fn1981(m, AW, 6)
	a = m.M
	AX = *(*int32)(unsafe.Add(a, _consts[33]))
	c6 = c5 + AX
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c6))) = e + 133
	AY = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+880)) = uint8(AY)
	*(*float64)(unsafe.Add(a, uint32(d)+872)) = base.F64_convert_i32_u(c5)
	AZ = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if c7 == AZ {
		goto b7
	}
	if uint32(c) < uint32(c7) {
		goto ds
	}
	A0 = *(*int32)(unsafe.Add(a, _consts[37]))
	c8 = int32(uint32(c) >> 5)
	c9 = A0 + c8&134217472 + c8&224
	abE = *(*int64)(unsafe.Add(a, uint32(c9)))
	abF = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	if abE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abF^-1) == 0 {
		goto b7
	}
ds:
	A1 = *(*int32)(unsafe.Add(a, _consts[36]))
	A2 = 1
	*(*uint8)(unsafe.Add(a, uint32(A1+int32(uint32(c)>>9)))) = uint8(A2)
b7:
	da = 0
	db = Fn1981(m, da, 6)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, _consts[33]))
	dc = db + A3
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dc))) = e + 143
	A4 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+928)) = uint8(A4)
	*(*float64)(unsafe.Add(a, uint32(d)+920)) = base.F64_convert_i32_u(db)
	A5 = 0
	dd = *(*int32)(unsafe.Add(a, _consts[35]))
	if dd == A5 {
		goto b8
	}
	if uint32(c) < uint32(dd) {
		goto dt
	}
	A6 = *(*int32)(unsafe.Add(a, _consts[37]))
	de = int32(uint32(c) >> 5)
	df = A6 + de&134217472 + de&224
	abG = *(*int64)(unsafe.Add(a, uint32(df)))
	abH = *(*int64)(unsafe.Add(a, uint32(df)+16))
	if abG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abH^-1) == 0 {
		goto b8
	}
dt:
	A7 = *(*int32)(unsafe.Add(a, _consts[36]))
	A8 = 1
	*(*uint8)(unsafe.Add(a, uint32(A7+int32(uint32(c)>>9)))) = uint8(A8)
b8:
	dg = 0
	dh = Fn1981(m, dg, 6)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, _consts[33]))
	di = dh + A9
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(di))) = e + 183
	Ba = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1824)) = uint8(Ba)
	*(*float64)(unsafe.Add(a, uint32(d)+1816)) = base.F64_convert_i32_u(dh)
	Bb = 0
	dj = *(*int32)(unsafe.Add(a, _consts[35]))
	if dj == Bb {
		goto b9
	}
	if uint32(c) < uint32(dj) {
		goto du
	}
	Bc = *(*int32)(unsafe.Add(a, _consts[37]))
	dk = int32(uint32(c) >> 5)
	dl = Bc + dk&134217472 + dk&224
	abI = *(*int64)(unsafe.Add(a, uint32(dl)))
	abJ = *(*int64)(unsafe.Add(a, uint32(dl)+16))
	if abI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abJ^-1) == 0 {
		goto b9
	}
du:
	Bd = *(*int32)(unsafe.Add(a, _consts[36]))
	Be = 1
	*(*uint8)(unsafe.Add(a, uint32(Bd+int32(uint32(c)>>9)))) = uint8(Be)
b9:
	dm = 0
	dn = Fn1981(m, dm, 6)
	a = m.M
	Bf = *(*int32)(unsafe.Add(a, _consts[33]))
	do = dn + Bf
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(do))) = e + 184
	Bg = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1872)) = uint8(Bg)
	*(*float64)(unsafe.Add(a, uint32(d)+1864)) = base.F64_convert_i32_u(dn)
	Bh = 0
	dp = *(*int32)(unsafe.Add(a, _consts[35]))
	if dp == Bh {
		goto ca
	}
	if uint32(c) < uint32(dp) {
		goto dv
	}
	Bi = *(*int32)(unsafe.Add(a, _consts[37]))
	dq = int32(uint32(c) >> 5)
	dr = Bi + dq&134217472 + dq&224
	abK = *(*int64)(unsafe.Add(a, uint32(dr)))
	abL = *(*int64)(unsafe.Add(a, uint32(dr)+16))
	if abK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abL^-1) == 0 {
		goto ca
	}
dv:
	Bj = *(*int32)(unsafe.Add(a, _consts[36]))
	Bk = 1
	*(*uint8)(unsafe.Add(a, uint32(Bj+int32(uint32(c)>>9)))) = uint8(Bk)
ca:
	Bl = 0
	ds = Fn1981(m, Bl, 6)
	a = m.M
	Bm = *(*int32)(unsafe.Add(a, _consts[33]))
	dt = ds + Bm
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dt))) = e + 161
	Bn = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1568)) = uint8(Bn)
	*(*float64)(unsafe.Add(a, uint32(d)+1560)) = base.F64_convert_i32_u(ds)
	Bo = 0
	du = *(*int32)(unsafe.Add(a, _consts[35]))
	if du == Bo {
		goto cb
	}
	if uint32(c) < uint32(du) {
		goto dw
	}
	Bp = *(*int32)(unsafe.Add(a, _consts[37]))
	dv = int32(uint32(c) >> 5)
	dw = Bp + dv&134217472 + dv&224
	abM = *(*int64)(unsafe.Add(a, uint32(dw)))
	abN = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	if abM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abN^-1) == 0 {
		goto cb
	}
dw:
	Bq = *(*int32)(unsafe.Add(a, _consts[36]))
	Br = 1
	*(*uint8)(unsafe.Add(a, uint32(Bq+int32(uint32(c)>>9)))) = uint8(Br)
cb:
	Bs = 0
	dx = Fn1981(m, Bs, 6)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, _consts[33]))
	dy = dx + Bt
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dy))) = e + 162
	Bu = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1584)) = uint8(Bu)
	*(*float64)(unsafe.Add(a, uint32(d)+1576)) = base.F64_convert_i32_u(dx)
	Bv = 0
	dz = *(*int32)(unsafe.Add(a, _consts[35]))
	if dz == Bv {
		goto cc
	}
	if uint32(c) < uint32(dz) {
		goto dx
	}
	Bw = *(*int32)(unsafe.Add(a, _consts[37]))
	dA = int32(uint32(c) >> 5)
	dB = Bw + dA&134217472 + dA&224
	abO = *(*int64)(unsafe.Add(a, uint32(dB)))
	abP = *(*int64)(unsafe.Add(a, uint32(dB)+16))
	if abO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abP^-1) == 0 {
		goto cc
	}
dx:
	Bx = *(*int32)(unsafe.Add(a, _consts[36]))
	By = 1
	*(*uint8)(unsafe.Add(a, uint32(Bx+int32(uint32(c)>>9)))) = uint8(By)
cc:
	Bz = 0
	dC = Fn1981(m, Bz, 6)
	a = m.M
	BA = *(*int32)(unsafe.Add(a, _consts[33]))
	dD = dC + BA
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dD))) = e + 164
	BB = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3744)) = uint8(BB)
	*(*float64)(unsafe.Add(a, uint32(d)+3736)) = base.F64_convert_i32_u(dC)
	BC = 0
	dE = *(*int32)(unsafe.Add(a, _consts[35]))
	if dE == BC {
		goto cd
	}
	if uint32(c) < uint32(dE) {
		goto dy
	}
	BD = *(*int32)(unsafe.Add(a, _consts[37]))
	dF = int32(uint32(c) >> 5)
	dG = BD + dF&134217472 + dF&224
	abQ = *(*int64)(unsafe.Add(a, uint32(dG)))
	abR = *(*int64)(unsafe.Add(a, uint32(dG)+16))
	if abQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abR^-1) == 0 {
		goto cd
	}
dy:
	BE = *(*int32)(unsafe.Add(a, _consts[36]))
	BF = 1
	*(*uint8)(unsafe.Add(a, uint32(BE+int32(uint32(c)>>9)))) = uint8(BF)
cd:
	BG = 0
	dH = Fn1981(m, BG, 6)
	a = m.M
	BH = *(*int32)(unsafe.Add(a, _consts[33]))
	dI = dH + BH
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dI))) = e + 165
	BI = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1616)) = uint8(BI)
	*(*float64)(unsafe.Add(a, uint32(d)+1608)) = base.F64_convert_i32_u(dH)
	BJ = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if dJ == BJ {
		goto ce
	}
	if uint32(c) < uint32(dJ) {
		goto dz
	}
	BK = *(*int32)(unsafe.Add(a, _consts[37]))
	dK = int32(uint32(c) >> 5)
	dL = BK + dK&134217472 + dK&224
	abS = *(*int64)(unsafe.Add(a, uint32(dL)))
	abT = *(*int64)(unsafe.Add(a, uint32(dL)+16))
	if abS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abT^-1) == 0 {
		goto ce
	}
dz:
	BL = *(*int32)(unsafe.Add(a, _consts[36]))
	BM = 1
	*(*uint8)(unsafe.Add(a, uint32(BL+int32(uint32(c)>>9)))) = uint8(BM)
ce:
	BN = 0
	dM = Fn1981(m, BN, 6)
	a = m.M
	BO = *(*int32)(unsafe.Add(a, _consts[33]))
	dN = dM + BO
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dN))) = e + 166
	BP = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3760)) = uint8(BP)
	*(*float64)(unsafe.Add(a, uint32(d)+3752)) = base.F64_convert_i32_u(dM)
	BQ = 0
	dO = *(*int32)(unsafe.Add(a, _consts[35]))
	if dO == BQ {
		goto cf
	}
	if uint32(c) < uint32(dO) {
		goto dA
	}
	BR = *(*int32)(unsafe.Add(a, _consts[37]))
	dP = int32(uint32(c) >> 5)
	dQ = BR + dP&134217472 + dP&224
	abU = *(*int64)(unsafe.Add(a, uint32(dQ)))
	abV = *(*int64)(unsafe.Add(a, uint32(dQ)+16))
	if abU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abV^-1) == 0 {
		goto cf
	}
dA:
	BS = *(*int32)(unsafe.Add(a, _consts[36]))
	BT = 1
	*(*uint8)(unsafe.Add(a, uint32(BS+int32(uint32(c)>>9)))) = uint8(BT)
cf:
	BU = 0
	dR = Fn1981(m, BU, 6)
	a = m.M
	BV = *(*int32)(unsafe.Add(a, _consts[33]))
	dS = dR + BV
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dS))) = e + 167
	BW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1696)) = uint8(BW)
	*(*float64)(unsafe.Add(a, uint32(d)+1688)) = base.F64_convert_i32_u(dR)
	BX = 0
	dT = *(*int32)(unsafe.Add(a, _consts[35]))
	if dT == BX {
		goto cg
	}
	if uint32(c) < uint32(dT) {
		goto dB
	}
	BY = *(*int32)(unsafe.Add(a, _consts[37]))
	dU = int32(uint32(c) >> 5)
	dV = BY + dU&134217472 + dU&224
	abW = *(*int64)(unsafe.Add(a, uint32(dV)))
	abX = *(*int64)(unsafe.Add(a, uint32(dV)+16))
	if abW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abX^-1) == 0 {
		goto cg
	}
dB:
	BZ = *(*int32)(unsafe.Add(a, _consts[36]))
	B0 = 1
	*(*uint8)(unsafe.Add(a, uint32(BZ+int32(uint32(c)>>9)))) = uint8(B0)
cg:
	B1 = 0
	dW = Fn1981(m, B1, 6)
	a = m.M
	B2 = *(*int32)(unsafe.Add(a, _consts[33]))
	dX = dW + B2
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dX))) = e + 168
	B3 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3792)) = uint8(B3)
	*(*float64)(unsafe.Add(a, uint32(d)+3784)) = base.F64_convert_i32_u(dW)
	B4 = 0
	dY = *(*int32)(unsafe.Add(a, _consts[35]))
	if dY == B4 {
		goto ch
	}
	if uint32(c) < uint32(dY) {
		goto dC
	}
	B5 = *(*int32)(unsafe.Add(a, _consts[37]))
	dZ = int32(uint32(c) >> 5)
	d0 = B5 + dZ&134217472 + dZ&224
	abY = *(*int64)(unsafe.Add(a, uint32(d0)))
	abZ = *(*int64)(unsafe.Add(a, uint32(d0)+16))
	if abY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(abZ^-1) == 0 {
		goto ch
	}
dC:
	B6 = *(*int32)(unsafe.Add(a, _consts[36]))
	B7 = 1
	*(*uint8)(unsafe.Add(a, uint32(B6+int32(uint32(c)>>9)))) = uint8(B7)
ch:
	d1 = 0
	d2 = Fn1981(m, d1, 6)
	a = m.M
	B8 = *(*int32)(unsafe.Add(a, _consts[33]))
	d3 = d2 + B8
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(d3))) = e + 185
	B9 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1888)) = uint8(B9)
	*(*float64)(unsafe.Add(a, uint32(d)+1880)) = base.F64_convert_i32_u(d2)
	Ca = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if d4 == Ca {
		goto ci
	}
	if uint32(c) < uint32(d4) {
		goto dD
	}
	Cb = *(*int32)(unsafe.Add(a, _consts[37]))
	d5 = int32(uint32(c) >> 5)
	d6 = Cb + d5&134217472 + d5&224
	ab0 = *(*int64)(unsafe.Add(a, uint32(d6)))
	ab1 = *(*int64)(unsafe.Add(a, uint32(d6)+16))
	if ab0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ab1^-1) == 0 {
		goto ci
	}
dD:
	Cc = *(*int32)(unsafe.Add(a, _consts[36]))
	Cd = 1
	*(*uint8)(unsafe.Add(a, uint32(Cc+int32(uint32(c)>>9)))) = uint8(Cd)
ci:
	d7 = 0
	d8 = Fn1981(m, d7, 6)
	a = m.M
	Ce = *(*int32)(unsafe.Add(a, _consts[33]))
	d9 = d8 + Ce
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(d9))) = e + 186
	Cf = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1904)) = uint8(Cf)
	*(*float64)(unsafe.Add(a, uint32(d)+1896)) = base.F64_convert_i32_u(d8)
	Cg = 0
	ea = *(*int32)(unsafe.Add(a, _consts[35]))
	if ea == Cg {
		goto cj
	}
	if uint32(c) < uint32(ea) {
		goto dE
	}
	Ch = *(*int32)(unsafe.Add(a, _consts[37]))
	eb = int32(uint32(c) >> 5)
	ec = Ch + eb&134217472 + eb&224
	ab2 = *(*int64)(unsafe.Add(a, uint32(ec)))
	ab3 = *(*int64)(unsafe.Add(a, uint32(ec)+16))
	if ab2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ab3^-1) == 0 {
		goto cj
	}
dE:
	Ci = *(*int32)(unsafe.Add(a, _consts[36]))
	Cj = 1
	*(*uint8)(unsafe.Add(a, uint32(Ci+int32(uint32(c)>>9)))) = uint8(Cj)
cj:
	Ck = 0
	ed = Fn1981(m, Ck, 6)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, _consts[33]))
	ee = ed + Cl
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ee))) = e + 189
	Cm = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2112)) = uint8(Cm)
	*(*float64)(unsafe.Add(a, uint32(d)+2104)) = base.F64_convert_i32_u(ed)
	Cn = 0
	ef = *(*int32)(unsafe.Add(a, _consts[35]))
	if ef == Cn {
		goto ck
	}
	if uint32(c) < uint32(ef) {
		goto dF
	}
	Co = *(*int32)(unsafe.Add(a, _consts[37]))
	eg = int32(uint32(c) >> 5)
	eh = Co + eg&134217472 + eg&224
	ab4 = *(*int64)(unsafe.Add(a, uint32(eh)))
	ab5 = *(*int64)(unsafe.Add(a, uint32(eh)+16))
	if ab4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ab5^-1) == 0 {
		goto ck
	}
dF:
	Cp = *(*int32)(unsafe.Add(a, _consts[36]))
	Cq = 1
	*(*uint8)(unsafe.Add(a, uint32(Cp+int32(uint32(c)>>9)))) = uint8(Cq)
ck:
	Cr = 0
	ei = Fn1981(m, Cr, 6)
	a = m.M
	Cs = *(*int32)(unsafe.Add(a, _consts[33]))
	ej = ei + Cs
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ej))) = e + 190
	Ct = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2160)) = uint8(Ct)
	*(*float64)(unsafe.Add(a, uint32(d)+2152)) = base.F64_convert_i32_u(ei)
	Cu = 0
	ek = *(*int32)(unsafe.Add(a, _consts[35]))
	if ek == Cu {
		goto cl
	}
	if uint32(c) < uint32(ek) {
		goto dG
	}
	Cv = *(*int32)(unsafe.Add(a, _consts[37]))
	el = int32(uint32(c) >> 5)
	em = Cv + el&134217472 + el&224
	ab6 = *(*int64)(unsafe.Add(a, uint32(em)))
	ab7 = *(*int64)(unsafe.Add(a, uint32(em)+16))
	if ab6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ab7^-1) == 0 {
		goto cl
	}
dG:
	Cw = *(*int32)(unsafe.Add(a, _consts[36]))
	Cx = 1
	*(*uint8)(unsafe.Add(a, uint32(Cw+int32(uint32(c)>>9)))) = uint8(Cx)
cl:
	Cy = 0
	en = Fn1981(m, Cy, 6)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, _consts[33]))
	eo = en + Cz
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eo))) = e + 191
	CA = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2176)) = uint8(CA)
	*(*float64)(unsafe.Add(a, uint32(d)+2168)) = base.F64_convert_i32_u(en)
	CB = 0
	ep = *(*int32)(unsafe.Add(a, _consts[35]))
	if ep == CB {
		goto cm
	}
	if uint32(c) < uint32(ep) {
		goto dH
	}
	CC = *(*int32)(unsafe.Add(a, _consts[37]))
	eq = int32(uint32(c) >> 5)
	er = CC + eq&134217472 + eq&224
	ab8 = *(*int64)(unsafe.Add(a, uint32(er)))
	ab9 = *(*int64)(unsafe.Add(a, uint32(er)+16))
	if ab8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ab9^-1) == 0 {
		goto cm
	}
dH:
	CD = *(*int32)(unsafe.Add(a, _consts[36]))
	CE = 1
	*(*uint8)(unsafe.Add(a, uint32(CD+int32(uint32(c)>>9)))) = uint8(CE)
cm:
	CF = 0
	es = Fn1981(m, CF, 6)
	a = m.M
	CG = *(*int32)(unsafe.Add(a, _consts[33]))
	et = es + CG
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(et))) = e + 192
	CH = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2192)) = uint8(CH)
	*(*float64)(unsafe.Add(a, uint32(d)+2184)) = base.F64_convert_i32_u(es)
	CI = 0
	eu = *(*int32)(unsafe.Add(a, _consts[35]))
	if eu == CI {
		goto cn
	}
	if uint32(c) < uint32(eu) {
		goto dI
	}
	CJ = *(*int32)(unsafe.Add(a, _consts[37]))
	ev = int32(uint32(c) >> 5)
	ew = CJ + ev&134217472 + ev&224
	aca = *(*int64)(unsafe.Add(a, uint32(ew)))
	acb = *(*int64)(unsafe.Add(a, uint32(ew)+16))
	if aca&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acb^-1) == 0 {
		goto cn
	}
dI:
	CK = *(*int32)(unsafe.Add(a, _consts[36]))
	CL = 1
	*(*uint8)(unsafe.Add(a, uint32(CK+int32(uint32(c)>>9)))) = uint8(CL)
cn:
	CM = 0
	ex = Fn1981(m, CM, 6)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, _consts[33]))
	ey = ex + CN
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ey))) = e + 193
	CO = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2208)) = uint8(CO)
	*(*float64)(unsafe.Add(a, uint32(d)+2200)) = base.F64_convert_i32_u(ex)
	CP = 0
	ez = *(*int32)(unsafe.Add(a, _consts[35]))
	if ez == CP {
		goto co
	}
	if uint32(c) < uint32(ez) {
		goto dJ
	}
	CQ = *(*int32)(unsafe.Add(a, _consts[37]))
	eA = int32(uint32(c) >> 5)
	eB = CQ + eA&134217472 + eA&224
	acc = *(*int64)(unsafe.Add(a, uint32(eB)))
	acd = *(*int64)(unsafe.Add(a, uint32(eB)+16))
	if acc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acd^-1) == 0 {
		goto co
	}
dJ:
	CR = *(*int32)(unsafe.Add(a, _consts[36]))
	CS = 1
	*(*uint8)(unsafe.Add(a, uint32(CR+int32(uint32(c)>>9)))) = uint8(CS)
co:
	CT = 0
	eC = Fn1981(m, CT, 6)
	a = m.M
	CU = *(*int32)(unsafe.Add(a, _consts[33]))
	eD = eC + CU
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eD))) = e + 194
	CV = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2224)) = uint8(CV)
	*(*float64)(unsafe.Add(a, uint32(d)+2216)) = base.F64_convert_i32_u(eC)
	CW = 0
	eE = *(*int32)(unsafe.Add(a, _consts[35]))
	if eE == CW {
		goto cp
	}
	if uint32(c) < uint32(eE) {
		goto dK
	}
	CX = *(*int32)(unsafe.Add(a, _consts[37]))
	eF = int32(uint32(c) >> 5)
	eG = CX + eF&134217472 + eF&224
	ace = *(*int64)(unsafe.Add(a, uint32(eG)))
	acf = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	if ace&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acf^-1) == 0 {
		goto cp
	}
dK:
	CY = *(*int32)(unsafe.Add(a, _consts[36]))
	CZ = 1
	*(*uint8)(unsafe.Add(a, uint32(CY+int32(uint32(c)>>9)))) = uint8(CZ)
cp:
	eH = 0
	eI = Fn1981(m, eH, 6)
	a = m.M
	C0 = *(*int32)(unsafe.Add(a, _consts[33]))
	eJ = eI + C0
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(eJ))) = e + 202
	C1 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2304)) = uint8(C1)
	*(*float64)(unsafe.Add(a, uint32(d)+2296)) = base.F64_convert_i32_u(eI)
	C2 = 0
	eK = *(*int32)(unsafe.Add(a, _consts[35]))
	if eK == C2 {
		goto cq
	}
	if uint32(c) < uint32(eK) {
		goto dL
	}
	C3 = *(*int32)(unsafe.Add(a, _consts[37]))
	eL = int32(uint32(c) >> 5)
	eM = C3 + eL&134217472 + eL&224
	acg = *(*int64)(unsafe.Add(a, uint32(eM)))
	ach = *(*int64)(unsafe.Add(a, uint32(eM)+16))
	if acg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ach^-1) == 0 {
		goto cq
	}
dL:
	C4 = *(*int32)(unsafe.Add(a, _consts[36]))
	C5 = 1
	*(*uint8)(unsafe.Add(a, uint32(C4+int32(uint32(c)>>9)))) = uint8(C5)
cq:
	eN = 0
	eO = Fn1981(m, eN, 6)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, _consts[33]))
	eP = eO + C6
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(eP))) = e + 216
	C7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2544)) = uint8(C7)
	*(*float64)(unsafe.Add(a, uint32(d)+2536)) = base.F64_convert_i32_u(eO)
	C8 = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if eQ == C8 {
		goto cr
	}
	if uint32(c) < uint32(eQ) {
		goto dM
	}
	C9 = *(*int32)(unsafe.Add(a, _consts[37]))
	eR = int32(uint32(c) >> 5)
	eS = C9 + eR&134217472 + eR&224
	aci = *(*int64)(unsafe.Add(a, uint32(eS)))
	acj = *(*int64)(unsafe.Add(a, uint32(eS)+16))
	if aci&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acj^-1) == 0 {
		goto cr
	}
dM:
	Da = *(*int32)(unsafe.Add(a, _consts[36]))
	Db = 1
	*(*uint8)(unsafe.Add(a, uint32(Da+int32(uint32(c)>>9)))) = uint8(Db)
cr:
	Dc = 0
	eT = Fn1981(m, Dc, 6)
	a = m.M
	Dd = *(*int32)(unsafe.Add(a, _consts[33]))
	eU = eT + Dd
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eU))) = e + 219
	De = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2560)) = uint8(De)
	*(*float64)(unsafe.Add(a, uint32(d)+2552)) = base.F64_convert_i32_u(eT)
	Df = 0
	eV = *(*int32)(unsafe.Add(a, _consts[35]))
	if eV == Df {
		goto cs
	}
	if uint32(c) < uint32(eV) {
		goto dN
	}
	Dg = *(*int32)(unsafe.Add(a, _consts[37]))
	eW = int32(uint32(c) >> 5)
	eX = Dg + eW&134217472 + eW&224
	ack = *(*int64)(unsafe.Add(a, uint32(eX)))
	acl = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	if ack&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acl^-1) == 0 {
		goto cs
	}
dN:
	Dh = *(*int32)(unsafe.Add(a, _consts[36]))
	Di = 1
	*(*uint8)(unsafe.Add(a, uint32(Dh+int32(uint32(c)>>9)))) = uint8(Di)
cs:
	Dj = 0
	eY = Fn1981(m, Dj, 6)
	a = m.M
	Dk = *(*int32)(unsafe.Add(a, _consts[33]))
	eZ = eY + Dk
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e + 217
	Dl = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2640)) = uint8(Dl)
	*(*float64)(unsafe.Add(a, uint32(d)+2632)) = base.F64_convert_i32_u(eY)
	Dm = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e0 == Dm {
		goto ct
	}
	if uint32(c) < uint32(e0) {
		goto dO
	}
	Dn = *(*int32)(unsafe.Add(a, _consts[37]))
	e1 = int32(uint32(c) >> 5)
	e2 = Dn + e1&134217472 + e1&224
	acm = *(*int64)(unsafe.Add(a, uint32(e2)))
	acn = *(*int64)(unsafe.Add(a, uint32(e2)+16))
	if acm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acn^-1) == 0 {
		goto ct
	}
dO:
	Do = *(*int32)(unsafe.Add(a, _consts[36]))
	Dp = 1
	*(*uint8)(unsafe.Add(a, uint32(Do+int32(uint32(c)>>9)))) = uint8(Dp)
ct:
	Dq = 0
	e3 = Fn1981(m, Dq, 6)
	a = m.M
	Dr = *(*int32)(unsafe.Add(a, _consts[33]))
	e4 = e3 + Dr
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e4))) = e + 218
	Ds = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2656)) = uint8(Ds)
	*(*float64)(unsafe.Add(a, uint32(d)+2648)) = base.F64_convert_i32_u(e3)
	Dt = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e5 == Dt {
		goto cu
	}
	if uint32(c) < uint32(e5) {
		goto dP
	}
	Du = *(*int32)(unsafe.Add(a, _consts[37]))
	e6 = int32(uint32(c) >> 5)
	e7 = Du + e6&134217472 + e6&224
	aco = *(*int64)(unsafe.Add(a, uint32(e7)))
	acp = *(*int64)(unsafe.Add(a, uint32(e7)+16))
	if aco&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acp^-1) == 0 {
		goto cu
	}
dP:
	Dv = *(*int32)(unsafe.Add(a, _consts[36]))
	Dw = 1
	*(*uint8)(unsafe.Add(a, uint32(Dv+int32(uint32(c)>>9)))) = uint8(Dw)
cu:
	Dx = 0
	e8 = Fn1981(m, Dx, 6)
	a = m.M
	Dy = *(*int32)(unsafe.Add(a, _consts[33]))
	e9 = e8 + Dy
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e9))) = e + 220
	Dz = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2784)) = uint8(Dz)
	*(*float64)(unsafe.Add(a, uint32(d)+2776)) = base.F64_convert_i32_u(e8)
	DA = 0
	fa = *(*int32)(unsafe.Add(a, _consts[35]))
	if fa == DA {
		goto cv
	}
	if uint32(c) < uint32(fa) {
		goto dQ
	}
	DB = *(*int32)(unsafe.Add(a, _consts[37]))
	fb = int32(uint32(c) >> 5)
	fc = DB + fb&134217472 + fb&224
	acq = *(*int64)(unsafe.Add(a, uint32(fc)))
	acr = *(*int64)(unsafe.Add(a, uint32(fc)+16))
	if acq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acr^-1) == 0 {
		goto cv
	}
dQ:
	DC = *(*int32)(unsafe.Add(a, _consts[36]))
	DD = 1
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(c)>>9)))) = uint8(DD)
cv:
	DE = 0
	fd = Fn1981(m, DE, 6)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, _consts[33]))
	fe = fd + DF
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fe))) = e + 221
	DG = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2672)) = uint8(DG)
	*(*float64)(unsafe.Add(a, uint32(d)+2664)) = base.F64_convert_i32_u(fd)
	DH = 0
	ff = *(*int32)(unsafe.Add(a, _consts[35]))
	if ff == DH {
		goto cw
	}
	if uint32(c) < uint32(ff) {
		goto dR
	}
	DI = *(*int32)(unsafe.Add(a, _consts[37]))
	fg = int32(uint32(c) >> 5)
	fh = DI + fg&134217472 + fg&224
	acs = *(*int64)(unsafe.Add(a, uint32(fh)))
	act = *(*int64)(unsafe.Add(a, uint32(fh)+16))
	if acs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(act^-1) == 0 {
		goto cw
	}
dR:
	DJ = *(*int32)(unsafe.Add(a, _consts[36]))
	DK = 1
	*(*uint8)(unsafe.Add(a, uint32(DJ+int32(uint32(c)>>9)))) = uint8(DK)
cw:
	DL = 0
	fi = Fn1981(m, DL, 6)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[33]))
	fj = fi + DM
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fj))) = e + 222
	DN = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2720)) = uint8(DN)
	*(*float64)(unsafe.Add(a, uint32(d)+2712)) = base.F64_convert_i32_u(fi)
	DO = 0
	fk = *(*int32)(unsafe.Add(a, _consts[35]))
	if fk == DO {
		goto cx
	}
	if uint32(c) < uint32(fk) {
		goto dS
	}
	DP = *(*int32)(unsafe.Add(a, _consts[37]))
	fl = int32(uint32(c) >> 5)
	fm = DP + fl&134217472 + fl&224
	acu = *(*int64)(unsafe.Add(a, uint32(fm)))
	acv = *(*int64)(unsafe.Add(a, uint32(fm)+16))
	if acu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acv^-1) == 0 {
		goto cx
	}
dS:
	DQ = *(*int32)(unsafe.Add(a, _consts[36]))
	DR = 1
	*(*uint8)(unsafe.Add(a, uint32(DQ+int32(uint32(c)>>9)))) = uint8(DR)
cx:
	DS = 0
	fn = Fn1981(m, DS, 6)
	a = m.M
	DT = *(*int32)(unsafe.Add(a, _consts[33]))
	fo = fn + DT
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fo))) = e + 228
	DU = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2768)) = uint8(DU)
	*(*float64)(unsafe.Add(a, uint32(d)+2760)) = base.F64_convert_i32_u(fn)
	DV = 0
	fp = *(*int32)(unsafe.Add(a, _consts[35]))
	if fp == DV {
		goto cy
	}
	if uint32(c) < uint32(fp) {
		goto dT
	}
	DW = *(*int32)(unsafe.Add(a, _consts[37]))
	fq = int32(uint32(c) >> 5)
	fr = DW + fq&134217472 + fq&224
	acw = *(*int64)(unsafe.Add(a, uint32(fr)))
	acx = *(*int64)(unsafe.Add(a, uint32(fr)+16))
	if acw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acx^-1) == 0 {
		goto cy
	}
dT:
	DX = *(*int32)(unsafe.Add(a, _consts[36]))
	DY = 1
	*(*uint8)(unsafe.Add(a, uint32(DX+int32(uint32(c)>>9)))) = uint8(DY)
cy:
	DZ = 0
	fs = Fn1981(m, DZ, 6)
	a = m.M
	D0 = *(*int32)(unsafe.Add(a, _consts[33]))
	ft = fs + D0
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ft))) = e + 254
	D1 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2848)) = uint8(D1)
	*(*float64)(unsafe.Add(a, uint32(d)+2840)) = base.F64_convert_i32_u(fs)
	D2 = 0
	fu = *(*int32)(unsafe.Add(a, _consts[35]))
	if fu == D2 {
		goto cz
	}
	if uint32(c) < uint32(fu) {
		goto dU
	}
	D3 = *(*int32)(unsafe.Add(a, _consts[37]))
	fv = int32(uint32(c) >> 5)
	fw = D3 + fv&134217472 + fv&224
	acy = *(*int64)(unsafe.Add(a, uint32(fw)))
	acz = *(*int64)(unsafe.Add(a, uint32(fw)+16))
	if acy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acz^-1) == 0 {
		goto cz
	}
dU:
	D4 = *(*int32)(unsafe.Add(a, _consts[36]))
	D5 = 1
	*(*uint8)(unsafe.Add(a, uint32(D4+int32(uint32(c)>>9)))) = uint8(D5)
cz:
	D6 = 0
	fx = Fn1981(m, D6, 6)
	a = m.M
	D7 = *(*int32)(unsafe.Add(a, _consts[33]))
	fy = fx + D7
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fy))) = e + 257
	D8 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2880)) = uint8(D8)
	*(*float64)(unsafe.Add(a, uint32(d)+2872)) = base.F64_convert_i32_u(fx)
	D9 = 0
	fz = *(*int32)(unsafe.Add(a, _consts[35]))
	if fz == D9 {
		goto cA
	}
	if uint32(c) < uint32(fz) {
		goto dV
	}
	Ea = *(*int32)(unsafe.Add(a, _consts[37]))
	fA = int32(uint32(c) >> 5)
	fB = Ea + fA&134217472 + fA&224
	acA = *(*int64)(unsafe.Add(a, uint32(fB)))
	acB = *(*int64)(unsafe.Add(a, uint32(fB)+16))
	if acA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acB^-1) == 0 {
		goto cA
	}
dV:
	Eb = *(*int32)(unsafe.Add(a, _consts[36]))
	Ec = 1
	*(*uint8)(unsafe.Add(a, uint32(Eb+int32(uint32(c)>>9)))) = uint8(Ec)
cA:
	Ed = 0
	fC = Fn1981(m, Ed, 6)
	a = m.M
	Ee = *(*int32)(unsafe.Add(a, _consts[33]))
	fD = fC + Ee
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fD))) = e + 258
	Ef = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2896)) = uint8(Ef)
	*(*float64)(unsafe.Add(a, uint32(d)+2888)) = base.F64_convert_i32_u(fC)
	Eg = 0
	fE = *(*int32)(unsafe.Add(a, _consts[35]))
	if fE == Eg {
		goto cB
	}
	if uint32(c) < uint32(fE) {
		goto dW
	}
	Eh = *(*int32)(unsafe.Add(a, _consts[37]))
	fF = int32(uint32(c) >> 5)
	fG = Eh + fF&134217472 + fF&224
	acC = *(*int64)(unsafe.Add(a, uint32(fG)))
	acD = *(*int64)(unsafe.Add(a, uint32(fG)+16))
	if acC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acD^-1) == 0 {
		goto cB
	}
dW:
	Ei = *(*int32)(unsafe.Add(a, _consts[36]))
	Ej = 1
	*(*uint8)(unsafe.Add(a, uint32(Ei+int32(uint32(c)>>9)))) = uint8(Ej)
cB:
	Ek = 0
	fH = Fn1981(m, Ek, 6)
	a = m.M
	El = *(*int32)(unsafe.Add(a, _consts[33]))
	fI = fH + El
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fI))) = e + 310
	Em = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2976)) = uint8(Em)
	*(*float64)(unsafe.Add(a, uint32(d)+2968)) = base.F64_convert_i32_u(fH)
	En = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if fJ == En {
		goto cC
	}
	if uint32(c) < uint32(fJ) {
		goto dX
	}
	Eo = *(*int32)(unsafe.Add(a, _consts[37]))
	fK = int32(uint32(c) >> 5)
	fL = Eo + fK&134217472 + fK&224
	acE = *(*int64)(unsafe.Add(a, uint32(fL)))
	acF = *(*int64)(unsafe.Add(a, uint32(fL)+16))
	if acE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acF^-1) == 0 {
		goto cC
	}
dX:
	Ep = *(*int32)(unsafe.Add(a, _consts[36]))
	Eq = 1
	*(*uint8)(unsafe.Add(a, uint32(Ep+int32(uint32(c)>>9)))) = uint8(Eq)
cC:
	Er = 0
	fM = Fn1981(m, Er, 6)
	a = m.M
	Es = *(*int32)(unsafe.Add(a, _consts[33]))
	fN = fM + Es
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fN))) = e + 302
	Et = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2944)) = uint8(Et)
	*(*float64)(unsafe.Add(a, uint32(d)+2936)) = base.F64_convert_i32_u(fM)
	Eu = 0
	fO = *(*int32)(unsafe.Add(a, _consts[35]))
	if fO == Eu {
		goto cD
	}
	if uint32(c) < uint32(fO) {
		goto dY
	}
	Ev = *(*int32)(unsafe.Add(a, _consts[37]))
	fP = int32(uint32(c) >> 5)
	fQ = Ev + fP&134217472 + fP&224
	acG = *(*int64)(unsafe.Add(a, uint32(fQ)))
	acH = *(*int64)(unsafe.Add(a, uint32(fQ)+16))
	if acG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acH^-1) == 0 {
		goto cD
	}
dY:
	Ew = *(*int32)(unsafe.Add(a, _consts[36]))
	Ex = 1
	*(*uint8)(unsafe.Add(a, uint32(Ew+int32(uint32(c)>>9)))) = uint8(Ex)
cD:
	Ey = 0
	fR = Fn1981(m, Ey, 6)
	a = m.M
	Ez = *(*int32)(unsafe.Add(a, _consts[33]))
	fS = fR + Ez
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fS))) = e + 308
	EA = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3120)) = uint8(EA)
	*(*float64)(unsafe.Add(a, uint32(d)+3112)) = base.F64_convert_i32_u(fR)
	EB = 0
	fT = *(*int32)(unsafe.Add(a, _consts[35]))
	if fT == EB {
		goto cE
	}
	if uint32(c) < uint32(fT) {
		goto dZ
	}
	EC = *(*int32)(unsafe.Add(a, _consts[37]))
	fU = int32(uint32(c) >> 5)
	fV = EC + fU&134217472 + fU&224
	acI = *(*int64)(unsafe.Add(a, uint32(fV)))
	acJ = *(*int64)(unsafe.Add(a, uint32(fV)+16))
	if acI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acJ^-1) == 0 {
		goto cE
	}
dZ:
	ED = *(*int32)(unsafe.Add(a, _consts[36]))
	EE = 1
	*(*uint8)(unsafe.Add(a, uint32(ED+int32(uint32(c)>>9)))) = uint8(EE)
cE:
	EF = 0
	fW = Fn1981(m, EF, 6)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, _consts[33]))
	fX = fW + EG
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fX))) = e + 299
	EH = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3168)) = uint8(EH)
	*(*float64)(unsafe.Add(a, uint32(d)+3160)) = base.F64_convert_i32_u(fW)
	EI = 0
	fY = *(*int32)(unsafe.Add(a, _consts[35]))
	if fY == EI {
		goto cF
	}
	if uint32(c) < uint32(fY) {
		goto d0
	}
	EJ = *(*int32)(unsafe.Add(a, _consts[37]))
	fZ = int32(uint32(c) >> 5)
	f0 = EJ + fZ&134217472 + fZ&224
	acK = *(*int64)(unsafe.Add(a, uint32(f0)))
	acL = *(*int64)(unsafe.Add(a, uint32(f0)+16))
	if acK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acL^-1) == 0 {
		goto cF
	}
d0:
	EK = *(*int32)(unsafe.Add(a, _consts[36]))
	EL = 1
	*(*uint8)(unsafe.Add(a, uint32(EK+int32(uint32(c)>>9)))) = uint8(EL)
cF:
	EM = 0
	f1 = Fn1981(m, EM, 6)
	a = m.M
	EN = *(*int32)(unsafe.Add(a, _consts[33]))
	f2 = f1 + EN
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f2))) = e + 291
	EO = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3184)) = uint8(EO)
	*(*float64)(unsafe.Add(a, uint32(d)+3176)) = base.F64_convert_i32_u(f1)
	EP = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[35]))
	if f3 == EP {
		goto cG
	}
	if uint32(c) < uint32(f3) {
		goto d1
	}
	EQ = *(*int32)(unsafe.Add(a, _consts[37]))
	f4 = int32(uint32(c) >> 5)
	f5 = EQ + f4&134217472 + f4&224
	acM = *(*int64)(unsafe.Add(a, uint32(f5)))
	acN = *(*int64)(unsafe.Add(a, uint32(f5)+16))
	if acM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acN^-1) == 0 {
		goto cG
	}
d1:
	ER = *(*int32)(unsafe.Add(a, _consts[36]))
	ES = 1
	*(*uint8)(unsafe.Add(a, uint32(ER+int32(uint32(c)>>9)))) = uint8(ES)
cG:
	ET = 0
	f6 = Fn1981(m, ET, 6)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[33]))
	f7 = f6 + EU
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f7))) = e + 287
	EV = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3136)) = uint8(EV)
	*(*float64)(unsafe.Add(a, uint32(d)+3128)) = base.F64_convert_i32_u(f6)
	EW = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if f8 == EW {
		goto cH
	}
	if uint32(c) < uint32(f8) {
		goto d2
	}
	EX = *(*int32)(unsafe.Add(a, _consts[37]))
	f9 = int32(uint32(c) >> 5)
	ga = EX + f9&134217472 + f9&224
	acO = *(*int64)(unsafe.Add(a, uint32(ga)))
	acP = *(*int64)(unsafe.Add(a, uint32(ga)+16))
	if acO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acP^-1) == 0 {
		goto cH
	}
d2:
	EY = *(*int32)(unsafe.Add(a, _consts[36]))
	EZ = 1
	*(*uint8)(unsafe.Add(a, uint32(EY+int32(uint32(c)>>9)))) = uint8(EZ)
cH:
	E0 = 0
	gb = Fn1981(m, E0, 6)
	a = m.M
	E1 = *(*int32)(unsafe.Add(a, _consts[33]))
	gc = gb + E1
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gc))) = e + 335
	E2 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3200)) = uint8(E2)
	*(*float64)(unsafe.Add(a, uint32(d)+3192)) = base.F64_convert_i32_u(gb)
	E3 = 0
	gd = *(*int32)(unsafe.Add(a, _consts[35]))
	if gd == E3 {
		goto cI
	}
	if uint32(c) < uint32(gd) {
		goto d3
	}
	E4 = *(*int32)(unsafe.Add(a, _consts[37]))
	ge = int32(uint32(c) >> 5)
	gf = E4 + ge&134217472 + ge&224
	acQ = *(*int64)(unsafe.Add(a, uint32(gf)))
	acR = *(*int64)(unsafe.Add(a, uint32(gf)+16))
	if acQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acR^-1) == 0 {
		goto cI
	}
d3:
	E5 = *(*int32)(unsafe.Add(a, _consts[36]))
	E6 = 1
	*(*uint8)(unsafe.Add(a, uint32(E5+int32(uint32(c)>>9)))) = uint8(E6)
cI:
	E7 = 0
	gg = Fn1981(m, E7, 6)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, _consts[33]))
	gh = gg + E8
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gh))) = e + 298
	E9 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3248)) = uint8(E9)
	*(*float64)(unsafe.Add(a, uint32(d)+3240)) = base.F64_convert_i32_u(gg)
	Fa = 0
	gi = *(*int32)(unsafe.Add(a, _consts[35]))
	if gi == Fa {
		goto cJ
	}
	if uint32(c) < uint32(gi) {
		goto d4
	}
	Fb = *(*int32)(unsafe.Add(a, _consts[37]))
	gj = int32(uint32(c) >> 5)
	gk = Fb + gj&134217472 + gj&224
	acS = *(*int64)(unsafe.Add(a, uint32(gk)))
	acT = *(*int64)(unsafe.Add(a, uint32(gk)+16))
	if acS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acT^-1) == 0 {
		goto cJ
	}
d4:
	Fc = *(*int32)(unsafe.Add(a, _consts[36]))
	Fd = 1
	*(*uint8)(unsafe.Add(a, uint32(Fc+int32(uint32(c)>>9)))) = uint8(Fd)
cJ:
	Fe = 0
	gl = Fn1981(m, Fe, 6)
	a = m.M
	Ff = *(*int32)(unsafe.Add(a, _consts[33]))
	gm = gl + Ff
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gm))) = e + 300
	Fg = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3216)) = uint8(Fg)
	*(*float64)(unsafe.Add(a, uint32(d)+3208)) = base.F64_convert_i32_u(gl)
	Fh = 0
	gn = *(*int32)(unsafe.Add(a, _consts[35]))
	if gn == Fh {
		goto cK
	}
	if uint32(c) < uint32(gn) {
		goto d5
	}
	Fi = *(*int32)(unsafe.Add(a, _consts[37]))
	gp = int32(uint32(c) >> 5)
	gq = Fi + gp&134217472 + gp&224
	acU = *(*int64)(unsafe.Add(a, uint32(gq)))
	acV = *(*int64)(unsafe.Add(a, uint32(gq)+16))
	if acU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acV^-1) == 0 {
		goto cK
	}
d5:
	Fj = *(*int32)(unsafe.Add(a, _consts[36]))
	Fk = 1
	*(*uint8)(unsafe.Add(a, uint32(Fj+int32(uint32(c)>>9)))) = uint8(Fk)
cK:
	Fl = 0
	gr = Fn1981(m, Fl, 6)
	a = m.M
	Fm = *(*int32)(unsafe.Add(a, _consts[33]))
	gs = gr + Fm
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gs))) = e + 316
	Fn = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+3344)) = uint8(Fn)
	*(*float64)(unsafe.Add(a, uint32(d)+3336)) = base.F64_convert_i32_u(gr)
	Fo = 0
	gt = *(*int32)(unsafe.Add(a, _consts[35]))
	if gt == Fo {
		goto cL
	}
	if uint32(c) < uint32(gt) {
		goto d6
	}
	Fp = *(*int32)(unsafe.Add(a, _consts[37]))
	gu = int32(uint32(c) >> 5)
	gv = Fp + gu&134217472 + gu&224
	acW = *(*int64)(unsafe.Add(a, uint32(gv)))
	acX = *(*int64)(unsafe.Add(a, uint32(gv)+16))
	if acW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(acX^-1) == 0 {
		goto cL
	}
d6:
	Fq = *(*int32)(unsafe.Add(a, _consts[36]))
	Fr = 1
	*(*uint8)(unsafe.Add(a, uint32(Fq+int32(uint32(c)>>9)))) = uint8(Fr)
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(gw)
	gx = g + gw
	sA = int64(*(*uint8)(unsafe.Add(a, uint32(gx)+144)))
	ayV = *(*float64)(unsafe.Add(a, uint32(gx)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ayV
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aT
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = acY
	Fn1311(m, b+11552, b+9920, b+9904)
	a = m.M
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	ayW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(d)+760)) = ayW
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(d)+768)) = uint8(sB)
	if uint32(base.I32_wrap_i64(sB)) < 3 {
		goto h
	}
	Ft = 0
	gy = *(*int32)(unsafe.Add(a, _consts[35]))
	if gy == Ft {
		goto h
	}
	if uint32(c) < uint32(gy) {
		goto d7
	}
	Fu = *(*int32)(unsafe.Add(a, _consts[37]))
	gz = int32(uint32(c) >> 5)
	gA = Fu + gz&134217472 + gz&224
	acZ = *(*int64)(unsafe.Add(a, uint32(gA)))
	ac0 = *(*int64)(unsafe.Add(a, uint32(gA)+16))
	if acZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ac0^-1) == 0 {
		goto h
	}
d7:
	Fv = *(*int32)(unsafe.Add(a, _consts[36]))
	Fw = 1
	*(*uint8)(unsafe.Add(a, uint32(Fv+int32(uint32(c)>>9)))) = uint8(Fw)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(gB)
	gC = g + gB
	sC = int64(*(*uint8)(unsafe.Add(a, uint32(gC)+176)))
	ayX = *(*float64)(unsafe.Add(a, uint32(gC)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ayX
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aU
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ac1
	Fn1311(m, b+11504, b+9888, b+9872)
	a = m.M
	Fx = m.ExcPending
	if Fx != 0 {
		goto a
	}
	sD = 4679708404791377920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = sD
	sE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sE
	Fn840(m, b+13648, b+9856)
	a = m.M
	Fy = m.ExcPending
	if Fy != 0 {
		goto a
	}
	ayY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2960)) = uint8(sF)
	*(*float64)(unsafe.Add(a, uint32(d)+2952)) = ayY
	if uint32(base.I32_wrap_i64(sF)) < 3 {
		goto i
	}
	Fz = 0
	gD = *(*int32)(unsafe.Add(a, _consts[35]))
	if gD == Fz {
		goto i
	}
	if uint32(c) < uint32(gD) {
		goto d8
	}
	FA = *(*int32)(unsafe.Add(a, _consts[37]))
	gE = int32(uint32(c) >> 5)
	gF = FA + gE&134217472 + gE&224
	ac2 = *(*int64)(unsafe.Add(a, uint32(gF)))
	ac3 = *(*int64)(unsafe.Add(a, uint32(gF)+16))
	if ac2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ac3^-1) == 0 {
		goto i
	}
d8:
	FB = *(*int32)(unsafe.Add(a, _consts[36]))
	FC = 1
	*(*uint8)(unsafe.Add(a, uint32(FB+int32(uint32(c)>>9)))) = uint8(FC)
i:
	sG = 4679710603814633472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = sG
	sH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = sH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = sH
	Fn840(m, b+13648, b+9840)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
	ayZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2048)) = uint8(sI)
	*(*float64)(unsafe.Add(a, uint32(d)+2040)) = ayZ
	if uint32(base.I32_wrap_i64(sI)) < 3 {
		goto j
	}
	FE = 0
	gG = *(*int32)(unsafe.Add(a, _consts[35]))
	if gG == FE {
		goto j
	}
	if uint32(c) < uint32(gG) {
		goto d9
	}
	FF = *(*int32)(unsafe.Add(a, _consts[37]))
	gH = int32(uint32(c) >> 5)
	gI = FF + gH&134217472 + gH&224
	ac4 = *(*int64)(unsafe.Add(a, uint32(gI)))
	ac5 = *(*int64)(unsafe.Add(a, uint32(gI)+16))
	if ac4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ac5^-1) == 0 {
		goto j
	}
d9:
	FG = *(*int32)(unsafe.Add(a, _consts[36]))
	FH = 1
	*(*uint8)(unsafe.Add(a, uint32(FG+int32(uint32(c)>>9)))) = uint8(FH)
j:
	sJ = 4679711703326261248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = sJ
	sK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = sJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = sK
	Fn840(m, b+13648, b+9824)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto a
	}
	ay0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1936)) = uint8(sL)
	*(*float64)(unsafe.Add(a, uint32(d)+1928)) = ay0
	if uint32(base.I32_wrap_i64(sL)) < 3 {
		goto k
	}
	FJ = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if gJ == FJ {
		goto k
	}
	if uint32(c) < uint32(gJ) {
		goto ea
	}
	FK = *(*int32)(unsafe.Add(a, _consts[37]))
	gK = int32(uint32(c) >> 5)
	gL = FK + gK&134217472 + gK&224
	ac6 = *(*int64)(unsafe.Add(a, uint32(gL)))
	ac7 = *(*int64)(unsafe.Add(a, uint32(gL)+16))
	if ac6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ac7^-1) == 0 {
		goto k
	}
ea:
	FL = *(*int32)(unsafe.Add(a, _consts[36]))
	FM = 1
	*(*uint8)(unsafe.Add(a, uint32(FL+int32(uint32(c)>>9)))) = uint8(FM)
k:
	sM = 4679713352593702912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = sM
	sN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = sN
	Fn840(m, b+13648, b+9808)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	ay1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1968)) = uint8(sO)
	*(*float64)(unsafe.Add(a, uint32(d)+1960)) = ay1
	if uint32(base.I32_wrap_i64(sO)) < 3 {
		goto l
	}
	FO = 0
	gM = *(*int32)(unsafe.Add(a, _consts[35]))
	if gM == FO {
		goto l
	}
	if uint32(c) < uint32(gM) {
		goto eb
	}
	FP = *(*int32)(unsafe.Add(a, _consts[37]))
	gN = int32(uint32(c) >> 5)
	gO = FP + gN&134217472 + gN&224
	ac8 = *(*int64)(unsafe.Add(a, uint32(gO)))
	ac9 = *(*int64)(unsafe.Add(a, uint32(gO)+16))
	if ac8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ac9^-1) == 0 {
		goto l
	}
eb:
	FQ = *(*int32)(unsafe.Add(a, _consts[36]))
	FR = 1
	*(*uint8)(unsafe.Add(a, uint32(FQ+int32(uint32(c)>>9)))) = uint8(FR)
l:
	sP = 4679715001861144576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sP
	sQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = sQ
	Fn840(m, b+13648, b+9792)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	ay2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1952)) = uint8(sR)
	*(*float64)(unsafe.Add(a, uint32(d)+1944)) = ay2
	if uint32(base.I32_wrap_i64(sR)) < 3 {
		goto m
	}
	FT = 0
	gP = *(*int32)(unsafe.Add(a, _consts[35]))
	if gP == FT {
		goto m
	}
	if uint32(c) < uint32(gP) {
		goto ec
	}
	FU = *(*int32)(unsafe.Add(a, _consts[37]))
	gQ = int32(uint32(c) >> 5)
	gR = FU + gQ&134217472 + gQ&224
	ada = *(*int64)(unsafe.Add(a, uint32(gR)))
	adb = *(*int64)(unsafe.Add(a, uint32(gR)+16))
	if ada&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adb^-1) == 0 {
		goto m
	}
ec:
	FV = *(*int32)(unsafe.Add(a, _consts[36]))
	FW = 1
	*(*uint8)(unsafe.Add(a, uint32(FV+int32(uint32(c)>>9)))) = uint8(FW)
m:
	sS = 4679716651128586240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = sS
	sT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = sS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = sT
	Fn840(m, b+13648, b+9776)
	a = m.M
	FX = m.ExcPending
	if FX != 0 {
		goto a
	}
	ay3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2080)) = uint8(sU)
	*(*float64)(unsafe.Add(a, uint32(d)+2072)) = ay3
	if uint32(base.I32_wrap_i64(sU)) < 3 {
		goto n
	}
	FY = 0
	gS = *(*int32)(unsafe.Add(a, _consts[35]))
	if gS == FY {
		goto n
	}
	if uint32(c) < uint32(gS) {
		goto ed
	}
	FZ = *(*int32)(unsafe.Add(a, _consts[37]))
	gT = int32(uint32(c) >> 5)
	gU = FZ + gT&134217472 + gT&224
	adc = *(*int64)(unsafe.Add(a, uint32(gU)))
	add = *(*int64)(unsafe.Add(a, uint32(gU)+16))
	if adc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(add^-1) == 0 {
		goto n
	}
ed:
	F0 = *(*int32)(unsafe.Add(a, _consts[36]))
	F1 = 1
	*(*uint8)(unsafe.Add(a, uint32(F0+int32(uint32(c)>>9)))) = uint8(F1)
n:
	sV = 4679718300396027904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = sV
	sW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = sV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sW
	Fn840(m, b+13648, b+9760)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	ay4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(sX)
	*(*float64)(unsafe.Add(a, uint32(d)+2056)) = ay4
	if uint32(base.I32_wrap_i64(sX)) < 3 {
		goto o
	}
	F3 = 0
	gV = *(*int32)(unsafe.Add(a, _consts[35]))
	if gV == F3 {
		goto o
	}
	if uint32(c) < uint32(gV) {
		goto ee
	}
	F4 = *(*int32)(unsafe.Add(a, _consts[37]))
	gW = int32(uint32(c) >> 5)
	gX = F4 + gW&134217472 + gW&224
	ade = *(*int64)(unsafe.Add(a, uint32(gX)))
	adf = *(*int64)(unsafe.Add(a, uint32(gX)+16))
	if ade&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adf^-1) == 0 {
		goto o
	}
ee:
	F5 = *(*int32)(unsafe.Add(a, _consts[36]))
	F6 = 1
	*(*uint8)(unsafe.Add(a, uint32(F5+int32(uint32(c)>>9)))) = uint8(F6)
o:
	sY = 4679719949663469568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = sY
	sZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sZ
	Fn840(m, b+13648, b+9744)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	ay5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2096)) = uint8(s0)
	*(*float64)(unsafe.Add(a, uint32(d)+2088)) = ay5
	if uint32(base.I32_wrap_i64(s0)) < 3 {
		goto p
	}
	F8 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[35]))
	if gY == F8 {
		goto p
	}
	if uint32(c) < uint32(gY) {
		goto ef
	}
	F9 = *(*int32)(unsafe.Add(a, _consts[37]))
	gZ = int32(uint32(c) >> 5)
	g0 = F9 + gZ&134217472 + gZ&224
	adg = *(*int64)(unsafe.Add(a, uint32(g0)))
	adh = *(*int64)(unsafe.Add(a, uint32(g0)+16))
	if adg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adh^-1) == 0 {
		goto p
	}
ef:
	Ga = *(*int32)(unsafe.Add(a, _consts[36]))
	Gb = 1
	*(*uint8)(unsafe.Add(a, uint32(Ga+int32(uint32(c)>>9)))) = uint8(Gb)
p:
	s1 = 4679721598930911232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = s1
	s2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = s1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = s2
	Fn840(m, b+13648, b+9728)
	a = m.M
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	ay6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1984)) = uint8(s3)
	*(*float64)(unsafe.Add(a, uint32(d)+1976)) = ay6
	if uint32(base.I32_wrap_i64(s3)) < 3 {
		goto q
	}
	Gd = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if g1 == Gd {
		goto q
	}
	if uint32(c) < uint32(g1) {
		goto eg
	}
	Ge = *(*int32)(unsafe.Add(a, _consts[37]))
	g2 = int32(uint32(c) >> 5)
	g3 = Ge + g2&134217472 + g2&224
	adi = *(*int64)(unsafe.Add(a, uint32(g3)))
	adj = *(*int64)(unsafe.Add(a, uint32(g3)+16))
	if adi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adj^-1) == 0 {
		goto q
	}
eg:
	Gf = *(*int32)(unsafe.Add(a, _consts[36]))
	Gg = 1
	*(*uint8)(unsafe.Add(a, uint32(Gf+int32(uint32(c)>>9)))) = uint8(Gg)
q:
	s4 = 4680075091919241216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = s4
	s5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = s5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = s5
	Fn840(m, b+13648, b+9712)
	a = m.M
	Gh = m.ExcPending
	if Gh != 0 {
		goto a
	}
	ay7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2000)) = uint8(s6)
	*(*float64)(unsafe.Add(a, uint32(d)+1992)) = ay7
	if uint32(base.I32_wrap_i64(s6)) < 3 {
		goto r
	}
	Gi = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if g4 == Gi {
		goto r
	}
	if uint32(c) < uint32(g4) {
		goto eh
	}
	Gj = *(*int32)(unsafe.Add(a, _consts[37]))
	g5 = int32(uint32(c) >> 5)
	g6 = Gj + g5&134217472 + g5&224
	adk = *(*int64)(unsafe.Add(a, uint32(g6)))
	adl = *(*int64)(unsafe.Add(a, uint32(g6)+16))
	if adk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adl^-1) == 0 {
		goto r
	}
eh:
	Gk = *(*int32)(unsafe.Add(a, _consts[36]))
	Gl = 1
	*(*uint8)(unsafe.Add(a, uint32(Gk+int32(uint32(c)>>9)))) = uint8(Gl)
r:
	s7 = 4679723248198352896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = s7
	s8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = s8
	Fn840(m, b+13648, b+9696)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	ay8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2128)) = uint8(s9)
	*(*float64)(unsafe.Add(a, uint32(d)+2120)) = ay8
	if uint32(base.I32_wrap_i64(s9)) < 3 {
		goto s
	}
	Gn = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if g7 == Gn {
		goto s
	}
	if uint32(c) < uint32(g7) {
		goto ei
	}
	Go = *(*int32)(unsafe.Add(a, _consts[37]))
	g8 = int32(uint32(c) >> 5)
	g9 = Go + g8&134217472 + g8&224
	adm = *(*int64)(unsafe.Add(a, uint32(g9)))
	adn = *(*int64)(unsafe.Add(a, uint32(g9)+16))
	if adm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adn^-1) == 0 {
		goto s
	}
ei:
	Gp = *(*int32)(unsafe.Add(a, _consts[36]))
	Gq = 1
	*(*uint8)(unsafe.Add(a, uint32(Gp+int32(uint32(c)>>9)))) = uint8(Gq)
s:
	ta = 4679724347709980672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ta
	tb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = tb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ta
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = tb
	Fn840(m, b+13648, b+9680)
	a = m.M
	Gr = m.ExcPending
	if Gr != 0 {
		goto a
	}
	ay9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2144)) = uint8(tc)
	*(*float64)(unsafe.Add(a, uint32(d)+2136)) = ay9
	if uint32(base.I32_wrap_i64(tc)) < 3 {
		goto t
	}
	Gs = 0
	ha = *(*int32)(unsafe.Add(a, _consts[35]))
	if ha == Gs {
		goto t
	}
	if uint32(c) < uint32(ha) {
		goto ej
	}
	Gt = *(*int32)(unsafe.Add(a, _consts[37]))
	hb = int32(uint32(c) >> 5)
	hc = Gt + hb&134217472 + hb&224
	ado = *(*int64)(unsafe.Add(a, uint32(hc)))
	adp = *(*int64)(unsafe.Add(a, uint32(hc)+16))
	if ado&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adp^-1) == 0 {
		goto t
	}
ej:
	Gu = *(*int32)(unsafe.Add(a, _consts[36]))
	Gv = 1
	*(*uint8)(unsafe.Add(a, uint32(Gu+int32(uint32(c)>>9)))) = uint8(Gv)
t:
	td = 4680076741186682880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = td
	te = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = te
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = td
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = te
	Fn840(m, b+13648, b+9664)
	a = m.M
	Gw = m.ExcPending
	if Gw != 0 {
		goto a
	}
	aza = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3104)) = uint8(tf)
	*(*float64)(unsafe.Add(a, uint32(d)+3096)) = aza
	if uint32(base.I32_wrap_i64(tf)) < 3 {
		goto u
	}
	Gx = 0
	hd = *(*int32)(unsafe.Add(a, _consts[35]))
	if hd == Gx {
		goto u
	}
	if uint32(c) < uint32(hd) {
		goto ek
	}
	Gy = *(*int32)(unsafe.Add(a, _consts[37]))
	he = int32(uint32(c) >> 5)
	hf = Gy + he&134217472 + he&224
	adq = *(*int64)(unsafe.Add(a, uint32(hf)))
	adr = *(*int64)(unsafe.Add(a, uint32(hf)+16))
	if adq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adr^-1) == 0 {
		goto u
	}
ek:
	Gz = *(*int32)(unsafe.Add(a, _consts[36]))
	GA = 1
	*(*uint8)(unsafe.Add(a, uint32(Gz+int32(uint32(c)>>9)))) = uint8(GA)
u:
	tg = 4679725447221608448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = tg
	th = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = th
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = tg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = th
	Fn840(m, b+13648, b+9648)
	a = m.M
	GB = m.ExcPending
	if GB != 0 {
		goto a
	}
	azb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2016)) = uint8(ti)
	*(*float64)(unsafe.Add(a, uint32(d)+2008)) = azb
	if uint32(base.I32_wrap_i64(ti)) < 3 {
		goto v
	}
	GC = 0
	hg = *(*int32)(unsafe.Add(a, _consts[35]))
	if hg == GC {
		goto v
	}
	if uint32(c) < uint32(hg) {
		goto el
	}
	GD = *(*int32)(unsafe.Add(a, _consts[37]))
	hh = int32(uint32(c) >> 5)
	hi = GD + hh&134217472 + hh&224
	ads = *(*int64)(unsafe.Add(a, uint32(hi)))
	adt = *(*int64)(unsafe.Add(a, uint32(hi)+16))
	if ads&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adt^-1) == 0 {
		goto v
	}
el:
	GE = *(*int32)(unsafe.Add(a, _consts[36]))
	GF = 1
	*(*uint8)(unsafe.Add(a, uint32(GE+int32(uint32(c)>>9)))) = uint8(GF)
v:
	tj = 4680077840698310656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = tj
	tk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = tk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = tk
	Fn840(m, b+13648, b+9632)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	azc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3056)) = uint8(tl)
	*(*float64)(unsafe.Add(a, uint32(d)+3048)) = azc
	if uint32(base.I32_wrap_i64(tl)) < 3 {
		goto w
	}
	GH = 0
	hj = *(*int32)(unsafe.Add(a, _consts[35]))
	if hj == GH {
		goto w
	}
	if uint32(c) < uint32(hj) {
		goto em
	}
	GI = *(*int32)(unsafe.Add(a, _consts[37]))
	hk = int32(uint32(c) >> 5)
	hl = GI + hk&134217472 + hk&224
	adu = *(*int64)(unsafe.Add(a, uint32(hl)))
	adv = *(*int64)(unsafe.Add(a, uint32(hl)+16))
	if adu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adv^-1) == 0 {
		goto w
	}
em:
	GJ = *(*int32)(unsafe.Add(a, _consts[36]))
	GK = 1
	*(*uint8)(unsafe.Add(a, uint32(GJ+int32(uint32(c)>>9)))) = uint8(GK)
w:
	tm = 4680079489965752320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = tm
	tn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = tn
	Fn840(m, b+13648, b+9616)
	a = m.M
	GL = m.ExcPending
	if GL != 0 {
		goto a
	}
	azd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2752)) = uint8(to)
	*(*float64)(unsafe.Add(a, uint32(d)+2744)) = azd
	if uint32(base.I32_wrap_i64(to)) < 3 {
		goto x
	}
	GM = 0
	hm = *(*int32)(unsafe.Add(a, _consts[35]))
	if hm == GM {
		goto x
	}
	if uint32(c) < uint32(hm) {
		goto en
	}
	GN = *(*int32)(unsafe.Add(a, _consts[37]))
	hn = int32(uint32(c) >> 5)
	ho = GN + hn&134217472 + hn&224
	adw = *(*int64)(unsafe.Add(a, uint32(ho)))
	adx = *(*int64)(unsafe.Add(a, uint32(ho)+16))
	if adw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adx^-1) == 0 {
		goto x
	}
en:
	GO = *(*int32)(unsafe.Add(a, _consts[36]))
	GP = 1
	*(*uint8)(unsafe.Add(a, uint32(GO+int32(uint32(c)>>9)))) = uint8(GP)
x:
	tp = 4679727096489050112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = tp
	tq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = tq
	Fn840(m, b+13648, b+9600)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto a
	}
	aze = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2032)) = uint8(tr)
	*(*float64)(unsafe.Add(a, uint32(d)+2024)) = aze
	if uint32(base.I32_wrap_i64(tr)) < 3 {
		goto y
	}
	GR = 0
	hp = *(*int32)(unsafe.Add(a, _consts[35]))
	if hp == GR {
		goto y
	}
	if uint32(c) < uint32(hp) {
		goto eo
	}
	GS = *(*int32)(unsafe.Add(a, _consts[37]))
	hq = int32(uint32(c) >> 5)
	hr = GS + hq&134217472 + hq&224
	ady = *(*int64)(unsafe.Add(a, uint32(hr)))
	adz = *(*int64)(unsafe.Add(a, uint32(hr)+16))
	if ady&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adz^-1) == 0 {
		goto y
	}
eo:
	GT = *(*int32)(unsafe.Add(a, _consts[36]))
	GU = 1
	*(*uint8)(unsafe.Add(a, uint32(GT+int32(uint32(c)>>9)))) = uint8(GU)
y:
	ts = 4679987130989019136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ts
	tt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = tt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ts
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = tt
	Fn840(m, b+13648, b+9584)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	azf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2352)) = uint8(tu)
	*(*float64)(unsafe.Add(a, uint32(d)+2344)) = azf
	if uint32(base.I32_wrap_i64(tu)) < 3 {
		goto z
	}
	GW = 0
	hs = *(*int32)(unsafe.Add(a, _consts[35]))
	if hs == GW {
		goto z
	}
	if uint32(c) < uint32(hs) {
		goto ep
	}
	GX = *(*int32)(unsafe.Add(a, _consts[37]))
	ht = int32(uint32(c) >> 5)
	hu = GX + ht&134217472 + ht&224
	adA = *(*int64)(unsafe.Add(a, uint32(hu)))
	adB = *(*int64)(unsafe.Add(a, uint32(hu)+16))
	if adA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adB^-1) == 0 {
		goto z
	}
ep:
	GY = *(*int32)(unsafe.Add(a, _consts[36]))
	GZ = 1
	*(*uint8)(unsafe.Add(a, uint32(GY+int32(uint32(c)>>9)))) = uint8(GZ)
z:
	azg = *(*float64)(unsafe.Add(a, _consts[125]))
	tv = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(tv)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = azg
	if uint32(base.I32_wrap_i64(tv)) < 3 {
		goto A
	}
	G1 = 0
	hv = *(*int32)(unsafe.Add(a, _consts[35]))
	if hv == G1 {
		goto A
	}
	if uint32(c) < uint32(hv) {
		goto eq
	}
	G2 = *(*int32)(unsafe.Add(a, _consts[37]))
	hw = int32(uint32(c) >> 5)
	hx = G2 + hw&134217472 + hw&224
	adC = *(*int64)(unsafe.Add(a, uint32(hx)))
	adD = *(*int64)(unsafe.Add(a, uint32(hx)+16))
	if adC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adD^-1) == 0 {
		goto A
	}
eq:
	G3 = *(*int32)(unsafe.Add(a, _consts[36]))
	G4 = 1
	*(*uint8)(unsafe.Add(a, uint32(G3+int32(uint32(c)>>9)))) = uint8(G4)
A:
	tw = 4679988780256460800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = tw
	tx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = tx
	Fn840(m, b+13648, b+9568)
	a = m.M
	G5 = m.ExcPending
	if G5 != 0 {
		goto a
	}
	azh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3152)) = uint8(ty)
	*(*float64)(unsafe.Add(a, uint32(d)+3144)) = azh
	if uint32(base.I32_wrap_i64(ty)) < 3 {
		goto B
	}
	G6 = 0
	hy = *(*int32)(unsafe.Add(a, _consts[35]))
	if hy == G6 {
		goto B
	}
	if uint32(c) < uint32(hy) {
		goto er
	}
	G7 = *(*int32)(unsafe.Add(a, _consts[37]))
	hz = int32(uint32(c) >> 5)
	hA = G7 + hz&134217472 + hz&224
	adE = *(*int64)(unsafe.Add(a, uint32(hA)))
	adF = *(*int64)(unsafe.Add(a, uint32(hA)+16))
	if adE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adF^-1) == 0 {
		goto B
	}
er:
	G8 = *(*int32)(unsafe.Add(a, _consts[36]))
	G9 = 1
	*(*uint8)(unsafe.Add(a, uint32(G8+int32(uint32(c)>>9)))) = uint8(G9)
B:
	Ha = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+832)) = uint8(Ha)
	*(*int64)(unsafe.Add(a, uint32(d)+824)) = 4678837591582179328
	Hb = 0
	hB = *(*int32)(unsafe.Add(a, _consts[35]))
	if hB == Hb {
		goto cM
	}
	if uint32(c) < uint32(hB) {
		goto es
	}
	Hc = *(*int32)(unsafe.Add(a, _consts[37]))
	hC = int32(uint32(c) >> 5)
	hD = Hc + hC&134217472 + hC&224
	adG = *(*int64)(unsafe.Add(a, uint32(hD)))
	adH = *(*int64)(unsafe.Add(a, uint32(hD)+16))
	if adG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adH^-1) == 0 {
		goto cM
	}
es:
	Hd = *(*int32)(unsafe.Add(a, _consts[36]))
	He = 1
	*(*uint8)(unsafe.Add(a, uint32(Hd+int32(uint32(c)>>9)))) = uint8(He)
cM:
	Hf = Fn975(m)
	a = m.M
	Hg = m.ExcPending
	if Hg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(Hf)
	tz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = tz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = tz
	adI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = adI
	Fn2110(m, b+11488, b+9552, 72264, 1054944)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto a
	}
	azi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = azi
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(tA)
	hE = base.I32_wrap_i64(tA)
	if uint32(hE) < 3 {
		goto C
	}
	Hi = 0
	hF = *(*int32)(unsafe.Add(a, _consts[35]))
	if hF == Hi {
		goto C
	}
	if uint32(c) < uint32(hF) {
		goto et
	}
	Hj = *(*int32)(unsafe.Add(a, _consts[37]))
	hG = int32(uint32(c) >> 5)
	hH = Hj + hG&134217472 + hG&224
	adJ = *(*int64)(unsafe.Add(a, uint32(hH)))
	adK = *(*int64)(unsafe.Add(a, uint32(hH)+16))
	if adJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adK^-1) == 0 {
		goto C
	}
et:
	Hk = *(*int32)(unsafe.Add(a, _consts[36]))
	Hl = 1
	*(*uint8)(unsafe.Add(a, uint32(Hk+int32(uint32(c)>>9)))) = uint8(Hl)
C:
	adL = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = adL
	adM = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = adM
	Fn2110(m, b+13648, b+9536, 77784, 1087704)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = tB
	Hn = m.G0
	j = Hn - 48
	m.G0 = j
	hI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if hI == 6 {
		goto eu
	}
	if hI != 33 {
		goto ev
	}
	Ho = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[33]))
	azj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	bd = hJ + base.I32_trunc_sat_f64_u(azj)
	Hp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if Hp == Ho {
		goto ew
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if Hq != 0 {
		goto ex
	}
ew:
	tD = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = tD
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = tD
c:
	tF = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = tG
	*(*int64)(unsafe.Add(a, uint32(j))) = tG
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = tF
	Fn1040(m, b+10992, j)
	a = m.M
cN:
	m.G0 = j + 48
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if 1 < uint64(tH+-1) {
		goto ey
	}
	zK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	zL = float64(0)
	if base.F64_gt(zK, zL)|base.F64_lt(zK, zL) == 1 {
		goto cO
	}
cP:
	Fn2001(m, 42, 73352)
	a = m.M
	abt = m.ExcPending
	if abt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
dk:
	Ak = Fn2003(m, cw, 37)
	a = m.M
	c = Ak
	goto dl
eu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 2
	Hs = *(*int32)(unsafe.Add(a, _consts[33]))
	azk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs+base.I32_trunc_sat_f64_u(azk))))
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(Ht)+uint32(_consts[141]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = base.F64_convert_i32_u(int32(uint32(Hu)>>4) & 1)
	goto cN
ev:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 0
	goto cN
ex:
	Hr = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	y = *(*int64)(unsafe.Add(a, uint32(hJ+Hr)))
	if y == 0 {
		tE = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = tE
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = tE
		goto c
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = y
		goto c
	}
	if y&4398046511104 != 0 {
		Fn1982(m, j+32, y)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto c
cO:
	Hy = 4
	hK = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(hK<<1)+uint32(_consts[29]))))
	be = hK * 12
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30])))
	Hz = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	if uint32(Hz) <= uint32(W) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30]))) = W + hL
	HA = *(*int32)(unsafe.Add(a, _consts[32]))
	HB = 7
	*(*uint8)(unsafe.Add(a, uint32(HA+int32(uint32(W)>>4)))) = uint8(HB)
	X = W
eA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(X)
	HD = 0
	HE = *(*int32)(unsafe.Add(a, _consts[33]))
	Y = HE + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(Hy)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(HD)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	hM = X + 16
	hN = 2147483647
	if uint32(hM) < uint32(hN) {
		goto eB
	}
	hO = hN
eC:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = hO
	adP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = adQ
	Fn2110(m, b+11456, b+9488, 328, 1087776)
	a = m.M
	HF = m.ExcPending
	if HF != 0 {
		goto a
	}
	adR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = adR
	adS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = adS
	adT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = adT
	adU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = adU
	Fn681(m, b+13648, b+9472, b+9456)
	a = m.M
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = -2251799813685248
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = tJ
	adV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = adV
	adW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = adW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = tJ
	Fn1336(m, b+11472, b+9440, b+9424, b+9408, 0, b+10984)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	azl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = azl
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(tK)
	if uint32(base.I32_wrap_i64(tK)) < 3 {
		goto D
	}
	HI = 0
	hP = *(*int32)(unsafe.Add(a, _consts[35]))
	if hP == HI {
		goto D
	}
	if uint32(c) < uint32(hP) {
		goto eD
	}
	HJ = *(*int32)(unsafe.Add(a, _consts[37]))
	hQ = int32(uint32(c) >> 5)
	hR = HJ + hQ&134217472 + hQ&224
	adX = *(*int64)(unsafe.Add(a, uint32(hR)))
	adY = *(*int64)(unsafe.Add(a, uint32(hR)+16))
	if adX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(adY^-1) == 0 {
		goto D
	}
eD:
	HK = *(*int32)(unsafe.Add(a, _consts[36]))
	HL = 1
	*(*uint8)(unsafe.Add(a, uint32(HK+int32(uint32(c)>>9)))) = uint8(HL)
D:
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hS<<1)+uint32(_consts[29]))))
	bf = hS * 12
	Z = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[30])))
	HM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	if uint32(HM) <= uint32(Z) {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[30]))) = Z + hT
	HN = *(*int32)(unsafe.Add(a, _consts[32]))
	HO = 72
	*(*uint8)(unsafe.Add(a, uint32(HN+int32(uint32(Z)>>4)))) = uint8(HO)
	G = Z
eF:
	HQ = 0
	hU = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = hU + G
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = HQ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 4
	hV = G + 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	base.MemoryFill(m, hU+hV, int32(0), int32(32))
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(g+G))) = hW
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(G)
	HR = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(HR)
	hX = *(*int32)(unsafe.Add(a, _consts[35]))
	if hX == hW {
		goto cQ
	}
	if uint32(c) < uint32(hX) {
		goto eG
	}
	HS = *(*int32)(unsafe.Add(a, _consts[37]))
	hY = int32(uint32(c) >> 5)
	hZ = HS + hY&134217472 + hY&224
	adZ = *(*int64)(unsafe.Add(a, uint32(hZ)))
	ad0 = *(*int64)(unsafe.Add(a, uint32(hZ)+16))
	if adZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ad0^-1) == 0 {
		goto cQ
	}
eG:
	HT = *(*int32)(unsafe.Add(a, _consts[36]))
	HU = 1
	*(*uint8)(unsafe.Add(a, uint32(HT+int32(uint32(c)>>9)))) = uint8(HU)
cQ:
	ad1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = ad2
	Fn2110(m, b+13648, b+9392, 77808, 1087848)
	a = m.M
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tL
	HW = 0
	h0 = Fn1981(m, HW, 6)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, _consts[33]))
	h1 = h0 + HX
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h1))) = e + 102
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(h0)
	HY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if HY == 0 {
		goto eH
	}
	ad3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ad3
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ad4
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ad6
	Fn727(m, b+11440, b+9376, 77824, b+9360, 1087920, 1)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	if hE != 6 {
		goto eI
	}
	ad7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ad8
	Fn581(m, b+10968, b+9264)
	a = m.M
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if 1 < uint64(tN+-1) {
		goto eJ
	}
	zO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	zP = float64(0)
	if base.F64_gt(zO, zP)|base.F64_lt(zO, zP) == 1 {
		goto cR
	}
cS:
	Ic = Fn963(m)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(Ic)
	tW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = tY
	tZ = 4680085537279705088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = tZ
	t0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = tZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = tY
	aet = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aet
	Fn1300(m, b+13648, b+9152, b+9136, b+9120)
	a = m.M
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	aeu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aev
eK:
	aew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aex
eL:
	azm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(t1)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = azm
	if uint32(base.I32_wrap_i64(t1)) < 3 {
		goto E
	}
	If = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if h2 == If {
		goto E
	}
	if uint32(c) < uint32(h2) {
		goto eM
	}
	Ig = *(*int32)(unsafe.Add(a, _consts[37]))
	h3 = int32(uint32(c) >> 5)
	h4 = Ig + h3&134217472 + h3&224
	aey = *(*int64)(unsafe.Add(a, uint32(h4)))
	aez = *(*int64)(unsafe.Add(a, uint32(h4)+16))
	if aey&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aez^-1) == 0 {
		goto E
	}
eM:
	Ih = *(*int32)(unsafe.Add(a, _consts[36]))
	Ii = 1
	*(*uint8)(unsafe.Add(a, uint32(Ih+int32(uint32(c)>>9)))) = uint8(Ii)
E:
	Ij = *(*int32)(unsafe.Add(a, _consts[175]))
	if Ij != 0 {
		zS = float64(62376)
		goto eN
	}
	Ik = Fn976(m)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	zS = base.F64_convert_i32_u(Ik)
eN:
	Im = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Im)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = zS
	In = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if h5 == In {
		goto cT
	}
	if uint32(c) < uint32(h5) {
		goto eO
	}
	Io = *(*int32)(unsafe.Add(a, _consts[37]))
	h6 = int32(uint32(c) >> 5)
	h7 = Io + h6&134217472 + h6&224
	aeA = *(*int64)(unsafe.Add(a, uint32(h7)))
	aeB = *(*int64)(unsafe.Add(a, uint32(h7)+16))
	if aeA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aeB^-1) == 0 {
		goto cT
	}
eO:
	Ip = *(*int32)(unsafe.Add(a, _consts[36]))
	Iq = 1
	*(*uint8)(unsafe.Add(a, uint32(Ip+int32(uint32(c)>>9)))) = uint8(Iq)
cT:
	Ir = Fn1009(m)
	a = m.M
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(Ir)
	t2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = t2
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aeC
	Fn2110(m, b+13648, b+9104, 77856, 1055016)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t3
	aeD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aeD
	h8 = base.I32_wrap_i64(t3)
	switch h8 {
	case 0:
		goto eP
	case 1:
		goto eQ
	case 2:
		goto eR
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto eS
	case 5:
		goto eT
	case 6:
		goto eU
	case 33:
		goto eV
	case 67:
		goto cU
	default:
	}
	if h8 == 195 {
		goto cU
	}
eS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4665148671816368128
b:
	aeL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aeL
	aeM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = aeM
	ib = 7648
	ic = 8
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	if t7&-129 == 67 {
		goto eW
	}
	H = 0
d:
	if H != 0 {
		goto eX
	}
	IC = 0
	id = Fn1981(m, IC, 6)
	a = m.M
	ID = *(*int32)(unsafe.Add(a, _consts[33]))
	ie = id + ID
	*(*int32)(unsafe.Add(a, uint32(ie)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ie))) = e + 106
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 6
	zT = base.F64_convert_i32_u(id)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = zT
	IE = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(IE)
	*(*float64)(unsafe.Add(a, uint32(d)+2920)) = zT
eY:
	IG = 0
	ig = *(*int32)(unsafe.Add(a, _consts[35]))
	if ig == IG {
		goto F
	}
	if uint32(c) < uint32(ig) {
		goto eZ
	}
	IH = *(*int32)(unsafe.Add(a, _consts[37]))
	ih = int32(uint32(c) >> 5)
	ii = IH + ih&134217472 + ih&224
	aeS = *(*int64)(unsafe.Add(a, uint32(ii)))
	aeT = *(*int64)(unsafe.Add(a, uint32(ii)+16))
	if aeS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aeT^-1) == 0 {
		goto F
	}
eZ:
	II = *(*int32)(unsafe.Add(a, _consts[36]))
	IJ = 1
	*(*uint8)(unsafe.Add(a, uint32(II+int32(uint32(c)>>9)))) = uint8(IJ)
F:
	IK = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(IK)
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 0
	IL = 0
	ij = *(*int32)(unsafe.Add(a, _consts[35]))
	if ij == IL {
		goto cV
	}
	if uint32(c) < uint32(ij) {
		goto e0
	}
	IM = *(*int32)(unsafe.Add(a, _consts[37]))
	ik = int32(uint32(c) >> 5)
	il = IM + ik&134217472 + ik&224
	aeU = *(*int64)(unsafe.Add(a, uint32(il)))
	aeV = *(*int64)(unsafe.Add(a, uint32(il)+16))
	if aeU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aeV^-1) == 0 {
		goto cV
	}
e0:
	IN = *(*int32)(unsafe.Add(a, _consts[36]))
	IO = 1
	*(*uint8)(unsafe.Add(a, uint32(IN+int32(uint32(c)>>9)))) = uint8(IO)
cV:
	IP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(IP)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = 0
	aeW = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = aeW
	aeX = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = aeX
	Fn2110(m, b+13648, b+9040, 77912, 1088208)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = ua
	IR = m.G0
	k = IR - 48
	m.G0 = k
	im = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if im == 6 {
		goto e1
	}
	if im != 33 {
		goto e2
	}
	IS = 0
	in = *(*int32)(unsafe.Add(a, _consts[33]))
	azr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	bk = in + base.I32_trunc_sat_f64_u(azr)
	IT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if IT == IS {
		goto e3
	}
	IU = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if IU != 0 {
		goto e4
	}
e3:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = uc
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = uc
e:
	ue = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = uf
	*(*int64)(unsafe.Add(a, uint32(k))) = uf
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ue
	Fn1040(m, b+10888, k)
	a = m.M
cW:
	m.G0 = k + 48
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if 1 < uint64(ug+-1) {
		goto e5
	}
	zU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	zV = float64(0)
	if base.F64_gt(zU, zV)|base.F64_lt(zU, zV) == 1 {
		goto cX
	}
cY:
	Fn2001(m, 42, 73352)
	a = m.M
	abs = m.ExcPending
	if abs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	if tH == 0 {
		goto cP
	}
	adN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = adO
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	if cd != 1 {
		goto e6
	}
	zM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	zN = float64(0)
	V = base.F64_gt(zM, zN) | base.F64_lt(zM, zN)
G:
	if V == 0 {
		goto cP
	}
	goto cO
e6:
	co = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if cd&-129 == 67 {
		Hv = 0
		Hw = *(*int32)(unsafe.Add(a, _consts[33]))
		Hx = *(*int32)(unsafe.Add(a, uint32(Hw+base.I32_trunc_sat_f64_u(co))))
		V = base.B2i32(Hx != Hv)
		goto G
	}
	if cd == 4 {
		V = base.F64_ne(co, float64(0))
		goto G
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(co) != 0)
	goto G
ez:
	HC = Fn2003(m, hL, 7)
	a = m.M
	X = HC
	goto eA
eB:
	hO = hM
	goto eC
eE:
	HP = Fn2003(m, hT, 72)
	a = m.M
	G = HP
	goto eF
eH:
	Fn2001(m, 42, 72808)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	aek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = ael
	Fn2110(m, b+11424, b+9344, 72288, 1252152)
	a = m.M
	H7 = m.ExcPending
	if H7 != 0 {
		goto a
	}
	H8 = Fn963(m)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(H8)
	tT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = tT
	tU = 4680085537279705088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = tU
	tV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = tV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = tT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = tU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = tV
	aem = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = aem
	aen = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = aep
	aeq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = aeq
	Fn1307(m, b+13648, b+9328, b+9312, b+9296, b+9280)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	aer = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aer
	aes = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aes
	goto eL
cR:
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = tP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = tO
	Fn2110(m, b+13648, b+9232, 72288, 1087992)
	a = m.M
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	aeb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aec
	H4 = Fn963(m)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(H4)
	tQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = tQ
	tR = 4680085537279705088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = tR
	tS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = tR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = tS
	aed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = aee
	aef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = aeg
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = aeh
	Fn1307(m, b+13648, b+9216, b+9200, b+9184, b+9168)
	a = m.M
	H6 = m.ExcPending
	if H6 != 0 {
		goto a
	}
	aei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aei
	aej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aej
	goto eK
eJ:
	if tN == 0 {
		goto cS
	}
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = aea
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	if ce != 1 {
		goto e7
	}
	zQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	zR = float64(0)
	ab = base.F64_gt(zQ, zR) | base.F64_lt(zQ, zR)
H:
	if ab == 0 {
		goto cS
	}
	goto cR
e7:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	if ce&-129 == 67 {
		H0 = 0
		H1 = *(*int32)(unsafe.Add(a, _consts[33]))
		H2 = *(*int32)(unsafe.Add(a, uint32(H1+base.I32_trunc_sat_f64_u(cp))))
		ab = base.B2i32(H2 != H0)
		goto H
	}
	if ce == 4 {
		ab = base.F64_ne(cp, float64(0))
		goto H
	}
	ab = base.B2i32(base.I32_trunc_sat_f64_u(cp) != 0)
	goto H
cU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4642648265865560064
	goto b
eV:
	aeE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = aeF
	Iu = 0
	Iv = m.G0
	i = Iv - 48
	m.G0 = i
	h9 = *(*int32)(unsafe.Add(a, _consts[33]))
	azn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	bg = h9 + base.I32_trunc_sat_f64_u(azn)
	Iw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if Iw == Iu {
		goto e8
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if Ix != 0 {
		goto e9
	}
e8:
	t4 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = t4
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = t4
f:
	t6 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = t6
	aeG = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aeG
	ia = base.I32_wrap_i64(t6)
	if ia == 33 {
		goto fa
	}
	if ia != 6 {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 4665131079630323712
cZ:
	m.G0 = i + 48
	aeJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aeJ
	aeK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aeK
	goto b
eT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4679768328175091712
	goto b
eU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4665131079630323712
	goto b
eP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4657900691166068736
	goto b
eR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4679767228663463936
	goto b
eQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4658340495817179136
	goto b
e9:
	Iy = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	z = *(*int64)(unsafe.Add(a, uint32(h9+Iy)))
	if z == 0 {
		t5 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = t5
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = t5
		goto f
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = z
		goto f
	}
	if z&4398046511104 != 0 {
		Fn1982(m, i+32, z)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto f
fb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 4665148671816368128
	goto cZ
fa:
	aeH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = aeH
	aeI = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aeI
	Fn1045(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 195
	azo = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(azo))
	goto cZ
eX:
	t8 = 4680086636791332864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = t8
	t9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = t9
	Fn617(m, b+13648, b+9056, 492411378)
	a = m.M
	IF = m.ExcPending
	if IF != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cf
	aeR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aeR
	azq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(cf)
	*(*float64)(unsafe.Add(a, uint32(d)+2920)) = azq
	if uint32(base.I32_wrap_i64(cf)) < 3 {
		goto F
	}
	goto eY
eW:
	azp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	bh = base.I32_trunc_sat_f64_u(azp)
	if ib == bh {
		H = 1
		goto d
	}
	Iz = 0
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	bj = bi + bh
	IA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if IA != ic {
		goto fc
	}
	if t7 == 195 {
		goto fd
	}
	IB = Fn2091(m, ib, bh, ic)
	a = m.M
	H = IB
	goto d
fc:
	H = Iz
	goto d
fd:
	aeN = *(*int64)(unsafe.Add(a, uint32(bj+4)))
	aeO = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[220])))
	aeP = *(*int64)(unsafe.Add(a, uint32(bj+4)))
	aeQ = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[220])))
	H = base.B2i32(aeN == aeO) & base.B2i32(aeP == aeQ)
	goto d
e1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = 2
	IW = *(*int32)(unsafe.Add(a, _consts[33]))
	azs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	IX = *(*int32)(unsafe.Add(a, uint32(IW+base.I32_trunc_sat_f64_u(azs))))
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(IX)+uint32(_consts[141]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = base.F64_convert_i32_u(int32(uint32(IY)>>4) & 1)
	goto cW
e2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 0
	goto cW
e4:
	IV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	A = *(*int64)(unsafe.Add(a, uint32(in+IV)))
	if A == 0 {
		ud = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = ud
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = ud
		goto e
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = A
		goto e
	}
	if A&4398046511104 != 0 {
		Fn1982(m, k+32, A)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto e
cX:
	I2 = 4
	io = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(io<<1)+uint32(_consts[29]))))
	bl = io * 12
	ad = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30])))
	I3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	if uint32(I3) <= uint32(ad) {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30]))) = ad + ip
	I4 = *(*int32)(unsafe.Add(a, _consts[32]))
	I5 = 7
	*(*uint8)(unsafe.Add(a, uint32(I4+int32(uint32(ad)>>4)))) = uint8(I5)
	ae = ad
ff:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(ae)
	I7 = 0
	I8 = *(*int32)(unsafe.Add(a, _consts[33]))
	af = I8 + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(I2)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(I7)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	iq = ae + 16
	ir = 2147483647
	if uint32(iq) < uint32(ir) {
		goto fg
	}
	is = ir
fh:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = is
	ae0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ae0
	ae1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ae1
	ae2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = ae3
	Fn2110(m, b+13648, b+8992, 328, 1088280)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ui
	ae4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = ae4
	ae5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = ae5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = ui
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = uh
	Fn681(m, b+13648, b+8976, b+8960)
	a = m.M
	Ja = m.ExcPending
	if Ja != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = -2251799813685248
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = uk
	ae6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ae7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = uk
	Fn1336(m, b+13648, b+8944, b+8928, b+8912, 0, b+10880)
	a = m.M
	Jb = m.ExcPending
	if Jb != 0 {
		goto a
	}
	azt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(ul)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = azt
	if uint32(base.I32_wrap_i64(ul)) < 3 {
		goto I
	}
	Jc = 0
	it = *(*int32)(unsafe.Add(a, _consts[35]))
	if it == Jc {
		goto I
	}
	if uint32(c) < uint32(it) {
		goto fi
	}
	Jd = *(*int32)(unsafe.Add(a, _consts[37]))
	iu = int32(uint32(c) >> 5)
	iv = Jd + iu&134217472 + iu&224
	ae8 = *(*int64)(unsafe.Add(a, uint32(iv)))
	ae9 = *(*int64)(unsafe.Add(a, uint32(iv)+16))
	if ae8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ae9^-1) == 0 {
		goto I
	}
fi:
	Je = *(*int32)(unsafe.Add(a, _consts[36]))
	Jf = 1
	*(*uint8)(unsafe.Add(a, uint32(Je+int32(uint32(c)>>9)))) = uint8(Jf)
I:
	Jg = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+896)) = uint8(Jg)
	*(*int64)(unsafe.Add(a, uint32(d)+888)) = 4678971732000768000
	Jh = 0
	iw = *(*int32)(unsafe.Add(a, _consts[35]))
	if iw == Jh {
		goto c0
	}
	if uint32(c) < uint32(iw) {
		goto fj
	}
	Ji = *(*int32)(unsafe.Add(a, _consts[37]))
	ix = int32(uint32(c) >> 5)
	iy = Ji + ix&134217472 + ix&224
	afa = *(*int64)(unsafe.Add(a, uint32(iy)))
	afb = *(*int64)(unsafe.Add(a, uint32(iy)+16))
	if afa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afb^-1) == 0 {
		goto c0
	}
fj:
	Jj = *(*int32)(unsafe.Add(a, _consts[36]))
	Jk = 1
	*(*uint8)(unsafe.Add(a, uint32(Jj+int32(uint32(c)>>9)))) = uint8(Jk)
c0:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = n
	um = 4680091584593657856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = um
	un = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = un
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = un
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = n
	Fn578(m, b+13648, b+8896, b+8880, b+8864, b+8848)
	a = m.M
	Jl = m.ExcPending
	if Jl != 0 {
		goto a
	}
	azu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(uo)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = azu
	if uint32(base.I32_wrap_i64(uo)) < 3 {
		goto J
	}
	Jm = 0
	iz = *(*int32)(unsafe.Add(a, _consts[35]))
	if iz == Jm {
		goto J
	}
	if uint32(c) < uint32(iz) {
		goto fk
	}
	Jn = *(*int32)(unsafe.Add(a, _consts[37]))
	iA = int32(uint32(c) >> 5)
	iB = Jn + iA&134217472 + iA&224
	afc = *(*int64)(unsafe.Add(a, uint32(iB)))
	afd = *(*int64)(unsafe.Add(a, uint32(iB)+16))
	if afc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afd^-1) == 0 {
		goto J
	}
fk:
	Jo = *(*int32)(unsafe.Add(a, _consts[36]))
	Jp = 1
	*(*uint8)(unsafe.Add(a, uint32(Jo+int32(uint32(c)>>9)))) = uint8(Jp)
J:
	Jq = 2
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(iC<<1)+uint32(_consts[29]))))
	bm = iC * 12
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30])))
	Jr = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[31])))
	if uint32(Jr) <= uint32(ag) {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30]))) = ag + iD
	Js = *(*int32)(unsafe.Add(a, _consts[32]))
	Jt = 7
	*(*uint8)(unsafe.Add(a, uint32(Js+int32(uint32(ag)>>4)))) = uint8(Jt)
	ah = ag
fm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(ah)
	Jv = 0
	Jw = *(*int32)(unsafe.Add(a, _consts[33]))
	ai = Jw + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(Jq)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(Jv)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	iE = ah + 16
	iF = 2147483647
	if uint32(iE) < uint32(iF) {
		goto fn
	}
	iG = iF
fo:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = iG
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ch
	afe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afe
	azv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(ch)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = azv
	if uint32(base.I32_wrap_i64(ch)) < 3 {
		goto K
	}
	Jx = 0
	iH = *(*int32)(unsafe.Add(a, _consts[35]))
	if iH == Jx {
		goto K
	}
	if uint32(c) < uint32(iH) {
		goto fp
	}
	Jy = *(*int32)(unsafe.Add(a, _consts[37]))
	iI = int32(uint32(c) >> 5)
	iJ = Jy + iI&134217472 + iI&224
	aff = *(*int64)(unsafe.Add(a, uint32(iJ)))
	afg = *(*int64)(unsafe.Add(a, uint32(iJ)+16))
	if aff&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afg^-1) == 0 {
		goto K
	}
fp:
	Jz = *(*int32)(unsafe.Add(a, _consts[36]))
	JA = 1
	*(*uint8)(unsafe.Add(a, uint32(Jz+int32(uint32(c)>>9)))) = uint8(JA)
K:
	JB = 2
	iK = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<1)+uint32(_consts[29]))))
	bn = iK * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[30])))
	JC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	if uint32(JC) <= uint32(aj) {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[30]))) = aj + iL
	JD = *(*int32)(unsafe.Add(a, _consts[32]))
	JE = 7
	*(*uint8)(unsafe.Add(a, uint32(JD+int32(uint32(aj)>>4)))) = uint8(JE)
	ak = aj
fr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(ak)
	JG = 0
	JH = *(*int32)(unsafe.Add(a, _consts[33]))
	al = JH + ak
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(JB)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(JG)
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = 65536
	iM = ak + 16
	iN = 2147483647
	if uint32(iM) < uint32(iN) {
		goto fs
	}
	iO = iN
ft:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = iO
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ci
	afh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afh
	azw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(ci)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = azw
	if uint32(base.I32_wrap_i64(ci)) < 3 {
		goto L
	}
	JI = 0
	iP = *(*int32)(unsafe.Add(a, _consts[35]))
	if iP == JI {
		goto L
	}
	if uint32(c) < uint32(iP) {
		goto fu
	}
	JJ = *(*int32)(unsafe.Add(a, _consts[37]))
	iQ = int32(uint32(c) >> 5)
	iR = JJ + iQ&134217472 + iQ&224
	afi = *(*int64)(unsafe.Add(a, uint32(iR)))
	afj = *(*int64)(unsafe.Add(a, uint32(iR)+16))
	if afi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afj^-1) == 0 {
		goto L
	}
fu:
	JK = *(*int32)(unsafe.Add(a, _consts[36]))
	JL = 1
	*(*uint8)(unsafe.Add(a, uint32(JK+int32(uint32(c)>>9)))) = uint8(JL)
L:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aV
	up = 4680115773849468928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = up
	uq = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = up
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = aW
	Fn845(m, b+13648, b+8832, b+8816, b+8800)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto a
	}
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = us
	ut = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = ut
	uu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = uu
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = uv
	uw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = uu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = ur
	Fn1134(m, b+13648, b+8784, b+8768, b+8752)
	a = m.M
	JN = m.ExcPending
	if JN != 0 {
		goto a
	}
	azx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+576)) = uint8(ux)
	*(*float64)(unsafe.Add(a, uint32(d)+568)) = azx
	if uint32(base.I32_wrap_i64(ux)) < 3 {
		goto M
	}
	JO = 0
	iS = *(*int32)(unsafe.Add(a, _consts[35]))
	if iS == JO {
		goto M
	}
	if uint32(c) < uint32(iS) {
		goto fv
	}
	JP = *(*int32)(unsafe.Add(a, _consts[37]))
	iT = int32(uint32(c) >> 5)
	iU = JP + iT&134217472 + iT&224
	afk = *(*int64)(unsafe.Add(a, uint32(iU)))
	afl = *(*int64)(unsafe.Add(a, uint32(iU)+16))
	if afk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afl^-1) == 0 {
		goto M
	}
fv:
	JQ = *(*int32)(unsafe.Add(a, _consts[36]))
	JR = 1
	*(*uint8)(unsafe.Add(a, uint32(JQ+int32(uint32(c)>>9)))) = uint8(JR)
M:
	JS = 0
	JT = m.G0
	p = JT - 32
	m.G0 = p
	JU = *(*int32)(unsafe.Add(a, _consts[33]))
	I = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[271])))
	bo = Fn2071(m, I, I)
	a = m.M
	iV = I << 3
	if iV == JS {
		goto fw
	}
	bp = *(*int32)(unsafe.Add(a, _consts[33]))
	JV = *(*int32)(unsafe.Add(a, uint32(bp+bo)+4))
	base.MemoryCopy(m, bp+JV, bp+84944, iV)
fw:
	if I < 1 {
		goto fx
	}
	JW = 0
	JX = *(*int32)(unsafe.Add(a, _consts[33]))
	bq = 84944
	br = JW
	bs = JX
fy:
	uy = *(*int64)(unsafe.Add(a, uint32(bs+bq)))
	if uy&-8796093022208 != -1618481116086272 {
		iW = bs
		goto fz
	}
	JY = Fn2080(m, base.I32_wrap_i64(uy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(JY)
	uz = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = uz
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = uz
	afm = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = afm
	Fn2077(m, bo, br, p)
	a = m.M
	JZ = *(*int32)(unsafe.Add(a, _consts[33]))
	iW = JZ
fz:
	iX = br + 1
	if I != iX {
		bq = bq + 8
		br = iX
		bs = iW
		goto fy
	}
fx:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(bo)
	uA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uA
	uB = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = uB
	uC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = uC
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = uD
	uE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = uC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = uA
	afn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = afn
	Fn753(m, b+13648, b+8736, b+8720, b+8704)
	a = m.M
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	azy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+752)) = uint8(uF)
	*(*float64)(unsafe.Add(a, uint32(d)+744)) = azy
	if uint32(base.I32_wrap_i64(uF)) < 3 {
		goto N
	}
	J1 = 0
	iY = *(*int32)(unsafe.Add(a, _consts[35]))
	if iY == J1 {
		goto N
	}
	if uint32(c) < uint32(iY) {
		goto fA
	}
	J2 = *(*int32)(unsafe.Add(a, _consts[37]))
	iZ = int32(uint32(c) >> 5)
	i0 = J2 + iZ&134217472 + iZ&224
	afo = *(*int64)(unsafe.Add(a, uint32(i0)))
	afp = *(*int64)(unsafe.Add(a, uint32(i0)+16))
	if afo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afp^-1) == 0 {
		goto N
	}
fA:
	J3 = *(*int32)(unsafe.Add(a, _consts[36]))
	J4 = 1
	*(*uint8)(unsafe.Add(a, uint32(J3+int32(uint32(c)>>9)))) = uint8(J4)
N:
	uG = 4680617151151734784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = uG
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = aX
	uH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = aX
	Fn695(m, b+13648, b+8688, b+8672)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	azz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(uI)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = azz
	if uint32(base.I32_wrap_i64(uI)) < 3 {
		goto O
	}
	J6 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if i1 == J6 {
		goto O
	}
	if uint32(c) < uint32(i1) {
		goto fB
	}
	J7 = *(*int32)(unsafe.Add(a, _consts[37]))
	i2 = int32(uint32(c) >> 5)
	i3 = J7 + i2&134217472 + i2&224
	afq = *(*int64)(unsafe.Add(a, uint32(i3)))
	afr = *(*int64)(unsafe.Add(a, uint32(i3)+16))
	if afq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afr^-1) == 0 {
		goto O
	}
fB:
	J8 = *(*int32)(unsafe.Add(a, _consts[36]))
	J9 = 1
	*(*uint8)(unsafe.Add(a, uint32(J8+int32(uint32(c)>>9)))) = uint8(J9)
O:
	uJ = 4680618250663362560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = uJ
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = aY
	uK = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = aY
	Fn695(m, b+13648, b+8656, b+8640)
	a = m.M
	Ka = m.ExcPending
	if Ka != 0 {
		goto a
	}
	azA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+544)) = uint8(uL)
	*(*float64)(unsafe.Add(a, uint32(d)+536)) = azA
	if uint32(base.I32_wrap_i64(uL)) < 3 {
		goto P
	}
	Kb = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if i4 == Kb {
		goto P
	}
	if uint32(c) < uint32(i4) {
		goto fC
	}
	Kc = *(*int32)(unsafe.Add(a, _consts[37]))
	i5 = int32(uint32(c) >> 5)
	i6 = Kc + i5&134217472 + i5&224
	afs = *(*int64)(unsafe.Add(a, uint32(i6)))
	aft = *(*int64)(unsafe.Add(a, uint32(i6)+16))
	if afs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aft^-1) == 0 {
		goto P
	}
fC:
	Kd = *(*int32)(unsafe.Add(a, _consts[36]))
	Ke = 1
	*(*uint8)(unsafe.Add(a, uint32(Kd+int32(uint32(c)>>9)))) = uint8(Ke)
P:
	uM = 4680619350174990336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = uM
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = aZ
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = uM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = uN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = aZ
	Fn695(m, b+13648, b+8624, b+8608)
	a = m.M
	Kf = m.ExcPending
	if Kf != 0 {
		goto a
	}
	azB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+560)) = uint8(uO)
	*(*float64)(unsafe.Add(a, uint32(d)+552)) = azB
	if uint32(base.I32_wrap_i64(uO)) < 3 {
		goto Q
	}
	Kg = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if i7 == Kg {
		goto Q
	}
	if uint32(c) < uint32(i7) {
		goto fD
	}
	Kh = *(*int32)(unsafe.Add(a, _consts[37]))
	i8 = int32(uint32(c) >> 5)
	i9 = Kh + i8&134217472 + i8&224
	afu = *(*int64)(unsafe.Add(a, uint32(i9)))
	afv = *(*int64)(unsafe.Add(a, uint32(i9)+16))
	if afu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afv^-1) == 0 {
		goto Q
	}
fD:
	Ki = *(*int32)(unsafe.Add(a, _consts[36]))
	Kj = 1
	*(*uint8)(unsafe.Add(a, uint32(Ki+int32(uint32(c)>>9)))) = uint8(Kj)
Q:
	uP = 4680619899930804224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = uP
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = a0
	uQ = 4680628696023826432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = a0
	Fn695(m, b+13648, b+8592, b+8576)
	a = m.M
	Kk = m.ExcPending
	if Kk != 0 {
		goto a
	}
	azC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(uR)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = azC
	if uint32(base.I32_wrap_i64(uR)) < 3 {
		goto R
	}
	Kl = 0
	ja = *(*int32)(unsafe.Add(a, _consts[35]))
	if ja == Kl {
		goto R
	}
	if uint32(c) < uint32(ja) {
		goto fE
	}
	Km = *(*int32)(unsafe.Add(a, _consts[37]))
	jb = int32(uint32(c) >> 5)
	jc = Km + jb&134217472 + jb&224
	afw = *(*int64)(unsafe.Add(a, uint32(jc)))
	afx = *(*int64)(unsafe.Add(a, uint32(jc)+16))
	if afw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afx^-1) == 0 {
		goto R
	}
fE:
	Kn = *(*int32)(unsafe.Add(a, _consts[36]))
	Ko = 1
	*(*uint8)(unsafe.Add(a, uint32(Kn+int32(uint32(c)>>9)))) = uint8(Ko)
R:
	afy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = afz
	Fn2110(m, b+13648, b+8560, 74416, 1088352)
	a = m.M
	Kp = m.ExcPending
	if Kp != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cj
	afA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afA
	azD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3264)) = uint8(cj)
	*(*float64)(unsafe.Add(a, uint32(d)+3256)) = azD
	if uint32(base.I32_wrap_i64(cj)) < 3 {
		goto S
	}
	Kq = 0
	jd = *(*int32)(unsafe.Add(a, _consts[35]))
	if jd == Kq {
		goto S
	}
	if uint32(c) < uint32(jd) {
		goto fF
	}
	Kr = *(*int32)(unsafe.Add(a, _consts[37]))
	je = int32(uint32(c) >> 5)
	jf = Kr + je&134217472 + je&224
	afB = *(*int64)(unsafe.Add(a, uint32(jf)))
	afC = *(*int64)(unsafe.Add(a, uint32(jf)+16))
	if afB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afC^-1) == 0 {
		goto S
	}
fF:
	Ks = *(*int32)(unsafe.Add(a, _consts[36]))
	Kt = 1
	*(*uint8)(unsafe.Add(a, uint32(Ks+int32(uint32(c)>>9)))) = uint8(Kt)
S:
	afD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = afE
	Fn2110(m, b+13648, b+8544, 76456, 1088424)
	a = m.M
	Ku = m.ExcPending
	if Ku != 0 {
		goto a
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uS
	Kv = 4
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg<<1)+uint32(_consts[29]))))
	bt = jg * 12
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[30])))
	Kw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[31])))
	if uint32(Kw) <= uint32(am) {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[30]))) = am + jh
	Kx = *(*int32)(unsafe.Add(a, _consts[32]))
	Ky = 7
	*(*uint8)(unsafe.Add(a, uint32(Kx+int32(uint32(am)>>4)))) = uint8(Ky)
	an = am
fH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(an)
	KA = 0
	KB = *(*int32)(unsafe.Add(a, _consts[33]))
	ao = KB + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(Kv)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(KA)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	ji = an + 16
	jj = 2147483647
	if uint32(ji) < uint32(jj) {
		goto fI
	}
	jk = jj
fJ:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = jk
	afF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = afG
	azE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azE))+24)) = a1
	azF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	KC = 2
	*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azF))+16)) = uint8(KC)
	azG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azG))+32)) = a1
	azH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azH))+17)) = uint8(bu)
	azI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azI))+40)) = a1
	azJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azJ))+18)) = uint8(bu)
	azK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azK))+48)) = a1
	azL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jl = g + base.I32_trunc_sat_f64_u(azL)
	*(*uint8)(unsafe.Add(a, uint32(jl)+19)) = uint8(bu)
	KD = 4
	*(*uint16)(unsafe.Add(a, uint32(jl))) = uint16(KD)
	jm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	if jm != 0 {
		goto fK
	}
	KE = 0
	KF = m.G0
	q = KF - 32
	m.G0 = q
	KG = *(*int32)(unsafe.Add(a, _consts[33]))
	J = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[319])))
	bv = Fn2071(m, J, J)
	a = m.M
	jn = J << 3
	if jn == KE {
		goto fL
	}
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	KH = *(*int32)(unsafe.Add(a, uint32(bw+bv)+4))
	base.MemoryCopy(m, bw+KH, bw+85808, jn)
fL:
	if J < 1 {
		goto fM
	}
	KI = 0
	KJ = *(*int32)(unsafe.Add(a, _consts[33]))
	bx = 85808
	by = KI
	bz = KJ
fN:
	uU = *(*int64)(unsafe.Add(a, uint32(bz+bx)))
	if uU&-8796093022208 != -1618481116086272 {
		jo = bz
		goto fO
	}
	KK = Fn2080(m, base.I32_wrap_i64(uU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(KK)
	uV = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = uV
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = uV
	afH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = afH
	Fn2077(m, bv, by, q)
	a = m.M
	KL = *(*int32)(unsafe.Add(a, _consts[33]))
	jo = KL
fO:
	jp = by + 1
	if J != jp {
		bx = bx + 8
		by = jp
		bz = jo
		goto fN
	}
fM:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(bv)
	uW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = uW
	afI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = afJ
	afK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = afK
	Fn1003(m, b+13648, b+8528, 1055088, b+8512)
	a = m.M
	KM = m.ExcPending
	if KM != 0 {
		goto a
	}
fP:
	azN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2736)) = uint8(uX)
	*(*float64)(unsafe.Add(a, uint32(d)+2728)) = azN
	if uint32(base.I32_wrap_i64(uX)) < 3 {
		goto T
	}
	KN = 0
	jq = *(*int32)(unsafe.Add(a, _consts[35]))
	if jq == KN {
		goto T
	}
	if uint32(c) < uint32(jq) {
		goto fQ
	}
	KO = *(*int32)(unsafe.Add(a, _consts[37]))
	jr = int32(uint32(c) >> 5)
	js = KO + jr&134217472 + jr&224
	afL = *(*int64)(unsafe.Add(a, uint32(js)))
	afM = *(*int64)(unsafe.Add(a, uint32(js)+16))
	if afL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afM^-1) == 0 {
		goto T
	}
fQ:
	KP = *(*int32)(unsafe.Add(a, _consts[36]))
	KQ = 1
	*(*uint8)(unsafe.Add(a, uint32(KP+int32(uint32(c)>>9)))) = uint8(KQ)
T:
	afN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = afN
	afO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = afO
	Fn2110(m, b+13648, b+8496, 76336, 1088496)
	a = m.M
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a2
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uY
	azO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(d)+1832)) = azO
	*(*uint8)(unsafe.Add(a, uint32(d)+1840)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto U
	}
	KS = 0
	jt = *(*int32)(unsafe.Add(a, _consts[35]))
	if jt == KS {
		goto U
	}
	if uint32(c) < uint32(jt) {
		goto fR
	}
	KT = *(*int32)(unsafe.Add(a, _consts[37]))
	ju = int32(uint32(c) >> 5)
	jv = KT + ju&134217472 + ju&224
	afP = *(*int64)(unsafe.Add(a, uint32(jv)))
	afQ = *(*int64)(unsafe.Add(a, uint32(jv)+16))
	if afP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(afQ^-1) == 0 {
		goto U
	}
fR:
	KU = *(*int32)(unsafe.Add(a, _consts[36]))
	KV = 1
	*(*uint8)(unsafe.Add(a, uint32(KU+int32(uint32(c)>>9)))) = uint8(KV)
U:
	afR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = afR
	afS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = afS
	afT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = afT
	afU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = afU
	Fn2110(m, b+13648, b+8480, 76184, 1088568)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = u0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uZ
	afV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = afV
	afW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = afW
	Fn2110(m, b+13648, b+8464, 76192, 1088640)
	a = m.M
	KX = m.ExcPending
	if KX != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u1
	afX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = afX
	azP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	KY = 0
	jw = Fn1981(m, KY, 6)
	a = m.M
	KZ = *(*int32)(unsafe.Add(a, _consts[33]))
	jx = jw + KZ
	*(*int32)(unsafe.Add(a, uint32(jx)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jx))) = e + 174
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 6
	zY = base.F64_convert_i32_u(jw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = zY
	K0 = 0
	jy = Fn1981(m, K0, 6)
	a = m.M
	K1 = *(*int32)(unsafe.Add(a, _consts[33]))
	jz = jy + K1
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jz))) = e + 175
	K2 = 0
	jA = Fn1981(m, K2, 6)
	a = m.M
	K3 = *(*int32)(unsafe.Add(a, _consts[33]))
	jB = jA + K3
	*(*int32)(unsafe.Add(a, uint32(jB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jB))) = e + 176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 6
	zZ = base.F64_convert_i32_u(jA)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = zZ
	K4 = 0
	jC = Fn1981(m, K4, 6)
	a = m.M
	K5 = *(*int32)(unsafe.Add(a, _consts[33]))
	jD = jC + K5
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jD))) = e + 177
	K6 = 0
	jE = Fn1981(m, K6, 6)
	a = m.M
	K7 = *(*int32)(unsafe.Add(a, _consts[33]))
	jF = jE + K7
	*(*int32)(unsafe.Add(a, uint32(jF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jF))) = e + 179
	K8 = 0
	jG = Fn1981(m, K8, 6)
	a = m.M
	K9 = *(*int32)(unsafe.Add(a, _consts[33]))
	jH = jG + K9
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jH))) = e + 178
	La = 0
	jI = Fn1981(m, La, 6)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[33]))
	jJ = jI + Lb
	*(*int32)(unsafe.Add(a, uint32(jJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(jJ))) = e + 180
	Lc = 16
	jK = int32(*(*uint8)(unsafe.Add(a, _consts[332])))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(jK<<1)+uint32(_consts[29]))))
	bA = jK * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[30])))
	Ld = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[31])))
	if uint32(Ld) <= uint32(ap) {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[30]))) = ap + jL
	Le = *(*int32)(unsafe.Add(a, _consts[32]))
	Lf = 7
	*(*uint8)(unsafe.Add(a, uint32(Le+int32(uint32(ap)>>4)))) = uint8(Lf)
	aq = ap
fT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(aq)
	Lh = 0
	Li = *(*int32)(unsafe.Add(a, _consts[33]))
	ar = Li + aq
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(Lc)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(Lh)
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 65536
	jM = aq + 16
	jN = 2147483647
	if uint32(jM) < uint32(jN) {
		goto fU
	}
	jO = jN
fV:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = jO
	azQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	l = g + base.I32_trunc_sat_f64_u(azQ)
	azR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = azR
	afY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(afY)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(u1)
	Lj = 1542
	*(*uint16)(unsafe.Add(a, uint32(l)+18)) = uint16(Lj)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 101058054
	Lk = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+88)) = uint8(Lk)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = azP
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = zY
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = base.F64_convert_i32_u(jy)
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = zZ
	*(*float64)(unsafe.Add(a, uint32(l)+64)) = base.F64_convert_i32_u(jC)
	*(*float64)(unsafe.Add(a, uint32(l)+72)) = base.F64_convert_i32_u(jE)
	*(*float64)(unsafe.Add(a, uint32(l)+80)) = base.F64_convert_i32_u(jG)
	*(*float64)(unsafe.Add(a, uint32(l)+96)) = base.F64_convert_i32_u(jI)
	Ll = 9
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Ll)
	jP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333])))
	if jP != 0 {
		goto fW
	}
	Lm = 0
	Ln = m.G0
	r = Ln - 32
	m.G0 = r
	Lo = *(*int32)(unsafe.Add(a, _consts[33]))
	K = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[334])))
	bB = Fn2071(m, K, K)
	a = m.M
	jQ = K << 3
	if jQ == Lm {
		goto fX
	}
	bC = *(*int32)(unsafe.Add(a, _consts[33]))
	Lp = *(*int32)(unsafe.Add(a, uint32(bC+bB)+4))
	base.MemoryCopy(m, bC+Lp, bC+91744, jQ)
fX:
	if K < 1 {
		goto fY
	}
	Lq = 0
	Lr = *(*int32)(unsafe.Add(a, _consts[33]))
	bD = 91744
	bE = Lq
	bF = Lr
fZ:
	u2 = *(*int64)(unsafe.Add(a, uint32(bF+bD)))
	if u2&-8796093022208 != -1618481116086272 {
		jR = bF
		goto f0
	}
	Ls = Fn2080(m, base.I32_wrap_i64(u2))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(Ls)
	u3 = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = u3
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = u3
	afZ = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = afZ
	Fn2077(m, bB, bE, r)
	a = m.M
	Lt = *(*int32)(unsafe.Add(a, _consts[33]))
	jR = Lt
f0:
	jS = bE + 1
	if K != jS {
		bD = bD + 8
		bE = jS
		bF = jR
		goto fZ
	}
fY:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = base.F64_convert_i32_u(bB)
	u4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = u4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = u4
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = af1
	af2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = af2
	Fn1003(m, b+13648, b+8448, 1056384, b+8432)
	a = m.M
	Lu = m.ExcPending
	if Lu != 0 {
		goto a
	}
f1:
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if Lv == 0 {
		goto f2
	}
	af3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = af5
	af6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = af6
	Fn727(m, b+13648, b+8416, 76336, b+8400, 1135224, 1)
	a = m.M
	Lw = m.ExcPending
	if Lw != 0 {
		goto a
	}
	jT = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(jT<<1)+uint32(_consts[29]))))
	bG = jT * 12
	as = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30])))
	Lx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[31])))
	if uint32(Lx) <= uint32(as) {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30]))) = as + jU
	Ly = *(*int32)(unsafe.Add(a, _consts[32]))
	Lz = 72
	*(*uint8)(unsafe.Add(a, uint32(Ly+int32(uint32(as)>>4)))) = uint8(Lz)
	L = as
f4:
	LB = 0
	jV = *(*int32)(unsafe.Add(a, _consts[33]))
	at = jV + L
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = LB
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 4
	jW = L + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	base.MemoryFill(m, jV+jW, int32(0), int32(32))
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(g+L))) = jX
	*(*float64)(unsafe.Add(a, uint32(d)+936)) = base.F64_convert_i32_u(L)
	LC = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+944)) = uint8(LC)
	jY = *(*int32)(unsafe.Add(a, _consts[35]))
	if jY == jX {
		goto c1
	}
	if uint32(c) < uint32(jY) {
		goto f5
	}
	LD = *(*int32)(unsafe.Add(a, _consts[37]))
	jZ = int32(uint32(c) >> 5)
	j0 = LD + jZ&134217472 + jZ&224
	af7 = *(*int64)(unsafe.Add(a, uint32(j0)))
	af8 = *(*int64)(unsafe.Add(a, uint32(j0)+16))
	if af7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(af8^-1) == 0 {
		goto c1
	}
f5:
	LE = *(*int32)(unsafe.Add(a, _consts[36]))
	LF = 1
	*(*uint8)(unsafe.Add(a, uint32(LE+int32(uint32(c)>>9)))) = uint8(LF)
c1:
	LG = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1440)) = uint8(LG)
	*(*int64)(unsafe.Add(a, uint32(d)+1432)) = 0
	LH = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if j1 == LH {
		goto c2
	}
	if uint32(c) < uint32(j1) {
		goto f6
	}
	LI = *(*int32)(unsafe.Add(a, _consts[37]))
	j2 = int32(uint32(c) >> 5)
	j3 = LI + j2&134217472 + j2&224
	af9 = *(*int64)(unsafe.Add(a, uint32(j3)))
	aga = *(*int64)(unsafe.Add(a, uint32(j3)+16))
	if af9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aga^-1) == 0 {
		goto c2
	}
f6:
	LJ = *(*int32)(unsafe.Add(a, _consts[36]))
	LK = 1
	*(*uint8)(unsafe.Add(a, uint32(LJ+int32(uint32(c)>>9)))) = uint8(LK)
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681045960686567424
	azS = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = azS
	u5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = u5
	agb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = agb
	Fn2110(m, b+13632, b+8384, 86240, 1089720)
	a = m.M
	LL = m.ExcPending
	if LL != 0 {
		goto a
	}
	agc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = agd
	age = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = age
	agf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = agg
	agh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = agh
	Fn1300(m, b+10544, b+8368, b+8352, b+8336)
	a = m.M
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681047609954009088
	azT = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = azT
	u6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = u6
	agi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = agi
	Fn2110(m, b+13632, b+8320, 86240, 1089720)
	a = m.M
	LN = m.ExcPending
	if LN != 0 {
		goto a
	}
	agj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = agj
	agk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = agk
	agl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = agl
	agm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = agm
	agn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = ago
	Fn1300(m, b+10544, b+8304, b+8288, b+8272)
	a = m.M
	LO = m.ExcPending
	if LO != 0 {
		goto a
	}
	azU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(u7)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = azU
	if uint32(base.I32_wrap_i64(u7)) < 3 {
		goto V
	}
	LP = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if j4 == LP {
		goto V
	}
	if uint32(c) < uint32(j4) {
		goto f7
	}
	LQ = *(*int32)(unsafe.Add(a, _consts[37]))
	j5 = int32(uint32(c) >> 5)
	j6 = LQ + j5&134217472 + j5&224
	agp = *(*int64)(unsafe.Add(a, uint32(j6)))
	agq = *(*int64)(unsafe.Add(a, uint32(j6)+16))
	if agp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(agq^-1) == 0 {
		goto V
	}
f7:
	LR = *(*int32)(unsafe.Add(a, _consts[36]))
	LS = 1
	*(*uint8)(unsafe.Add(a, uint32(LR+int32(uint32(c)>>9)))) = uint8(LS)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681048709465636864
	azV = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = azV
	u8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = u8
	agr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = agr
	Fn2110(m, b+13632, b+8256, 86240, 1089720)
	a = m.M
	LT = m.ExcPending
	if LT != 0 {
		goto a
	}
	ags = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = ags
	agt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = agu
	agv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = agw
	agx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = agx
	Fn1300(m, b+10544, b+8240, b+8224, b+8208)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto a
	}
	azW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(u9)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = azW
	if uint32(base.I32_wrap_i64(u9)) < 3 {
		goto W
	}
	LV = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if j7 == LV {
		goto W
	}
	if uint32(c) < uint32(j7) {
		goto f8
	}
	LW = *(*int32)(unsafe.Add(a, _consts[37]))
	j8 = int32(uint32(c) >> 5)
	j9 = LW + j8&134217472 + j8&224
	agy = *(*int64)(unsafe.Add(a, uint32(j9)))
	agz = *(*int64)(unsafe.Add(a, uint32(j9)+16))
	if agy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(agz^-1) == 0 {
		goto W
	}
f8:
	LX = *(*int32)(unsafe.Add(a, _consts[36]))
	LY = 1
	*(*uint8)(unsafe.Add(a, uint32(LX+int32(uint32(c)>>9)))) = uint8(LY)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681049808977264640
	azX = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = azX
	va = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = va
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = va
	agA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = agA
	Fn2110(m, b+13632, b+8192, 86240, 1089720)
	a = m.M
	LZ = m.ExcPending
	if LZ != 0 {
		goto a
	}
	agB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = agC
	agD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = agF
	agG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = agG
	Fn1300(m, b+10544, b+8176, b+8160, b+8144)
	a = m.M
	L0 = m.ExcPending
	if L0 != 0 {
		goto a
	}
	azY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(vb)
	*(*float64)(unsafe.Add(a, uint32(d)+392)) = azY
	if uint32(base.I32_wrap_i64(vb)) < 3 {
		goto X
	}
	L2 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[35]))
	if ka == L2 {
		goto X
	}
	if uint32(c) < uint32(ka) {
		goto f9
	}
	L3 = *(*int32)(unsafe.Add(a, _consts[37]))
	kb = int32(uint32(c) >> 5)
	kc = L3 + kb&134217472 + kb&224
	agH = *(*int64)(unsafe.Add(a, uint32(kc)))
	agI = *(*int64)(unsafe.Add(a, uint32(kc)+16))
	if agH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(agI^-1) == 0 {
		goto X
	}
f9:
	L5 = *(*int32)(unsafe.Add(a, _consts[36]))
	L6 = 1
	*(*uint8)(unsafe.Add(a, uint32(L5+int32(uint32(c)>>9)))) = uint8(L6)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681051458244706304
	azZ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = azZ
	vc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = vc
	agJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = agJ
	Fn2110(m, b+13632, b+8128, 86240, 1089720)
	a = m.M
	L8 = m.ExcPending
	if L8 != 0 {
		goto a
	}
	agK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = agK
	agL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = agL
	agM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = agM
	agN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = agN
	agO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = agO
	agP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = agP
	Fn1300(m, b+10544, b+8112, b+8096, b+8080)
	a = m.M
	L9 = m.ExcPending
	if L9 != 0 {
		goto a
	}
	az0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+496)) = uint8(vd)
	*(*float64)(unsafe.Add(a, uint32(d)+488)) = az0
	if uint32(base.I32_wrap_i64(vd)) < 3 {
		goto Y
	}
	Ma = 0
	kd = *(*int32)(unsafe.Add(a, _consts[35]))
	if kd == Ma {
		goto Y
	}
	if uint32(c) < uint32(kd) {
		goto ga
	}
	Mb = *(*int32)(unsafe.Add(a, _consts[37]))
	ke = int32(uint32(c) >> 5)
	kf = Mb + ke&134217472 + ke&224
	agQ = *(*int64)(unsafe.Add(a, uint32(kf)))
	agR = *(*int64)(unsafe.Add(a, uint32(kf)+16))
	if agQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(agR^-1) == 0 {
		goto Y
	}
ga:
	Mc = *(*int32)(unsafe.Add(a, _consts[36]))
	Md = 1
	*(*uint8)(unsafe.Add(a, uint32(Mc+int32(uint32(c)>>9)))) = uint8(Md)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681053657267961856
	az1 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = az1
	ve = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = ve
	agS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = agS
	Fn2110(m, b+13632, b+8064, 86240, 1089720)
	a = m.M
	Me = m.ExcPending
	if Me != 0 {
		goto a
	}
	agT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = agT
	agU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = agV
	agW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = agW
	agX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = agX
	agY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = agY
	Fn1300(m, b+10544, b+8048, b+8032, b+8016)
	a = m.M
	Mf = m.ExcPending
	if Mf != 0 {
		goto a
	}
	az2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+432)) = uint8(vf)
	*(*float64)(unsafe.Add(a, uint32(d)+424)) = az2
	if uint32(base.I32_wrap_i64(vf)) < 3 {
		goto Z
	}
	Mg = 0
	kg = *(*int32)(unsafe.Add(a, _consts[35]))
	if kg == Mg {
		goto Z
	}
	if uint32(c) < uint32(kg) {
		goto gb
	}
	Mh = *(*int32)(unsafe.Add(a, _consts[37]))
	kh = int32(uint32(c) >> 5)
	ki = Mh + kh&134217472 + kh&224
	agZ = *(*int64)(unsafe.Add(a, uint32(ki)))
	ag0 = *(*int64)(unsafe.Add(a, uint32(ki)+16))
	if agZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ag0^-1) == 0 {
		goto Z
	}
gb:
	Mi = *(*int32)(unsafe.Add(a, _consts[36]))
	Mj = 1
	*(*uint8)(unsafe.Add(a, uint32(Mi+int32(uint32(c)>>9)))) = uint8(Mj)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681054756779589632
	az3 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = az3
	vg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = vg
	ag1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = ag1
	Fn2110(m, b+13632, b+8000, 86240, 1089720)
	a = m.M
	Mk = m.ExcPending
	if Mk != 0 {
		goto a
	}
	ag2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = ag2
	ag3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = ag3
	ag4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = ag4
	ag5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = ag5
	ag6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = ag6
	ag7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = ag7
	Fn1300(m, b+10544, b+7984, b+7968, b+7952)
	a = m.M
	Ml = m.ExcPending
	if Ml != 0 {
		goto a
	}
	az4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+448)) = uint8(vh)
	*(*float64)(unsafe.Add(a, uint32(d)+440)) = az4
	if uint32(base.I32_wrap_i64(vh)) < 3 {
		goto aa
	}
	Mm = 0
	kj = *(*int32)(unsafe.Add(a, _consts[35]))
	if kj == Mm {
		goto aa
	}
	if uint32(c) < uint32(kj) {
		goto gc
	}
	Mn = *(*int32)(unsafe.Add(a, _consts[37]))
	kk = int32(uint32(c) >> 5)
	kl = Mn + kk&134217472 + kk&224
	ag8 = *(*int64)(unsafe.Add(a, uint32(kl)))
	ag9 = *(*int64)(unsafe.Add(a, uint32(kl)+16))
	if ag8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ag9^-1) == 0 {
		goto aa
	}
gc:
	Mo = *(*int32)(unsafe.Add(a, _consts[36]))
	Mp = 1
	*(*uint8)(unsafe.Add(a, uint32(Mo+int32(uint32(c)>>9)))) = uint8(Mp)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681055856291217408
	az5 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = az5
	vi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = vi
	aha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = aha
	Fn2110(m, b+13632, b+7936, 86240, 1089720)
	a = m.M
	Mq = m.ExcPending
	if Mq != 0 {
		goto a
	}
	ahb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ahb
	ahc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = ahc
	ahd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = ahd
	ahe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = ahf
	ahg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = ahg
	Fn1300(m, b+10544, b+7920, b+7904, b+7888)
	a = m.M
	Mr = m.ExcPending
	if Mr != 0 {
		goto a
	}
	az6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+464)) = uint8(vj)
	*(*float64)(unsafe.Add(a, uint32(d)+456)) = az6
	if uint32(base.I32_wrap_i64(vj)) < 3 {
		goto ab
	}
	Ms = 0
	km = *(*int32)(unsafe.Add(a, _consts[35]))
	if km == Ms {
		goto ab
	}
	if uint32(c) < uint32(km) {
		goto gd
	}
	Mt = *(*int32)(unsafe.Add(a, _consts[37]))
	kn = int32(uint32(c) >> 5)
	ko = Mt + kn&134217472 + kn&224
	ahh = *(*int64)(unsafe.Add(a, uint32(ko)))
	ahi = *(*int64)(unsafe.Add(a, uint32(ko)+16))
	if ahh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ahi^-1) == 0 {
		goto ab
	}
gd:
	Mu = *(*int32)(unsafe.Add(a, _consts[36]))
	Mv = 1
	*(*uint8)(unsafe.Add(a, uint32(Mu+int32(uint32(c)>>9)))) = uint8(Mv)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681057505558659072
	az7 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = az7
	vk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = vk
	ahj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = ahj
	Fn2110(m, b+13632, b+7872, 86240, 1089720)
	a = m.M
	Mw = m.ExcPending
	if Mw != 0 {
		goto a
	}
	ahk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ahk
	ahl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = ahm
	ahn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = ahn
	aho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = aho
	ahp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = ahp
	Fn1300(m, b+10544, b+7856, b+7840, b+7824)
	a = m.M
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	az8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+480)) = uint8(vl)
	*(*float64)(unsafe.Add(a, uint32(d)+472)) = az8
	if uint32(base.I32_wrap_i64(vl)) < 3 {
		goto ac
	}
	My = 0
	kp = *(*int32)(unsafe.Add(a, _consts[35]))
	if kp == My {
		goto ac
	}
	if uint32(c) < uint32(kp) {
		goto ge
	}
	Mz = *(*int32)(unsafe.Add(a, _consts[37]))
	kq = int32(uint32(c) >> 5)
	kr = Mz + kq&134217472 + kq&224
	ahq = *(*int64)(unsafe.Add(a, uint32(kr)))
	ahr = *(*int64)(unsafe.Add(a, uint32(kr)+16))
	if ahq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ahr^-1) == 0 {
		goto ac
	}
ge:
	MA = *(*int32)(unsafe.Add(a, _consts[36]))
	MB = 1
	*(*uint8)(unsafe.Add(a, uint32(MA+int32(uint32(c)>>9)))) = uint8(MB)
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681059154826100736
	az9 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = az9
	vm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = vm
	ahs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = ahs
	Fn2110(m, b+13632, b+7808, 86240, 1089720)
	a = m.M
	MC = m.ExcPending
	if MC != 0 {
		goto a
	}
	aht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = aht
	ahu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = ahv
	ahw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = ahw
	ahx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = ahx
	ahy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = ahy
	Fn1300(m, b+10544, b+7792, b+7776, b+7760)
	a = m.M
	MD = m.ExcPending
	if MD != 0 {
		goto a
	}
	aAa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(vn)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = aAa
	if uint32(base.I32_wrap_i64(vn)) < 3 {
		goto ad
	}
	ME = 0
	ks = *(*int32)(unsafe.Add(a, _consts[35]))
	if ks == ME {
		goto ad
	}
	if uint32(c) < uint32(ks) {
		goto gf
	}
	MF = *(*int32)(unsafe.Add(a, _consts[37]))
	kt = int32(uint32(c) >> 5)
	ku = MF + kt&134217472 + kt&224
	ahz = *(*int64)(unsafe.Add(a, uint32(ku)))
	ahA = *(*int64)(unsafe.Add(a, uint32(ku)+16))
	if ahz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ahA^-1) == 0 {
		goto ad
	}
gf:
	MG = *(*int32)(unsafe.Add(a, _consts[36]))
	MH = 1
	*(*uint8)(unsafe.Add(a, uint32(MG+int32(uint32(c)>>9)))) = uint8(MH)
ad:
	vo = 4681060254337728512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = vo
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = a3
	vp = 4681061903605170176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = vp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = vp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = a3
	Fn695(m, b+13648, b+7744, b+7728)
	a = m.M
	MI = m.ExcPending
	if MI != 0 {
		goto a
	}
	aAb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(vq)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = aAb
	if uint32(base.I32_wrap_i64(vq)) < 3 {
		goto ae
	}
	MJ = 0
	kv = *(*int32)(unsafe.Add(a, _consts[35]))
	if kv == MJ {
		goto ae
	}
	if uint32(c) < uint32(kv) {
		goto gg
	}
	MK = *(*int32)(unsafe.Add(a, _consts[37]))
	kw = int32(uint32(c) >> 5)
	kx = MK + kw&134217472 + kw&224
	ahB = *(*int64)(unsafe.Add(a, uint32(kx)))
	ahC = *(*int64)(unsafe.Add(a, uint32(kx)+16))
	if ahB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ahC^-1) == 0 {
		goto ae
	}
gg:
	ML = *(*int32)(unsafe.Add(a, _consts[36]))
	MM = 1
	*(*uint8)(unsafe.Add(a, uint32(ML+int32(uint32(c)>>9)))) = uint8(MM)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681062453360984064
	aAc = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAc
	vr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = vr
	ahD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = ahD
	Fn2110(m, b+13632, b+7712, 86240, 1089720)
	a = m.M
	MN = m.ExcPending
	if MN != 0 {
		goto a
	}
	ahE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = ahE
	ahF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = ahF
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = ahG
	ahH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = ahH
	ahI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = ahJ
	Fn1300(m, b+10544, b+7696, b+7680, b+7664)
	a = m.M
	MO = m.ExcPending
	if MO != 0 {
		goto a
	}
	aAd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(vs)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = aAd
	if uint32(base.I32_wrap_i64(vs)) < 3 {
		goto af
	}
	MP = 0
	ky = *(*int32)(unsafe.Add(a, _consts[35]))
	if ky == MP {
		goto af
	}
	if uint32(c) < uint32(ky) {
		goto gh
	}
	MQ = *(*int32)(unsafe.Add(a, _consts[37]))
	kz = int32(uint32(c) >> 5)
	kA = MQ + kz&134217472 + kz&224
	ahK = *(*int64)(unsafe.Add(a, uint32(kA)))
	ahL = *(*int64)(unsafe.Add(a, uint32(kA)+16))
	if ahK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ahL^-1) == 0 {
		goto af
	}
gh:
	MR = *(*int32)(unsafe.Add(a, _consts[36]))
	MS = 1
	*(*uint8)(unsafe.Add(a, uint32(MR+int32(uint32(c)>>9)))) = uint8(MS)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681048709465636864
	aAe = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAe
	vt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = vt
	ahM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = ahM
	Fn2110(m, b+13632, b+7648, 86240, 1089720)
	a = m.M
	MT = m.ExcPending
	if MT != 0 {
		goto a
	}
	ahN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = ahO
	ahP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = ahP
	ahQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = ahQ
	ahR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = ahR
	ahS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = ahS
	Fn1300(m, b+10544, b+7632, b+7616, b+7600)
	a = m.M
	MU = m.ExcPending
	if MU != 0 {
		goto a
	}
	aAf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(vu)
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = aAf
	if uint32(base.I32_wrap_i64(vu)) < 3 {
		goto ag
	}
	MV = 0
	kB = *(*int32)(unsafe.Add(a, _consts[35]))
	if kB == MV {
		goto ag
	}
	if uint32(c) < uint32(kB) {
		goto gi
	}
	MW = *(*int32)(unsafe.Add(a, _consts[37]))
	kC = int32(uint32(c) >> 5)
	kD = MW + kC&134217472 + kC&224
	ahT = *(*int64)(unsafe.Add(a, uint32(kD)))
	ahU = *(*int64)(unsafe.Add(a, uint32(kD)+16))
	if ahT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ahU^-1) == 0 {
		goto ag
	}
gi:
	MX = *(*int32)(unsafe.Add(a, _consts[36]))
	MY = 1
	*(*uint8)(unsafe.Add(a, uint32(MX+int32(uint32(c)>>9)))) = uint8(MY)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681064652384239616
	aAg = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAg
	vv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = vv
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = ahV
	Fn2110(m, b+13632, b+7584, 86240, 1089720)
	a = m.M
	MZ = m.ExcPending
	if MZ != 0 {
		goto a
	}
	ahW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = ahW
	ahX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = ahX
	ahY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = ahY
	ahZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = ahZ
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = ah0
	ah1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = ah1
	Fn1300(m, b+10544, b+7568, b+7552, b+7536)
	a = m.M
	M0 = m.ExcPending
	if M0 != 0 {
		goto a
	}
	aAh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+512)) = uint8(vw)
	*(*float64)(unsafe.Add(a, uint32(d)+504)) = aAh
	if uint32(base.I32_wrap_i64(vw)) < 3 {
		goto ah
	}
	M1 = 0
	kE = *(*int32)(unsafe.Add(a, _consts[35]))
	if kE == M1 {
		goto ah
	}
	if uint32(c) < uint32(kE) {
		goto gj
	}
	M2 = *(*int32)(unsafe.Add(a, _consts[37]))
	kF = int32(uint32(c) >> 5)
	kG = M2 + kF&134217472 + kF&224
	ah2 = *(*int64)(unsafe.Add(a, uint32(kG)))
	ah3 = *(*int64)(unsafe.Add(a, uint32(kG)+16))
	if ah2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ah3^-1) == 0 {
		goto ah
	}
gj:
	M3 = *(*int32)(unsafe.Add(a, _consts[36]))
	M4 = 1
	*(*uint8)(unsafe.Add(a, uint32(M3+int32(uint32(c)>>9)))) = uint8(M4)
ah:
	vx = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = vx
	vy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = vy
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = C
	vz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = C
	Fn753(m, b+13648, b+7520, b+7504, b+7488)
	a = m.M
	M5 = m.ExcPending
	if M5 != 0 {
		goto a
	}
	aAi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+528)) = uint8(vA)
	*(*float64)(unsafe.Add(a, uint32(d)+520)) = aAi
	if uint32(base.I32_wrap_i64(vA)) < 3 {
		goto ai
	}
	M6 = 0
	kH = *(*int32)(unsafe.Add(a, _consts[35]))
	if kH == M6 {
		goto ai
	}
	if uint32(c) < uint32(kH) {
		goto gk
	}
	M7 = *(*int32)(unsafe.Add(a, _consts[37]))
	kI = int32(uint32(c) >> 5)
	kJ = M7 + kI&134217472 + kI&224
	ah4 = *(*int64)(unsafe.Add(a, uint32(kJ)))
	ah5 = *(*int64)(unsafe.Add(a, uint32(kJ)+16))
	if ah4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ah5^-1) == 0 {
		goto ai
	}
gk:
	M8 = *(*int32)(unsafe.Add(a, _consts[36]))
	M9 = 1
	*(*uint8)(unsafe.Add(a, uint32(M8+int32(uint32(c)>>9)))) = uint8(M9)
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681065751895867392
	aAj = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAj
	vB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = vB
	ah6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = ah6
	Fn2110(m, b+13632, b+7472, 86240, 1089720)
	a = m.M
	Na = m.ExcPending
	if Na != 0 {
		goto a
	}
	ah7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = ah7
	ah8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = ah8
	ah9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = ah9
	aia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = aia
	aib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = aib
	aic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = aic
	Fn1300(m, b+10544, b+7456, b+7440, b+7424)
	a = m.M
	Nb = m.ExcPending
	if Nb != 0 {
		goto a
	}
	aAk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+592)) = uint8(vC)
	*(*float64)(unsafe.Add(a, uint32(d)+584)) = aAk
	if uint32(base.I32_wrap_i64(vC)) < 3 {
		goto aj
	}
	Nc = 0
	kK = *(*int32)(unsafe.Add(a, _consts[35]))
	if kK == Nc {
		goto aj
	}
	if uint32(c) < uint32(kK) {
		goto gl
	}
	Nd = *(*int32)(unsafe.Add(a, _consts[37]))
	kL = int32(uint32(c) >> 5)
	kM = Nd + kL&134217472 + kL&224
	aid = *(*int64)(unsafe.Add(a, uint32(kM)))
	aie = *(*int64)(unsafe.Add(a, uint32(kM)+16))
	if aid&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aie^-1) == 0 {
		goto aj
	}
gl:
	Ne = *(*int32)(unsafe.Add(a, _consts[36]))
	Nf = 1
	*(*uint8)(unsafe.Add(a, uint32(Ne+int32(uint32(c)>>9)))) = uint8(Nf)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4679792517430902784
	aAl = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAl
	vD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = vD
	aif = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = aif
	Fn2110(m, b+13632, b+7408, 86240, 1089720)
	a = m.M
	Ng = m.ExcPending
	if Ng != 0 {
		goto a
	}
	aig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = aig
	aih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = aih
	aii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = aii
	aij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = aij
	aik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = aik
	ail = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = ail
	Fn1300(m, b+10544, b+7392, b+7376, b+7360)
	a = m.M
	Nh = m.ExcPending
	if Nh != 0 {
		goto a
	}
	aAm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+608)) = uint8(vE)
	*(*float64)(unsafe.Add(a, uint32(d)+600)) = aAm
	if uint32(base.I32_wrap_i64(vE)) < 3 {
		goto ak
	}
	Ni = 0
	kN = *(*int32)(unsafe.Add(a, _consts[35]))
	if kN == Ni {
		goto ak
	}
	if uint32(c) < uint32(kN) {
		goto gm
	}
	Nj = *(*int32)(unsafe.Add(a, _consts[37]))
	kO = int32(uint32(c) >> 5)
	kP = Nj + kO&134217472 + kO&224
	aim = *(*int64)(unsafe.Add(a, uint32(kP)))
	ain = *(*int64)(unsafe.Add(a, uint32(kP)+16))
	if aim&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ain^-1) == 0 {
		goto ak
	}
gm:
	Nk = *(*int32)(unsafe.Add(a, _consts[36]))
	Nl = 1
	*(*uint8)(unsafe.Add(a, uint32(Nk+int32(uint32(c)>>9)))) = uint8(Nl)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681066851407495168
	aAn = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAn
	vF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = vF
	aio = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = aio
	Fn2110(m, b+13632, b+7344, 86240, 1089720)
	a = m.M
	Nm = m.ExcPending
	if Nm != 0 {
		goto a
	}
	aip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = aip
	aiq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = aiq
	air = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = air
	ais = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = ais
	ait = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = ait
	aiu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = aiu
	Fn1300(m, b+10544, b+7328, b+7312, b+7296)
	a = m.M
	Nn = m.ExcPending
	if Nn != 0 {
		goto a
	}
	aAo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+624)) = uint8(vG)
	*(*float64)(unsafe.Add(a, uint32(d)+616)) = aAo
	if uint32(base.I32_wrap_i64(vG)) < 3 {
		goto al
	}
	No = 0
	kQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if kQ == No {
		goto al
	}
	if uint32(c) < uint32(kQ) {
		goto gn
	}
	Np = *(*int32)(unsafe.Add(a, _consts[37]))
	kR = int32(uint32(c) >> 5)
	kS = Np + kR&134217472 + kR&224
	aiv = *(*int64)(unsafe.Add(a, uint32(kS)))
	aiw = *(*int64)(unsafe.Add(a, uint32(kS)+16))
	if aiv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aiw^-1) == 0 {
		goto al
	}
gn:
	Nq = *(*int32)(unsafe.Add(a, _consts[36]))
	Nr = 1
	*(*uint8)(unsafe.Add(a, uint32(Nq+int32(uint32(c)>>9)))) = uint8(Nr)
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680180645035507712
	aAp = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAp
	vH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = vH
	aix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = aix
	Fn2110(m, b+13632, b+7280, 86240, 1089720)
	a = m.M
	Ns = m.ExcPending
	if Ns != 0 {
		goto a
	}
	aiy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = aiy
	aiz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = aiz
	aiA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = aiB
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = aiC
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = aiD
	Fn1300(m, b+10544, b+7264, b+7248, b+7232)
	a = m.M
	Nt = m.ExcPending
	if Nt != 0 {
		goto a
	}
	aAq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+640)) = uint8(vI)
	*(*float64)(unsafe.Add(a, uint32(d)+632)) = aAq
	if uint32(base.I32_wrap_i64(vI)) < 3 {
		goto am
	}
	Nu = 0
	kT = *(*int32)(unsafe.Add(a, _consts[35]))
	if kT == Nu {
		goto am
	}
	if uint32(c) < uint32(kT) {
		goto gp
	}
	Nv = *(*int32)(unsafe.Add(a, _consts[37]))
	kU = int32(uint32(c) >> 5)
	kV = Nv + kU&134217472 + kU&224
	aiE = *(*int64)(unsafe.Add(a, uint32(kV)))
	aiF = *(*int64)(unsafe.Add(a, uint32(kV)+16))
	if aiE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aiF^-1) == 0 {
		goto am
	}
gp:
	Nw = *(*int32)(unsafe.Add(a, _consts[36]))
	Nx = 1
	*(*uint8)(unsafe.Add(a, uint32(Nw+int32(uint32(c)>>9)))) = uint8(Nx)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680865640779612160
	aAr = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAr
	vJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = vJ
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = aiG
	Fn2110(m, b+13632, b+7216, 86240, 1089720)
	a = m.M
	Ny = m.ExcPending
	if Ny != 0 {
		goto a
	}
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = aiH
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = aiI
	aiJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = aiL
	aiM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = aiM
	Fn1300(m, b+10544, b+7200, b+7184, b+7168)
	a = m.M
	Nz = m.ExcPending
	if Nz != 0 {
		goto a
	}
	aAs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+672)) = uint8(vK)
	*(*float64)(unsafe.Add(a, uint32(d)+664)) = aAs
	if uint32(base.I32_wrap_i64(vK)) < 3 {
		goto an
	}
	NA = 0
	kW = *(*int32)(unsafe.Add(a, _consts[35]))
	if kW == NA {
		goto an
	}
	if uint32(c) < uint32(kW) {
		goto gq
	}
	NB = *(*int32)(unsafe.Add(a, _consts[37]))
	kX = int32(uint32(c) >> 5)
	kY = NB + kX&134217472 + kX&224
	aiN = *(*int64)(unsafe.Add(a, uint32(kY)))
	aiO = *(*int64)(unsafe.Add(a, uint32(kY)+16))
	if aiN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aiO^-1) == 0 {
		goto an
	}
gq:
	NC = *(*int32)(unsafe.Add(a, _consts[36]))
	ND = 1
	*(*uint8)(unsafe.Add(a, uint32(NC+int32(uint32(c)>>9)))) = uint8(ND)
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680864541267984384
	aAt = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAt
	vL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = vL
	aiP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = aiP
	Fn2110(m, b+13632, b+7152, 86240, 1089720)
	a = m.M
	NE = m.ExcPending
	if NE != 0 {
		goto a
	}
	aiQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = aiQ
	aiR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = aiR
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = aiS
	aiT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = aiT
	aiU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = aiU
	aiV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = aiV
	Fn1300(m, b+10544, b+7136, b+7120, b+7104)
	a = m.M
	NF = m.ExcPending
	if NF != 0 {
		goto a
	}
	aAu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+416)) = uint8(vM)
	*(*float64)(unsafe.Add(a, uint32(d)+408)) = aAu
	if uint32(base.I32_wrap_i64(vM)) < 3 {
		goto ao
	}
	NG = 0
	kZ = *(*int32)(unsafe.Add(a, _consts[35]))
	if kZ == NG {
		goto ao
	}
	if uint32(c) < uint32(kZ) {
		goto gr
	}
	NH = *(*int32)(unsafe.Add(a, _consts[37]))
	k0 = int32(uint32(c) >> 5)
	k1 = NH + k0&134217472 + k0&224
	aiW = *(*int64)(unsafe.Add(a, uint32(k1)))
	aiX = *(*int64)(unsafe.Add(a, uint32(k1)+16))
	if aiW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aiX^-1) == 0 {
		goto ao
	}
gr:
	NI = *(*int32)(unsafe.Add(a, _consts[36]))
	NJ = 1
	*(*uint8)(unsafe.Add(a, uint32(NI+int32(uint32(c)>>9)))) = uint8(NJ)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681067401163309056
	aAv = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAv
	vN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = vN
	aiY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = aiY
	Fn2110(m, b+13632, b+7088, 86240, 1089720)
	a = m.M
	NK = m.ExcPending
	if NK != 0 {
		goto a
	}
	aiZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = aiZ
	ai0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = ai0
	ai1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = ai1
	ai2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = ai2
	ai3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = ai3
	ai4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = ai4
	Fn1300(m, b+10544, b+7072, b+7056, b+7040)
	a = m.M
	NL = m.ExcPending
	if NL != 0 {
		goto a
	}
	aAw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(vO)
	*(*float64)(unsafe.Add(a, uint32(d)+648)) = aAw
	if uint32(base.I32_wrap_i64(vO)) < 3 {
		goto ap
	}
	NM = 0
	k2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if k2 == NM {
		goto ap
	}
	if uint32(c) < uint32(k2) {
		goto gs
	}
	NN = *(*int32)(unsafe.Add(a, _consts[37]))
	k3 = int32(uint32(c) >> 5)
	k4 = NN + k3&134217472 + k3&224
	ai5 = *(*int64)(unsafe.Add(a, uint32(k4)))
	ai6 = *(*int64)(unsafe.Add(a, uint32(k4)+16))
	if ai5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ai6^-1) == 0 {
		goto ap
	}
gs:
	NO = *(*int32)(unsafe.Add(a, _consts[36]))
	NP = 1
	*(*uint8)(unsafe.Add(a, uint32(NO+int32(uint32(c)>>9)))) = uint8(NP)
ap:
	vP = 4681067950919122944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = vP
	vQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = vQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = vP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = vQ
	Fn364(m, b+13648, c, b+7024)
	a = m.M
	NQ = m.ExcPending
	if NQ != 0 {
		goto a
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = vR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = vS
	aAx = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAx
	vT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = vT
	ai7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = ai7
	Fn2110(m, b+13632, b+7008, 86240, 1089720)
	a = m.M
	NR = m.ExcPending
	if NR != 0 {
		goto a
	}
	ai8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = ai8
	ai9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = ai9
	aja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = aja
	ajb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = ajc
	ajd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = ajd
	Fn1300(m, b+10544, b+6992, b+6976, b+6960)
	a = m.M
	NS = m.ExcPending
	if NS != 0 {
		goto a
	}
	aAy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+736)) = uint8(vU)
	*(*float64)(unsafe.Add(a, uint32(d)+728)) = aAy
	if uint32(base.I32_wrap_i64(vU)) < 3 {
		goto aq
	}
	NT = 0
	k5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if k5 == NT {
		goto aq
	}
	if uint32(c) < uint32(k5) {
		goto gt
	}
	NU = *(*int32)(unsafe.Add(a, _consts[37]))
	k6 = int32(uint32(c) >> 5)
	k7 = NU + k6&134217472 + k6&224
	aje = *(*int64)(unsafe.Add(a, uint32(k7)))
	ajf = *(*int64)(unsafe.Add(a, uint32(k7)+16))
	if aje&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ajf^-1) == 0 {
		goto aq
	}
gt:
	NV = *(*int32)(unsafe.Add(a, _consts[36]))
	NW = 1
	*(*uint8)(unsafe.Add(a, uint32(NV+int32(uint32(c)>>9)))) = uint8(NW)
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681072898721447936
	aAz = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAz
	vV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = vV
	ajg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = ajg
	Fn2110(m, b+13632, b+6944, 86240, 1089720)
	a = m.M
	NX = m.ExcPending
	if NX != 0 {
		goto a
	}
	ajh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = ajh
	aji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = aji
	ajj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = ajj
	ajk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = ajk
	ajl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = ajm
	Fn1300(m, b+10544, b+6928, b+6912, b+6896)
	a = m.M
	NY = m.ExcPending
	if NY != 0 {
		goto a
	}
	aAA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+688)) = uint8(vW)
	*(*float64)(unsafe.Add(a, uint32(d)+680)) = aAA
	if uint32(base.I32_wrap_i64(vW)) < 3 {
		goto ar
	}
	NZ = 0
	k8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if k8 == NZ {
		goto ar
	}
	if uint32(c) < uint32(k8) {
		goto gu
	}
	N0 = *(*int32)(unsafe.Add(a, _consts[37]))
	k9 = int32(uint32(c) >> 5)
	la = N0 + k9&134217472 + k9&224
	ajn = *(*int64)(unsafe.Add(a, uint32(la)))
	ajo = *(*int64)(unsafe.Add(a, uint32(la)+16))
	if ajn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ajo^-1) == 0 {
		goto ar
	}
gu:
	N1 = *(*int32)(unsafe.Add(a, _consts[36]))
	N2 = 1
	*(*uint8)(unsafe.Add(a, uint32(N1+int32(uint32(c)>>9)))) = uint8(N2)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680907971977281536
	aAB = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAB
	vX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = vX
	ajp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = ajp
	Fn2110(m, b+13632, b+6880, 86240, 1089720)
	a = m.M
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	ajq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = ajq
	ajr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = ajs
	ajt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = ajt
	aju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = aju
	ajv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = ajv
	Fn1300(m, b+10544, b+6864, b+6848, b+6832)
	a = m.M
	N4 = m.ExcPending
	if N4 != 0 {
		goto a
	}
	aAC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(vY)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = aAC
	if uint32(base.I32_wrap_i64(vY)) < 3 {
		goto as
	}
	N5 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[35]))
	if lb == N5 {
		goto as
	}
	if uint32(c) < uint32(lb) {
		goto gv
	}
	N6 = *(*int32)(unsafe.Add(a, _consts[37]))
	lc = int32(uint32(c) >> 5)
	ld = N6 + lc&134217472 + lc&224
	ajw = *(*int64)(unsafe.Add(a, uint32(ld)))
	ajx = *(*int64)(unsafe.Add(a, uint32(ld)+16))
	if ajw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ajx^-1) == 0 {
		goto as
	}
gv:
	N7 = *(*int32)(unsafe.Add(a, _consts[36]))
	N8 = 1
	*(*uint8)(unsafe.Add(a, uint32(N7+int32(uint32(c)>>9)))) = uint8(N8)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681074547988889600
	aAD = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAD
	vZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = vZ
	ajy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = ajy
	Fn2110(m, b+13632, b+6816, 86240, 1089720)
	a = m.M
	N9 = m.ExcPending
	if N9 != 0 {
		goto a
	}
	ajz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = ajz
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = ajA
	ajB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = ajB
	ajC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = ajD
	ajE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = ajE
	Fn1300(m, b+10544, b+6800, b+6784, b+6768)
	a = m.M
	Oa = m.ExcPending
	if Oa != 0 {
		goto a
	}
	aAE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+720)) = uint8(v0)
	*(*float64)(unsafe.Add(a, uint32(d)+712)) = aAE
	if uint32(base.I32_wrap_i64(v0)) < 3 {
		goto at
	}
	Ob = 0
	le = *(*int32)(unsafe.Add(a, _consts[35]))
	if le == Ob {
		goto at
	}
	if uint32(c) < uint32(le) {
		goto gw
	}
	Oc = *(*int32)(unsafe.Add(a, _consts[37]))
	lf = int32(uint32(c) >> 5)
	lg = Oc + lf&134217472 + lf&224
	ajF = *(*int64)(unsafe.Add(a, uint32(lg)))
	ajG = *(*int64)(unsafe.Add(a, uint32(lg)+16))
	if ajF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ajG^-1) == 0 {
		goto at
	}
gw:
	Od = *(*int32)(unsafe.Add(a, _consts[36]))
	Oe = 1
	*(*uint8)(unsafe.Add(a, uint32(Od+int32(uint32(c)>>9)))) = uint8(Oe)
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681075097744703488
	aAF = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAF
	v1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = v1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = v1
	ajH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = ajH
	Fn2110(m, b+13632, b+6752, 86240, 1089720)
	a = m.M
	Of = m.ExcPending
	if Of != 0 {
		goto a
	}
	ajI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = ajJ
	ajK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = ajL
	ajM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = ajN
	Fn1300(m, b+10544, b+6736, b+6720, b+6704)
	a = m.M
	Og = m.ExcPending
	if Og != 0 {
		goto a
	}
	aAG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+848)) = uint8(v2)
	*(*float64)(unsafe.Add(a, uint32(d)+840)) = aAG
	if uint32(base.I32_wrap_i64(v2)) < 3 {
		goto au
	}
	Oh = 0
	lh = *(*int32)(unsafe.Add(a, _consts[35]))
	if lh == Oh {
		goto au
	}
	if uint32(c) < uint32(lh) {
		goto gx
	}
	Oi = *(*int32)(unsafe.Add(a, _consts[37]))
	li = int32(uint32(c) >> 5)
	lj = Oi + li&134217472 + li&224
	ajO = *(*int64)(unsafe.Add(a, uint32(lj)))
	ajP = *(*int64)(unsafe.Add(a, uint32(lj)+16))
	if ajO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ajP^-1) == 0 {
		goto au
	}
gx:
	Oj = *(*int32)(unsafe.Add(a, _consts[36]))
	Ok = 1
	*(*uint8)(unsafe.Add(a, uint32(Oj+int32(uint32(c)>>9)))) = uint8(Ok)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681076197256331264
	aAH = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAH
	v3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = v3
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = ajQ
	Fn2110(m, b+13632, b+6688, 86240, 1089720)
	a = m.M
	Ol = m.ExcPending
	if Ol != 0 {
		goto a
	}
	ajR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = ajR
	ajS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = ajS
	ajT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = ajU
	ajV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = ajW
	Fn1300(m, b+10544, b+6672, b+6656, b+6640)
	a = m.M
	Om = m.ExcPending
	if Om != 0 {
		goto a
	}
	aAI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+784)) = uint8(v4)
	*(*float64)(unsafe.Add(a, uint32(d)+776)) = aAI
	if uint32(base.I32_wrap_i64(v4)) < 3 {
		goto av
	}
	On = 0
	lk = *(*int32)(unsafe.Add(a, _consts[35]))
	if lk == On {
		goto av
	}
	if uint32(c) < uint32(lk) {
		goto gy
	}
	Oo = *(*int32)(unsafe.Add(a, _consts[37]))
	ll = int32(uint32(c) >> 5)
	lm = Oo + ll&134217472 + ll&224
	ajX = *(*int64)(unsafe.Add(a, uint32(lm)))
	ajY = *(*int64)(unsafe.Add(a, uint32(lm)+16))
	if ajX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ajY^-1) == 0 {
		goto av
	}
gy:
	Op = *(*int32)(unsafe.Add(a, _consts[36]))
	Oq = 1
	*(*uint8)(unsafe.Add(a, uint32(Op+int32(uint32(c)>>9)))) = uint8(Oq)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681101486023770112
	aAJ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAJ
	v5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = v5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = v5
	ajZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = ajZ
	Fn2110(m, b+13632, b+6624, 86240, 1089720)
	a = m.M
	Or = m.ExcPending
	if Or != 0 {
		goto a
	}
	aj0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = aj0
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = aj1
	aj2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = aj3
	aj4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = aj4
	aj5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = aj5
	Fn1300(m, b+10544, b+6608, b+6592, b+6576)
	a = m.M
	Os = m.ExcPending
	if Os != 0 {
		goto a
	}
	aAK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2992)) = uint8(v6)
	*(*float64)(unsafe.Add(a, uint32(d)+2984)) = aAK
	if uint32(base.I32_wrap_i64(v6)) < 3 {
		goto aw
	}
	Ot = 0
	ln = *(*int32)(unsafe.Add(a, _consts[35]))
	if ln == Ot {
		goto aw
	}
	if uint32(c) < uint32(ln) {
		goto gz
	}
	Ou = *(*int32)(unsafe.Add(a, _consts[37]))
	lo = int32(uint32(c) >> 5)
	lp = Ou + lo&134217472 + lo&224
	aj6 = *(*int64)(unsafe.Add(a, uint32(lp)))
	aj7 = *(*int64)(unsafe.Add(a, uint32(lp)+16))
	if aj6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aj7^-1) == 0 {
		goto aw
	}
gz:
	Ov = *(*int32)(unsafe.Add(a, _consts[36]))
	Ow = 1
	*(*uint8)(unsafe.Add(a, uint32(Ov+int32(uint32(c)>>9)))) = uint8(Ow)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681102585535397888
	aAL = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAL
	v7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = v7
	aj8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = aj8
	Fn2110(m, b+13632, b+6560, 86240, 1089720)
	a = m.M
	Ox = m.ExcPending
	if Ox != 0 {
		goto a
	}
	aj9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = aj9
	aka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = aka
	akb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = akc
	akd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = akd
	ake = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = ake
	Fn1300(m, b+10544, b+6544, b+6528, b+6512)
	a = m.M
	Oy = m.ExcPending
	if Oy != 0 {
		goto a
	}
	aAM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3008)) = uint8(v8)
	*(*float64)(unsafe.Add(a, uint32(d)+3000)) = aAM
	if uint32(base.I32_wrap_i64(v8)) < 3 {
		goto ax
	}
	Oz = 0
	lq = *(*int32)(unsafe.Add(a, _consts[35]))
	if lq == Oz {
		goto ax
	}
	if uint32(c) < uint32(lq) {
		goto gA
	}
	OA = *(*int32)(unsafe.Add(a, _consts[37]))
	lr = int32(uint32(c) >> 5)
	ls = OA + lr&134217472 + lr&224
	akf = *(*int64)(unsafe.Add(a, uint32(ls)))
	akg = *(*int64)(unsafe.Add(a, uint32(ls)+16))
	if akf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akg^-1) == 0 {
		goto ax
	}
gA:
	OB = *(*int32)(unsafe.Add(a, _consts[36]))
	OC = 1
	*(*uint8)(unsafe.Add(a, uint32(OB+int32(uint32(c)>>9)))) = uint8(OC)
ax:
	v9 = 4681103685047025664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = v9
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = a4
	wa = 4681061903605170176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = a4
	Fn695(m, b+13648, b+6496, b+6480)
	a = m.M
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	aAN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+912)) = uint8(wb)
	*(*float64)(unsafe.Add(a, uint32(d)+904)) = aAN
	if uint32(base.I32_wrap_i64(wb)) < 3 {
		goto ay
	}
	OE = 0
	lt = *(*int32)(unsafe.Add(a, _consts[35]))
	if lt == OE {
		goto ay
	}
	if uint32(c) < uint32(lt) {
		goto gB
	}
	OF = *(*int32)(unsafe.Add(a, _consts[37]))
	lu = int32(uint32(c) >> 5)
	lv = OF + lu&134217472 + lu&224
	akh = *(*int64)(unsafe.Add(a, uint32(lv)))
	aki = *(*int64)(unsafe.Add(a, uint32(lv)+16))
	if akh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aki^-1) == 0 {
		goto ay
	}
gB:
	OG = *(*int32)(unsafe.Add(a, _consts[36]))
	OH = 1
	*(*uint8)(unsafe.Add(a, uint32(OG+int32(uint32(c)>>9)))) = uint8(OH)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681105334314467328
	aAO = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAO
	wc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = wc
	akj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = akj
	Fn2110(m, b+13632, b+6464, 86240, 1089720)
	a = m.M
	OI = m.ExcPending
	if OI != 0 {
		goto a
	}
	akk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = akk
	akl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = akl
	akm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = akm
	akn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = akn
	ako = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = ako
	akp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = akp
	Fn1300(m, b+10544, b+6448, b+6432, b+6416)
	a = m.M
	OJ = m.ExcPending
	if OJ != 0 {
		goto a
	}
	aAP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+960)) = uint8(wd)
	*(*float64)(unsafe.Add(a, uint32(d)+952)) = aAP
	if uint32(base.I32_wrap_i64(wd)) < 3 {
		goto az
	}
	OK = 0
	lw = *(*int32)(unsafe.Add(a, _consts[35]))
	if lw == OK {
		goto az
	}
	if uint32(c) < uint32(lw) {
		goto gC
	}
	OL = *(*int32)(unsafe.Add(a, _consts[37]))
	lx = int32(uint32(c) >> 5)
	ly = OL + lx&134217472 + lx&224
	akq = *(*int64)(unsafe.Add(a, uint32(ly)))
	akr = *(*int64)(unsafe.Add(a, uint32(ly)+16))
	if akq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akr^-1) == 0 {
		goto az
	}
gC:
	OM = *(*int32)(unsafe.Add(a, _consts[36]))
	ON = 1
	*(*uint8)(unsafe.Add(a, uint32(OM+int32(uint32(c)>>9)))) = uint8(ON)
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681106433826095104
	aAQ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAQ
	we = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = we
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = we
	aks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = aks
	Fn2110(m, b+13632, b+6400, 86240, 1089720)
	a = m.M
	OO = m.ExcPending
	if OO != 0 {
		goto a
	}
	akt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = akt
	aku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = akv
	akw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = akx
	aky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = aky
	Fn1300(m, b+10544, b+6384, b+6368, b+6352)
	a = m.M
	OP = m.ExcPending
	if OP != 0 {
		goto a
	}
	aAR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+976)) = uint8(wf)
	*(*float64)(unsafe.Add(a, uint32(d)+968)) = aAR
	if uint32(base.I32_wrap_i64(wf)) < 3 {
		goto aA
	}
	OQ = 0
	lz = *(*int32)(unsafe.Add(a, _consts[35]))
	if lz == OQ {
		goto aA
	}
	if uint32(c) < uint32(lz) {
		goto gD
	}
	OR = *(*int32)(unsafe.Add(a, _consts[37]))
	lA = int32(uint32(c) >> 5)
	lB = OR + lA&134217472 + lA&224
	akz = *(*int64)(unsafe.Add(a, uint32(lB)))
	akA = *(*int64)(unsafe.Add(a, uint32(lB)+16))
	if akz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akA^-1) == 0 {
		goto aA
	}
gD:
	OS = *(*int32)(unsafe.Add(a, _consts[36]))
	OT = 1
	*(*uint8)(unsafe.Add(a, uint32(OS+int32(uint32(c)>>9)))) = uint8(OT)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681107533337722880
	aAS = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAS
	wg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = wg
	akB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = akB
	Fn2110(m, b+13632, b+6336, 86240, 1089720)
	a = m.M
	OU = m.ExcPending
	if OU != 0 {
		goto a
	}
	akC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = akD
	akE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = akE
	akF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = akF
	akG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = akG
	akH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = akH
	Fn1300(m, b+10544, b+6320, b+6304, b+6288)
	a = m.M
	OV = m.ExcPending
	if OV != 0 {
		goto a
	}
	aAT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+992)) = uint8(wh)
	*(*float64)(unsafe.Add(a, uint32(d)+984)) = aAT
	if uint32(base.I32_wrap_i64(wh)) < 3 {
		goto aB
	}
	OW = 0
	lC = *(*int32)(unsafe.Add(a, _consts[35]))
	if lC == OW {
		goto aB
	}
	if uint32(c) < uint32(lC) {
		goto gE
	}
	OX = *(*int32)(unsafe.Add(a, _consts[37]))
	lD = int32(uint32(c) >> 5)
	lE = OX + lD&134217472 + lD&224
	akI = *(*int64)(unsafe.Add(a, uint32(lE)))
	akJ = *(*int64)(unsafe.Add(a, uint32(lE)+16))
	if akI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akJ^-1) == 0 {
		goto aB
	}
gE:
	OY = *(*int32)(unsafe.Add(a, _consts[36]))
	OZ = 1
	*(*uint8)(unsafe.Add(a, uint32(OY+int32(uint32(c)>>9)))) = uint8(OZ)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680989885593550848
	aAU = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAU
	wi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = wi
	akK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = akK
	Fn2110(m, b+13632, b+6272, 86240, 1089720)
	a = m.M
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	akL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = akL
	akM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = akM
	akN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = akN
	akO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = akO
	akP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = akP
	akQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = akQ
	Fn1300(m, b+10544, b+6256, b+6240, b+6224)
	a = m.M
	O1 = m.ExcPending
	if O1 != 0 {
		goto a
	}
	aAV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+864)) = uint8(wj)
	*(*float64)(unsafe.Add(a, uint32(d)+856)) = aAV
	if uint32(base.I32_wrap_i64(wj)) < 3 {
		goto aC
	}
	O2 = 0
	lF = *(*int32)(unsafe.Add(a, _consts[35]))
	if lF == O2 {
		goto aC
	}
	if uint32(c) < uint32(lF) {
		goto gF
	}
	O3 = *(*int32)(unsafe.Add(a, _consts[37]))
	lG = int32(uint32(c) >> 5)
	lH = O3 + lG&134217472 + lG&224
	akR = *(*int64)(unsafe.Add(a, uint32(lH)))
	akS = *(*int64)(unsafe.Add(a, uint32(lH)+16))
	if akR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akS^-1) == 0 {
		goto aC
	}
gF:
	O4 = *(*int32)(unsafe.Add(a, _consts[36]))
	O5 = 1
	*(*uint8)(unsafe.Add(a, uint32(O4+int32(uint32(c)>>9)))) = uint8(O5)
aC:
	wk = 4681108632849350656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = wk
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = a5
	wl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = wk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = a5
	Fn695(m, b+13648, b+6208, b+6192)
	a = m.M
	O6 = m.ExcPending
	if O6 != 0 {
		goto a
	}
	aAW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+816)) = uint8(wm)
	*(*float64)(unsafe.Add(a, uint32(d)+808)) = aAW
	if uint32(base.I32_wrap_i64(wm)) < 3 {
		goto aD
	}
	O7 = 0
	lI = *(*int32)(unsafe.Add(a, _consts[35]))
	if lI == O7 {
		goto aD
	}
	if uint32(c) < uint32(lI) {
		goto gG
	}
	O8 = *(*int32)(unsafe.Add(a, _consts[37]))
	lJ = int32(uint32(c) >> 5)
	lK = O8 + lJ&134217472 + lJ&224
	akT = *(*int64)(unsafe.Add(a, uint32(lK)))
	akU = *(*int64)(unsafe.Add(a, uint32(lK)+16))
	if akT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akU^-1) == 0 {
		goto aD
	}
gG:
	O9 = *(*int32)(unsafe.Add(a, _consts[36]))
	Pa = 1
	*(*uint8)(unsafe.Add(a, uint32(O9+int32(uint32(c)>>9)))) = uint8(Pa)
aD:
	wn = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = wn
	wo = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = wo
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = D
	wp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = wp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = wn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = wp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = D
	Fn753(m, b+13648, b+6176, b+6160, b+6144)
	a = m.M
	Pb = m.ExcPending
	if Pb != 0 {
		goto a
	}
	aAX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+800)) = uint8(wq)
	*(*float64)(unsafe.Add(a, uint32(d)+792)) = aAX
	if uint32(base.I32_wrap_i64(wq)) < 3 {
		goto aE
	}
	Pc = 0
	lL = *(*int32)(unsafe.Add(a, _consts[35]))
	if lL == Pc {
		goto aE
	}
	if uint32(c) < uint32(lL) {
		goto gH
	}
	Pd = *(*int32)(unsafe.Add(a, _consts[37]))
	lM = int32(uint32(c) >> 5)
	lN = Pd + lM&134217472 + lM&224
	akV = *(*int64)(unsafe.Add(a, uint32(lN)))
	akW = *(*int64)(unsafe.Add(a, uint32(lN)+16))
	if akV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(akW^-1) == 0 {
		goto aE
	}
gH:
	Pe = *(*int32)(unsafe.Add(a, _consts[36]))
	Pf = 1
	*(*uint8)(unsafe.Add(a, uint32(Pe+int32(uint32(c)>>9)))) = uint8(Pf)
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681110831872606208
	aAY = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aAY
	wr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = wr
	akX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = akX
	Fn2110(m, b+13632, b+6128, 86240, 1089720)
	a = m.M
	Pg = m.ExcPending
	if Pg != 0 {
		goto a
	}
	akY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = akZ
	ak0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = ak0
	ak1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = ak1
	ak2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = ak3
	Fn1300(m, b+10544, b+6112, b+6096, b+6080)
	a = m.M
	Ph = m.ExcPending
	if Ph != 0 {
		goto a
	}
	aAZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1008)) = uint8(ws)
	*(*float64)(unsafe.Add(a, uint32(d)+1000)) = aAZ
	if uint32(base.I32_wrap_i64(ws)) < 3 {
		goto aF
	}
	Pi = 0
	lO = *(*int32)(unsafe.Add(a, _consts[35]))
	if lO == Pi {
		goto aF
	}
	if uint32(c) < uint32(lO) {
		goto gI
	}
	Pj = *(*int32)(unsafe.Add(a, _consts[37]))
	lP = int32(uint32(c) >> 5)
	lQ = Pj + lP&134217472 + lP&224
	ak4 = *(*int64)(unsafe.Add(a, uint32(lQ)))
	ak5 = *(*int64)(unsafe.Add(a, uint32(lQ)+16))
	if ak4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ak5^-1) == 0 {
		goto aF
	}
gI:
	Pk = *(*int32)(unsafe.Add(a, _consts[36]))
	Pl = 1
	*(*uint8)(unsafe.Add(a, uint32(Pk+int32(uint32(c)>>9)))) = uint8(Pl)
aF:
	wt = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = wt
	wu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = wu
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = E
	wv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = wu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = E
	Fn753(m, b+13648, b+6064, b+6048, b+6032)
	a = m.M
	Pm = m.ExcPending
	if Pm != 0 {
		goto a
	}
	aA0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1024)) = uint8(ww)
	*(*float64)(unsafe.Add(a, uint32(d)+1016)) = aA0
	if uint32(base.I32_wrap_i64(ww)) < 3 {
		goto aG
	}
	Pn = 0
	lR = *(*int32)(unsafe.Add(a, _consts[35]))
	if lR == Pn {
		goto aG
	}
	if uint32(c) < uint32(lR) {
		goto gJ
	}
	Po = *(*int32)(unsafe.Add(a, _consts[37]))
	lS = int32(uint32(c) >> 5)
	lT = Po + lS&134217472 + lS&224
	ak6 = *(*int64)(unsafe.Add(a, uint32(lT)))
	ak7 = *(*int64)(unsafe.Add(a, uint32(lT)+16))
	if ak6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ak7^-1) == 0 {
		goto aG
	}
gJ:
	Pp = *(*int32)(unsafe.Add(a, _consts[36]))
	Pq = 1
	*(*uint8)(unsafe.Add(a, uint32(Pp+int32(uint32(c)>>9)))) = uint8(Pq)
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681112481140047872
	aA1 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aA1
	wx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = wx
	ak8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = ak8
	Fn2110(m, b+13632, b+6016, 86240, 1089720)
	a = m.M
	Pr = m.ExcPending
	if Pr != 0 {
		goto a
	}
	ak9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = ak9
	ala = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = ala
	alb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = alb
	alc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = alc
	ald = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = ald
	ale = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = ale
	Fn1300(m, b+10544, b+6000, b+5984, b+5968)
	a = m.M
	Ps = m.ExcPending
	if Ps != 0 {
		goto a
	}
	aA2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3776)) = uint8(wy)
	*(*float64)(unsafe.Add(a, uint32(d)+3768)) = aA2
	if uint32(base.I32_wrap_i64(wy)) < 3 {
		goto aH
	}
	Pt = 0
	lU = *(*int32)(unsafe.Add(a, _consts[35]))
	if lU == Pt {
		goto aH
	}
	if uint32(c) < uint32(lU) {
		goto gK
	}
	Pu = *(*int32)(unsafe.Add(a, _consts[37]))
	lV = int32(uint32(c) >> 5)
	lW = Pu + lV&134217472 + lV&224
	alf = *(*int64)(unsafe.Add(a, uint32(lW)))
	alg = *(*int64)(unsafe.Add(a, uint32(lW)+16))
	if alf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(alg^-1) == 0 {
		goto aH
	}
gK:
	Pv = *(*int32)(unsafe.Add(a, _consts[36]))
	Pw = 1
	*(*uint8)(unsafe.Add(a, uint32(Pv+int32(uint32(c)>>9)))) = uint8(Pw)
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681116879186558976
	aA3 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aA3
	wz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = wz
	alh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = alh
	Fn2110(m, b+13632, b+5952, 86240, 1089720)
	a = m.M
	Px = m.ExcPending
	if Px != 0 {
		goto a
	}
	ali = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = alj
	alk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = alk
	all = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = all
	alm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = alm
	aln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = aln
	Fn1300(m, b+10544, b+5936, b+5920, b+5904)
	a = m.M
	Py = m.ExcPending
	if Py != 0 {
		goto a
	}
	aA4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3312)) = uint8(wA)
	*(*float64)(unsafe.Add(a, uint32(d)+3304)) = aA4
	if uint32(base.I32_wrap_i64(wA)) < 3 {
		goto aI
	}
	Pz = 0
	lX = *(*int32)(unsafe.Add(a, _consts[35]))
	if lX == Pz {
		goto aI
	}
	if uint32(c) < uint32(lX) {
		goto gL
	}
	PA = *(*int32)(unsafe.Add(a, _consts[37]))
	lY = int32(uint32(c) >> 5)
	lZ = PA + lY&134217472 + lY&224
	alo = *(*int64)(unsafe.Add(a, uint32(lZ)))
	alp = *(*int64)(unsafe.Add(a, uint32(lZ)+16))
	if alo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(alp^-1) == 0 {
		goto aI
	}
gL:
	PB = *(*int32)(unsafe.Add(a, _consts[36]))
	PC = 1
	*(*uint8)(unsafe.Add(a, uint32(PB+int32(uint32(c)>>9)))) = uint8(PC)
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681045960686567424
	aA5 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aA5
	wB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = wB
	alq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = alq
	Fn2110(m, b+13632, b+5888, 86240, 1089720)
	a = m.M
	PD = m.ExcPending
	if PD != 0 {
		goto a
	}
	alr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = alr
	als = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = als
	alt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = alt
	alu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = alu
	alv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = alv
	alw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = alw
	Fn1300(m, b+10544, b+5872, b+5856, b+5840)
	a = m.M
	PE = m.ExcPending
	if PE != 0 {
		goto a
	}
	aA6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3328)) = uint8(wC)
	*(*float64)(unsafe.Add(a, uint32(d)+3320)) = aA6
	if uint32(base.I32_wrap_i64(wC)) < 3 {
		goto aJ
	}
	PF = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if l4 == PF {
		goto aJ
	}
	if uint32(c) < uint32(l4) {
		goto gM
	}
	PG = *(*int32)(unsafe.Add(a, _consts[37]))
	l5 = int32(uint32(c) >> 5)
	l6 = PG + l5&134217472 + l5&224
	alx = *(*int64)(unsafe.Add(a, uint32(l6)))
	aly = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	if alx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aly^-1) == 0 {
		goto aJ
	}
gM:
	PH = *(*int32)(unsafe.Add(a, _consts[36]))
	PI = 1
	*(*uint8)(unsafe.Add(a, uint32(PH+int32(uint32(c)>>9)))) = uint8(PI)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681118528454000640
	aA7 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aA7
	wD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = wD
	alz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = alz
	Fn2110(m, b+13632, b+5824, 86240, 1089720)
	a = m.M
	PJ = m.ExcPending
	if PJ != 0 {
		goto a
	}
	alA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = alA
	alB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = alB
	alC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = alC
	alD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = alD
	alE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = alE
	alF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = alF
	Fn1300(m, b+10544, b+5808, b+5792, b+5776)
	a = m.M
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	aA8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3072)) = uint8(wE)
	*(*float64)(unsafe.Add(a, uint32(d)+3064)) = aA8
	if uint32(base.I32_wrap_i64(wE)) < 3 {
		goto aK
	}
	PL = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if l7 == PL {
		goto aK
	}
	if uint32(c) < uint32(l7) {
		goto gN
	}
	PM = *(*int32)(unsafe.Add(a, _consts[37]))
	l8 = int32(uint32(c) >> 5)
	l9 = PM + l8&134217472 + l8&224
	alG = *(*int64)(unsafe.Add(a, uint32(l9)))
	alH = *(*int64)(unsafe.Add(a, uint32(l9)+16))
	if alG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(alH^-1) == 0 {
		goto aK
	}
gN:
	PN = *(*int32)(unsafe.Add(a, _consts[36]))
	PO = 1
	*(*uint8)(unsafe.Add(a, uint32(PN+int32(uint32(c)>>9)))) = uint8(PO)
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681119627965628416
	aA9 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aA9
	wF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = wF
	alI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = alI
	Fn2110(m, b+13632, b+5760, 86240, 1089720)
	a = m.M
	PP = m.ExcPending
	if PP != 0 {
		goto a
	}
	alJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = alJ
	alK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = alK
	alL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = alL
	alM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = alM
	alN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = alN
	alO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = alO
	Fn1300(m, b+10544, b+5744, b+5728, b+5712)
	a = m.M
	PQ = m.ExcPending
	if PQ != 0 {
		goto a
	}
	aBa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3088)) = uint8(wG)
	*(*float64)(unsafe.Add(a, uint32(d)+3080)) = aBa
	if uint32(base.I32_wrap_i64(wG)) < 3 {
		goto aL
	}
	PR = 0
	ma = *(*int32)(unsafe.Add(a, _consts[35]))
	if ma == PR {
		goto aL
	}
	if uint32(c) < uint32(ma) {
		goto gO
	}
	PS = *(*int32)(unsafe.Add(a, _consts[37]))
	mb = int32(uint32(c) >> 5)
	mc = PS + mb&134217472 + mb&224
	alP = *(*int64)(unsafe.Add(a, uint32(mc)))
	alQ = *(*int64)(unsafe.Add(a, uint32(mc)+16))
	if alP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(alQ^-1) == 0 {
		goto aL
	}
gO:
	PT = *(*int32)(unsafe.Add(a, _consts[36]))
	PU = 1
	*(*uint8)(unsafe.Add(a, uint32(PT+int32(uint32(c)>>9)))) = uint8(PU)
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681120727477256192
	aBb = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBb
	wH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = wH
	alR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = alR
	Fn2110(m, b+13632, b+5696, 86240, 1089720)
	a = m.M
	PV = m.ExcPending
	if PV != 0 {
		goto a
	}
	alS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = alS
	alT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = alT
	alU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = alU
	alV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = alV
	alW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = alW
	alX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = alX
	Fn1300(m, b+10544, b+5680, b+5664, b+5648)
	a = m.M
	PW = m.ExcPending
	if PW != 0 {
		goto a
	}
	aBc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3488)) = uint8(wI)
	*(*float64)(unsafe.Add(a, uint32(d)+3480)) = aBc
	if uint32(base.I32_wrap_i64(wI)) < 3 {
		goto aM
	}
	PX = 0
	md = *(*int32)(unsafe.Add(a, _consts[35]))
	if md == PX {
		goto aM
	}
	if uint32(c) < uint32(md) {
		goto gP
	}
	PY = *(*int32)(unsafe.Add(a, _consts[37]))
	me = int32(uint32(c) >> 5)
	mf = PY + me&134217472 + me&224
	alY = *(*int64)(unsafe.Add(a, uint32(mf)))
	alZ = *(*int64)(unsafe.Add(a, uint32(mf)+16))
	if alY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(alZ^-1) == 0 {
		goto aM
	}
gP:
	PZ = *(*int32)(unsafe.Add(a, _consts[36]))
	P0 = 1
	*(*uint8)(unsafe.Add(a, uint32(PZ+int32(uint32(c)>>9)))) = uint8(P0)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681121826988883968
	aBd = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBd
	wJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = wJ
	al0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = al0
	Fn2110(m, b+13632, b+5632, 86240, 1089720)
	a = m.M
	P1 = m.ExcPending
	if P1 != 0 {
		goto a
	}
	al1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = al1
	al2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = al2
	al3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = al3
	al4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = al4
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = al5
	al6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = al6
	Fn1300(m, b+10544, b+5616, b+5600, b+5584)
	a = m.M
	P2 = m.ExcPending
	if P2 != 0 {
		goto a
	}
	aBe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1040)) = uint8(wK)
	*(*float64)(unsafe.Add(a, uint32(d)+1032)) = aBe
	if uint32(base.I32_wrap_i64(wK)) < 3 {
		goto aN
	}
	P3 = 0
	mg = *(*int32)(unsafe.Add(a, _consts[35]))
	if mg == P3 {
		goto aN
	}
	if uint32(c) < uint32(mg) {
		goto gQ
	}
	P4 = *(*int32)(unsafe.Add(a, _consts[37]))
	mh = int32(uint32(c) >> 5)
	mi = P4 + mh&134217472 + mh&224
	al7 = *(*int64)(unsafe.Add(a, uint32(mi)))
	al8 = *(*int64)(unsafe.Add(a, uint32(mi)+16))
	if al7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(al8^-1) == 0 {
		goto aN
	}
gQ:
	P5 = *(*int32)(unsafe.Add(a, _consts[36]))
	P6 = 1
	*(*uint8)(unsafe.Add(a, uint32(P5+int32(uint32(c)>>9)))) = uint8(P6)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681045960686567424
	aBf = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBf
	wL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = wL
	al9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = al9
	Fn2110(m, b+13632, b+5568, 86240, 1089720)
	a = m.M
	P7 = m.ExcPending
	if P7 != 0 {
		goto a
	}
	ama = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = ama
	amb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = amb
	amc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = amc
	amd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = amd
	ame = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = ame
	amf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = amf
	Fn1300(m, b+10544, b+5552, b+5536, b+5520)
	a = m.M
	P8 = m.ExcPending
	if P8 != 0 {
		goto a
	}
	aBg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1056)) = uint8(wM)
	*(*float64)(unsafe.Add(a, uint32(d)+1048)) = aBg
	if uint32(base.I32_wrap_i64(wM)) < 3 {
		goto aO
	}
	P9 = 0
	mj = *(*int32)(unsafe.Add(a, _consts[35]))
	if mj == P9 {
		goto aO
	}
	if uint32(c) < uint32(mj) {
		goto gR
	}
	Qa = *(*int32)(unsafe.Add(a, _consts[37]))
	mk = int32(uint32(c) >> 5)
	ml = Qa + mk&134217472 + mk&224
	amg = *(*int64)(unsafe.Add(a, uint32(ml)))
	amh = *(*int64)(unsafe.Add(a, uint32(ml)+16))
	if amg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(amh^-1) == 0 {
		goto aO
	}
gR:
	Qb = *(*int32)(unsafe.Add(a, _consts[36]))
	Qc = 1
	*(*uint8)(unsafe.Add(a, uint32(Qb+int32(uint32(c)>>9)))) = uint8(Qc)
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681124026012139520
	aBh = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBh
	wN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = wN
	ami = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = ami
	Fn2110(m, b+13632, b+5504, 86240, 1089720)
	a = m.M
	Qd = m.ExcPending
	if Qd != 0 {
		goto a
	}
	amj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = amj
	amk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = amk
	aml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = aml
	amm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = amm
	amn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = amn
	amo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = amo
	Fn1300(m, b+10544, b+5488, b+5472, b+5456)
	a = m.M
	Qe = m.ExcPending
	if Qe != 0 {
		goto a
	}
	aBi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3360)) = uint8(wO)
	*(*float64)(unsafe.Add(a, uint32(d)+3352)) = aBi
	if uint32(base.I32_wrap_i64(wO)) < 3 {
		goto aP
	}
	Qf = 0
	mm = *(*int32)(unsafe.Add(a, _consts[35]))
	if mm == Qf {
		goto aP
	}
	if uint32(c) < uint32(mm) {
		goto gS
	}
	Qg = *(*int32)(unsafe.Add(a, _consts[37]))
	mn = int32(uint32(c) >> 5)
	mo = Qg + mn&134217472 + mn&224
	amp = *(*int64)(unsafe.Add(a, uint32(mo)))
	amq = *(*int64)(unsafe.Add(a, uint32(mo)+16))
	if amp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(amq^-1) == 0 {
		goto aP
	}
gS:
	Qh = *(*int32)(unsafe.Add(a, _consts[36]))
	Qi = 1
	*(*uint8)(unsafe.Add(a, uint32(Qh+int32(uint32(c)>>9)))) = uint8(Qi)
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681125125523767296
	aBj = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBj
	wP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = wP
	amr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = amr
	Fn2110(m, b+13632, b+5440, 86240, 1089720)
	a = m.M
	Qj = m.ExcPending
	if Qj != 0 {
		goto a
	}
	ams = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = ams
	amt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = amt
	amu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = amu
	amv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = amv
	amw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = amx
	Fn1300(m, b+10544, b+5424, b+5408, b+5392)
	a = m.M
	Qk = m.ExcPending
	if Qk != 0 {
		goto a
	}
	aBk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3504)) = uint8(wQ)
	*(*float64)(unsafe.Add(a, uint32(d)+3496)) = aBk
	if uint32(base.I32_wrap_i64(wQ)) < 3 {
		goto aQ
	}
	Ql = 0
	mp = *(*int32)(unsafe.Add(a, _consts[35]))
	if mp == Ql {
		goto aQ
	}
	if uint32(c) < uint32(mp) {
		goto gT
	}
	Qm = *(*int32)(unsafe.Add(a, _consts[37]))
	mq = int32(uint32(c) >> 5)
	mr = Qm + mq&134217472 + mq&224
	amy = *(*int64)(unsafe.Add(a, uint32(mr)))
	amz = *(*int64)(unsafe.Add(a, uint32(mr)+16))
	if amy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(amz^-1) == 0 {
		goto aQ
	}
gT:
	Qn = *(*int32)(unsafe.Add(a, _consts[36]))
	Qo = 1
	*(*uint8)(unsafe.Add(a, uint32(Qn+int32(uint32(c)>>9)))) = uint8(Qo)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681126225035395072
	aBl = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBl
	wR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = wR
	amA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = amA
	Fn2110(m, b+13632, b+5376, 86240, 1089720)
	a = m.M
	Qp = m.ExcPending
	if Qp != 0 {
		goto a
	}
	amB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = amB
	amC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = amC
	amD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = amD
	amE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = amE
	amF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = amF
	amG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = amG
	Fn1300(m, b+10544, b+5360, b+5344, b+5328)
	a = m.M
	Qq = m.ExcPending
	if Qq != 0 {
		goto a
	}
	aBm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3376)) = uint8(wS)
	*(*float64)(unsafe.Add(a, uint32(d)+3368)) = aBm
	if uint32(base.I32_wrap_i64(wS)) < 3 {
		goto aR
	}
	Qr = 0
	ms = *(*int32)(unsafe.Add(a, _consts[35]))
	if ms == Qr {
		goto aR
	}
	if uint32(c) < uint32(ms) {
		goto gU
	}
	Qs = *(*int32)(unsafe.Add(a, _consts[37]))
	mt = int32(uint32(c) >> 5)
	mu = Qs + mt&134217472 + mt&224
	amH = *(*int64)(unsafe.Add(a, uint32(mu)))
	amI = *(*int64)(unsafe.Add(a, uint32(mu)+16))
	if amH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(amI^-1) == 0 {
		goto aR
	}
gU:
	Qt = *(*int32)(unsafe.Add(a, _consts[36]))
	Qu = 1
	*(*uint8)(unsafe.Add(a, uint32(Qt+int32(uint32(c)>>9)))) = uint8(Qu)
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680864541267984384
	aBn = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBn
	wT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = wT
	amJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = amJ
	Fn2110(m, b+13632, b+5312, 86240, 1089720)
	a = m.M
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	amK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = amK
	amL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = amL
	amM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = amM
	amN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = amN
	amO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = amP
	Fn1300(m, b+10544, b+5296, b+5280, b+5264)
	a = m.M
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	aBo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3408)) = uint8(wU)
	*(*float64)(unsafe.Add(a, uint32(d)+3400)) = aBo
	if uint32(base.I32_wrap_i64(wU)) < 3 {
		goto aS
	}
	Qx = 0
	mv = *(*int32)(unsafe.Add(a, _consts[35]))
	if mv == Qx {
		goto aS
	}
	if uint32(c) < uint32(mv) {
		goto gV
	}
	Qy = *(*int32)(unsafe.Add(a, _consts[37]))
	mw = int32(uint32(c) >> 5)
	mx = Qy + mw&134217472 + mw&224
	amQ = *(*int64)(unsafe.Add(a, uint32(mx)))
	amR = *(*int64)(unsafe.Add(a, uint32(mx)+16))
	if amQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(amR^-1) == 0 {
		goto aS
	}
gV:
	Qz = *(*int32)(unsafe.Add(a, _consts[36]))
	QA = 1
	*(*uint8)(unsafe.Add(a, uint32(Qz+int32(uint32(c)>>9)))) = uint8(QA)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681127324547022848
	aBp = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBp
	wV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = wV
	amS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = amS
	Fn2110(m, b+13632, b+5248, 86240, 1089720)
	a = m.M
	QB = m.ExcPending
	if QB != 0 {
		goto a
	}
	amT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = amT
	amU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = amU
	amV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = amV
	amW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = amW
	amX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = amX
	amY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = amY
	Fn1300(m, b+10544, b+5232, b+5216, b+5200)
	a = m.M
	QC = m.ExcPending
	if QC != 0 {
		goto a
	}
	aBq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3392)) = uint8(wW)
	*(*float64)(unsafe.Add(a, uint32(d)+3384)) = aBq
	if uint32(base.I32_wrap_i64(wW)) < 3 {
		goto aT
	}
	QD = 0
	my = *(*int32)(unsafe.Add(a, _consts[35]))
	if my == QD {
		goto aT
	}
	if uint32(c) < uint32(my) {
		goto gW
	}
	QE = *(*int32)(unsafe.Add(a, _consts[37]))
	mz = int32(uint32(c) >> 5)
	mA = QE + mz&134217472 + mz&224
	amZ = *(*int64)(unsafe.Add(a, uint32(mA)))
	am0 = *(*int64)(unsafe.Add(a, uint32(mA)+16))
	if amZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(am0^-1) == 0 {
		goto aT
	}
gW:
	QF = *(*int32)(unsafe.Add(a, _consts[36]))
	QG = 1
	*(*uint8)(unsafe.Add(a, uint32(QF+int32(uint32(c)>>9)))) = uint8(QG)
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681128424058650624
	aBr = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBr
	wX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = wX
	am1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = am1
	Fn2110(m, b+13632, b+5184, 86240, 1089720)
	a = m.M
	QH = m.ExcPending
	if QH != 0 {
		goto a
	}
	am2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = am2
	am3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = am3
	am4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = am4
	am5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = am5
	am6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = am6
	am7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = am7
	Fn1300(m, b+10544, b+5168, b+5152, b+5136)
	a = m.M
	QI = m.ExcPending
	if QI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681129523570278400
	aBs = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBs
	wY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = wY
	am8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = am8
	Fn2110(m, b+13632, b+5120, 86240, 1089720)
	a = m.M
	QJ = m.ExcPending
	if QJ != 0 {
		goto a
	}
	am9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = am9
	ana = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = ana
	anb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = anb
	anc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = anc
	and = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = and
	ane = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = ane
	Fn1300(m, b+10544, b+5104, b+5088, b+5072)
	a = m.M
	QK = m.ExcPending
	if QK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681130623081906176
	aBt = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBt
	wZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = wZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = wZ
	anf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = anf
	Fn2110(m, b+13632, b+5056, 86240, 1089720)
	a = m.M
	QL = m.ExcPending
	if QL != 0 {
		goto a
	}
	ang = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = anh
	ani = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = anj
	ank = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = ank
	anl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = anl
	Fn1300(m, b+10544, b+5040, b+5024, b+5008)
	a = m.M
	QM = m.ExcPending
	if QM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681132272349347840
	aBu = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBu
	w0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = w0
	anm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = anm
	Fn2110(m, b+13632, b+4992, 86240, 1089720)
	a = m.M
	QN = m.ExcPending
	if QN != 0 {
		goto a
	}
	ann = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = ann
	ano = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = ano
	anp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = anp
	anq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = anq
	anr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = anr
	ans = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = ans
	Fn1300(m, b+10544, b+4976, b+4960, b+4944)
	a = m.M
	QO = m.ExcPending
	if QO != 0 {
		goto a
	}
	aBv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3424)) = uint8(w1)
	*(*float64)(unsafe.Add(a, uint32(d)+3416)) = aBv
	if uint32(base.I32_wrap_i64(w1)) < 3 {
		goto aU
	}
	QP = 0
	mB = *(*int32)(unsafe.Add(a, _consts[35]))
	if mB == QP {
		goto aU
	}
	if uint32(c) < uint32(mB) {
		goto gX
	}
	QQ = *(*int32)(unsafe.Add(a, _consts[37]))
	mC = int32(uint32(c) >> 5)
	mD = QQ + mC&134217472 + mC&224
	ant = *(*int64)(unsafe.Add(a, uint32(mD)))
	anu = *(*int64)(unsafe.Add(a, uint32(mD)+16))
	if ant&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(anu^-1) == 0 {
		goto aU
	}
gX:
	QR = *(*int32)(unsafe.Add(a, _consts[36]))
	QS = 1
	*(*uint8)(unsafe.Add(a, uint32(QR+int32(uint32(c)>>9)))) = uint8(QS)
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681133371860975616
	aBw = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBw
	w2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = w2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = w2
	anv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = anv
	Fn2110(m, b+13632, b+4928, 86240, 1089720)
	a = m.M
	QT = m.ExcPending
	if QT != 0 {
		goto a
	}
	anw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = anw
	anx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = anx
	anz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = anz
	anA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = anA
	anB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = anB
	anC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = anC
	Fn1300(m, b+10544, b+4912, b+4896, b+4880)
	a = m.M
	QU = m.ExcPending
	if QU != 0 {
		goto a
	}
	aBx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1072)) = uint8(w3)
	*(*float64)(unsafe.Add(a, uint32(d)+1064)) = aBx
	if uint32(base.I32_wrap_i64(w3)) < 3 {
		goto aV
	}
	QV = 0
	mE = *(*int32)(unsafe.Add(a, _consts[35]))
	if mE == QV {
		goto aV
	}
	if uint32(c) < uint32(mE) {
		goto gY
	}
	QW = *(*int32)(unsafe.Add(a, _consts[37]))
	mF = int32(uint32(c) >> 5)
	mG = QW + mF&134217472 + mF&224
	anD = *(*int64)(unsafe.Add(a, uint32(mG)))
	anE = *(*int64)(unsafe.Add(a, uint32(mG)+16))
	if anD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(anE^-1) == 0 {
		goto aV
	}
gY:
	QX = *(*int32)(unsafe.Add(a, _consts[36]))
	QY = 1
	*(*uint8)(unsafe.Add(a, uint32(QX+int32(uint32(c)>>9)))) = uint8(QY)
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aBy = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBy
	w4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = w4
	anF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = anF
	Fn2110(m, b+13632, b+4864, 86240, 1089720)
	a = m.M
	QZ = m.ExcPending
	if QZ != 0 {
		goto a
	}
	anG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = anG
	anH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = anH
	anI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = anI
	anJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = anJ
	anK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = anK
	anL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = anL
	Fn1300(m, b+10544, b+4848, b+4832, b+4816)
	a = m.M
	Q0 = m.ExcPending
	if Q0 != 0 {
		goto a
	}
	aBz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1088)) = uint8(w5)
	*(*float64)(unsafe.Add(a, uint32(d)+1080)) = aBz
	if uint32(base.I32_wrap_i64(w5)) < 3 {
		goto aW
	}
	Q1 = 0
	mH = *(*int32)(unsafe.Add(a, _consts[35]))
	if mH == Q1 {
		goto aW
	}
	if uint32(c) < uint32(mH) {
		goto gZ
	}
	Q2 = *(*int32)(unsafe.Add(a, _consts[37]))
	mI = int32(uint32(c) >> 5)
	mJ = Q2 + mI&134217472 + mI&224
	anM = *(*int64)(unsafe.Add(a, uint32(mJ)))
	anN = *(*int64)(unsafe.Add(a, uint32(mJ)+16))
	if anM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(anN^-1) == 0 {
		goto aW
	}
gZ:
	Q3 = *(*int32)(unsafe.Add(a, _consts[36]))
	Q4 = 1
	*(*uint8)(unsafe.Add(a, uint32(Q3+int32(uint32(c)>>9)))) = uint8(Q4)
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135570884231168
	aBA = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBA
	w6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = w6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = w6
	anO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = anO
	Fn2110(m, b+13632, b+4800, 86240, 1089720)
	a = m.M
	Q5 = m.ExcPending
	if Q5 != 0 {
		goto a
	}
	anP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = anP
	anQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = anQ
	anR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = anR
	anS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = anS
	anT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = anT
	anU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = anU
	Fn1300(m, b+10544, b+4784, b+4768, b+4752)
	a = m.M
	Q6 = m.ExcPending
	if Q6 != 0 {
		goto a
	}
	aBB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1296)) = uint8(w7)
	*(*float64)(unsafe.Add(a, uint32(d)+1288)) = aBB
	if uint32(base.I32_wrap_i64(w7)) < 3 {
		goto aX
	}
	Q7 = 0
	mK = *(*int32)(unsafe.Add(a, _consts[35]))
	if mK == Q7 {
		goto aX
	}
	if uint32(c) < uint32(mK) {
		goto g0
	}
	Q8 = *(*int32)(unsafe.Add(a, _consts[37]))
	mL = int32(uint32(c) >> 5)
	mM = Q8 + mL&134217472 + mL&224
	anV = *(*int64)(unsafe.Add(a, uint32(mM)))
	anW = *(*int64)(unsafe.Add(a, uint32(mM)+16))
	if anV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(anW^-1) == 0 {
		goto aX
	}
g0:
	Q9 = *(*int32)(unsafe.Add(a, _consts[36]))
	Ra = 1
	*(*uint8)(unsafe.Add(a, uint32(Q9+int32(uint32(c)>>9)))) = uint8(Ra)
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681136670395858944
	aBC = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBC
	w8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = w8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = w8
	anX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = anX
	Fn2110(m, b+13632, b+4736, 86240, 1089720)
	a = m.M
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	anY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = anY
	anZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = anZ
	an0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = an0
	an1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = an1
	an2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = an2
	an3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = an3
	Fn1300(m, b+10544, b+4720, b+4704, b+4688)
	a = m.M
	Rc = m.ExcPending
	if Rc != 0 {
		goto a
	}
	aBD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(w9)
	*(*float64)(unsafe.Add(a, uint32(d)+1096)) = aBD
	if uint32(base.I32_wrap_i64(w9)) < 3 {
		goto aY
	}
	Rd = 0
	mN = *(*int32)(unsafe.Add(a, _consts[35]))
	if mN == Rd {
		goto aY
	}
	if uint32(c) < uint32(mN) {
		goto g1
	}
	Re = *(*int32)(unsafe.Add(a, _consts[37]))
	mO = int32(uint32(c) >> 5)
	mP = Re + mO&134217472 + mO&224
	an4 = *(*int64)(unsafe.Add(a, uint32(mP)))
	an5 = *(*int64)(unsafe.Add(a, uint32(mP)+16))
	if an4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(an5^-1) == 0 {
		goto aY
	}
g1:
	Rf = *(*int32)(unsafe.Add(a, _consts[36]))
	Rg = 1
	*(*uint8)(unsafe.Add(a, uint32(Rf+int32(uint32(c)>>9)))) = uint8(Rg)
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aBE = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBE
	xa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = xa
	an6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = an6
	Fn2110(m, b+13632, b+4672, 86240, 1089720)
	a = m.M
	Rh = m.ExcPending
	if Rh != 0 {
		goto a
	}
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = an7
	an8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = an8
	an9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = an9
	aoa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = aoa
	aob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = aob
	aoc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = aoc
	Fn1300(m, b+10544, b+4656, b+4640, b+4624)
	a = m.M
	Ri = m.ExcPending
	if Ri != 0 {
		goto a
	}
	aBF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1120)) = uint8(xb)
	*(*float64)(unsafe.Add(a, uint32(d)+1112)) = aBF
	if uint32(base.I32_wrap_i64(xb)) < 3 {
		goto aZ
	}
	Rj = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if mQ == Rj {
		goto aZ
	}
	if uint32(c) < uint32(mQ) {
		goto g2
	}
	Rk = *(*int32)(unsafe.Add(a, _consts[37]))
	mR = int32(uint32(c) >> 5)
	mS = Rk + mR&134217472 + mR&224
	aod = *(*int64)(unsafe.Add(a, uint32(mS)))
	aoe = *(*int64)(unsafe.Add(a, uint32(mS)+16))
	if aod&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aoe^-1) == 0 {
		goto aZ
	}
g2:
	Rl = *(*int32)(unsafe.Add(a, _consts[36]))
	Rm = 1
	*(*uint8)(unsafe.Add(a, uint32(Rl+int32(uint32(c)>>9)))) = uint8(Rm)
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681140518686556160
	aBG = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBG
	xc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = xc
	aof = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = aof
	Fn2110(m, b+13632, b+4608, 86240, 1089720)
	a = m.M
	Rn = m.ExcPending
	if Rn != 0 {
		goto a
	}
	aog = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = aog
	aoh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = aoh
	aoi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = aoi
	aoj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = aoj
	aok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = aok
	aol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = aol
	Fn1300(m, b+10544, b+4592, b+4576, b+4560)
	a = m.M
	Ro = m.ExcPending
	if Ro != 0 {
		goto a
	}
	aBH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1312)) = uint8(xd)
	*(*float64)(unsafe.Add(a, uint32(d)+1304)) = aBH
	if uint32(base.I32_wrap_i64(xd)) < 3 {
		goto a0
	}
	Rp = 0
	mT = *(*int32)(unsafe.Add(a, _consts[35]))
	if mT == Rp {
		goto a0
	}
	if uint32(c) < uint32(mT) {
		goto g3
	}
	Rq = *(*int32)(unsafe.Add(a, _consts[37]))
	mU = int32(uint32(c) >> 5)
	mV = Rq + mU&134217472 + mU&224
	aom = *(*int64)(unsafe.Add(a, uint32(mV)))
	aon = *(*int64)(unsafe.Add(a, uint32(mV)+16))
	if aom&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aon^-1) == 0 {
		goto a0
	}
g3:
	Rr = *(*int32)(unsafe.Add(a, _consts[36]))
	Rs = 1
	*(*uint8)(unsafe.Add(a, uint32(Rr+int32(uint32(c)>>9)))) = uint8(Rs)
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681141618198183936
	aBI = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBI
	xe = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = xe
	aoo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = aoo
	Fn2110(m, b+13632, b+4544, 86240, 1089720)
	a = m.M
	Rt = m.ExcPending
	if Rt != 0 {
		goto a
	}
	aop = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = aop
	aoq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = aoq
	aor = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = aor
	aos = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = aos
	aot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = aot
	aou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = aou
	Fn1300(m, b+10544, b+4528, b+4512, b+4496)
	a = m.M
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	aBJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1136)) = uint8(xf)
	*(*float64)(unsafe.Add(a, uint32(d)+1128)) = aBJ
	if uint32(base.I32_wrap_i64(xf)) < 3 {
		goto a1
	}
	Rv = 0
	mW = *(*int32)(unsafe.Add(a, _consts[35]))
	if mW == Rv {
		goto a1
	}
	if uint32(c) < uint32(mW) {
		goto g4
	}
	Rw = *(*int32)(unsafe.Add(a, _consts[37]))
	mX = int32(uint32(c) >> 5)
	mY = Rw + mX&134217472 + mX&224
	aov = *(*int64)(unsafe.Add(a, uint32(mY)))
	aow = *(*int64)(unsafe.Add(a, uint32(mY)+16))
	if aov&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aow^-1) == 0 {
		goto a1
	}
g4:
	Rx = *(*int32)(unsafe.Add(a, _consts[36]))
	Ry = 1
	*(*uint8)(unsafe.Add(a, uint32(Rx+int32(uint32(c)>>9)))) = uint8(Ry)
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aBK = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBK
	xg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = xg
	aox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = aox
	Fn2110(m, b+13632, b+4480, 86240, 1089720)
	a = m.M
	Rz = m.ExcPending
	if Rz != 0 {
		goto a
	}
	aoy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = aoy
	aoz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = aoz
	aoA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = aoA
	aoB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = aoB
	aoC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = aoC
	aoD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = aoD
	Fn1300(m, b+10544, b+4464, b+4448, b+4432)
	a = m.M
	RA = m.ExcPending
	if RA != 0 {
		goto a
	}
	aBL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1152)) = uint8(xh)
	*(*float64)(unsafe.Add(a, uint32(d)+1144)) = aBL
	if uint32(base.I32_wrap_i64(xh)) < 3 {
		goto a2
	}
	RB = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[35]))
	if mZ == RB {
		goto a2
	}
	if uint32(c) < uint32(mZ) {
		goto g5
	}
	RC = *(*int32)(unsafe.Add(a, _consts[37]))
	m0 = int32(uint32(c) >> 5)
	m1 = RC + m0&134217472 + m0&224
	aoE = *(*int64)(unsafe.Add(a, uint32(m1)))
	aoF = *(*int64)(unsafe.Add(a, uint32(m1)+16))
	if aoE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aoF^-1) == 0 {
		goto a2
	}
g5:
	RD = *(*int32)(unsafe.Add(a, _consts[36]))
	RE = 1
	*(*uint8)(unsafe.Add(a, uint32(RD+int32(uint32(c)>>9)))) = uint8(RE)
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681145466488881152
	aBM = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBM
	xi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = xi
	aoG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = aoG
	Fn2110(m, b+13632, b+4416, 86240, 1089720)
	a = m.M
	RF = m.ExcPending
	if RF != 0 {
		goto a
	}
	aoH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = aoH
	aoI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = aoI
	aoJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = aoJ
	aoK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = aoK
	aoL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = aoL
	aoM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = aoM
	Fn1300(m, b+10544, b+4400, b+4384, b+4368)
	a = m.M
	RG = m.ExcPending
	if RG != 0 {
		goto a
	}
	aBN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1328)) = uint8(xj)
	*(*float64)(unsafe.Add(a, uint32(d)+1320)) = aBN
	if uint32(base.I32_wrap_i64(xj)) < 3 {
		goto a3
	}
	RH = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if m2 == RH {
		goto a3
	}
	if uint32(c) < uint32(m2) {
		goto g6
	}
	RI = *(*int32)(unsafe.Add(a, _consts[37]))
	m3 = int32(uint32(c) >> 5)
	m4 = RI + m3&134217472 + m3&224
	aoN = *(*int64)(unsafe.Add(a, uint32(m4)))
	aoO = *(*int64)(unsafe.Add(a, uint32(m4)+16))
	if aoN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aoO^-1) == 0 {
		goto a3
	}
g6:
	RJ = *(*int32)(unsafe.Add(a, _consts[36]))
	RK = 1
	*(*uint8)(unsafe.Add(a, uint32(RJ+int32(uint32(c)>>9)))) = uint8(RK)
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681146566000508928
	aBO = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBO
	xk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = xk
	aoP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = aoP
	Fn2110(m, b+13632, b+4352, 86240, 1089720)
	a = m.M
	RL = m.ExcPending
	if RL != 0 {
		goto a
	}
	aoQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = aoQ
	aoR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = aoR
	aoS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = aoS
	aoT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = aoT
	aoU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = aoU
	aoV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = aoV
	Fn1300(m, b+10544, b+4336, b+4320, b+4304)
	a = m.M
	RM = m.ExcPending
	if RM != 0 {
		goto a
	}
	aBP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1168)) = uint8(xl)
	*(*float64)(unsafe.Add(a, uint32(d)+1160)) = aBP
	if uint32(base.I32_wrap_i64(xl)) < 3 {
		goto a4
	}
	RN = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if m5 == RN {
		goto a4
	}
	if uint32(c) < uint32(m5) {
		goto g7
	}
	RO = *(*int32)(unsafe.Add(a, _consts[37]))
	m6 = int32(uint32(c) >> 5)
	m7 = RO + m6&134217472 + m6&224
	aoW = *(*int64)(unsafe.Add(a, uint32(m7)))
	aoX = *(*int64)(unsafe.Add(a, uint32(m7)+16))
	if aoW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aoX^-1) == 0 {
		goto a4
	}
g7:
	RP = *(*int32)(unsafe.Add(a, _consts[36]))
	RQ = 1
	*(*uint8)(unsafe.Add(a, uint32(RP+int32(uint32(c)>>9)))) = uint8(RQ)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aBQ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBQ
	xm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = xm
	aoY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = aoY
	Fn2110(m, b+13632, b+4288, 86240, 1089720)
	a = m.M
	RR = m.ExcPending
	if RR != 0 {
		goto a
	}
	aoZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = aoZ
	ao0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = ao0
	ao1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = ao1
	ao2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = ao2
	ao3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = ao3
	ao4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = ao4
	Fn1300(m, b+10544, b+4272, b+4256, b+4240)
	a = m.M
	RS = m.ExcPending
	if RS != 0 {
		goto a
	}
	aBR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1184)) = uint8(xn)
	*(*float64)(unsafe.Add(a, uint32(d)+1176)) = aBR
	if uint32(base.I32_wrap_i64(xn)) < 3 {
		goto a5
	}
	RT = 0
	m8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if m8 == RT {
		goto a5
	}
	if uint32(c) < uint32(m8) {
		goto g8
	}
	RU = *(*int32)(unsafe.Add(a, _consts[37]))
	m9 = int32(uint32(c) >> 5)
	na = RU + m9&134217472 + m9&224
	ao5 = *(*int64)(unsafe.Add(a, uint32(na)))
	ao6 = *(*int64)(unsafe.Add(a, uint32(na)+16))
	if ao5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ao6^-1) == 0 {
		goto a5
	}
g8:
	RV = *(*int32)(unsafe.Add(a, _consts[36]))
	RW = 1
	*(*uint8)(unsafe.Add(a, uint32(RV+int32(uint32(c)>>9)))) = uint8(RW)
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681148215267950592
	aBS = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBS
	xo = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = xo
	ao7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = ao7
	Fn2110(m, b+13632, b+4224, 86240, 1089720)
	a = m.M
	RX = m.ExcPending
	if RX != 0 {
		goto a
	}
	ao8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = ao8
	ao9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = ao9
	apa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = apa
	apb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = apb
	apc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = apc
	apd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = apd
	Fn1300(m, b+10544, b+4208, b+4192, b+4176)
	a = m.M
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	aBT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1344)) = uint8(xp)
	*(*float64)(unsafe.Add(a, uint32(d)+1336)) = aBT
	if uint32(base.I32_wrap_i64(xp)) < 3 {
		goto a6
	}
	RZ = 0
	nb = *(*int32)(unsafe.Add(a, _consts[35]))
	if nb == RZ {
		goto a6
	}
	if uint32(c) < uint32(nb) {
		goto g9
	}
	R0 = *(*int32)(unsafe.Add(a, _consts[37]))
	nc = int32(uint32(c) >> 5)
	nd = R0 + nc&134217472 + nc&224
	ape = *(*int64)(unsafe.Add(a, uint32(nd)))
	apf = *(*int64)(unsafe.Add(a, uint32(nd)+16))
	if ape&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(apf^-1) == 0 {
		goto a6
	}
g9:
	R1 = *(*int32)(unsafe.Add(a, _consts[36]))
	R2 = 1
	*(*uint8)(unsafe.Add(a, uint32(R1+int32(uint32(c)>>9)))) = uint8(R2)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681149314779578368
	aBU = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBU
	xq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = xq
	apg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = apg
	Fn2110(m, b+13632, b+4160, 86240, 1089720)
	a = m.M
	R3 = m.ExcPending
	if R3 != 0 {
		goto a
	}
	aph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = aph
	api = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = api
	apj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = apj
	apk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = apk
	apl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = apl
	apm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = apm
	Fn1300(m, b+10544, b+4144, b+4128, b+4112)
	a = m.M
	R4 = m.ExcPending
	if R4 != 0 {
		goto a
	}
	aBV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1200)) = uint8(xr)
	*(*float64)(unsafe.Add(a, uint32(d)+1192)) = aBV
	if uint32(base.I32_wrap_i64(xr)) < 3 {
		goto a7
	}
	R5 = 0
	ne = *(*int32)(unsafe.Add(a, _consts[35]))
	if ne == R5 {
		goto a7
	}
	if uint32(c) < uint32(ne) {
		goto ha
	}
	R6 = *(*int32)(unsafe.Add(a, _consts[37]))
	nf = int32(uint32(c) >> 5)
	ng = R6 + nf&134217472 + nf&224
	apn = *(*int64)(unsafe.Add(a, uint32(ng)))
	apo = *(*int64)(unsafe.Add(a, uint32(ng)+16))
	if apn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(apo^-1) == 0 {
		goto a7
	}
ha:
	R7 = *(*int32)(unsafe.Add(a, _consts[36]))
	R8 = 1
	*(*uint8)(unsafe.Add(a, uint32(R7+int32(uint32(c)>>9)))) = uint8(R8)
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aBW = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBW
	xs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = xs
	app = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = app
	Fn2110(m, b+13632, b+4096, 86240, 1089720)
	a = m.M
	R9 = m.ExcPending
	if R9 != 0 {
		goto a
	}
	apq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = apq
	apr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = apr
	aps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = aps
	apt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = apt
	apu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = apu
	apv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = apv
	Fn1300(m, b+10544, b+4080, b+4064, b+4048)
	a = m.M
	Sa = m.ExcPending
	if Sa != 0 {
		goto a
	}
	aBX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1216)) = uint8(xt)
	*(*float64)(unsafe.Add(a, uint32(d)+1208)) = aBX
	if uint32(base.I32_wrap_i64(xt)) < 3 {
		goto a8
	}
	Sb = 0
	nh = *(*int32)(unsafe.Add(a, _consts[35]))
	if nh == Sb {
		goto a8
	}
	if uint32(c) < uint32(nh) {
		goto hb
	}
	Sc = *(*int32)(unsafe.Add(a, _consts[37]))
	ni = int32(uint32(c) >> 5)
	nj = Sc + ni&134217472 + ni&224
	apw = *(*int64)(unsafe.Add(a, uint32(nj)))
	apx = *(*int64)(unsafe.Add(a, uint32(nj)+16))
	if apw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(apx^-1) == 0 {
		goto a8
	}
hb:
	Sd = *(*int32)(unsafe.Add(a, _consts[36]))
	Se = 1
	*(*uint8)(unsafe.Add(a, uint32(Sd+int32(uint32(c)>>9)))) = uint8(Se)
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681151513802833920
	aBY = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aBY
	xu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xu
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = xu
	apy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = apy
	Fn2110(m, b+13632, b+4032, 86240, 1089720)
	a = m.M
	Sf = m.ExcPending
	if Sf != 0 {
		goto a
	}
	apz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = apz
	apA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = apA
	apB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = apB
	apC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = apC
	apD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = apD
	apE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = apE
	Fn1300(m, b+10544, b+4016, b+4000, b+3984)
	a = m.M
	Sg = m.ExcPending
	if Sg != 0 {
		goto a
	}
	aBZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1360)) = uint8(xv)
	*(*float64)(unsafe.Add(a, uint32(d)+1352)) = aBZ
	if uint32(base.I32_wrap_i64(xv)) < 3 {
		goto a9
	}
	Sh = 0
	nk = *(*int32)(unsafe.Add(a, _consts[35]))
	if nk == Sh {
		goto a9
	}
	if uint32(c) < uint32(nk) {
		goto hc
	}
	Si = *(*int32)(unsafe.Add(a, _consts[37]))
	nl = int32(uint32(c) >> 5)
	nm = Si + nl&134217472 + nl&224
	apF = *(*int64)(unsafe.Add(a, uint32(nm)))
	apG = *(*int64)(unsafe.Add(a, uint32(nm)+16))
	if apF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(apG^-1) == 0 {
		goto a9
	}
hc:
	Sj = *(*int32)(unsafe.Add(a, _consts[36]))
	Sk = 1
	*(*uint8)(unsafe.Add(a, uint32(Sj+int32(uint32(c)>>9)))) = uint8(Sk)
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681153163070275584
	aB0 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aB0
	xw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xw
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = xw
	apH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = apH
	Fn2110(m, b+13632, b+3968, 86240, 1089720)
	a = m.M
	Sl = m.ExcPending
	if Sl != 0 {
		goto a
	}
	apI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = apI
	apJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = apJ
	apK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = apK
	apL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = apL
	apM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = apM
	apN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = apN
	Fn1300(m, b+10544, b+3952, b+3936, b+3920)
	a = m.M
	Sm = m.ExcPending
	if Sm != 0 {
		goto a
	}
	aB1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1232)) = uint8(xx)
	*(*float64)(unsafe.Add(a, uint32(d)+1224)) = aB1
	if uint32(base.I32_wrap_i64(xx)) < 3 {
		goto ba
	}
	Sn = 0
	nn = *(*int32)(unsafe.Add(a, _consts[35]))
	if nn == Sn {
		goto ba
	}
	if uint32(c) < uint32(nn) {
		goto hd
	}
	So = *(*int32)(unsafe.Add(a, _consts[37]))
	no = int32(uint32(c) >> 5)
	np = So + no&134217472 + no&224
	apO = *(*int64)(unsafe.Add(a, uint32(np)))
	apP = *(*int64)(unsafe.Add(a, uint32(np)+16))
	if apO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(apP^-1) == 0 {
		goto ba
	}
hd:
	Sp = *(*int32)(unsafe.Add(a, _consts[36]))
	Sq = 1
	*(*uint8)(unsafe.Add(a, uint32(Sp+int32(uint32(c)>>9)))) = uint8(Sq)
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aB2 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aB2
	xy = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xy
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = xy
	apQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = apQ
	Fn2110(m, b+13632, b+3904, 86240, 1089720)
	a = m.M
	Sr = m.ExcPending
	if Sr != 0 {
		goto a
	}
	apR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = apR
	apS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = apS
	apT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = apT
	apU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = apU
	apV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = apV
	apW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = apW
	Fn1300(m, b+10544, b+3888, b+3872, b+3856)
	a = m.M
	Ss = m.ExcPending
	if Ss != 0 {
		goto a
	}
	aB3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1248)) = uint8(xz)
	*(*float64)(unsafe.Add(a, uint32(d)+1240)) = aB3
	if uint32(base.I32_wrap_i64(xz)) < 3 {
		goto bb
	}
	St = 0
	nq = *(*int32)(unsafe.Add(a, _consts[35]))
	if nq == St {
		goto bb
	}
	if uint32(c) < uint32(nq) {
		goto he
	}
	Su = *(*int32)(unsafe.Add(a, _consts[37]))
	nr = int32(uint32(c) >> 5)
	ns = Su + nr&134217472 + nr&224
	apX = *(*int64)(unsafe.Add(a, uint32(ns)))
	apY = *(*int64)(unsafe.Add(a, uint32(ns)+16))
	if apX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(apY^-1) == 0 {
		goto bb
	}
he:
	Sv = *(*int32)(unsafe.Add(a, _consts[36]))
	Sw = 1
	*(*uint8)(unsafe.Add(a, uint32(Sv+int32(uint32(c)>>9)))) = uint8(Sw)
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681155362093531136
	aB4 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aB4
	xA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = xA
	apZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = apZ
	Fn2110(m, b+13632, b+3840, 86240, 1089720)
	a = m.M
	Sx = m.ExcPending
	if Sx != 0 {
		goto a
	}
	ap0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ap0
	ap1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ap1
	ap2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ap2
	ap3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ap3
	ap4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ap4
	ap5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ap5
	Fn1300(m, b+10544, b+3824, b+3808, b+3792)
	a = m.M
	Sy = m.ExcPending
	if Sy != 0 {
		goto a
	}
	aB5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1376)) = uint8(xB)
	*(*float64)(unsafe.Add(a, uint32(d)+1368)) = aB5
	if uint32(base.I32_wrap_i64(xB)) < 3 {
		goto bc
	}
	Sz = 0
	nt = *(*int32)(unsafe.Add(a, _consts[35]))
	if nt == Sz {
		goto bc
	}
	if uint32(c) < uint32(nt) {
		goto hf
	}
	SA = *(*int32)(unsafe.Add(a, _consts[37]))
	nu = int32(uint32(c) >> 5)
	nv = SA + nu&134217472 + nu&224
	ap6 = *(*int64)(unsafe.Add(a, uint32(nv)))
	ap7 = *(*int64)(unsafe.Add(a, uint32(nv)+16))
	if ap6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ap7^-1) == 0 {
		goto bc
	}
hf:
	SB = *(*int32)(unsafe.Add(a, _consts[36]))
	SC = 1
	*(*uint8)(unsafe.Add(a, uint32(SB+int32(uint32(c)>>9)))) = uint8(SC)
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681157011360972800
	aB6 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aB6
	xC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xC
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = xC
	ap8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ap8
	Fn2110(m, b+13632, b+3776, 86240, 1089720)
	a = m.M
	SD = m.ExcPending
	if SD != 0 {
		goto a
	}
	ap9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ap9
	aqa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aqa
	aqb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aqb
	aqc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aqc
	aqd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aqd
	aqe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aqe
	Fn1300(m, b+10544, b+3760, b+3744, b+3728)
	a = m.M
	SE = m.ExcPending
	if SE != 0 {
		goto a
	}
	aB7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1264)) = uint8(xD)
	*(*float64)(unsafe.Add(a, uint32(d)+1256)) = aB7
	if uint32(base.I32_wrap_i64(xD)) < 3 {
		goto bd
	}
	SF = 0
	nw = *(*int32)(unsafe.Add(a, _consts[35]))
	if nw == SF {
		goto bd
	}
	if uint32(c) < uint32(nw) {
		goto hg
	}
	SG = *(*int32)(unsafe.Add(a, _consts[37]))
	nx = int32(uint32(c) >> 5)
	ny = SG + nx&134217472 + nx&224
	aqf = *(*int64)(unsafe.Add(a, uint32(ny)))
	aqg = *(*int64)(unsafe.Add(a, uint32(ny)+16))
	if aqf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aqg^-1) == 0 {
		goto bd
	}
hg:
	SH = *(*int32)(unsafe.Add(a, _consts[36]))
	SI = 1
	*(*uint8)(unsafe.Add(a, uint32(SH+int32(uint32(c)>>9)))) = uint8(SI)
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aB8 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aB8
	xE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xE
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = xE
	aqh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aqh
	Fn2110(m, b+13632, b+3712, 86240, 1089720)
	a = m.M
	SJ = m.ExcPending
	if SJ != 0 {
		goto a
	}
	aqi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aqi
	aqj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aqj
	aqk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aqk
	aql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aql
	aqm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aqm
	aqn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aqn
	Fn1300(m, b+10544, b+3696, b+3680, b+3664)
	a = m.M
	SK = m.ExcPending
	if SK != 0 {
		goto a
	}
	aB9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1280)) = uint8(xF)
	*(*float64)(unsafe.Add(a, uint32(d)+1272)) = aB9
	if uint32(base.I32_wrap_i64(xF)) < 3 {
		goto be
	}
	SL = 0
	nz = *(*int32)(unsafe.Add(a, _consts[35]))
	if nz == SL {
		goto be
	}
	if uint32(c) < uint32(nz) {
		goto hh
	}
	SM = *(*int32)(unsafe.Add(a, _consts[37]))
	nA = int32(uint32(c) >> 5)
	nB = SM + nA&134217472 + nA&224
	aqo = *(*int64)(unsafe.Add(a, uint32(nB)))
	aqp = *(*int64)(unsafe.Add(a, uint32(nB)+16))
	if aqo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aqp^-1) == 0 {
		goto be
	}
hh:
	SN = *(*int32)(unsafe.Add(a, _consts[36]))
	SO = 1
	*(*uint8)(unsafe.Add(a, uint32(SN+int32(uint32(c)>>9)))) = uint8(SO)
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681159210384228352
	aCa = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCa
	xG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xG
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = xG
	aqq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aqq
	Fn2110(m, b+13632, b+3648, 86240, 1089720)
	a = m.M
	SP = m.ExcPending
	if SP != 0 {
		goto a
	}
	aqr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aqr
	aqs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aqs
	aqt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aqt
	aqu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aqu
	aqv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aqv
	aqw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aqw
	Fn1300(m, b+10544, b+3632, b+3616, b+3600)
	a = m.M
	SQ = m.ExcPending
	if SQ != 0 {
		goto a
	}
	aCb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1392)) = uint8(xH)
	*(*float64)(unsafe.Add(a, uint32(d)+1384)) = aCb
	if uint32(base.I32_wrap_i64(xH)) < 3 {
		goto bf
	}
	SR = 0
	nC = *(*int32)(unsafe.Add(a, _consts[35]))
	if nC == SR {
		goto bf
	}
	if uint32(c) < uint32(nC) {
		goto hi
	}
	SS = *(*int32)(unsafe.Add(a, _consts[37]))
	nD = int32(uint32(c) >> 5)
	nE = SS + nD&134217472 + nD&224
	aqx = *(*int64)(unsafe.Add(a, uint32(nE)))
	aqy = *(*int64)(unsafe.Add(a, uint32(nE)+16))
	if aqx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aqy^-1) == 0 {
		goto bf
	}
hi:
	ST = *(*int32)(unsafe.Add(a, _consts[36]))
	SU = 1
	*(*uint8)(unsafe.Add(a, uint32(ST+int32(uint32(c)>>9)))) = uint8(SU)
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681160859651670016
	aCc = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCc
	xI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xI
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = xI
	aqz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = aqz
	Fn2110(m, b+13632, b+3584, 86240, 1089720)
	a = m.M
	SV = m.ExcPending
	if SV != 0 {
		goto a
	}
	aqA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aqA
	aqB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aqB
	aqC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aqC
	aqD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aqD
	aqE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aqE
	aqF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aqF
	Fn1300(m, b+10544, b+3568, b+3552, b+3536)
	a = m.M
	SW = m.ExcPending
	if SW != 0 {
		goto a
	}
	aCd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3680)) = uint8(xJ)
	*(*float64)(unsafe.Add(a, uint32(d)+3672)) = aCd
	if uint32(base.I32_wrap_i64(xJ)) < 3 {
		goto bg
	}
	SX = 0
	nF = *(*int32)(unsafe.Add(a, _consts[35]))
	if nF == SX {
		goto bg
	}
	if uint32(c) < uint32(nF) {
		goto hj
	}
	SY = *(*int32)(unsafe.Add(a, _consts[37]))
	nG = int32(uint32(c) >> 5)
	nH = SY + nG&134217472 + nG&224
	aqG = *(*int64)(unsafe.Add(a, uint32(nH)))
	aqH = *(*int64)(unsafe.Add(a, uint32(nH)+16))
	if aqG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aqH^-1) == 0 {
		goto bg
	}
hj:
	SZ = *(*int32)(unsafe.Add(a, _consts[36]))
	S0 = 1
	*(*uint8)(unsafe.Add(a, uint32(SZ+int32(uint32(c)>>9)))) = uint8(S0)
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681175153302831104
	aCe = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCe
	xK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xK
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = xK
	aqI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aqI
	Fn2110(m, b+13632, b+3520, 86240, 1089720)
	a = m.M
	S1 = m.ExcPending
	if S1 != 0 {
		goto a
	}
	aqJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aqJ
	aqK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aqK
	aqL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aqL
	aqM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aqM
	aqN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aqN
	aqO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aqO
	Fn1300(m, b+10544, b+3504, b+3488, b+3472)
	a = m.M
	S2 = m.ExcPending
	if S2 != 0 {
		goto a
	}
	aCf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3696)) = uint8(xL)
	*(*float64)(unsafe.Add(a, uint32(d)+3688)) = aCf
	if uint32(base.I32_wrap_i64(xL)) < 3 {
		goto bh
	}
	S3 = 0
	nI = *(*int32)(unsafe.Add(a, _consts[35]))
	if nI == S3 {
		goto bh
	}
	if uint32(c) < uint32(nI) {
		goto hk
	}
	S4 = *(*int32)(unsafe.Add(a, _consts[37]))
	nJ = int32(uint32(c) >> 5)
	nK = S4 + nJ&134217472 + nJ&224
	aqP = *(*int64)(unsafe.Add(a, uint32(nK)))
	aqQ = *(*int64)(unsafe.Add(a, uint32(nK)+16))
	if aqP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aqQ^-1) == 0 {
		goto bh
	}
hk:
	S5 = *(*int32)(unsafe.Add(a, _consts[36]))
	S6 = 1
	*(*uint8)(unsafe.Add(a, uint32(S5+int32(uint32(c)>>9)))) = uint8(S6)
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681176252814458880
	aCg = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCg
	xM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xM
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = xM
	aqR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aqR
	Fn2110(m, b+13632, b+3456, 86240, 1089720)
	a = m.M
	S7 = m.ExcPending
	if S7 != 0 {
		goto a
	}
	aqS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aqS
	aqT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aqT
	aqU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aqU
	aqV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aqV
	aqW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aqW
	aqX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aqX
	Fn1300(m, b+10544, b+3440, b+3424, b+3408)
	a = m.M
	S8 = m.ExcPending
	if S8 != 0 {
		goto a
	}
	aCh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3712)) = uint8(xN)
	*(*float64)(unsafe.Add(a, uint32(d)+3704)) = aCh
	if uint32(base.I32_wrap_i64(xN)) < 3 {
		goto bi
	}
	S9 = 0
	nL = *(*int32)(unsafe.Add(a, _consts[35]))
	if nL == S9 {
		goto bi
	}
	if uint32(c) < uint32(nL) {
		goto hl
	}
	Ta = *(*int32)(unsafe.Add(a, _consts[37]))
	nM = int32(uint32(c) >> 5)
	nN = Ta + nM&134217472 + nM&224
	aqY = *(*int64)(unsafe.Add(a, uint32(nN)))
	aqZ = *(*int64)(unsafe.Add(a, uint32(nN)+16))
	if aqY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aqZ^-1) == 0 {
		goto bi
	}
hl:
	Tb = *(*int32)(unsafe.Add(a, _consts[36]))
	Tc = 1
	*(*uint8)(unsafe.Add(a, uint32(Tb+int32(uint32(c)>>9)))) = uint8(Tc)
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681176802570272768
	aCi = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCi
	xO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xO
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = xO
	aq0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aq0
	Fn2110(m, b+13632, b+3392, 86240, 1089720)
	a = m.M
	Td = m.ExcPending
	if Td != 0 {
		goto a
	}
	aq1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aq1
	aq2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aq2
	aq3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aq3
	aq4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aq4
	aq5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aq5
	aq6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aq6
	Fn1300(m, b+10544, b+3376, b+3360, b+3344)
	a = m.M
	Te = m.ExcPending
	if Te != 0 {
		goto a
	}
	aCj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3728)) = uint8(xP)
	*(*float64)(unsafe.Add(a, uint32(d)+3720)) = aCj
	if uint32(base.I32_wrap_i64(xP)) < 3 {
		goto bj
	}
	Tf = 0
	nO = *(*int32)(unsafe.Add(a, _consts[35]))
	if nO == Tf {
		goto bj
	}
	if uint32(c) < uint32(nO) {
		goto hm
	}
	Tg = *(*int32)(unsafe.Add(a, _consts[37]))
	nP = int32(uint32(c) >> 5)
	nQ = Tg + nP&134217472 + nP&224
	aq7 = *(*int64)(unsafe.Add(a, uint32(nQ)))
	aq8 = *(*int64)(unsafe.Add(a, uint32(nQ)+16))
	if aq7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq8^-1) == 0 {
		goto bj
	}
hm:
	Th = *(*int32)(unsafe.Add(a, _consts[36]))
	Ti = 1
	*(*uint8)(unsafe.Add(a, uint32(Th+int32(uint32(c)>>9)))) = uint8(Ti)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681177902081900544
	aCk = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCk
	xQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = xQ
	aq9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aq9
	Fn2110(m, b+13632, b+3328, 86240, 1089720)
	a = m.M
	Tj = m.ExcPending
	if Tj != 0 {
		goto a
	}
	ara = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ara
	arb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = arb
	arc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = arc
	ard = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ard
	are = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = are
	arf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = arf
	Fn1300(m, b+10544, b+3312, b+3296, b+3280)
	a = m.M
	Tk = m.ExcPending
	if Tk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681180650860969984
	aCl = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCl
	xR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xR
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = xR
	arg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = arg
	Fn2110(m, b+13632, b+3264, 86240, 1089720)
	a = m.M
	Tl = m.ExcPending
	if Tl != 0 {
		goto a
	}
	arh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = arh
	ari = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ari
	arj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = arj
	ark = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ark
	arl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = arl
	arm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = arm
	Fn1300(m, b+10544, b+3248, b+3232, b+3216)
	a = m.M
	Tm = m.ExcPending
	if Tm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681181750372597760
	aCm = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCm
	xS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xS
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = xS
	arn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = arn
	Fn2110(m, b+13632, b+3200, 86240, 1089720)
	a = m.M
	Tn = m.ExcPending
	if Tn != 0 {
		goto a
	}
	aro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aro
	arp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = arp
	arq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = arq
	arr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = arr
	ars = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ars
	art = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = art
	Fn1300(m, b+10544, b+3184, b+3168, b+3152)
	a = m.M
	To = m.ExcPending
	if To != 0 {
		goto a
	}
	aCn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3536)) = uint8(xT)
	*(*float64)(unsafe.Add(a, uint32(d)+3528)) = aCn
	if uint32(base.I32_wrap_i64(xT)) < 3 {
		goto bk
	}
	Tp = 0
	nR = *(*int32)(unsafe.Add(a, _consts[35]))
	if nR == Tp {
		goto bk
	}
	if uint32(c) < uint32(nR) {
		goto hn
	}
	Tq = *(*int32)(unsafe.Add(a, _consts[37]))
	nS = int32(uint32(c) >> 5)
	nT = Tq + nS&134217472 + nS&224
	aru = *(*int64)(unsafe.Add(a, uint32(nT)))
	arv = *(*int64)(unsafe.Add(a, uint32(nT)+16))
	if aru&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(arv^-1) == 0 {
		goto bk
	}
hn:
	Tr = *(*int32)(unsafe.Add(a, _consts[36]))
	Ts = 1
	*(*uint8)(unsafe.Add(a, uint32(Tr+int32(uint32(c)>>9)))) = uint8(Ts)
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681239474733056000
	aCo = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCo
	xU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = xU
	arw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = arw
	Fn2110(m, b+13632, b+3136, 86240, 1089864)
	a = m.M
	Tt = m.ExcPending
	if Tt != 0 {
		goto a
	}
	arx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = arx
	ary = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ary
	arz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = arz
	arA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = arA
	arB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = arB
	arC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = arC
	Fn1300(m, b+10544, b+3120, b+3104, b+3088)
	a = m.M
	Tu = m.ExcPending
	if Tu != 0 {
		goto a
	}
	aCp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3552)) = uint8(xV)
	*(*float64)(unsafe.Add(a, uint32(d)+3544)) = aCp
	if uint32(base.I32_wrap_i64(xV)) < 3 {
		goto bl
	}
	Tv = 0
	nU = *(*int32)(unsafe.Add(a, _consts[35]))
	if nU == Tv {
		goto bl
	}
	if uint32(c) < uint32(nU) {
		goto ho
	}
	Tw = *(*int32)(unsafe.Add(a, _consts[37]))
	nV = int32(uint32(c) >> 5)
	nW = Tw + nV&134217472 + nV&224
	arD = *(*int64)(unsafe.Add(a, uint32(nW)))
	arE = *(*int64)(unsafe.Add(a, uint32(nW)+16))
	if arD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(arE^-1) == 0 {
		goto bl
	}
ho:
	Tx = *(*int32)(unsafe.Add(a, _consts[36]))
	Ty = 1
	*(*uint8)(unsafe.Add(a, uint32(Tx+int32(uint32(c)>>9)))) = uint8(Ty)
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681425292198150144
	aCq = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCq
	xW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xW
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = xW
	arF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = arF
	Fn2110(m, b+13632, b+3072, 86240, 1089720)
	a = m.M
	Tz = m.ExcPending
	if Tz != 0 {
		goto a
	}
	arG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = arG
	arH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = arH
	arI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = arI
	arJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = arJ
	arK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = arK
	arL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = arL
	Fn1300(m, b+10544, b+3056, b+3040, b+3024)
	a = m.M
	TA = m.ExcPending
	if TA != 0 {
		goto a
	}
	aCr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3600)) = uint8(xX)
	*(*float64)(unsafe.Add(a, uint32(d)+3592)) = aCr
	if uint32(base.I32_wrap_i64(xX)) < 3 {
		goto bm
	}
	TB = 0
	nX = *(*int32)(unsafe.Add(a, _consts[35]))
	if nX == TB {
		goto bm
	}
	if uint32(c) < uint32(nX) {
		goto hp
	}
	TC = *(*int32)(unsafe.Add(a, _consts[37]))
	nY = int32(uint32(c) >> 5)
	nZ = TC + nY&134217472 + nY&224
	arM = *(*int64)(unsafe.Add(a, uint32(nZ)))
	arN = *(*int64)(unsafe.Add(a, uint32(nZ)+16))
	if arM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(arN^-1) == 0 {
		goto bm
	}
hp:
	TD = *(*int32)(unsafe.Add(a, _consts[36]))
	TE = 1
	*(*uint8)(unsafe.Add(a, uint32(TD+int32(uint32(c)>>9)))) = uint8(TE)
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681426391709777920
	aCs = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCs
	xY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xY
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = xY
	arO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = arO
	Fn2110(m, b+13632, b+3008, 86240, 1089720)
	a = m.M
	TF = m.ExcPending
	if TF != 0 {
		goto a
	}
	arP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = arP
	arQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = arQ
	arR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = arR
	arS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = arS
	arT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = arT
	arU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = arU
	Fn1300(m, b+10544, b+2992, b+2976, b+2960)
	a = m.M
	TG = m.ExcPending
	if TG != 0 {
		goto a
	}
	aCt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3568)) = uint8(xZ)
	*(*float64)(unsafe.Add(a, uint32(d)+3560)) = aCt
	if uint32(base.I32_wrap_i64(xZ)) < 3 {
		goto bn
	}
	TH = 0
	n0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if n0 == TH {
		goto bn
	}
	if uint32(c) < uint32(n0) {
		goto hq
	}
	TI = *(*int32)(unsafe.Add(a, _consts[37]))
	n1 = int32(uint32(c) >> 5)
	n2 = TI + n1&134217472 + n1&224
	arV = *(*int64)(unsafe.Add(a, uint32(n2)))
	arW = *(*int64)(unsafe.Add(a, uint32(n2)+16))
	if arV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(arW^-1) == 0 {
		goto bn
	}
hq:
	TJ = *(*int32)(unsafe.Add(a, _consts[36]))
	TK = 1
	*(*uint8)(unsafe.Add(a, uint32(TJ+int32(uint32(c)>>9)))) = uint8(TK)
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681503357523722240
	aCu = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCu
	x0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = x0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = x0
	arX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = arX
	Fn2110(m, b+13632, b+2944, 86240, 1089720)
	a = m.M
	TL = m.ExcPending
	if TL != 0 {
		goto a
	}
	arY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = arY
	arZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = arZ
	ar0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ar0
	ar1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ar1
	ar2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ar2
	ar3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ar3
	Fn1300(m, b+10544, b+2928, b+2912, b+2896)
	a = m.M
	TM = m.ExcPending
	if TM != 0 {
		goto a
	}
	aCv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3584)) = uint8(x1)
	*(*float64)(unsafe.Add(a, uint32(d)+3576)) = aCv
	if uint32(base.I32_wrap_i64(x1)) < 3 {
		goto bo
	}
	TN = 0
	n3 = *(*int32)(unsafe.Add(a, _consts[35]))
	if n3 == TN {
		goto bo
	}
	if uint32(c) < uint32(n3) {
		goto hr
	}
	TO = *(*int32)(unsafe.Add(a, _consts[37]))
	n4 = int32(uint32(c) >> 5)
	n5 = TO + n4&134217472 + n4&224
	ar4 = *(*int64)(unsafe.Add(a, uint32(n5)))
	ar5 = *(*int64)(unsafe.Add(a, uint32(n5)+16))
	if ar4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ar5^-1) == 0 {
		goto bo
	}
hr:
	TP = *(*int32)(unsafe.Add(a, _consts[36]))
	TQ = 1
	*(*uint8)(unsafe.Add(a, uint32(TP+int32(uint32(c)>>9)))) = uint8(TQ)
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681176252814458880
	aCw = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCw
	x2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = x2
	ar6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ar6
	Fn2110(m, b+13632, b+2880, 86240, 1089720)
	a = m.M
	TR = m.ExcPending
	if TR != 0 {
		goto a
	}
	ar7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ar7
	ar8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ar8
	ar9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ar9
	asa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = asa
	asb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = asb
	asc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = asc
	Fn1300(m, b+10544, b+2864, b+2848, b+2832)
	a = m.M
	TS = m.ExcPending
	if TS != 0 {
		goto a
	}
	aCx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3616)) = uint8(x3)
	*(*float64)(unsafe.Add(a, uint32(d)+3608)) = aCx
	if uint32(base.I32_wrap_i64(x3)) < 3 {
		goto bp
	}
	TT = 0
	n6 = *(*int32)(unsafe.Add(a, _consts[35]))
	if n6 == TT {
		goto bp
	}
	if uint32(c) < uint32(n6) {
		goto hs
	}
	TU = *(*int32)(unsafe.Add(a, _consts[37]))
	n7 = int32(uint32(c) >> 5)
	n8 = TU + n7&134217472 + n7&224
	asd = *(*int64)(unsafe.Add(a, uint32(n8)))
	ase = *(*int64)(unsafe.Add(a, uint32(n8)+16))
	if asd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ase^-1) == 0 {
		goto bp
	}
hs:
	TV = *(*int32)(unsafe.Add(a, _consts[36]))
	TW = 1
	*(*uint8)(unsafe.Add(a, uint32(TV+int32(uint32(c)>>9)))) = uint8(TW)
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681504457035350016
	aCy = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCy
	x4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = x4
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = x4
	asf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = asf
	Fn2110(m, b+13632, b+2816, 86240, 1089720)
	a = m.M
	TX = m.ExcPending
	if TX != 0 {
		goto a
	}
	asg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = asg
	ash = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ash
	asi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = asi
	asj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = asj
	ask = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ask
	asl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = asl
	Fn1300(m, b+10544, b+2800, b+2784, b+2768)
	a = m.M
	TY = m.ExcPending
	if TY != 0 {
		goto a
	}
	aCz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3632)) = uint8(x5)
	*(*float64)(unsafe.Add(a, uint32(d)+3624)) = aCz
	if uint32(base.I32_wrap_i64(x5)) < 3 {
		goto bq
	}
	TZ = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if n9 == TZ {
		goto bq
	}
	if uint32(c) < uint32(n9) {
		goto ht
	}
	T0 = *(*int32)(unsafe.Add(a, _consts[37]))
	oa = int32(uint32(c) >> 5)
	ob = T0 + oa&134217472 + oa&224
	asm = *(*int64)(unsafe.Add(a, uint32(ob)))
	asn = *(*int64)(unsafe.Add(a, uint32(ob)+16))
	if asm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(asn^-1) == 0 {
		goto bq
	}
ht:
	T1 = *(*int32)(unsafe.Add(a, _consts[36]))
	T2 = 1
	*(*uint8)(unsafe.Add(a, uint32(T1+int32(uint32(c)>>9)))) = uint8(T2)
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680864541267984384
	aCA = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCA
	x6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = x6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = x6
	aso = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aso
	Fn2110(m, b+13632, b+2752, 86240, 1089720)
	a = m.M
	T3 = m.ExcPending
	if T3 != 0 {
		goto a
	}
	asp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = asp
	asq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = asq
	asr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = asr
	ass = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ass
	ast = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ast
	asu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = asu
	Fn1300(m, b+10544, b+2736, b+2720, b+2704)
	a = m.M
	T4 = m.ExcPending
	if T4 != 0 {
		goto a
	}
	aCB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(x7)
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = aCB
	if uint32(base.I32_wrap_i64(x7)) < 3 {
		goto br
	}
	T5 = 0
	oc = *(*int32)(unsafe.Add(a, _consts[35]))
	if oc == T5 {
		goto br
	}
	if uint32(c) < uint32(oc) {
		goto hu
	}
	T6 = *(*int32)(unsafe.Add(a, _consts[37]))
	od = int32(uint32(c) >> 5)
	oe = T6 + od&134217472 + od&224
	asv = *(*int64)(unsafe.Add(a, uint32(oe)))
	asw = *(*int64)(unsafe.Add(a, uint32(oe)+16))
	if asv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(asw^-1) == 0 {
		goto br
	}
hu:
	T7 = *(*int32)(unsafe.Add(a, _consts[36]))
	T8 = 1
	*(*uint8)(unsafe.Add(a, uint32(T7+int32(uint32(c)>>9)))) = uint8(T8)
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681505006791163904
	aCC = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCC
	x8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = x8
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = x8
	asx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = asx
	Fn2110(m, b+13632, b+2688, 86240, 1089720)
	a = m.M
	T9 = m.ExcPending
	if T9 != 0 {
		goto a
	}
	asy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = asy
	asz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = asz
	asA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = asA
	asB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = asB
	asC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = asC
	asD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = asD
	Fn1300(m, b+10544, b+2672, b+2656, b+2640)
	a = m.M
	Ua = m.ExcPending
	if Ua != 0 {
		goto a
	}
	aCD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3664)) = uint8(x9)
	*(*float64)(unsafe.Add(a, uint32(d)+3656)) = aCD
	if uint32(base.I32_wrap_i64(x9)) < 3 {
		goto bs
	}
	Ub = 0
	of = *(*int32)(unsafe.Add(a, _consts[35]))
	if of == Ub {
		goto bs
	}
	if uint32(c) < uint32(of) {
		goto hv
	}
	Uc = *(*int32)(unsafe.Add(a, _consts[37]))
	og = int32(uint32(c) >> 5)
	oh = Uc + og&134217472 + og&224
	asE = *(*int64)(unsafe.Add(a, uint32(oh)))
	asF = *(*int64)(unsafe.Add(a, uint32(oh)+16))
	if asE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(asF^-1) == 0 {
		goto bs
	}
hv:
	Ud = *(*int32)(unsafe.Add(a, _consts[36]))
	Ue = 1
	*(*uint8)(unsafe.Add(a, uint32(Ud+int32(uint32(c)>>9)))) = uint8(Ue)
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681506106302791680
	aCE = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCE
	ya = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ya
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ya
	asG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = asG
	Fn2110(m, b+13632, b+2624, 86240, 1089720)
	a = m.M
	Uf = m.ExcPending
	if Uf != 0 {
		goto a
	}
	asH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = asH
	asI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = asI
	asJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = asJ
	asK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = asK
	asL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = asL
	asM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = asM
	Fn1300(m, b+10544, b+2608, b+2592, b+2576)
	a = m.M
	Ug = m.ExcPending
	if Ug != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681508855081861120
	aCF = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCF
	yb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yb
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = yb
	asN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = asN
	Fn2110(m, b+13632, b+2560, 86240, 1089720)
	a = m.M
	Uh = m.ExcPending
	if Uh != 0 {
		goto a
	}
	asO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = asO
	asP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = asP
	asQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = asQ
	asR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = asR
	asS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = asS
	asT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = asT
	Fn1300(m, b+10544, b+2544, b+2528, b+2512)
	a = m.M
	Ui = m.ExcPending
	if Ui != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681511603860930560
	aCG = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCG
	yc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = yc
	asU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = asU
	Fn2110(m, b+13632, b+2496, 86240, 1089720)
	a = m.M
	Uj = m.ExcPending
	if Uj != 0 {
		goto a
	}
	asV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = asV
	asW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = asW
	asX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = asX
	asY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = asY
	asZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = asZ
	as0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = as0
	Fn1300(m, b+10544, b+2480, b+2464, b+2448)
	a = m.M
	Uk = m.ExcPending
	if Uk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681512703372558336
	aCH = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCH
	yd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yd
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = yd
	as1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = as1
	Fn2110(m, b+13632, b+2432, 86240, 1089720)
	a = m.M
	Ul = m.ExcPending
	if Ul != 0 {
		goto a
	}
	as2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = as2
	as3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = as3
	as4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = as4
	as5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = as5
	as6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = as6
	as7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = as7
	Fn1300(m, b+10544, b+2416, b+2400, b+2384)
	a = m.M
	Um = m.ExcPending
	if Um != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681513802884186112
	aCI = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCI
	ye = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ye
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ye
	as8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = as8
	Fn2110(m, b+13632, b+2368, 86240, 1089720)
	a = m.M
	Un = m.ExcPending
	if Un != 0 {
		goto a
	}
	as9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = as9
	ata = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ata
	atb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = atb
	atc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = atc
	atd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = atd
	ate = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ate
	Fn1300(m, b+10544, b+2352, b+2336, b+2320)
	a = m.M
	Uo = m.ExcPending
	if Uo != 0 {
		goto a
	}
	aCJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3520)) = uint8(yf)
	*(*float64)(unsafe.Add(a, uint32(d)+3512)) = aCJ
	if uint32(base.I32_wrap_i64(yf)) < 3 {
		goto bt
	}
	Up = 0
	oi = *(*int32)(unsafe.Add(a, _consts[35]))
	if oi == Up {
		goto bt
	}
	if uint32(c) < uint32(oi) {
		goto hw
	}
	Uq = *(*int32)(unsafe.Add(a, _consts[37]))
	oj = int32(uint32(c) >> 5)
	ok = Uq + oj&134217472 + oj&224
	atf = *(*int64)(unsafe.Add(a, uint32(ok)))
	atg = *(*int64)(unsafe.Add(a, uint32(ok)+16))
	if atf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(atg^-1) == 0 {
		goto bt
	}
hw:
	Ur = *(*int32)(unsafe.Add(a, _consts[36]))
	Us = 1
	*(*uint8)(unsafe.Add(a, uint32(Ur+int32(uint32(c)>>9)))) = uint8(Us)
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681528096535347200
	aCK = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCK
	yg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yg
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = yg
	ath = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ath
	Fn2110(m, b+13632, b+2304, 86240, 1089720)
	a = m.M
	Ut = m.ExcPending
	if Ut != 0 {
		goto a
	}
	ati = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ati
	atj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = atj
	atk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = atk
	atl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = atl
	atm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = atm
	atn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = atn
	Fn1300(m, b+10544, b+2288, b+2272, b+2256)
	a = m.M
	Uu = m.ExcPending
	if Uu != 0 {
		goto a
	}
	aCL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3808)) = uint8(yh)
	*(*float64)(unsafe.Add(a, uint32(d)+3800)) = aCL
	if uint32(base.I32_wrap_i64(yh)) < 3 {
		goto bu
	}
	Uv = 0
	ol = *(*int32)(unsafe.Add(a, _consts[35]))
	if ol == Uv {
		goto bu
	}
	if uint32(c) < uint32(ol) {
		goto hx
	}
	Uw = *(*int32)(unsafe.Add(a, _consts[37]))
	om = int32(uint32(c) >> 5)
	on = Uw + om&134217472 + om&224
	ato = *(*int64)(unsafe.Add(a, uint32(on)))
	atp = *(*int64)(unsafe.Add(a, uint32(on)+16))
	if ato&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(atp^-1) == 0 {
		goto bu
	}
hx:
	Ux = *(*int32)(unsafe.Add(a, _consts[36]))
	Uy = 1
	*(*uint8)(unsafe.Add(a, uint32(Ux+int32(uint32(c)>>9)))) = uint8(Uy)
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681542939942322176
	aCM = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCM
	yi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yi
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = yi
	atq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = atq
	Fn2110(m, b+13632, b+2240, 86240, 1089720)
	a = m.M
	Uz = m.ExcPending
	if Uz != 0 {
		goto a
	}
	atr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = atr
	ats = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ats
	att = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = att
	atu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = atu
	atv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = atv
	atw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = atw
	Fn1300(m, b+10544, b+2224, b+2208, b+2192)
	a = m.M
	UA = m.ExcPending
	if UA != 0 {
		goto a
	}
	aCN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3824)) = uint8(yj)
	*(*float64)(unsafe.Add(a, uint32(d)+3816)) = aCN
	if uint32(base.I32_wrap_i64(yj)) < 3 {
		goto bv
	}
	UB = 0
	oo = *(*int32)(unsafe.Add(a, _consts[35]))
	if oo == UB {
		goto bv
	}
	if uint32(c) < uint32(oo) {
		goto hy
	}
	UC = *(*int32)(unsafe.Add(a, _consts[37]))
	op = int32(uint32(c) >> 5)
	oq = UC + op&134217472 + op&224
	atx = *(*int64)(unsafe.Add(a, uint32(oq)))
	aty = *(*int64)(unsafe.Add(a, uint32(oq)+16))
	if atx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aty^-1) == 0 {
		goto bv
	}
hy:
	UD = *(*int32)(unsafe.Add(a, _consts[36]))
	UE = 1
	*(*uint8)(unsafe.Add(a, uint32(UD+int32(uint32(c)>>9)))) = uint8(UE)
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680864541267984384
	aCO = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCO
	yk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yk
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = yk
	atz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = atz
	Fn2110(m, b+13632, b+2176, 86240, 1089720)
	a = m.M
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	atA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = atA
	atB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = atB
	atC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = atC
	atD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = atD
	atE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = atE
	atF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = atF
	Fn1300(m, b+10544, b+2160, b+2144, b+2128)
	a = m.M
	UG = m.ExcPending
	if UG != 0 {
		goto a
	}
	aCP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3840)) = uint8(yl)
	*(*float64)(unsafe.Add(a, uint32(d)+3832)) = aCP
	if uint32(base.I32_wrap_i64(yl)) < 3 {
		goto bw
	}
	UH = 0
	or = *(*int32)(unsafe.Add(a, _consts[35]))
	if or == UH {
		goto bw
	}
	if uint32(c) < uint32(or) {
		goto hz
	}
	UI = *(*int32)(unsafe.Add(a, _consts[37]))
	os = int32(uint32(c) >> 5)
	ot = UI + os&134217472 + os&224
	atG = *(*int64)(unsafe.Add(a, uint32(ot)))
	atH = *(*int64)(unsafe.Add(a, uint32(ot)+16))
	if atG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(atH^-1) == 0 {
		goto bw
	}
hz:
	UJ = *(*int32)(unsafe.Add(a, _consts[36]))
	UK = 1
	*(*uint8)(unsafe.Add(a, uint32(UJ+int32(uint32(c)>>9)))) = uint8(UK)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4674799085373358080
	aCQ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCQ
	ym = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ym
	atI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = atI
	Fn2110(m, b+13632, b+2112, 86240, 1089720)
	a = m.M
	UL = m.ExcPending
	if UL != 0 {
		goto a
	}
	atJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = atJ
	atK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = atK
	atL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = atL
	atM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = atM
	atN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = atN
	atO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = atO
	Fn1300(m, b+10544, b+2096, b+2080, b+2064)
	a = m.M
	UM = m.ExcPending
	if UM != 0 {
		goto a
	}
	aCR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3856)) = uint8(yn)
	*(*float64)(unsafe.Add(a, uint32(d)+3848)) = aCR
	if uint32(base.I32_wrap_i64(yn)) < 3 {
		goto bx
	}
	UN = 0
	ou = *(*int32)(unsafe.Add(a, _consts[35]))
	if ou == UN {
		goto bx
	}
	if uint32(c) < uint32(ou) {
		goto hA
	}
	UO = *(*int32)(unsafe.Add(a, _consts[37]))
	ov = int32(uint32(c) >> 5)
	ow = UO + ov&134217472 + ov&224
	atP = *(*int64)(unsafe.Add(a, uint32(ow)))
	atQ = *(*int64)(unsafe.Add(a, uint32(ow)+16))
	if atP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(atQ^-1) == 0 {
		goto bx
	}
hA:
	UP = *(*int32)(unsafe.Add(a, _consts[36]))
	UQ = 1
	*(*uint8)(unsafe.Add(a, uint32(UP+int32(uint32(c)>>9)))) = uint8(UQ)
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4657935875538157568
	aCS = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCS
	yo = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yo
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = yo
	atR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = atR
	Fn2110(m, b+13632, b+2048, 86240, 1089720)
	a = m.M
	UR = m.ExcPending
	if UR != 0 {
		goto a
	}
	atS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = atS
	atT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = atT
	atU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = atU
	atV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = atV
	atW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = atW
	atX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = atX
	Fn1300(m, b+10544, b+2032, b+2016, b+2000)
	a = m.M
	US = m.ExcPending
	if US != 0 {
		goto a
	}
	aCT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3872)) = uint8(yp)
	*(*float64)(unsafe.Add(a, uint32(d)+3864)) = aCT
	if uint32(base.I32_wrap_i64(yp)) < 3 {
		goto by
	}
	UT = 0
	ox = *(*int32)(unsafe.Add(a, _consts[35]))
	if ox == UT {
		goto by
	}
	if uint32(c) < uint32(ox) {
		goto hB
	}
	UU = *(*int32)(unsafe.Add(a, _consts[37]))
	oy = int32(uint32(c) >> 5)
	oz = UU + oy&134217472 + oy&224
	atY = *(*int64)(unsafe.Add(a, uint32(oz)))
	atZ = *(*int64)(unsafe.Add(a, uint32(oz)+16))
	if atY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(atZ^-1) == 0 {
		goto by
	}
hB:
	UV = *(*int32)(unsafe.Add(a, _consts[36]))
	UW = 1
	*(*uint8)(unsafe.Add(a, uint32(UV+int32(uint32(c)>>9)))) = uint8(UW)
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681505006791163904
	aCU = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCU
	yq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yq
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = yq
	at0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = at0
	Fn2110(m, b+13632, b+1984, 86240, 1089720)
	a = m.M
	UX = m.ExcPending
	if UX != 0 {
		goto a
	}
	at1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = at1
	at2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = at2
	at3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = at3
	at4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = at4
	at5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = at5
	at6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = at6
	Fn1300(m, b+10544, b+1968, b+1952, b+1936)
	a = m.M
	UY = m.ExcPending
	if UY != 0 {
		goto a
	}
	aCV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3888)) = uint8(yr)
	*(*float64)(unsafe.Add(a, uint32(d)+3880)) = aCV
	if uint32(base.I32_wrap_i64(yr)) < 3 {
		goto bz
	}
	UZ = 0
	oA = *(*int32)(unsafe.Add(a, _consts[35]))
	if oA == UZ {
		goto bz
	}
	if uint32(c) < uint32(oA) {
		goto hC
	}
	U0 = *(*int32)(unsafe.Add(a, _consts[37]))
	oB = int32(uint32(c) >> 5)
	oC = U0 + oB&134217472 + oB&224
	at7 = *(*int64)(unsafe.Add(a, uint32(oC)))
	at8 = *(*int64)(unsafe.Add(a, uint32(oC)+16))
	if at7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(at8^-1) == 0 {
		goto bz
	}
hC:
	U1 = *(*int32)(unsafe.Add(a, _consts[36]))
	U2 = 1
	*(*uint8)(unsafe.Add(a, uint32(U1+int32(uint32(c)>>9)))) = uint8(U2)
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681544039453949952
	aCW = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCW
	ys = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ys
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ys
	at9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = at9
	Fn2110(m, b+13632, b+1920, 86240, 1089720)
	a = m.M
	U3 = m.ExcPending
	if U3 != 0 {
		goto a
	}
	aua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aua
	aub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aub
	auc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = auc
	aud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aud
	aue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aue
	auf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = auf
	Fn1300(m, b+10544, b+1904, b+1888, b+1872)
	a = m.M
	U4 = m.ExcPending
	if U4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681546788233019392
	aCX = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCX
	yt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yt
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = yt
	aug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aug
	Fn2110(m, b+13632, b+1856, 86240, 1089720)
	a = m.M
	U5 = m.ExcPending
	if U5 != 0 {
		goto a
	}
	auh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = auh
	aui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aui
	auj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = auj
	auk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = auk
	aul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aul
	aum = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aum
	Fn1300(m, b+10544, b+1840, b+1824, b+1808)
	a = m.M
	U6 = m.ExcPending
	if U6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681548437500461056
	aCY = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCY
	yu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yu
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = yu
	aun = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aun
	Fn2110(m, b+13632, b+1792, 86240, 1089720)
	a = m.M
	U7 = m.ExcPending
	if U7 != 0 {
		goto a
	}
	auo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = auo
	aup = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aup
	auq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = auq
	aur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aur
	aus = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aus
	aut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aut
	Fn1300(m, b+10544, b+1776, b+1760, b+1744)
	a = m.M
	U8 = m.ExcPending
	if U8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681549537012088832
	aCZ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aCZ
	yv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yv
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = yv
	auu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = auu
	Fn2110(m, b+13632, b+1728, 86240, 1089720)
	a = m.M
	U9 = m.ExcPending
	if U9 != 0 {
		goto a
	}
	auv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = auv
	auw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = auw
	aux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aux
	auy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = auy
	auz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = auz
	auA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = auA
	Fn1300(m, b+10544, b+1712, b+1696, b+1680)
	a = m.M
	Va = m.ExcPending
	if Va != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681551186279530496
	aC0 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aC0
	yw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yw
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = yw
	auB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = auB
	Fn2110(m, b+13632, b+1664, 86240, 1089720)
	a = m.M
	Vb = m.ExcPending
	if Vb != 0 {
		goto a
	}
	auC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = auC
	auD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = auD
	auE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = auE
	auF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = auF
	auG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = auG
	auH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = auH
	Fn1300(m, b+10544, b+1648, b+1632, b+1616)
	a = m.M
	Vc = m.ExcPending
	if Vc != 0 {
		goto a
	}
	yx = 4681552835546972160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = yx
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = a6
	yy = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = yy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = yx
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = yy
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a6
	Fn695(m, b+13648, b+1600, b+1584)
	a = m.M
	Vd = m.ExcPending
	if Vd != 0 {
		goto a
	}
	aC1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1408)) = uint8(yz)
	*(*float64)(unsafe.Add(a, uint32(d)+1400)) = aC1
	if uint32(base.I32_wrap_i64(yz)) < 3 {
		goto bA
	}
	Ve = 0
	oD = *(*int32)(unsafe.Add(a, _consts[35]))
	if oD == Ve {
		goto bA
	}
	if uint32(c) < uint32(oD) {
		goto hD
	}
	Vf = *(*int32)(unsafe.Add(a, _consts[37]))
	oE = int32(uint32(c) >> 5)
	oF = Vf + oE&134217472 + oE&224
	auI = *(*int64)(unsafe.Add(a, uint32(oF)))
	auJ = *(*int64)(unsafe.Add(a, uint32(oF)+16))
	if auI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(auJ^-1) == 0 {
		goto bA
	}
hD:
	Vg = *(*int32)(unsafe.Add(a, _consts[36]))
	Vh = 1
	*(*uint8)(unsafe.Add(a, uint32(Vg+int32(uint32(c)>>9)))) = uint8(Vh)
bA:
	yA = 4681554484814413824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = yA
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = a7
	yB = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = yB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = yB
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	Fn695(m, b+13648, b+1568, b+1552)
	a = m.M
	Vi = m.ExcPending
	if Vi != 0 {
		goto a
	}
	aC2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1424)) = uint8(yC)
	*(*float64)(unsafe.Add(a, uint32(d)+1416)) = aC2
	if uint32(base.I32_wrap_i64(yC)) < 3 {
		goto bB
	}
	Vj = 0
	oG = *(*int32)(unsafe.Add(a, _consts[35]))
	if oG == Vj {
		goto bB
	}
	if uint32(c) < uint32(oG) {
		goto hE
	}
	Vk = *(*int32)(unsafe.Add(a, _consts[37]))
	oH = int32(uint32(c) >> 5)
	oI = Vk + oH&134217472 + oH&224
	auK = *(*int64)(unsafe.Add(a, uint32(oI)))
	auL = *(*int64)(unsafe.Add(a, uint32(oI)+16))
	if auK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(auL^-1) == 0 {
		goto bB
	}
hE:
	Vl = *(*int32)(unsafe.Add(a, _consts[36]))
	Vm = 1
	*(*uint8)(unsafe.Add(a, uint32(Vl+int32(uint32(c)>>9)))) = uint8(Vm)
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681556134081855488
	aC3 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aC3
	yD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = yD
	auM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = auM
	Fn2110(m, b+13632, b+1536, 86240, 1089720)
	a = m.M
	Vn = m.ExcPending
	if Vn != 0 {
		goto a
	}
	auN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = auN
	auO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = auO
	auP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = auP
	auQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = auQ
	auR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = auR
	auS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = auS
	Fn1300(m, b+10544, b+1520, b+1504, b+1488)
	a = m.M
	Vo = m.ExcPending
	if Vo != 0 {
		goto a
	}
	aC4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1456)) = uint8(yE)
	*(*float64)(unsafe.Add(a, uint32(d)+1448)) = aC4
	if uint32(base.I32_wrap_i64(yE)) < 3 {
		goto bC
	}
	Vp = 0
	oJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if oJ == Vp {
		goto bC
	}
	if uint32(c) < uint32(oJ) {
		goto hF
	}
	Vq = *(*int32)(unsafe.Add(a, _consts[37]))
	oK = int32(uint32(c) >> 5)
	oL = Vq + oK&134217472 + oK&224
	auT = *(*int64)(unsafe.Add(a, uint32(oL)))
	auU = *(*int64)(unsafe.Add(a, uint32(oL)+16))
	if auT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(auU^-1) == 0 {
		goto bC
	}
hF:
	Vr = *(*int32)(unsafe.Add(a, _consts[36]))
	Vs = 1
	*(*uint8)(unsafe.Add(a, uint32(Vr+int32(uint32(c)>>9)))) = uint8(Vs)
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681558882860924928
	aC5 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aC5
	yF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yF
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = yF
	auV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = auV
	Fn2110(m, b+13632, b+1472, 86240, 1089720)
	a = m.M
	Vt = m.ExcPending
	if Vt != 0 {
		goto a
	}
	auW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = auW
	auX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = auX
	auY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = auY
	auZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = auZ
	au0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = au0
	au1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = au1
	Fn1300(m, b+10544, b+1456, b+1440, b+1424)
	a = m.M
	Vu = m.ExcPending
	if Vu != 0 {
		goto a
	}
	aC6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1472)) = uint8(yG)
	*(*float64)(unsafe.Add(a, uint32(d)+1464)) = aC6
	if uint32(base.I32_wrap_i64(yG)) < 3 {
		goto bD
	}
	Vv = 0
	oM = *(*int32)(unsafe.Add(a, _consts[35]))
	if oM == Vv {
		goto bD
	}
	if uint32(c) < uint32(oM) {
		goto hG
	}
	Vw = *(*int32)(unsafe.Add(a, _consts[37]))
	oN = int32(uint32(c) >> 5)
	oO = Vw + oN&134217472 + oN&224
	au2 = *(*int64)(unsafe.Add(a, uint32(oO)))
	au3 = *(*int64)(unsafe.Add(a, uint32(oO)+16))
	if au2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(au3^-1) == 0 {
		goto bD
	}
hG:
	Vx = *(*int32)(unsafe.Add(a, _consts[36]))
	Vy = 1
	*(*uint8)(unsafe.Add(a, uint32(Vx+int32(uint32(c)>>9)))) = uint8(Vy)
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aC7 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aC7
	yH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yH
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = yH
	au4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = au4
	Fn2110(m, b+13632, b+1408, 86240, 1089720)
	a = m.M
	Vz = m.ExcPending
	if Vz != 0 {
		goto a
	}
	au5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au5
	au6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = au6
	au7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = au7
	au8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = au8
	au9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = au9
	ava = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ava
	Fn1300(m, b+10544, b+1392, b+1376, b+1360)
	a = m.M
	VA = m.ExcPending
	if VA != 0 {
		goto a
	}
	aC8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1504)) = uint8(yI)
	*(*float64)(unsafe.Add(a, uint32(d)+1496)) = aC8
	if uint32(base.I32_wrap_i64(yI)) < 3 {
		goto bE
	}
	VB = 0
	oP = *(*int32)(unsafe.Add(a, _consts[35]))
	if oP == VB {
		goto bE
	}
	if uint32(c) < uint32(oP) {
		goto hH
	}
	VC = *(*int32)(unsafe.Add(a, _consts[37]))
	oQ = int32(uint32(c) >> 5)
	oR = VC + oQ&134217472 + oQ&224
	avb = *(*int64)(unsafe.Add(a, uint32(oR)))
	avc = *(*int64)(unsafe.Add(a, uint32(oR)+16))
	if avb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avc^-1) == 0 {
		goto bE
	}
hH:
	VD = *(*int32)(unsafe.Add(a, _consts[36]))
	VE = 1
	*(*uint8)(unsafe.Add(a, uint32(VD+int32(uint32(c)>>9)))) = uint8(VE)
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681560532128366592
	aC9 = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aC9
	yJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = yJ
	avd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = avd
	Fn2110(m, b+13632, b+1344, 86240, 1089720)
	a = m.M
	VF = m.ExcPending
	if VF != 0 {
		goto a
	}
	ave = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ave
	avf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = avf
	avg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = avg
	avh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = avh
	avi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = avi
	avj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = avj
	Fn1300(m, b+10544, b+1328, b+1312, b+1296)
	a = m.M
	VG = m.ExcPending
	if VG != 0 {
		goto a
	}
	aDa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1536)) = uint8(yK)
	*(*float64)(unsafe.Add(a, uint32(d)+1528)) = aDa
	if uint32(base.I32_wrap_i64(yK)) < 3 {
		goto bF
	}
	VH = 0
	oS = *(*int32)(unsafe.Add(a, _consts[35]))
	if oS == VH {
		goto bF
	}
	if uint32(c) < uint32(oS) {
		goto hI
	}
	VI = *(*int32)(unsafe.Add(a, _consts[37]))
	oT = int32(uint32(c) >> 5)
	oU = VI + oT&134217472 + oT&224
	avk = *(*int64)(unsafe.Add(a, uint32(oU)))
	avl = *(*int64)(unsafe.Add(a, uint32(oU)+16))
	if avk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avl^-1) == 0 {
		goto bF
	}
hI:
	VJ = *(*int32)(unsafe.Add(a, _consts[36]))
	VK = 1
	*(*uint8)(unsafe.Add(a, uint32(VJ+int32(uint32(c)>>9)))) = uint8(VK)
bF:
	oV = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1552)) = uint8(oV)
	*(*int64)(unsafe.Add(a, uint32(d)+1544)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1520)) = uint8(oV)
	*(*int64)(unsafe.Add(a, uint32(d)+1512)) = 4607182418800017408
	oW = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(oW<<1)+uint32(_consts[29]))))
	bH = oW * 12
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	VL = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[31])))
	if uint32(VL) <= uint32(au) {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30]))) = au + oX
	VM = *(*int32)(unsafe.Add(a, _consts[32]))
	VN = 72
	*(*uint8)(unsafe.Add(a, uint32(VM+int32(uint32(au)>>4)))) = uint8(VN)
	N = au
hK:
	VP = 0
	oY = *(*int32)(unsafe.Add(a, _consts[33]))
	av = oY + N
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = VP
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 4
	oZ = N + 16
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = oZ
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	base.MemoryFill(m, oY+oZ, int32(0), int32(32))
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(g+N))) = o0
	*(*float64)(unsafe.Add(a, uint32(d)+1592)) = base.F64_convert_i32_u(N)
	VQ = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+1600)) = uint8(VQ)
	o1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if o1 == o0 {
		goto c3
	}
	if uint32(c) < uint32(o1) {
		goto hL
	}
	VR = *(*int32)(unsafe.Add(a, _consts[37]))
	o2 = int32(uint32(c) >> 5)
	o3 = VR + o2&134217472 + o2&224
	avm = *(*int64)(unsafe.Add(a, uint32(o3)))
	avn = *(*int64)(unsafe.Add(a, uint32(o3)+16))
	if avm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avn^-1) == 0 {
		goto c3
	}
hL:
	VS = *(*int32)(unsafe.Add(a, _consts[36]))
	VT = 1
	*(*uint8)(unsafe.Add(a, uint32(VS+int32(uint32(c)>>9)))) = uint8(VT)
c3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681561631639994368
	aDb = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDb
	yL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yL
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = yL
	avo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = avo
	Fn2110(m, b+13632, b+1280, 86240, 1089720)
	a = m.M
	VU = m.ExcPending
	if VU != 0 {
		goto a
	}
	avp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = avp
	avq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = avq
	avr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = avr
	avs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = avs
	avt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = avt
	avu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = avu
	Fn1300(m, b+10544, b+1264, b+1248, b+1232)
	a = m.M
	VV = m.ExcPending
	if VV != 0 {
		goto a
	}
	aDc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1632)) = uint8(yM)
	*(*float64)(unsafe.Add(a, uint32(d)+1624)) = aDc
	if uint32(base.I32_wrap_i64(yM)) < 3 {
		goto bG
	}
	VW = 0
	o4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if o4 == VW {
		goto bG
	}
	if uint32(c) < uint32(o4) {
		goto hM
	}
	VX = *(*int32)(unsafe.Add(a, _consts[37]))
	o5 = int32(uint32(c) >> 5)
	o6 = VX + o5&134217472 + o5&224
	avv = *(*int64)(unsafe.Add(a, uint32(o6)))
	avw = *(*int64)(unsafe.Add(a, uint32(o6)+16))
	if avv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avw^-1) == 0 {
		goto bG
	}
hM:
	VY = *(*int32)(unsafe.Add(a, _consts[36]))
	VZ = 1
	*(*uint8)(unsafe.Add(a, uint32(VY+int32(uint32(c)>>9)))) = uint8(VZ)
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681558882860924928
	aDd = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDd
	yN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yN
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = yN
	avx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = avx
	Fn2110(m, b+13632, b+1216, 86240, 1089720)
	a = m.M
	V0 = m.ExcPending
	if V0 != 0 {
		goto a
	}
	avy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = avy
	avz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = avz
	avA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = avA
	avB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = avB
	avC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = avC
	avD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = avD
	Fn1300(m, b+10544, b+1200, b+1184, b+1168)
	a = m.M
	V1 = m.ExcPending
	if V1 != 0 {
		goto a
	}
	aDe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1648)) = uint8(yO)
	*(*float64)(unsafe.Add(a, uint32(d)+1640)) = aDe
	if uint32(base.I32_wrap_i64(yO)) < 3 {
		goto bH
	}
	V2 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if o7 == V2 {
		goto bH
	}
	if uint32(c) < uint32(o7) {
		goto hN
	}
	V3 = *(*int32)(unsafe.Add(a, _consts[37]))
	o8 = int32(uint32(c) >> 5)
	o9 = V3 + o8&134217472 + o8&224
	avE = *(*int64)(unsafe.Add(a, uint32(o9)))
	avF = *(*int64)(unsafe.Add(a, uint32(o9)+16))
	if avE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avF^-1) == 0 {
		goto bH
	}
hN:
	V4 = *(*int32)(unsafe.Add(a, _consts[36]))
	V5 = 1
	*(*uint8)(unsafe.Add(a, uint32(V4+int32(uint32(c)>>9)))) = uint8(V5)
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4680180645035507712
	aDf = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDf
	yP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yP
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = yP
	avG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = avG
	Fn2110(m, b+13632, b+1152, 86240, 1089720)
	a = m.M
	V6 = m.ExcPending
	if V6 != 0 {
		goto a
	}
	avH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = avH
	avI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = avI
	avJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = avJ
	avK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = avK
	avL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = avL
	avM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = avM
	Fn1300(m, b+10544, b+1136, b+1120, b+1104)
	a = m.M
	V7 = m.ExcPending
	if V7 != 0 {
		goto a
	}
	aDg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1488)) = uint8(yQ)
	*(*float64)(unsafe.Add(a, uint32(d)+1480)) = aDg
	if uint32(base.I32_wrap_i64(yQ)) < 3 {
		goto bI
	}
	V8 = 0
	pa = *(*int32)(unsafe.Add(a, _consts[35]))
	if pa == V8 {
		goto bI
	}
	if uint32(c) < uint32(pa) {
		goto hO
	}
	V9 = *(*int32)(unsafe.Add(a, _consts[37]))
	pb = int32(uint32(c) >> 5)
	pc = V9 + pb&134217472 + pb&224
	avN = *(*int64)(unsafe.Add(a, uint32(pc)))
	avO = *(*int64)(unsafe.Add(a, uint32(pc)+16))
	if avN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avO^-1) == 0 {
		goto bI
	}
hO:
	Wa = *(*int32)(unsafe.Add(a, _consts[36]))
	Wb = 1
	*(*uint8)(unsafe.Add(a, uint32(Wa+int32(uint32(c)>>9)))) = uint8(Wb)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681135021128417280
	aDh = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDh
	yR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yR
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = yR
	avP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = avP
	Fn2110(m, b+13632, b+1088, 86240, 1089720)
	a = m.M
	Wc = m.ExcPending
	if Wc != 0 {
		goto a
	}
	avQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = avQ
	avR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = avR
	avS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = avS
	avT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = avT
	avU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = avU
	avV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = avV
	Fn1300(m, b+10544, b+1072, b+1056, b+1040)
	a = m.M
	Wd = m.ExcPending
	if Wd != 0 {
		goto a
	}
	aDi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1664)) = uint8(yS)
	*(*float64)(unsafe.Add(a, uint32(d)+1656)) = aDi
	if uint32(base.I32_wrap_i64(yS)) < 3 {
		goto bJ
	}
	We = 0
	pd = *(*int32)(unsafe.Add(a, _consts[35]))
	if pd == We {
		goto bJ
	}
	if uint32(c) < uint32(pd) {
		goto hP
	}
	Wf = *(*int32)(unsafe.Add(a, _consts[37]))
	pe = int32(uint32(c) >> 5)
	pf = Wf + pe&134217472 + pe&224
	avW = *(*int64)(unsafe.Add(a, uint32(pf)))
	avX = *(*int64)(unsafe.Add(a, uint32(pf)+16))
	if avW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(avX^-1) == 0 {
		goto bJ
	}
hP:
	Wg = *(*int32)(unsafe.Add(a, _consts[36]))
	Wh = 1
	*(*uint8)(unsafe.Add(a, uint32(Wg+int32(uint32(c)>>9)))) = uint8(Wh)
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681560532128366592
	aDj = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDj
	yT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yT
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = yT
	avY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = avY
	Fn2110(m, b+13632, b+1024, 86240, 1089720)
	a = m.M
	Wi = m.ExcPending
	if Wi != 0 {
		goto a
	}
	avZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = avZ
	av0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = av0
	av1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = av1
	av2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = av2
	av3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = av3
	av4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av4
	Fn1300(m, b+10544, b+1008, b+992, b+976)
	a = m.M
	Wj = m.ExcPending
	if Wj != 0 {
		goto a
	}
	aDk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1680)) = uint8(yU)
	*(*float64)(unsafe.Add(a, uint32(d)+1672)) = aDk
	if uint32(base.I32_wrap_i64(yU)) < 3 {
		goto bK
	}
	Wk = 0
	pg = *(*int32)(unsafe.Add(a, _consts[35]))
	if pg == Wk {
		goto bK
	}
	if uint32(c) < uint32(pg) {
		goto hQ
	}
	Wl = *(*int32)(unsafe.Add(a, _consts[37]))
	ph = int32(uint32(c) >> 5)
	pi = Wl + ph&134217472 + ph&224
	av5 = *(*int64)(unsafe.Add(a, uint32(pi)))
	av6 = *(*int64)(unsafe.Add(a, uint32(pi)+16))
	if av5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(av6^-1) == 0 {
		goto bK
	}
hQ:
	Wm = *(*int32)(unsafe.Add(a, _consts[36]))
	Wn = 1
	*(*uint8)(unsafe.Add(a, uint32(Wm+int32(uint32(c)>>9)))) = uint8(Wn)
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681563280907436032
	aDl = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDl
	yV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = yV
	av7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = av7
	Fn2110(m, b+13632, b+960, 86240, 1089720)
	a = m.M
	Wo = m.ExcPending
	if Wo != 0 {
		goto a
	}
	av8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av8
	av9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = av9
	awa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = awa
	awb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = awb
	awc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = awc
	awd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = awd
	Fn1300(m, b+10544, b+944, b+928, b+912)
	a = m.M
	Wp = m.ExcPending
	if Wp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681565479930691584
	aDm = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDm
	yW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yW
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = yW
	awe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = awe
	Fn2110(m, b+13632, b+896, 86240, 1089720)
	a = m.M
	Wq = m.ExcPending
	if Wq != 0 {
		goto a
	}
	awf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = awf
	awg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = awg
	awh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = awh
	awi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = awi
	awj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = awj
	awk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = awk
	Fn1300(m, b+10544, b+880, b+864, b+848)
	a = m.M
	Wr = m.ExcPending
	if Wr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681567678953947136
	aDn = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDn
	yX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = yX
	awl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = awl
	Fn2110(m, b+13632, b+832, 86240, 1089720)
	a = m.M
	Ws = m.ExcPending
	if Ws != 0 {
		goto a
	}
	awm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = awm
	awn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = awn
	awo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = awo
	awp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = awp
	awq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = awq
	awr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = awr
	Fn1300(m, b+10544, b+816, b+800, b+784)
	a = m.M
	Wt = m.ExcPending
	if Wt != 0 {
		goto a
	}
	aDo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1712)) = uint8(yY)
	*(*float64)(unsafe.Add(a, uint32(d)+1704)) = aDo
	if uint32(base.I32_wrap_i64(yY)) < 3 {
		goto bL
	}
	Wu = 0
	pj = *(*int32)(unsafe.Add(a, _consts[35]))
	if pj == Wu {
		goto bL
	}
	if uint32(c) < uint32(pj) {
		goto hR
	}
	Wv = *(*int32)(unsafe.Add(a, _consts[37]))
	pk = int32(uint32(c) >> 5)
	pl = Wv + pk&134217472 + pk&224
	aws = *(*int64)(unsafe.Add(a, uint32(pl)))
	awt = *(*int64)(unsafe.Add(a, uint32(pl)+16))
	if aws&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(awt^-1) == 0 {
		goto bL
	}
hR:
	Ww = *(*int32)(unsafe.Add(a, _consts[36]))
	Wx = 1
	*(*uint8)(unsafe.Add(a, uint32(Ww+int32(uint32(c)>>9)))) = uint8(Wx)
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4664506557025746944
	aDp = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDp
	yZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = yZ
	awu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = awu
	Fn2110(m, b+13632, b+768, 86240, 1089720)
	a = m.M
	Wy = m.ExcPending
	if Wy != 0 {
		goto a
	}
	awv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = awv
	aww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aww
	awx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = awx
	awy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = awy
	awz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = awz
	awA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = awA
	Fn1300(m, b+10544, b+752, b+736, b+720)
	a = m.M
	Wz = m.ExcPending
	if Wz != 0 {
		goto a
	}
	aDq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1728)) = uint8(y0)
	*(*float64)(unsafe.Add(a, uint32(d)+1720)) = aDq
	if uint32(base.I32_wrap_i64(y0)) < 3 {
		goto bM
	}
	WA = 0
	pm = *(*int32)(unsafe.Add(a, _consts[35]))
	if pm == WA {
		goto bM
	}
	if uint32(c) < uint32(pm) {
		goto hS
	}
	WB = *(*int32)(unsafe.Add(a, _consts[37]))
	pn = int32(uint32(c) >> 5)
	po = WB + pn&134217472 + pn&224
	awB = *(*int64)(unsafe.Add(a, uint32(po)))
	awC = *(*int64)(unsafe.Add(a, uint32(po)+16))
	if awB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(awC^-1) == 0 {
		goto bM
	}
hS:
	WC = *(*int32)(unsafe.Add(a, _consts[36]))
	WD = 1
	*(*uint8)(unsafe.Add(a, uint32(WC+int32(uint32(c)>>9)))) = uint8(WD)
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4681568778465574912
	aDr = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDr
	y1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = y1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y1
	awD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = awD
	Fn2110(m, b+13632, b+704, 86240, 1089720)
	a = m.M
	WE = m.ExcPending
	if WE != 0 {
		goto a
	}
	awE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = awE
	awF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = awF
	awG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = awG
	awH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = awH
	awI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = awI
	awJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = awJ
	Fn1300(m, b+10544, b+688, b+672, b+656)
	a = m.M
	WF = m.ExcPending
	if WF != 0 {
		goto a
	}
	aDs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1760)) = uint8(y2)
	*(*float64)(unsafe.Add(a, uint32(d)+1752)) = aDs
	if uint32(base.I32_wrap_i64(y2)) < 3 {
		goto bN
	}
	WG = 0
	pp = *(*int32)(unsafe.Add(a, _consts[35]))
	if pp == WG {
		goto bN
	}
	if uint32(c) < uint32(pp) {
		goto hT
	}
	WH = *(*int32)(unsafe.Add(a, _consts[37]))
	pq = int32(uint32(c) >> 5)
	pr = WH + pq&134217472 + pq&224
	awK = *(*int64)(unsafe.Add(a, uint32(pr)))
	awL = *(*int64)(unsafe.Add(a, uint32(pr)+16))
	if awK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(awL^-1) == 0 {
		goto bN
	}
hT:
	WI = *(*int32)(unsafe.Add(a, _consts[36]))
	WJ = 1
	*(*uint8)(unsafe.Add(a, uint32(WI+int32(uint32(c)>>9)))) = uint8(WJ)
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4674799085373358080
	aDt = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDt
	y3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = y3
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y3
	awM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = awM
	Fn2110(m, b+13632, b+640, 86240, 1089720)
	a = m.M
	WK = m.ExcPending
	if WK != 0 {
		goto a
	}
	awN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = awN
	awO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = awO
	awP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = awP
	awQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = awQ
	awR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = awR
	awS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = awS
	Fn1300(m, b+10544, b+624, b+608, b+592)
	a = m.M
	WL = m.ExcPending
	if WL != 0 {
		goto a
	}
	aDu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1776)) = uint8(y4)
	*(*float64)(unsafe.Add(a, uint32(d)+1768)) = aDu
	if uint32(base.I32_wrap_i64(y4)) < 3 {
		goto bO
	}
	WM = 0
	ps = *(*int32)(unsafe.Add(a, _consts[35]))
	if ps == WM {
		goto bO
	}
	if uint32(c) < uint32(ps) {
		goto hU
	}
	WN = *(*int32)(unsafe.Add(a, _consts[37]))
	pt = int32(uint32(c) >> 5)
	pu = WN + pt&134217472 + pt&224
	awT = *(*int64)(unsafe.Add(a, uint32(pu)))
	awU = *(*int64)(unsafe.Add(a, uint32(pu)+16))
	if awT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(awU^-1) == 0 {
		goto bO
	}
hU:
	WO = *(*int32)(unsafe.Add(a, _consts[36]))
	WP = 1
	*(*uint8)(unsafe.Add(a, uint32(WO+int32(uint32(c)>>9)))) = uint8(WP)
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 4664515353118769152
	aDv = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aDv
	y5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = y5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y5
	awV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = awV
	Fn2110(m, b+13632, b+576, 86240, 1089720)
	a = m.M
	WQ = m.ExcPending
	if WQ != 0 {
		goto a
	}
	awW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = awW
	awX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = awX
	awY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = awY
	awZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = awZ
	aw0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aw0
	aw1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw1
	Fn1300(m, b+10544, b+560, b+544, b+528)
	a = m.M
	WR = m.ExcPending
	if WR != 0 {
		goto a
	}
	aDw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1744)) = uint8(y6)
	*(*float64)(unsafe.Add(a, uint32(d)+1736)) = aDw
	if uint32(base.I32_wrap_i64(y6)) < 3 {
		goto bP
	}
	WS = 0
	pv = *(*int32)(unsafe.Add(a, _consts[35]))
	if pv == WS {
		goto bP
	}
	if uint32(c) < uint32(pv) {
		goto hV
	}
	WT = *(*int32)(unsafe.Add(a, _consts[37]))
	pw = int32(uint32(c) >> 5)
	px = WT + pw&134217472 + pw&224
	aw2 = *(*int64)(unsafe.Add(a, uint32(px)))
	aw3 = *(*int64)(unsafe.Add(a, uint32(px)+16))
	if aw2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aw3^-1) == 0 {
		goto bP
	}
hV:
	WU = *(*int32)(unsafe.Add(a, _consts[36]))
	WV = 1
	*(*uint8)(unsafe.Add(a, uint32(WU+int32(uint32(c)>>9)))) = uint8(WV)
bP:
	y7 = 4681569328221388800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = y7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = a8
	y8 = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = y8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	Fn695(m, b+13648, b+512, b+496)
	a = m.M
	WW = m.ExcPending
	if WW != 0 {
		goto a
	}
	aDx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1808)) = uint8(y9)
	*(*float64)(unsafe.Add(a, uint32(d)+1800)) = aDx
	if uint32(base.I32_wrap_i64(y9)) < 3 {
		goto bQ
	}
	WX = 0
	py = *(*int32)(unsafe.Add(a, _consts[35]))
	if py == WX {
		goto bQ
	}
	if uint32(c) < uint32(py) {
		goto hW
	}
	WY = *(*int32)(unsafe.Add(a, _consts[37]))
	pz = int32(uint32(c) >> 5)
	pA = WY + pz&134217472 + pz&224
	aw4 = *(*int64)(unsafe.Add(a, uint32(pA)))
	aw5 = *(*int64)(unsafe.Add(a, uint32(pA)+16))
	if aw4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aw5^-1) == 0 {
		goto bQ
	}
hW:
	WZ = *(*int32)(unsafe.Add(a, _consts[36]))
	W0 = 1
	*(*uint8)(unsafe.Add(a, uint32(WZ+int32(uint32(c)>>9)))) = uint8(W0)
bQ:
	za = 4681570427733016576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = za
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = a9
	zb = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = zb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = za
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = zb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	Fn695(m, b+13648, b+480, b+464)
	a = m.M
	W1 = m.ExcPending
	if W1 != 0 {
		goto a
	}
	aDy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1856)) = uint8(zc)
	*(*float64)(unsafe.Add(a, uint32(d)+1848)) = aDy
	if uint32(base.I32_wrap_i64(zc)) < 3 {
		goto bR
	}
	W2 = 0
	pB = *(*int32)(unsafe.Add(a, _consts[35]))
	if pB == W2 {
		goto bR
	}
	if uint32(c) < uint32(pB) {
		goto hX
	}
	W3 = *(*int32)(unsafe.Add(a, _consts[37]))
	pC = int32(uint32(c) >> 5)
	pD = W3 + pC&134217472 + pC&224
	aw6 = *(*int64)(unsafe.Add(a, uint32(pD)))
	aw7 = *(*int64)(unsafe.Add(a, uint32(pD)+16))
	if aw6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aw7^-1) == 0 {
		goto bR
	}
hX:
	W4 = *(*int32)(unsafe.Add(a, _consts[36]))
	W5 = 1
	*(*uint8)(unsafe.Add(a, uint32(W4+int32(uint32(c)>>9)))) = uint8(W5)
bR:
	W6 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2864)) = uint8(W6)
	*(*int64)(unsafe.Add(a, uint32(d)+2856)) = 4678898064721707008
	W7 = 0
	pE = *(*int32)(unsafe.Add(a, _consts[35]))
	if pE == W7 {
		goto c4
	}
	if uint32(c) < uint32(pE) {
		goto hY
	}
	W8 = *(*int32)(unsafe.Add(a, _consts[37]))
	pF = int32(uint32(c) >> 5)
	pG = W8 + pF&134217472 + pF&224
	aw8 = *(*int64)(unsafe.Add(a, uint32(pG)))
	aw9 = *(*int64)(unsafe.Add(a, uint32(pG)+16))
	if aw8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aw9^-1) == 0 {
		goto c4
	}
hY:
	W9 = *(*int32)(unsafe.Add(a, _consts[36]))
	Xa = 1
	*(*uint8)(unsafe.Add(a, uint32(W9+int32(uint32(c)>>9)))) = uint8(Xa)
c4:
	zd = 4681571527244644352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = zd
	ze = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = ze
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = zd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ze
	Fn840(m, b+13648, b+448)
	a = m.M
	Xb = m.ExcPending
	if Xb != 0 {
		goto a
	}
	aDz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1920)) = uint8(zf)
	*(*float64)(unsafe.Add(a, uint32(d)+1912)) = aDz
	if uint32(base.I32_wrap_i64(zf)) < 3 {
		goto bS
	}
	Xc = 0
	pH = *(*int32)(unsafe.Add(a, _consts[35]))
	if pH == Xc {
		goto bS
	}
	if uint32(c) < uint32(pH) {
		goto hZ
	}
	Xd = *(*int32)(unsafe.Add(a, _consts[37]))
	pI = int32(uint32(c) >> 5)
	pJ = Xd + pI&134217472 + pI&224
	axa = *(*int64)(unsafe.Add(a, uint32(pJ)))
	axb = *(*int64)(unsafe.Add(a, uint32(pJ)+16))
	if axa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axb^-1) == 0 {
		goto bS
	}
hZ:
	Xe = *(*int32)(unsafe.Add(a, _consts[36]))
	Xf = 1
	*(*uint8)(unsafe.Add(a, uint32(Xe+int32(uint32(c)>>9)))) = uint8(Xf)
bS:
	Xg = 2
	pK = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(pK<<1)+uint32(_consts[29]))))
	bI = pK * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
	Xh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[31])))
	if uint32(Xh) <= uint32(aw) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30]))) = aw + pL
	Xi = *(*int32)(unsafe.Add(a, _consts[32]))
	Xj = 7
	*(*uint8)(unsafe.Add(a, uint32(Xi+int32(uint32(aw)>>4)))) = uint8(Xj)
	ax = aw
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(ax)
	Xl = 0
	Xm = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = Xm + ax
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(Xg)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(Xl)
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 65536
	pM = ax + 16
	pN = 2147483647
	if uint32(pM) < uint32(pN) {
		goto h2
	}
	pO = pN
h3:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = pO
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ck
	axc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = axc
	aDA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3024)) = uint8(ck)
	*(*float64)(unsafe.Add(a, uint32(d)+3016)) = aDA
	if uint32(base.I32_wrap_i64(ck)) < 3 {
		goto bT
	}
	Xn = 0
	pP = *(*int32)(unsafe.Add(a, _consts[35]))
	if pP == Xn {
		goto bT
	}
	if uint32(c) < uint32(pP) {
		goto h4
	}
	Xo = *(*int32)(unsafe.Add(a, _consts[37]))
	pQ = int32(uint32(c) >> 5)
	pR = Xo + pQ&134217472 + pQ&224
	axd = *(*int64)(unsafe.Add(a, uint32(pR)))
	axe = *(*int64)(unsafe.Add(a, uint32(pR)+16))
	if axd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axe^-1) == 0 {
		goto bT
	}
h4:
	Xp = *(*int32)(unsafe.Add(a, _consts[36]))
	Xq = 1
	*(*uint8)(unsafe.Add(a, uint32(Xp+int32(uint32(c)>>9)))) = uint8(Xq)
bT:
	Xr = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2240)) = uint8(Xr)
	*(*int64)(unsafe.Add(a, uint32(d)+2232)) = 0
	Xs = 0
	pS = *(*int32)(unsafe.Add(a, _consts[35]))
	if pS == Xs {
		goto c5
	}
	if uint32(c) < uint32(pS) {
		goto h5
	}
	Xt = *(*int32)(unsafe.Add(a, _consts[37]))
	pT = int32(uint32(c) >> 5)
	pU = Xt + pT&134217472 + pT&224
	axf = *(*int64)(unsafe.Add(a, uint32(pU)))
	axg = *(*int64)(unsafe.Add(a, uint32(pU)+16))
	if axf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axg^-1) == 0 {
		goto c5
	}
h5:
	Xu = *(*int32)(unsafe.Add(a, _consts[36]))
	Xv = 1
	*(*uint8)(unsafe.Add(a, uint32(Xu+int32(uint32(c)>>9)))) = uint8(Xv)
c5:
	pV = 0
	pW = Fn1981(m, pV, 6)
	a = m.M
	Xw = *(*int32)(unsafe.Add(a, _consts[33]))
	pX = pW + Xw
	*(*int32)(unsafe.Add(a, uint32(pX)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(pX))) = e + 196
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(pW)
	pY = 0
	pZ = Fn1981(m, pY, 6)
	a = m.M
	Xx = *(*int32)(unsafe.Add(a, _consts[33]))
	p0 = pZ + Xx
	*(*int32)(unsafe.Add(a, uint32(p0)+4)) = pY
	*(*int32)(unsafe.Add(a, uint32(p0))) = e + 197
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	z0 = base.F64_convert_i32_u(pZ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z0
	p1 = 0
	p2 = Fn1981(m, p1, 6)
	a = m.M
	Xy = *(*int32)(unsafe.Add(a, _consts[33]))
	p3 = p2 + Xy
	*(*int32)(unsafe.Add(a, uint32(p3)+4)) = p1
	*(*int32)(unsafe.Add(a, uint32(p3))) = e + 198
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 6
	z1 = base.F64_convert_i32_u(p2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z1
	Xz = 3
	p4 = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4<<1)+uint32(_consts[29]))))
	bJ = p4 * 12
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[30])))
	XA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[31])))
	if uint32(XA) <= uint32(az) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[30]))) = az + p5
	XB = *(*int32)(unsafe.Add(a, _consts[32]))
	XC = 7
	*(*uint8)(unsafe.Add(a, uint32(XB+int32(uint32(az)>>4)))) = uint8(XC)
	aA = az
h7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(aA)
	XE = 0
	XF = *(*int32)(unsafe.Add(a, _consts[33]))
	aB = XF + aA
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(Xz)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(XE)
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = 65536
	p6 = aA + 16
	p7 = 2147483647
	if uint32(p6) < uint32(p7) {
		goto h8
	}
	p8 = p7
h9:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = p8
	axh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = axh
	axi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = axi
	z2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	x = g + base.I32_trunc_sat_f64_u(z2)
	aDB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = aDB
	axj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(axj)
	XG = 1542
	*(*uint16)(unsafe.Add(a, uint32(x)+17)) = uint16(XG)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = z0
	*(*float64)(unsafe.Add(a, uint32(x)+40)) = z1
	XH = 3
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(XH)
	p9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[939])))
	if p9 != 0 {
		goto ia
	}
	XI = 0
	XJ = m.G0
	s = XJ - 32
	m.G0 = s
	XK = *(*int32)(unsafe.Add(a, _consts[33]))
	O = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[940])))
	bK = Fn2071(m, O, O)
	a = m.M
	qa = O << 3
	if qa == XI {
		goto ib
	}
	bL = *(*int32)(unsafe.Add(a, _consts[33]))
	XL = *(*int32)(unsafe.Add(a, uint32(bL+bK)+4))
	base.MemoryCopy(m, bL+XL, bL+99568, qa)
ib:
	if O < 1 {
		goto ic
	}
	XM = 0
	XN = *(*int32)(unsafe.Add(a, _consts[33]))
	bM = 99568
	bN = XM
	bO = XN
id:
	zg = *(*int64)(unsafe.Add(a, uint32(bO+bM)))
	if zg&-8796093022208 != -1618481116086272 {
		qb = bO
		goto ie
	}
	XO = Fn2080(m, base.I32_wrap_i64(zg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(XO)
	zh = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = zh
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = zh
	axk = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = axk
	Fn2077(m, bK, bN, s)
	a = m.M
	XP = *(*int32)(unsafe.Add(a, _consts[33]))
	qb = XP
ie:
	qc = bN + 1
	if O != qc {
		bM = bM + 8
		bN = qc
		bO = qb
		goto id
	}
ic:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = base.F64_convert_i32_u(bK)
	zi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = zi
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = zi
	axl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = axl
	axm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = axm
	axn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = axn
	Fn1003(m, b+13648, b+432, 1056456, b+416)
	a = m.M
	XQ = m.ExcPending
	if XQ != 0 {
		goto a
	}
ig:
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3040)) = uint8(zj)
	*(*float64)(unsafe.Add(a, uint32(d)+3032)) = z2
	if uint32(base.I32_wrap_i64(zj)) < 3 {
		goto bU
	}
	XR = 0
	qd = *(*int32)(unsafe.Add(a, _consts[35]))
	if qd == XR {
		goto bU
	}
	if uint32(c) < uint32(qd) {
		goto ih
	}
	XS = *(*int32)(unsafe.Add(a, _consts[37]))
	qe = int32(uint32(c) >> 5)
	qf = XS + qe&134217472 + qe&224
	axo = *(*int64)(unsafe.Add(a, uint32(qf)))
	axp = *(*int64)(unsafe.Add(a, uint32(qf)+16))
	if axo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axp^-1) == 0 {
		goto bU
	}
ih:
	XT = *(*int32)(unsafe.Add(a, _consts[36]))
	XU = 1
	*(*uint8)(unsafe.Add(a, uint32(XT+int32(uint32(c)>>9)))) = uint8(XU)
bU:
	XV = 2
	qg = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(qg<<1)+uint32(_consts[29]))))
	bP = qg * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[30])))
	XW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31])))
	if uint32(XW) <= uint32(aC) {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[30]))) = aC + qh
	XX = *(*int32)(unsafe.Add(a, _consts[32]))
	XY = 7
	*(*uint8)(unsafe.Add(a, uint32(XX+int32(uint32(aC)>>4)))) = uint8(XY)
	aD = aC
ij:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(aD)
	X0 = 0
	X1 = *(*int32)(unsafe.Add(a, _consts[33]))
	aE = X1 + aD
	*(*uint16)(unsafe.Add(a, uint32(aE)+2)) = uint16(XV)
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(X0)
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = 65536
	qi = aD + 16
	qj = 2147483647
	if uint32(qi) < uint32(qj) {
		goto ik
	}
	qk = qj
il:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = qk
	axq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = axq
	axr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = axr
	aDC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ql = g + base.I32_trunc_sat_f64_u(aDC)
	X2 = 1
	*(*uint8)(unsafe.Add(a, uint32(ql)+16)) = uint8(X2)
	*(*int64)(unsafe.Add(a, uint32(ql)+24)) = 4607182418800017408
	aDD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aDD))+32)) = 0
	aDE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	qm = g + base.I32_trunc_sat_f64_u(aDE)
	X3 = 195
	*(*uint8)(unsafe.Add(a, uint32(qm)+17)) = uint8(X3)
	X4 = 2
	*(*uint16)(unsafe.Add(a, uint32(qm))) = uint16(X4)
	qn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[943])))
	if qn != 0 {
		goto im
	}
	X5 = 0
	X6 = m.G0
	t = X6 - 32
	m.G0 = t
	X7 = *(*int32)(unsafe.Add(a, _consts[33]))
	P = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[944])))
	bQ = Fn2071(m, P, P)
	a = m.M
	qo = P << 3
	if qo == X5 {
		goto in
	}
	bR = *(*int32)(unsafe.Add(a, _consts[33]))
	X8 = *(*int32)(unsafe.Add(a, uint32(bR+bQ)+4))
	base.MemoryCopy(m, bR+X8, bR+99624, qo)
in:
	if P < 1 {
		goto io
	}
	X9 = 0
	Ya = *(*int32)(unsafe.Add(a, _consts[33]))
	bS = 99624
	bT = X9
	bU = Ya
ip:
	zk = *(*int64)(unsafe.Add(a, uint32(bU+bS)))
	if zk&-8796093022208 != -1618481116086272 {
		qp = bU
		goto iq
	}
	Yb = Fn2080(m, base.I32_wrap_i64(zk))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(Yb)
	zl = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = zl
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = zl
	axs = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = axs
	Fn2077(m, bQ, bT, t)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, _consts[33]))
	qp = Yc
iq:
	qq = bT + 1
	if P != qq {
		bS = bS + 8
		bT = qq
		bU = qp
		goto ip
	}
io:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = base.F64_convert_i32_u(bQ)
	zm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = zm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = zm
	axt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = axt
	axu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = axu
	axv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = axv
	Fn1003(m, b+13648, b+400, 1056528, b+384)
	a = m.M
	Yd = m.ExcPending
	if Yd != 0 {
		goto a
	}
ir:
	aDG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2912)) = uint8(zn)
	*(*float64)(unsafe.Add(a, uint32(d)+2904)) = aDG
	if uint32(base.I32_wrap_i64(zn)) < 3 {
		goto bV
	}
	Ye = 0
	qr = *(*int32)(unsafe.Add(a, _consts[35]))
	if qr == Ye {
		goto bV
	}
	if uint32(c) < uint32(qr) {
		goto is
	}
	Yf = *(*int32)(unsafe.Add(a, _consts[37]))
	qs = int32(uint32(c) >> 5)
	qt = Yf + qs&134217472 + qs&224
	axw = *(*int64)(unsafe.Add(a, uint32(qt)))
	axx = *(*int64)(unsafe.Add(a, uint32(qt)+16))
	if axw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axx^-1) == 0 {
		goto bV
	}
is:
	Yg = *(*int32)(unsafe.Add(a, _consts[36]))
	Yh = 1
	*(*uint8)(unsafe.Add(a, uint32(Yg+int32(uint32(c)>>9)))) = uint8(Yh)
bV:
	zo = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = zo
	zp = 4678936547628679168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = zp
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = zp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zo
	bV = b + 368
	cl = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	if cl != 1 {
		goto it
	}
	z3 = *(*float64)(unsafe.Add(a, uint32(bV)))
	z4 = float64(0)
	aF = base.F64_gt(z3, z4) | base.F64_lt(z3, z4)
bW:
	if aF != 0 {
		cs = float64(63328)
		goto iu
	}
	Yl = 0
	qu = Fn1981(m, Yl, 6)
	a = m.M
	Ym = *(*int32)(unsafe.Add(a, _consts[33]))
	qv = qu + Ym
	*(*int32)(unsafe.Add(a, uint32(qv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(qv))) = e + 201
	cs = base.F64_convert_i32_u(qu)
iu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cs
	Yn = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2256)) = uint8(Yn)
	*(*float64)(unsafe.Add(a, uint32(d)+2248)) = cs
	Yo = 0
	qw = *(*int32)(unsafe.Add(a, _consts[35]))
	if qw == Yo {
		goto c6
	}
	if uint32(c) < uint32(qw) {
		goto iv
	}
	Yp = *(*int32)(unsafe.Add(a, _consts[37]))
	qx = int32(uint32(c) >> 5)
	qy = Yp + qx&134217472 + qx&224
	axy = *(*int64)(unsafe.Add(a, uint32(qy)))
	axz = *(*int64)(unsafe.Add(a, uint32(qy)+16))
	if axy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axz^-1) == 0 {
		goto c6
	}
iv:
	Yq = *(*int32)(unsafe.Add(a, _consts[36]))
	Yr = 1
	*(*uint8)(unsafe.Add(a, uint32(Yq+int32(uint32(c)>>9)))) = uint8(Yr)
c6:
	Ys = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2272)) = uint8(Ys)
	*(*int64)(unsafe.Add(a, uint32(d)+2264)) = 4678947542744956928
	Yt = 0
	qz = *(*int32)(unsafe.Add(a, _consts[35]))
	if qz == Yt {
		goto c7
	}
	if uint32(c) < uint32(qz) {
		goto iw
	}
	Yu = *(*int32)(unsafe.Add(a, _consts[37]))
	qA = int32(uint32(c) >> 5)
	qB = Yu + qA&134217472 + qA&224
	axA = *(*int64)(unsafe.Add(a, uint32(qB)))
	axB = *(*int64)(unsafe.Add(a, uint32(qB)+16))
	if axA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axB^-1) == 0 {
		goto c7
	}
iw:
	Yv = *(*int32)(unsafe.Add(a, _consts[36]))
	Yw = 1
	*(*uint8)(unsafe.Add(a, uint32(Yv+int32(uint32(c)>>9)))) = uint8(Yw)
c7:
	qC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2288)) = uint8(qC)
	*(*int64)(unsafe.Add(a, uint32(d)+2280)) = 4604418534313441775
	qD = int32(*(*uint8)(unsafe.Add(a, _consts[947])))
	qE = 72
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(qD<<(uint(qC)%32))+uint32(_consts[29]))))
	bW = qD * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30])))
	Yx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	if uint32(Yx) <= uint32(aG) {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30]))) = aG + qF
	Yy = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*uint8)(unsafe.Add(a, uint32(Yy+int32(uint32(aG)>>4)))) = uint8(qE)
	aH = aG
iy:
	aI = g + aH
	cm = 4646800021772042240
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = cm
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aH + 16
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = base.F64_convert_i32_u(aH)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = w
	zq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = zq
	zr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = zr
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = zq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = zr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	axC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = axC
	Fn240(m, b+13648, b+352, b+336, b+320, b+304)
	a = m.M
	YA = m.ExcPending
	if YA != 0 {
		goto a
	}
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zt
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = zt
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	Fn751(m, b+13648, b+288, b+272, b+256, b+240)
	a = m.M
	YB = m.ExcPending
	if YB != 0 {
		goto a
	}
	aDH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2336)) = uint8(zu)
	*(*float64)(unsafe.Add(a, uint32(d)+2328)) = aDH
	if uint32(base.I32_wrap_i64(zu)) < 3 {
		goto bX
	}
	YC = 0
	qG = *(*int32)(unsafe.Add(a, _consts[35]))
	if qG == YC {
		goto bX
	}
	if uint32(c) < uint32(qG) {
		goto iz
	}
	YD = *(*int32)(unsafe.Add(a, _consts[37]))
	qH = int32(uint32(c) >> 5)
	qI = YD + qH&134217472 + qH&224
	axD = *(*int64)(unsafe.Add(a, uint32(qI)))
	axE = *(*int64)(unsafe.Add(a, uint32(qI)+16))
	if axD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axE^-1) == 0 {
		goto bX
	}
iz:
	YE = *(*int32)(unsafe.Add(a, _consts[36]))
	YF = 1
	*(*uint8)(unsafe.Add(a, uint32(YE+int32(uint32(c)>>9)))) = uint8(YF)
bX:
	YG = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2320)) = uint8(YG)
	*(*int64)(unsafe.Add(a, uint32(d)+2312)) = 0
	YH = 0
	qJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if qJ == YH {
		goto c8
	}
	if uint32(c) < uint32(qJ) {
		goto iA
	}
	YI = *(*int32)(unsafe.Add(a, _consts[37]))
	qK = int32(uint32(c) >> 5)
	qL = YI + qK&134217472 + qK&224
	axF = *(*int64)(unsafe.Add(a, uint32(qL)))
	axG = *(*int64)(unsafe.Add(a, uint32(qL)+16))
	if axF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axG^-1) == 0 {
		goto c8
	}
iA:
	YJ = *(*int32)(unsafe.Add(a, _consts[36]))
	YK = 1
	*(*uint8)(unsafe.Add(a, uint32(YJ+int32(uint32(c)>>9)))) = uint8(YK)
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4678980528093790208
	zv = 4665131079630323712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = zv
	zw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = zw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = zv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = zw
	qM = b + 224
	qN = 7648
	qO = 8
	zx = *(*int64)(unsafe.Add(a, uint32(qM)+8))
	if zx&-129 == 67 {
		goto iB
	}
	Q = 0
g:
	if Q != 0 {
		ct = float64(63648)
		goto iC
	}
	qP = 0
	qQ = Fn1981(m, qP, 6)
	a = m.M
	YO = *(*int32)(unsafe.Add(a, _consts[33]))
	qR = qQ + YO
	*(*int32)(unsafe.Add(a, uint32(qR)+4)) = qP
	*(*int32)(unsafe.Add(a, uint32(qR))) = e + 207
	ct = base.F64_convert_i32_u(qQ)
iC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ct
	YP = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+2576)) = uint8(YP)
	*(*float64)(unsafe.Add(a, uint32(d)+2568)) = ct
	YQ = 0
	qS = *(*int32)(unsafe.Add(a, _consts[35]))
	if qS == YQ {
		goto c9
	}
	if uint32(c) < uint32(qS) {
		goto iD
	}
	YR = *(*int32)(unsafe.Add(a, _consts[37]))
	qT = int32(uint32(c) >> 5)
	qU = YR + qT&134217472 + qT&224
	axL = *(*int64)(unsafe.Add(a, uint32(qU)))
	axM = *(*int64)(unsafe.Add(a, uint32(qU)+16))
	if axL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axM^-1) == 0 {
		goto c9
	}
iD:
	YS = *(*int32)(unsafe.Add(a, _consts[36]))
	YT = 1
	*(*uint8)(unsafe.Add(a, uint32(YS+int32(uint32(c)>>9)))) = uint8(YT)
c9:
	YU = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2368)) = uint8(YU)
	*(*int64)(unsafe.Add(a, uint32(d)+2360)) = 0
	YV = 0
	qV = *(*int32)(unsafe.Add(a, _consts[35]))
	if qV == YV {
		goto da
	}
	if uint32(c) < uint32(qV) {
		goto iE
	}
	YW = *(*int32)(unsafe.Add(a, _consts[37]))
	qW = int32(uint32(c) >> 5)
	qX = YW + qW&134217472 + qW&224
	axN = *(*int64)(unsafe.Add(a, uint32(qX)))
	axO = *(*int64)(unsafe.Add(a, uint32(qX)+16))
	if axN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axO^-1) == 0 {
		goto da
	}
iE:
	YX = *(*int32)(unsafe.Add(a, _consts[36]))
	YY = 1
	*(*uint8)(unsafe.Add(a, uint32(YX+int32(uint32(c)>>9)))) = uint8(YY)
da:
	YZ = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2496)) = uint8(YZ)
	*(*int64)(unsafe.Add(a, uint32(d)+2488)) = 0
	Y0 = 0
	qY = *(*int32)(unsafe.Add(a, _consts[35]))
	if qY == Y0 {
		goto db
	}
	if uint32(c) < uint32(qY) {
		goto iF
	}
	Y1 = *(*int32)(unsafe.Add(a, _consts[37]))
	qZ = int32(uint32(c) >> 5)
	q0 = Y1 + qZ&134217472 + qZ&224
	axP = *(*int64)(unsafe.Add(a, uint32(q0)))
	axQ = *(*int64)(unsafe.Add(a, uint32(q0)+16))
	if axP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axQ^-1) == 0 {
		goto db
	}
iF:
	Y2 = *(*int32)(unsafe.Add(a, _consts[36]))
	Y3 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y2+int32(uint32(c)>>9)))) = uint8(Y3)
db:
	Y4 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2480)) = uint8(Y4)
	*(*int64)(unsafe.Add(a, uint32(d)+2472)) = 0
	Y5 = 0
	q1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if q1 == Y5 {
		goto dc
	}
	if uint32(c) < uint32(q1) {
		goto iG
	}
	Y6 = *(*int32)(unsafe.Add(a, _consts[37]))
	q2 = int32(uint32(c) >> 5)
	q3 = Y6 + q2&134217472 + q2&224
	axR = *(*int64)(unsafe.Add(a, uint32(q3)))
	axS = *(*int64)(unsafe.Add(a, uint32(q3)+16))
	if axR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axS^-1) == 0 {
		goto dc
	}
iG:
	Y7 = *(*int32)(unsafe.Add(a, _consts[36]))
	Y8 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y7+int32(uint32(c)>>9)))) = uint8(Y8)
dc:
	Y9 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2464)) = uint8(Y9)
	*(*int64)(unsafe.Add(a, uint32(d)+2456)) = 0
	Za = 0
	q4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if q4 == Za {
		goto dd
	}
	if uint32(c) < uint32(q4) {
		goto iH
	}
	Zb = *(*int32)(unsafe.Add(a, _consts[37]))
	q5 = int32(uint32(c) >> 5)
	q6 = Zb + q5&134217472 + q5&224
	axT = *(*int64)(unsafe.Add(a, uint32(q6)))
	axU = *(*int64)(unsafe.Add(a, uint32(q6)+16))
	if axT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axU^-1) == 0 {
		goto dd
	}
iH:
	Zc = *(*int32)(unsafe.Add(a, _consts[36]))
	Zd = 1
	*(*uint8)(unsafe.Add(a, uint32(Zc+int32(uint32(c)>>9)))) = uint8(Zd)
dd:
	Ze = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2416)) = uint8(Ze)
	*(*int64)(unsafe.Add(a, uint32(d)+2408)) = 0
	Zf = 0
	q7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if q7 == Zf {
		goto de
	}
	if uint32(c) < uint32(q7) {
		goto iI
	}
	Zg = *(*int32)(unsafe.Add(a, _consts[37]))
	q8 = int32(uint32(c) >> 5)
	q9 = Zg + q8&134217472 + q8&224
	axV = *(*int64)(unsafe.Add(a, uint32(q9)))
	axW = *(*int64)(unsafe.Add(a, uint32(q9)+16))
	if axV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axW^-1) == 0 {
		goto de
	}
iI:
	Zh = *(*int32)(unsafe.Add(a, _consts[36]))
	Zi = 1
	*(*uint8)(unsafe.Add(a, uint32(Zh+int32(uint32(c)>>9)))) = uint8(Zi)
de:
	Zj = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2400)) = uint8(Zj)
	*(*int64)(unsafe.Add(a, uint32(d)+2392)) = 0
	Zk = 0
	ra = *(*int32)(unsafe.Add(a, _consts[35]))
	if ra == Zk {
		goto df
	}
	if uint32(c) < uint32(ra) {
		goto iJ
	}
	Zl = *(*int32)(unsafe.Add(a, _consts[37]))
	rb = int32(uint32(c) >> 5)
	rc = Zl + rb&134217472 + rb&224
	axX = *(*int64)(unsafe.Add(a, uint32(rc)))
	axY = *(*int64)(unsafe.Add(a, uint32(rc)+16))
	if axX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(axY^-1) == 0 {
		goto df
	}
iJ:
	Zm = *(*int32)(unsafe.Add(a, _consts[36]))
	Zn = 1
	*(*uint8)(unsafe.Add(a, uint32(Zm+int32(uint32(c)>>9)))) = uint8(Zn)
df:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2704)) = uint8(aJ)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+2696)) = F
	rd = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2512)) = uint8(rd)
	*(*int64)(unsafe.Add(a, uint32(d)+2504)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+2432)) = uint8(rd)
	*(*int64)(unsafe.Add(a, uint32(d)+2424)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+2624)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(d)+2616)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+2608)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(d)+2600)) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(d)+2592)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(d)+2584)) = F
	Zo = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2448)) = uint8(Zo)
	*(*int64)(unsafe.Add(a, uint32(d)+2440)) = F
	Zp = 0
	re = *(*int32)(unsafe.Add(a, _consts[35]))
	if re == Zp {
		goto dg
	}
	if uint32(c) < uint32(re) {
		goto iK
	}
	Zq = *(*int32)(unsafe.Add(a, _consts[37]))
	rf = int32(uint32(c) >> 5)
	rg = Zq + rf&134217472 + rf&224
	axZ = *(*int64)(unsafe.Add(a, uint32(rg)))
	ax0 = *(*int64)(unsafe.Add(a, uint32(rg)+16))
	if axZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ax0^-1) == 0 {
		goto dg
	}
iK:
	Zr = *(*int32)(unsafe.Add(a, _consts[36]))
	Zs = 1
	*(*uint8)(unsafe.Add(a, uint32(Zr+int32(uint32(c)>>9)))) = uint8(Zs)
dg:
	Zt = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2528)) = uint8(Zt)
	*(*int64)(unsafe.Add(a, uint32(d)+2520)) = 0
	Zu = 0
	rh = *(*int32)(unsafe.Add(a, _consts[35]))
	if rh == Zu {
		goto dh
	}
	if uint32(c) < uint32(rh) {
		goto iL
	}
	Zv = *(*int32)(unsafe.Add(a, _consts[37]))
	ri = int32(uint32(c) >> 5)
	rj = Zv + ri&134217472 + ri&224
	ax1 = *(*int64)(unsafe.Add(a, uint32(rj)))
	ax2 = *(*int64)(unsafe.Add(a, uint32(rj)+16))
	if ax1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ax2^-1) == 0 {
		goto dh
	}
iL:
	Zw = *(*int32)(unsafe.Add(a, _consts[36]))
	Zx = 1
	*(*uint8)(unsafe.Add(a, uint32(Zw+int32(uint32(c)>>9)))) = uint8(Zx)
dh:
	Zy = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2384)) = uint8(Zy)
	*(*int64)(unsafe.Add(a, uint32(d)+2376)) = 0
	rk = 0
	rl = Fn1981(m, rk, 6)
	a = m.M
	Zz = *(*int32)(unsafe.Add(a, _consts[33]))
	rm = rl + Zz
	*(*int32)(unsafe.Add(a, uint32(rm)+4)) = rk
	*(*int32)(unsafe.Add(a, uint32(rm))) = e + 229
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(rl)
	ZA = 0
	rn = Fn1981(m, ZA, 6)
	a = m.M
	ZB = *(*int32)(unsafe.Add(a, _consts[33]))
	ro = rn + ZB
	*(*int32)(unsafe.Add(a, uint32(ro)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ro))) = e + 230
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	z5 = base.F64_convert_i32_u(rn)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z5
	ZC = 0
	rp = Fn1981(m, ZC, 6)
	a = m.M
	ZD = *(*int32)(unsafe.Add(a, _consts[33]))
	rq = rp + ZD
	*(*int32)(unsafe.Add(a, uint32(rq)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rq))) = e + 231
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 6
	z6 = base.F64_convert_i32_u(rp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z6
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2656)))
	z7 = *(*float64)(unsafe.Add(a, uint32(d)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = z7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.I64_extend_i32_u(rr) & 255
	ZE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2640)))
	aDJ = *(*float64)(unsafe.Add(a, uint32(d)+2632))
	ZF = 0
	rs = Fn1981(m, ZF, 6)
	a = m.M
	ZG = *(*int32)(unsafe.Add(a, _consts[33]))
	rt = rs + ZG
	*(*int32)(unsafe.Add(a, uint32(rt)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rt))) = e + 232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 6
	z8 = base.F64_convert_i32_u(rs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = z8
	ZH = 0
	ru = Fn1981(m, ZH, 6)
	a = m.M
	ZI = *(*int32)(unsafe.Add(a, _consts[33]))
	rv = ru + ZI
	*(*int32)(unsafe.Add(a, uint32(rv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rv))) = e + 233
	cu = *(*float64)(unsafe.Add(a, uint32(d)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cu
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2304)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.I64_extend_i32_u(b0) & 255
	ZJ = 0
	rw = Fn1981(m, ZJ, 6)
	a = m.M
	ZK = *(*int32)(unsafe.Add(a, _consts[33]))
	rx = rw + ZK
	*(*int32)(unsafe.Add(a, uint32(rx)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rx))) = e + 234
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2304)))
	ba = *(*float64)(unsafe.Add(a, uint32(d)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(aK) & 255
	ZL = 0
	ry = Fn1981(m, ZL, 6)
	a = m.M
	ZM = *(*int32)(unsafe.Add(a, _consts[33]))
	rz = ry + ZM
	*(*int32)(unsafe.Add(a, uint32(rz)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rz))) = e + 236
	ZN = 0
	rA = Fn1981(m, ZN, 6)
	a = m.M
	ZO = *(*int32)(unsafe.Add(a, _consts[33]))
	rB = rA + ZO
	*(*int32)(unsafe.Add(a, uint32(rB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rB))) = e + 237
	ZP = 0
	rC = Fn1981(m, ZP, 6)
	a = m.M
	ZQ = *(*int32)(unsafe.Add(a, _consts[33]))
	rD = rC + ZQ
	*(*int32)(unsafe.Add(a, uint32(rD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rD))) = e + 238
	ZR = 0
	rE = Fn1981(m, ZR, 6)
	a = m.M
	ZS = *(*int32)(unsafe.Add(a, _consts[33]))
	rF = rE + ZS
	*(*int32)(unsafe.Add(a, uint32(rF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rF))) = e + 239
	ZT = 0
	rG = Fn1981(m, ZT, 6)
	a = m.M
	ZU = *(*int32)(unsafe.Add(a, _consts[33]))
	rH = rG + ZU
	*(*int32)(unsafe.Add(a, uint32(rH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rH))) = e + 240
	ZV = 0
	rI = Fn1981(m, ZV, 6)
	a = m.M
	ZW = *(*int32)(unsafe.Add(a, _consts[33]))
	rJ = rI + ZW
	*(*int32)(unsafe.Add(a, uint32(rJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rJ))) = e + 223
	ZX = 0
	rK = Fn1981(m, ZX, 6)
	a = m.M
	ZY = *(*int32)(unsafe.Add(a, _consts[33]))
	rL = rK + ZY
	*(*int32)(unsafe.Add(a, uint32(rL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rL))) = e + 241
	ZZ = 0
	rM = Fn1981(m, ZZ, 6)
	a = m.M
	Z0 = *(*int32)(unsafe.Add(a, _consts[33]))
	rN = rM + Z0
	*(*int32)(unsafe.Add(a, uint32(rN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rN))) = e + 242
	Z1 = 0
	rO = Fn1981(m, Z1, 6)
	a = m.M
	Z2 = *(*int32)(unsafe.Add(a, _consts[33]))
	rP = rO + Z2
	*(*int32)(unsafe.Add(a, uint32(rP)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rP))) = e + 243
	Z3 = 0
	rQ = Fn1981(m, Z3, 6)
	a = m.M
	Z4 = *(*int32)(unsafe.Add(a, _consts[33]))
	rR = rQ + Z4
	*(*int32)(unsafe.Add(a, uint32(rR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(rR))) = e + 244
	Z5 = 24
	rS = int32(*(*uint8)(unsafe.Add(a, _consts[964])))
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(rS<<1)+uint32(_consts[29]))))
	b1 = rS * 12
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[30])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	if uint32(Z6) <= uint32(aL) {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[30]))) = aL + rT
	Z7 = *(*int32)(unsafe.Add(a, _consts[32]))
	Z8 = 7
	*(*uint8)(unsafe.Add(a, uint32(Z7+int32(uint32(aL)>>4)))) = uint8(Z8)
	aM = aL
iN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(aM)
	aaa = 0
	aab = *(*int32)(unsafe.Add(a, _consts[33]))
	aN = aab + aM
	*(*uint16)(unsafe.Add(a, uint32(aN)+2)) = uint16(Z5)
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(aaa)
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = 65536
	rU = aM + 16
	rV = 2147483647
	if uint32(rU) < uint32(rV) {
		goto iO
	}
	rW = rV
iP:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = rW
	aDK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	f = g + base.I32_trunc_sat_f64_u(aDK)
	aDL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aDL
	ax3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = z5
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ax3)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = z6
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = z7
	aO = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aO)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = aDJ
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(rr)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = z8
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ZE)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(ru)
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = cu
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(aO)
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = cu
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(b0)
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = base.F64_convert_i32_u(rw)
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(b0)
	*(*float64)(unsafe.Add(a, uint32(f)+112)) = ba
	aP = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+89)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = ba
	*(*uint8)(unsafe.Add(a, uint32(f)+90)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(f)+128)) = ba
	*(*uint8)(unsafe.Add(a, uint32(f)+91)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = base.F64_convert_i32_u(ry)
	*(*float64)(unsafe.Add(a, uint32(f)+144)) = base.F64_convert_i32_u(rA)
	*(*uint16)(unsafe.Add(a, uint32(f)+93)) = uint16(aO)
	*(*float64)(unsafe.Add(a, uint32(f)+168)) = base.F64_convert_i32_u(rE)
	*(*float64)(unsafe.Add(a, uint32(f)+152)) = base.F64_convert_i32_u(rC)
	*(*uint8)(unsafe.Add(a, uint32(f)+95)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(f)+176)) = base.F64_convert_i32_u(rG)
	z9 = base.F64_convert_i32_u(rI)
	*(*float64)(unsafe.Add(a, uint32(f)+184)) = z9
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(f)+192)) = z9
	*(*float64)(unsafe.Add(a, uint32(f)+200)) = base.F64_convert_i32_u(rK)
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(f)+208)) = base.F64_convert_i32_u(rM)
	*(*uint16)(unsafe.Add(a, uint32(f)+165)) = uint16(aO)
	*(*uint8)(unsafe.Add(a, uint32(f)+167)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(f)+216)) = base.F64_convert_i32_u(rO)
	*(*float64)(unsafe.Add(a, uint32(f)+224)) = base.F64_convert_i32_u(rQ)
	aac = 24
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aac)
	rX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[965])))
	if rX != 0 {
		goto iQ
	}
	aad = 0
	aae = m.G0
	u = aae - 32
	m.G0 = u
	aaf = *(*int32)(unsafe.Add(a, _consts[33]))
	R = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[966])))
	b2 = Fn2071(m, R, R)
	a = m.M
	rY = R << 3
	if rY == aad {
		goto iR
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[33]))
	aag = *(*int32)(unsafe.Add(a, uint32(b3+b2)+4))
	base.MemoryCopy(m, b3+aag, b3+100112, rY)
iR:
	if R < 1 {
		goto iS
	}
	aah = 0
	aai = *(*int32)(unsafe.Add(a, _consts[33]))
	b4 = 100112
	b5 = aah
	b6 = aai
iT:
	zy = *(*int64)(unsafe.Add(a, uint32(b6+b4)))
	if zy&-8796093022208 != -1618481116086272 {
		rZ = b6
		goto iU
	}
	aaj = Fn2080(m, base.I32_wrap_i64(zy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(aaj)
	zz = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = zz
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = zz
	ax4 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = ax4
	Fn2077(m, b2, b5, u)
	a = m.M
	aak = *(*int32)(unsafe.Add(a, _consts[33]))
	rZ = aak
iU:
	r0 = b5 + 1
	if R != r0 {
		b4 = b4 + 8
		b5 = r0
		b6 = rZ
		goto iT
	}
iS:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = base.F64_convert_i32_u(b2)
	zA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = zA
	ax5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax5
	ax6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax6
	ax7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax7
	Fn1003(m, b+13648, b+208, 1057104, b+192)
	a = m.M
	aal = m.ExcPending
	if aal != 0 {
		goto a
	}
	aDM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	Ab = aDM
iV:
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3280)) = uint8(zB)
	*(*float64)(unsafe.Add(a, uint32(d)+3272)) = Ab
	if uint32(base.I32_wrap_i64(zB)) < 3 {
		goto bY
	}
	aam = 0
	r1 = *(*int32)(unsafe.Add(a, _consts[35]))
	if r1 == aam {
		goto bY
	}
	if uint32(c) < uint32(r1) {
		goto iW
	}
	aan = *(*int32)(unsafe.Add(a, _consts[37]))
	r2 = int32(uint32(c) >> 5)
	r3 = aan + r2&134217472 + r2&224
	ax8 = *(*int64)(unsafe.Add(a, uint32(r3)))
	ax9 = *(*int64)(unsafe.Add(a, uint32(r3)+16))
	if ax8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ax9^-1) == 0 {
		goto bY
	}
iW:
	aao = *(*int32)(unsafe.Add(a, _consts[36]))
	aap = 1
	*(*uint8)(unsafe.Add(a, uint32(aao+int32(uint32(c)>>9)))) = uint8(aap)
bY:
	aaq = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2688)) = uint8(aaq)
	*(*int64)(unsafe.Add(a, uint32(d)+2680)) = 0
	aar = 0
	r4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if r4 == aar {
		goto di
	}
	if uint32(c) < uint32(r4) {
		goto iX
	}
	aas = *(*int32)(unsafe.Add(a, _consts[37]))
	r5 = int32(uint32(c) >> 5)
	r6 = aas + r5&134217472 + r5&224
	aya = *(*int64)(unsafe.Add(a, uint32(r6)))
	ayb = *(*int64)(unsafe.Add(a, uint32(r6)+16))
	if aya&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ayb^-1) == 0 {
		goto di
	}
iX:
	aat = *(*int32)(unsafe.Add(a, _consts[36]))
	aau = 1
	*(*uint8)(unsafe.Add(a, uint32(aat+int32(uint32(c)>>9)))) = uint8(aau)
di:
	aav = 0
	r7 = Fn1981(m, aav, 6)
	a = m.M
	aaw = *(*int32)(unsafe.Add(a, _consts[33]))
	r8 = r7 + aaw
	*(*int32)(unsafe.Add(a, uint32(r8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r8))) = e + 245
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(r7)
	aax = 0
	r9 = Fn1981(m, aax, 6)
	a = m.M
	aay = *(*int32)(unsafe.Add(a, _consts[33]))
	sa = r9 + aay
	*(*int32)(unsafe.Add(a, uint32(sa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(sa))) = e + 246
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	Ac = base.F64_convert_i32_u(r9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ac
	aaz = 2
	sb = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(sb<<1)+uint32(_consts[29]))))
	b7 = sb * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[30])))
	aaA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[31])))
	if uint32(aaA) <= uint32(aQ) {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[30]))) = aQ + sc
	aaB = *(*int32)(unsafe.Add(a, _consts[32]))
	aaC = 7
	*(*uint8)(unsafe.Add(a, uint32(aaB+int32(uint32(aQ)>>4)))) = uint8(aaC)
	aR = aQ
iZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(aR)
	aaE = 0
	aaF = *(*int32)(unsafe.Add(a, _consts[33]))
	aS = aaF + aR
	*(*uint16)(unsafe.Add(a, uint32(aS)+2)) = uint16(aaz)
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aaE)
	*(*int64)(unsafe.Add(a, uint32(aS)+4)) = 65536
	sd = aR + 16
	se = 2147483647
	if uint32(sd) < uint32(se) {
		goto i0
	}
	sf = se
i1:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = sf
	ayc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayc
	ayd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ayd
	Ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	B = g + base.I32_trunc_sat_f64_u(Ad)
	aDN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = aDN
	aye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(aye)
	aaG = 6
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(aaG)
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = Ac
	aaH = 2
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aaH)
	sg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[969])))
	if sg != 0 {
		goto i2
	}
	aaI = 0
	aaJ = m.G0
	v = aaJ - 32
	m.G0 = v
	aaK = *(*int32)(unsafe.Add(a, _consts[33]))
	S = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[970])))
	b8 = Fn2071(m, S, S)
	a = m.M
	sh = S << 3
	if sh == aaI {
		goto i3
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[33]))
	aaL = *(*int32)(unsafe.Add(a, uint32(b9+b8)+4))
	base.MemoryCopy(m, b9+aaL, b9+100344, sh)
i3:
	if S < 1 {
		goto i4
	}
	aaM = 0
	aaN = *(*int32)(unsafe.Add(a, _consts[33]))
	ca = 100344
	cb = aaM
	cc = aaN
i5:
	zC = *(*int64)(unsafe.Add(a, uint32(cc+ca)))
	if zC&-8796093022208 != -1618481116086272 {
		si = cc
		goto i6
	}
	aaO = Fn2080(m, base.I32_wrap_i64(zC))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(aaO)
	zD = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = zD
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = zD
	ayf = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = ayf
	Fn2077(m, b8, cb, v)
	a = m.M
	aaP = *(*int32)(unsafe.Add(a, _consts[33]))
	si = aaP
i6:
	sj = cb + 1
	if S != sj {
		ca = ca + 8
		cb = sj
		cc = si
		goto i5
	}
i4:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = base.F64_convert_i32_u(b8)
	zE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = zE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = zE
	ayg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ayg
	ayh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ayh
	ayi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ayi
	Fn1003(m, b+13648, b+176, 1057176, b+160)
	a = m.M
	aaQ = m.ExcPending
	if aaQ != 0 {
		goto a
	}
i7:
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(d)+3296)) = uint8(zF)
	*(*float64)(unsafe.Add(a, uint32(d)+3288)) = Ad
	if uint32(base.I32_wrap_i64(zF)) < 3 {
		goto bZ
	}
	aaR = 0
	sk = *(*int32)(unsafe.Add(a, _consts[35]))
	if sk == aaR {
		goto bZ
	}
	if uint32(c) < uint32(sk) {
		goto i8
	}
	aaS = *(*int32)(unsafe.Add(a, _consts[37]))
	sl = int32(uint32(c) >> 5)
	sm = aaS + sl&134217472 + sl&224
	ayj = *(*int64)(unsafe.Add(a, uint32(sm)))
	ayk = *(*int64)(unsafe.Add(a, uint32(sm)+16))
	if ayj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ayk^-1) == 0 {
		goto bZ
	}
i8:
	aaT = *(*int32)(unsafe.Add(a, _consts[36]))
	aaU = 1
	*(*uint8)(unsafe.Add(a, uint32(aaT+int32(uint32(c)>>9)))) = uint8(aaU)
bZ:
	aaV = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2832)) = uint8(aaV)
	zG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+2824)) = zG
	aaW = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+1792)) = uint8(aaW)
	*(*int64)(unsafe.Add(a, uint32(d)+1784)) = zG
	aaX = 0
	sn = *(*int32)(unsafe.Add(a, _consts[35]))
	if sn == aaX {
		goto dj
	}
	if uint32(c) < uint32(sn) {
		goto i9
	}
	aaY = *(*int32)(unsafe.Add(a, _consts[37]))
	so = int32(uint32(c) >> 5)
	sp = aaY + so&134217472 + so&224
	ayl = *(*int64)(unsafe.Add(a, uint32(sp)))
	aym = *(*int64)(unsafe.Add(a, uint32(sp)+16))
	if ayl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aym^-1) == 0 {
		goto dj
	}
i9:
	aaZ = *(*int32)(unsafe.Add(a, _consts[36]))
	aa0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aaZ+int32(uint32(c)>>9)))) = uint8(aa0)
dj:
	aa1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3456)) = uint8(aa1)
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(d)+3448)) = cn
	sq = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3472)) = uint8(sq)
	*(*int64)(unsafe.Add(a, uint32(d)+3464)) = cn
	*(*uint8)(unsafe.Add(a, uint32(d)+3440)) = uint8(sq)
	*(*int64)(unsafe.Add(a, uint32(d)+3432)) = cn
	Fn276(m, b+13648, c)
	a = m.M
	aa2 = m.ExcPending
	if aa2 != 0 {
		goto a
	}
	Fn276(m, b+13648, c)
	a = m.M
	aa3 = m.ExcPending
	if aa3 != 0 {
		goto a
	}
	ayn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ayn
	ayo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ayo
	aa4 = 0
	sr = Fn1981(m, aa4, 6)
	a = m.M
	aa5 = *(*int32)(unsafe.Add(a, _consts[33]))
	ss = sr + aa5
	*(*int32)(unsafe.Add(a, uint32(ss)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ss))) = e + 338
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(sr)
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if aa6 == 0 {
		goto ja
	}
	ayp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ayp
	ayq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ayq
	ayr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ayr
	ays = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ays
	Fn727(m, b+13648, b+144, 100360, b+128, 1239696, 1)
	a = m.M
	aa7 = m.ExcPending
	if aa7 != 0 {
		goto a
	}
	ayt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ayt
	ayu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayu
	ayv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ayv
	ayw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ayw
	aa8 = 0
	st = Fn1981(m, aa8, 6)
	a = m.M
	aa9 = *(*int32)(unsafe.Add(a, _consts[33]))
	su = st + aa9
	*(*int32)(unsafe.Add(a, uint32(su)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(su))) = e + 344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(st)
	aba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if aba == 0 {
		goto jb
	}
	ayx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ayx
	ayy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ayy
	ayz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ayz
	ayA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ayA
	Fn727(m, b+13648, b+112, 106616, b+96, 1241424, 1)
	a = m.M
	abb = m.ExcPending
	if abb != 0 {
		goto a
	}
	ayB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ayB
	ayC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayC
	ayD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ayD
	ayE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ayE
	abc = 0
	sv = Fn1981(m, abc, 6)
	a = m.M
	abd = *(*int32)(unsafe.Add(a, _consts[33]))
	sw = sv + abd
	*(*int32)(unsafe.Add(a, uint32(sw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(sw))) = e + 353
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(sv)
	abe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if abe == 0 {
		goto jc
	}
	ayF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ayF
	ayG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ayG
	ayH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ayH
	ayI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ayI
	Fn727(m, b+13648, b+80, 106728, b+64, 1243440, 1)
	a = m.M
	abf = m.ExcPending
	if abf != 0 {
		goto a
	}
	ayJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ayJ
	ayK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayK
	ayL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ayL
	ayM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ayM
	abg = 0
	sx = Fn1981(m, abg, 6)
	a = m.M
	abh = *(*int32)(unsafe.Add(a, _consts[33]))
	sy = sx + abh
	*(*int32)(unsafe.Add(a, uint32(sy)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(sy))) = e + 361
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(sx)
	abi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if abi == 0 {
		goto jd
	}
	ayN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ayN
	ayO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ayO
	ayP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ayP
	ayQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ayQ
	Fn727(m, b+13648, b+48, 106848, b+32, 1244160, 1)
	a = m.M
	abj = m.ExcPending
	if abj != 0 {
		goto a
	}
	ayR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ayR
	ayS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ayS
	abk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if abk == 0 {
		goto je
	}
	zH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = zH
	zI = 4679945899302977536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = zI
	ayT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ayU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = zI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = zH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ayU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ayT
	Fn727(m, b+13648, b+16, 75792, b, 1244232, 1)
	a = m.M
	abl = m.ExcPending
	if abl != 0 {
		goto a
	}
	zJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = zJ
	m.G0 = b + 13664
	return
e5:
	if ug == 0 {
		goto cY
	}
	aeY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = aeY
	aeZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = aeZ
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975])))
	if cg != 1 {
		goto jf
	}
	zW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[976])))
	zX = float64(0)
	ac = base.F64_gt(zW, zX) | base.F64_lt(zW, zX)
b0:
	if ac == 0 {
		goto cY
	}
	goto cX
jf:
	cq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[976])))
	if cg&-129 == 67 {
		IZ = 0
		I0 = *(*int32)(unsafe.Add(a, _consts[33]))
		I1 = *(*int32)(unsafe.Add(a, uint32(I0+base.I32_trunc_sat_f64_u(cq))))
		ac = base.B2i32(I1 != IZ)
		goto b0
	}
	if cg == 4 {
		ac = base.F64_ne(cq, float64(0))
		goto b0
	}
	ac = base.B2i32(base.I32_trunc_sat_f64_u(cq) != 0)
	goto b0
fe:
	I6 = Fn2003(m, ip, 7)
	a = m.M
	ae = I6
	goto ff
fg:
	is = iq
	goto fh
fl:
	Ju = Fn2003(m, iD, 7)
	a = m.M
	ah = Ju
	goto fm
fn:
	iG = iE
	goto fo
fq:
	JF = Fn2003(m, iL, 7)
	a = m.M
	ak = JF
	goto fr
fs:
	iO = iM
	goto ft
fG:
	Kz = Fn2003(m, jh, 7)
	a = m.M
	an = Kz
	goto fH
fI:
	jk = ji
	goto fJ
fK:
	azM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(azM))+6)) = uint16(jm)
	goto fP
fS:
	Lg = Fn2003(m, jL, 7)
	a = m.M
	aq = Lg
	goto fT
fU:
	jO = jM
	goto fV
fW:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(jP)
	goto f1
je:
	Fn2001(m, 42, 72808)
	a = m.M
	abr = m.ExcPending
	if abr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jd:
	Fn2001(m, 42, 72808)
	a = m.M
	abq = m.ExcPending
	if abq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	Fn2001(m, 42, 72808)
	a = m.M
	abp = m.ExcPending
	if abp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jb:
	Fn2001(m, 42, 72808)
	a = m.M
	abo = m.ExcPending
	if abo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	Fn2001(m, 42, 72808)
	a = m.M
	abn = m.ExcPending
	if abn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	Fn2001(m, 42, 72808)
	a = m.M
	abm = m.ExcPending
	if abm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	LA = Fn2003(m, jU, 72)
	a = m.M
	L = LA
	goto f4
hJ:
	VO = Fn2003(m, oX, 72)
	a = m.M
	N = VO
	goto hK
h0:
	Xk = Fn2003(m, pL, 7)
	a = m.M
	ax = Xk
	goto h1
h2:
	pO = pM
	goto h3
h6:
	XD = Fn2003(m, p5, 7)
	a = m.M
	aA = XD
	goto h7
h8:
	p8 = p6
	goto h9
ia:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(p9)
	goto ig
ii:
	XZ = Fn2003(m, qh, 7)
	a = m.M
	aD = XZ
	goto ij
ik:
	qk = qi
	goto il
im:
	aDF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aDF))+6)) = uint16(qn)
	goto ir
it:
	cr = *(*float64)(unsafe.Add(a, uint32(bV)))
	if cl&-129 == 67 {
		Yi = 0
		Yj = *(*int32)(unsafe.Add(a, _consts[33]))
		Yk = *(*int32)(unsafe.Add(a, uint32(Yj+base.I32_trunc_sat_f64_u(cr))))
		aF = base.B2i32(Yk != Yi)
		goto bW
	}
	if cl == 4 {
		aF = base.F64_ne(cr, float64(0))
		goto bW
	}
	aF = base.B2i32(base.I32_trunc_sat_f64_u(cr) != 0)
	goto bW
ix:
	Yz = Fn2003(m, qF, qE)
	a = m.M
	aH = Yz
	goto iy
iB:
	aDI = *(*float64)(unsafe.Add(a, uint32(qM)))
	bX = base.I32_trunc_sat_f64_u(aDI)
	if qN == bX {
		Q = 1
		goto g
	}
	YL = 0
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	bZ = bY + bX
	YM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if YM != qO {
		goto jg
	}
	if zx == 195 {
		goto jh
	}
	YN = Fn2091(m, qN, bX, qO)
	a = m.M
	Q = YN
	goto g
jg:
	Q = YL
	goto g
jh:
	axH = *(*int64)(unsafe.Add(a, uint32(bZ+4)))
	axI = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[220])))
	axJ = *(*int64)(unsafe.Add(a, uint32(bZ+4)))
	axK = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[220])))
	Q = base.B2i32(axH == axI) & base.B2i32(axJ == axK)
	goto g
iM:
	Z9 = Fn2003(m, rT, 7)
	a = m.M
	aM = Z9
	goto iN
iO:
	rW = rU
	goto iP
iQ:
	Aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(Aa))+6)) = uint16(rX)
	Ab = Aa
	goto iV
iY:
	aaD = Fn2003(m, sc, 7)
	a = m.M
	aR = aaD
	goto iZ
i0:
	sf = sd
	goto i1
i2:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(sg)
	goto i7
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var io, b, ip, iq, e, d, aT, ir, is, it, S, iu, iv, iw, T, ix int32
	var iy, iz, iA, iB, U, iC, iD, iE, V, c6, c7, aU, iF, aV, aW, iG int32
	var iH, iI, iJ, iK, iL, A, c8, c9, da, aX, iM, aY, aZ, iN, iO, iP int32
	var iQ, iR, iS, B, db, dc, dd, a0, iT, a1, a2, iU, iV, iW, iX, iY int32
	var iZ, C, i0, i1, i2, a3, i3, i4, i5, W, i6, i7, i8, a4, i9, ja int32
	var jb, X, a5, jc, jd, a6, je, jf, jg, Y, jh, ji, jj, a7, jk, jl int32
	var jm, Z, jn, a8, jo, jp, jq, aa, jr, js, jt, ju, a9, jv, jw, jx int32
	var ab, jy, jz, jA, jB, ba, jC, jD, jE, ac, jF, jG, de, df, bb, ad int32
	var jH, jI, jJ, jK, ae, jL, jM, af, dg, dh, di, jN, jO, jP, jQ, bc int32
	var jR, jS, jT, ag, jU, jV, jW, dj, dk, dl, bd, jX, be, bf, jY, jZ int32
	var j0, j1, j2, j3, D, j4, j5, j6, j7, j8, j9, ka, dm, kb, dn, kc int32
	var kd, ke, kf, kg, bg, kh, ki, kj, ah, kk, E, kl, km, kn, ko, kp int32
	var kq, kr, t, ks, g, kt, do, bh, ku, dp, kv, kw, kx, ky, kz, kA int32
	var u, kB, h, kC, dq, bi, kD, dr, ds, bj, ai, kE, kF, kG, kH, F int32
	var kI, dt, aj, du, kJ, dv, dw, bk, ak, kK, kL, kM, kN, al, kO, kP int32
	var am, dx, dy, dz, i, kQ, kR, dA, kS, kT, j, kU, G, bl, dB, bm int32
	var kV, kW, kX, bn, bo, bp, kY, kZ, dC, dD, k0, k1, k2, dE, dF, dG int32
	var bq, k3, br, bs, k4, k5, k6, k7, k8, k9, H, la, lb, lc, ld, dH int32
	var dI, bt, an, le, lf, lg, lh, I, li, dJ, ao, dK, lj, dL, dM, bu int32
	var ap, lk, ll, lm, ln, aq, lo, lp, ar, dN, dO, dP, k, lq, lr, dQ int32
	var ls, lt, l, lu, J, bv, dR, bw, lv, lw, lx, bx, by, bz, ly, lz int32
	var dS, dT, lA, lB, lC, lD, bA, lE, lF, lG, as, lH, lI, lJ, dU, dV int32
	var bB, at, lK, lL, lM, lN, v, dW, lO, au, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, l7, bC, l8, l9, ma, av, mb, mc, md, me, bD int32
	var mf, mg, mh, aw, mi, mj, mk, dX, dY, dZ, bE, ml, bF, bG, mm, mn int32
	var mo, mp, mq, mr, K, ms, mt, mu, mv, mw, mx, my, d0, mz, d1, mA int32
	var mB, mC, mD, mE, bH, mF, mG, mH, ax, mI, L, mJ, mK, mL, mM, mN int32
	var mO, mP, w, mQ, n, mR, d2, bI, mS, d3, mT, mU, mV, mW, mX, mY int32
	var x, mZ, o, m0, d4, bJ, m1, d5, d6, bK, ay, m2, m3, m4, m5, N int32
	var m6, d7, az, d8, bL, m7, m8, m9, aA, na, d9, ea, bM, aB, nb, nc int32
	var nd, ne, aC, nf, ng, aD, eb, ec, ed, p, nh, ni, ee, nj, nk, q int32
	var nl, O, bN, ef, bO, nm, nn, no, bP, bQ, bR, np, nq, eg, eh, nr int32
	var ns, nt, ei, ej, ek, bS, nu, bT, bU, nv, nw, nx, ny, nz, nA, P int32
	var nB, nC, nD, nE, nF, nG, nH, el, em, bV, aE, nI, nJ, nK, nL, Q int32
	var nM, en, aF, eo, nN, nO, nP, nQ, nR, nS, ep, eq, bW, aG, nT, nU int32
	var nV, nW, aH, nX, nY, aI, er, es, et, r, nZ, n0, eu, n1, n2, s int32
	var n3, R, bX, ev, bY, n4, n5, n6, bZ, b0, b1, n7, n8, ew, ex, n9 int32
	var oa, ob, oc, b2, od, oe, of, aJ, og, oh, oi, ey, ez, b3, aK, oj int32
	var ok, ol, om, y, eA, on, aL, oo, op, oq, or, os, ot, ou int32
	var c, ov, ow, b4, ox, z, oy, oz, oA, b5, oB, oC, oD, oE, oF, oG int64
	var eB, eC, eD, oH, oI, b6, eE, oJ, oK, b7, oL, oM, eF, oN, oO, eG int64
	var oP, oQ, eH, oR, oS, b8, b9, eI, eJ, oT, oU, oV, oW, ca, oX, eK int64
	var oY, oZ, cb, o0, o1, eL, eM, o2, o3, eN, eO, o4, o5, eP, eQ, eR int64
	var o6, o7, cc, eS, o8, o9, eT, pa, pb, eU, pc, pd, eV, cd, pe, pf int64
	var pg, ce, ph, pi, cf, cg, eW, eX, pj, pk, pl, pm, ch, pn, po, pp int64
	var ci, pq, pr, eY, ps, pt, cj, pu, pv, eZ, pw, px, ck, cl, e0, e1 int64
	var py, pz, pA, pB, cm, pC, pD, pE, cn, pF, pG, e2, e3, pH, pI, e4 int64
	var e5, co, cp, pJ, pK, pL, pM, cq, pN, pO, pP, cr, pQ, pR, e6, e7 int64
	var e8, pS, pT, e9, fa, pU, pV, pW, pX, fb, pY, pZ, p0, p1, p2, p3 int64
	var p4, aM, fc, p5, p6, cs, p7, p8, fd, p9, fe, qa, qb, qc, qd, qe int64
	var qf, ff, qg, qh, qi, qj, qk, ql, fg, qm, qn, fh, fi, qo, qp, fj int64
	var qq, fk, qr, qs, fl, qt, qu, qv, qw, qx, qy, fm, qz, qA, qB, qC int64
	var qD, qE, qF, fn, fo, fp, fq, fr, qG, qH, qI, qJ, qK, aN, fs, qL int64
	var qM, ct, ft, fu, qN, qO, fv, qP, fw, fx, qQ, qR, qS, qT, fy, fz int64
	var qU, qV, qW, qX, qY, qZ, fA, fB, q0, q1, q2, q3, fC, fD, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, rs, rt, fE, fF, ru, rv, cu, rw, rx, ry int64
	var rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, fG, fH, rJ, rK, rL, rM int64
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, fI, fJ, se, fK, sf int64
	var sg, sh, si, aO, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, fL int64
	var su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ int64
	var sK, sL, sM, sN, sO, fM, fN, sP, fO, sQ, sR, sS, sT, sU, aP, sV int64
	var sW, sX, sY, fP, fQ, sZ, s0, s1, s2, fR, fS, s3, s4, fT, s5, s6 int64
	var cv, s7, s8, fU, s9, ta, tb, fV, tc, td, te, tf, fW, fX, tg, th int64
	var fY, fZ, cw, ti, tj, tk, tl, tm, tn, to, f0, f1, f2, f3, tp, tq int64
	var tr, ts, tt, tu, f4, f5, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE int64
	var tF, tG, tH, tI, tJ, tK, cx, cy, f6, f7, tL, tM, tN, tO, cz, tP int64
	var tQ, tR, cA, tS, tT, f8, tU, tV, f9, ga, gb, tW, tX, tY, tZ, t0 int64
	var aQ, gc, t1, t2, cB, t3, t4, gd, t5, ge, t6, t7, t8, t9, ua, ub int64
	var uc, gf, ud, ue, uf, ug, uh, ui, gg, gh, uj, uk, ul, um, gi, un int64
	var uo, gj, up, gk, uq, ur, gl, us, ut, uu, uv, uw, ux, gm, uy, uz int64
	var uA, uB, uC, uD, uE, gn, gp, gq, gr, gs, uF, uG, uH, uI, uJ, cC int64
	var uK, uL, uM, cD, gt, uN, uO, gu, gv, uP, uQ, gw, gx, uR, uS, gy int64
	var uT, uU, gz, uV, uW, gA, gB, gC, uX, uY, uZ, u0, u1, u2, u3, u4 int64
	var u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk int64
	var vl, vm, gD, gE, vn, vo, cE, vp, vq, vr, vs, vt, vu, vv, vw, vx int64
	var vy, vz, vA, vB, gF, gG, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL int64
	var vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1 int64
	var v2, gH, v3, v4, cF, gI, v5, v6, v7, v8, v9, wa, wb, wc, gJ, gK int64
	var wd, gL, we, wf, wg, wh, aR, wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	var wr, ws, gM, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF int64
	var wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV int64
	var wW, gN, gO, gP, gQ, wX, wY, wZ, w0, w1, w2, gR, gS, w3, w4, w5 int64
	var w6, w7, w8, w9, xa, xb, xc, xd, gT, gU, xe, gV, xf, xg, xh, xi int64
	var xj, aS, xk, xl, xm, xn, gW, gX, xo, xp, xq, xr, gY, gZ, xs, xt int64
	var g0, xu, xv, cG, xw, xx, g1, xy, xz, xA, g2, xB, xC, xD, xE, g3 int64
	var g4, xF, xG, g5, g6, cH, xH, xI, xJ, xK, xL, xM, xN, g7, xO, cI int64
	var cJ, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, g8 int64
	var f, cK, cL, g9, ha, cM, xZ, cN, hb, hc, hd, he, cO, hf, hg, hh float64
	var hi, cP, hj, hk, hl, hm, cQ, x0, x1, x2, hn, ho, hp, hq, hr, hs float64
	var cR, ht, hu, hv, hw, cS, x3, hx, hy, hz, hA, cT, hB, hC, hD, hE float64
	var cU, hF, hG, cV, hH, hI, hJ, hK, cW, hL, hM, hN, hO, cX, x4, hP float64
	var hQ, hR, hS, cY, x5, x6, x7, x8, x9, ya, yb, yc, hT, hU, hV, hW float64
	var cZ, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, hX, hY, hZ float64
	var h0, c0, yp, h1, yq, yr, h2, h3, h4, h5, c1, ys, h6, h7, h8, h9 float64
	var c2, yt, yu, yv, yw, yx, yy, yz, yA, ia, ib, ic, id, c3, yB, yC float64
	var yD, yE, ie, ig, ih, ii, c4, yF, yG, yH, yI, yJ, yK, yL, yM, ij float64
	var ik, il, im, c5, yN, in, yO float64
	io = m.G0
	b = io - 7152
	m.G0 = b
	if 33030144 <= uint32(b+5088) {
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(ip-(b+5088)) < 131073 {
		goto U
	}
	Fn474(m, b+5088)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
U:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = c
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = 37
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	d = e + l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	cK = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = base.I64_extend_i32_u(aT) & 255
	if 1 < uint32((aT+-1)&255) {
		goto aD
	}
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto V
	}
	cN = cL
	z = 7
W:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = z
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = oy
	if 1 < uint64(z+-1) {
		goto aE
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	hc = float64(0)
	if base.F64_gt(hb, hc)|base.F64_lt(hb, hc) == 1 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	yO = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = yO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g7
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xO
	Fn2110(m, b+7136, b+80, 76216, 1131192)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = cI
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	xR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = xW
	Fn1939(m, b+7136, b+64, b+48, b+32, b+16, b)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
c:
	ou = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ou == 0 {
		goto aF
	}
	xX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xY
b:
	m.G0 = b + 7152
	return
a:
	return
Z:
	cN = float64(0)
	z = 7
	goto W
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = f
	ox = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	xZ = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	cN = xZ
	z = ox
	goto W
aD:
	if aT&255 == 0 {
		goto Z
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = ow
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908])))
	if b4 != 1 {
		goto aG
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[907])))
	ha = float64(0)
	S = base.F64_gt(g9, ha) | base.F64_lt(g9, ha)
n:
	if S == 0 {
		goto Z
	}
	goto V
aG:
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[907])))
	if b4&-129 == 67 {
		ir = 0
		is = *(*int32)(unsafe.Add(a, _consts[33]))
		it = *(*int32)(unsafe.Add(a, uint32(is+base.I32_trunc_sat_f64_u(cM))))
		S = base.B2i32(it != ir)
		goto n
	}
	if b4 == 4 {
		S = base.F64_ne(cM, float64(0))
		goto n
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(cM) != 0)
	goto n
X:
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = oC
	Fn2110(m, b+5056, b+4160, 85840, 1127304)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = oG
	Fn2110(m, b+7136, b+4144, 85864, 1127376)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = eB
	eD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(eD+-1) {
		goto aH
	}
	hf = *(*float64)(unsafe.Add(a, uint32(l5)))
	hg = float64(0)
	if base.F64_gt(hf, hg)|base.F64_lt(hf, hg) == 1 {
		goto aa
	}
	goto c
aE:
	if z == 0 {
		goto Y
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = oA
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910])))
	if b5 != 1 {
		goto aI
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[909])))
	he = float64(0)
	T = base.F64_gt(hd, he) | base.F64_lt(hd, he)
o:
	if T == 0 {
		goto Y
	}
	goto X
aI:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[909])))
	if b5&-129 == 67 {
		iu = 0
		iv = *(*int32)(unsafe.Add(a, _consts[33]))
		iw = *(*int32)(unsafe.Add(a, uint32(iv+base.I32_trunc_sat_f64_u(cO))))
		T = base.B2i32(iw != iu)
		goto o
	}
	if b5 == 4 {
		T = base.F64_ne(cO, float64(0))
		goto o
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(cO) != 0)
	goto o
aa:
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(eE+-1) {
		goto aJ
	}
	hj = *(*float64)(unsafe.Add(a, uint32(l4)))
	hk = float64(0)
	if base.F64_gt(hj, hk)|base.F64_lt(hj, hk) == 1 {
		goto ab
	}
	goto c
aH:
	if eD == 0 {
		goto c
	}
	oH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = oI
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916])))
	if b6 != 1 {
		goto aK
	}
	hh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[915])))
	hi = float64(0)
	U = base.F64_gt(hh, hi) | base.F64_lt(hh, hi)
p:
	if U == 0 {
		goto c
	}
	goto aa
aK:
	cP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[915])))
	if b6&-129 == 67 {
		iz = 0
		iA = *(*int32)(unsafe.Add(a, _consts[33]))
		iB = *(*int32)(unsafe.Add(a, uint32(iA+base.I32_trunc_sat_f64_u(cP))))
		U = base.B2i32(iB != iz)
		goto p
	}
	if b6 == 4 {
		U = base.F64_ne(cP, float64(0))
		goto p
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(cP) != 0)
	goto p
ab:
	oL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = oM
	c6 = 90984
	c7 = 5
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
	if eF&-129 == 67 {
		goto aL
	}
	A = 0
g:
	if A != 0 {
		goto aM
	}
	oN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = oO
	c8 = b + 2576
	c9 = 76880
	da = 5
	eG = *(*int64)(unsafe.Add(a, uint32(c8)+8))
	if eG&-129 == 67 {
		goto aN
	}
	B = 0
h:
	if B != 0 {
		goto aO
	}
	oP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oQ
	db = b + 2032
	dc = 76952
	dd = 6
	eH = *(*int64)(unsafe.Add(a, uint32(db)+8))
	if eH&-129 == 67 {
		goto aP
	}
	C = 0
i:
	if C == 0 {
		goto aQ
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oS
	Fn2110(m, b+7136, b+2016, 91176, 1129464)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b8
	Fn2110(m, b+4736, b+2000, 72264, 1256184)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eI
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = oW
	Fn1300(m, b+7136, b+1984, b+1968, b+1952)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = ca
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = oX
	if 1 < uint64(ca+-1) {
		goto aR
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	ho = float64(0)
	if base.F64_gt(hn, ho)|base.F64_lt(hn, ho) == 1 {
		goto ac
	}
ad:
	el = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el<<1)+uint32(_consts[29]))))
	bV = el * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	nI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[31])))
	if uint32(nI) <= uint32(aE) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30]))) = aE + em
	nJ = *(*int32)(unsafe.Add(a, _consts[32]))
	nK = 72
	*(*uint8)(unsafe.Add(a, uint32(nJ+int32(uint32(aE)>>4)))) = uint8(nK)
	Q = aE
aT:
	nM = 0
	en = *(*int32)(unsafe.Add(a, _consts[33]))
	aF = en + Q
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = nM
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 4
	eo = Q + 16
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	base.MemoryFill(m, en+eo, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = base.F64_convert_i32_u(Q)
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = wW
	Fn2110(m, b+7136, b+1920, 91080, 1129536)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gN
	Fn2110(m, b+7136, b+1904, 88456, 1129608)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gP
	wX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	wY = *(*int64)(unsafe.Add(a, uint32(l4)))
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = wX
	Fn1305(m, b+7136, b+1888, b+1872, b+1856)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = w2
	Fn2110(m, b+7136, b+1840, 88472, 1129680)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gR
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = w4
	Fn1320(m, b+7136, b+1824, b+1808)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f
	w5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = w5
	yJ = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = yJ
	w6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = w9
	nS = 3
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(ep<<1)+uint32(_consts[29]))))
	bW = ep * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30])))
	nT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	if uint32(nT) <= uint32(aG) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[30]))) = aG + eq
	nU = *(*int32)(unsafe.Add(a, _consts[32]))
	nV = 7
	*(*uint8)(unsafe.Add(a, uint32(nU+int32(uint32(aG)>>4)))) = uint8(nV)
	aH = aG
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = base.F64_convert_i32_u(aH)
	nX = 0
	nY = *(*int32)(unsafe.Add(a, _consts[33]))
	aI = nY + aH
	*(*uint16)(unsafe.Add(a, uint32(aI)+2)) = uint16(nS)
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(nX)
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = 65536
	er = aH + 16
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto aW
	}
	et = es
aX:
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = et
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = xb
	yK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	r = e + base.I32_trunc_sat_f64_u(yK)
	nZ = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(nZ)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4680034959744827392
	yL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = yL
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(xc)
	yM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = yM
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(xd)
	n0 = 3
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(n0)
	eu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[977])))
	if eu != 0 {
		goto aY
	}
	n1 = 0
	n2 = m.G0
	s = n2 - 32
	m.G0 = s
	n3 = *(*int32)(unsafe.Add(a, _consts[33]))
	R = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[978])))
	bX = Fn2071(m, R, R)
	a = m.M
	ev = R << 3
	if ev == n1 {
		goto aZ
	}
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	n4 = *(*int32)(unsafe.Add(a, uint32(bY+bX)+4))
	base.MemoryCopy(m, bY+n4, bY+91216, ev)
aZ:
	if R < 1 {
		goto a0
	}
	n5 = 0
	n6 = *(*int32)(unsafe.Add(a, _consts[33]))
	bZ = 91216
	b0 = n5
	b1 = n6
a1:
	gT = *(*int64)(unsafe.Add(a, uint32(b1+bZ)))
	if gT&-8796093022208 != -1618481116086272 {
		ew = b1
		goto a2
	}
	n7 = Fn2080(m, base.I32_wrap_i64(gT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(n7)
	gU = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gU
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gU
	xe = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = xe
	Fn2077(m, bX, b0, s)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, _consts[33]))
	ew = n8
a2:
	ex = b0 + 1
	if R != ex {
		bZ = bZ + 8
		b0 = ex
		b1 = ew
		goto a1
	}
a0:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = base.F64_convert_i32_u(bX)
	gV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gV
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = xh
	Fn1003(m, b+7136, b+1792, 1055664, b+1776)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
a3:
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = xj
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = aS
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = xl
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aS
	xm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = xn
	Fn1307(m, b+7136, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = gX
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gW
	Fn244(m, b+7136, l1, b+1696, b+1680)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = xr
	Fn2110(m, b+7136, b+1664, 91176, 1129752)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = gY
	xs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = xt
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(g0+-1) {
		goto a4
	}
	ij = *(*float64)(unsafe.Add(a, uint32(l6)))
	ik = float64(0)
	if base.F64_gt(ij, ik)|base.F64_lt(ij, ik) == 1 {
		goto ae
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = f
	xC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	yN = *(*float64)(unsafe.Add(a, uint32(d)+936))
	in = yN
	cH = xC
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = in
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	xK = *(*int64)(unsafe.Add(a, uint32(l4)))
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = xL
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = xK
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = xJ
	Fn1303(m, b+7136, b+1536, b+1520, b+1504)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
d:
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xN
	Fn299(m, b+7136, l1, b+96)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto c
aJ:
	if eE == 0 {
		goto c
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = oK
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918])))
	if b7 != 1 {
		goto a6
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[917])))
	hm = float64(0)
	V = base.F64_gt(hl, hm) | base.F64_lt(hl, hm)
r:
	if V == 0 {
		goto c
	}
	goto ab
a6:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[917])))
	if b7&-129 == 67 {
		iC = 0
		iD = *(*int32)(unsafe.Add(a, _consts[33]))
		iE = *(*int32)(unsafe.Add(a, uint32(iD+base.I32_trunc_sat_f64_u(cQ))))
		V = base.B2i32(iE != iC)
		goto r
	}
	if b7 == 4 {
		V = base.F64_ne(cQ, float64(0))
		goto r
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(cQ) != 0)
	goto r
s:
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = tK
	Fn2110(m, b+7136, b+3888, 91008, 1127664)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cx
	Fn2110(m, b+4912, b+3872, 72264, 1256040)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = f6
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = tO
	Fn1300(m, b+7136, b+3856, b+3840, b+3824)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = cz
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = tP
	if 1 < uint64(cz+-1) {
		goto a7
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	h3 = float64(0)
	if base.F64_gt(h2, h3)|base.F64_lt(h2, h3) == 1 {
		goto af
	}
ag:
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = tV
	Fn2110(m, b+7136, b+3792, 91008, 1127736)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = f
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	ys = *(*float64)(unsafe.Add(a, uint32(d)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = ys
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = f9
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = gb
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = tY
	Fn1303(m, b+7136, b+3776, b+3760, b+3744)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = t0
	Fn2110(m, b+7136, b+3728, 85896, 1127808)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = aQ
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = aQ
	if 1 < uint64(aQ+-1) {
		goto a8
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	h7 = float64(0)
	if base.F64_gt(h6, h7)|base.F64_lt(h6, h7) == 1 {
		goto ah
	}
e:
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<1)+uint32(_consts[29]))))
	bK = d5 * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[30])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[31])))
	if uint32(m2) <= uint32(ay) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[30]))) = ay + d6
	m3 = *(*int32)(unsafe.Add(a, _consts[32]))
	m4 = 72
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(ay)>>4)))) = uint8(m4)
	N = ay
ba:
	m6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[33]))
	az = d7 + N
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = m6
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 4
	d8 = N + 16
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	base.MemoryFill(m, d7+d8, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = base.F64_convert_i32_u(N)
	v2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	yE = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = yE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = v2
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	if 1 < uint64(gH+-1) {
		goto bb
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	ig = float64(0)
	if base.F64_gt(ie, ig)|base.F64_lt(ie, ig) == 1 {
		goto ai
	}
aj:
	v5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = v6
bc:
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = wa
	na = 3
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[29]))))
	bM = d9 * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[30])))
	nb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[31])))
	if uint32(nb) <= uint32(aB) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[30]))) = aB + ea
	nc = *(*int32)(unsafe.Add(a, _consts[32]))
	nd = 7
	*(*uint8)(unsafe.Add(a, uint32(nc+int32(uint32(aB)>>4)))) = uint8(nd)
	aC = aB
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = base.F64_convert_i32_u(aC)
	nf = 0
	ng = *(*int32)(unsafe.Add(a, _consts[33]))
	aD = ng + aC
	*(*uint16)(unsafe.Add(a, uint32(aD)+2)) = uint16(na)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(nf)
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = 65536
	eb = aC + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto bf
	}
	ed = ec
bg:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ed
	yF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	p = e + base.I32_trunc_sat_f64_u(yF)
	nh = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(nh)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4680034959744827392
	yG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = yG
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(wb)
	yH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = yH
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(wc)
	ni = 3
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ni)
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[979])))
	if ee != 0 {
		goto bh
	}
	nj = 0
	nk = m.G0
	q = nk - 32
	m.G0 = q
	nl = *(*int32)(unsafe.Add(a, _consts[33]))
	O = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[980])))
	bN = Fn2071(m, O, O)
	a = m.M
	ef = O << 3
	if ef == nj {
		goto bi
	}
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	nm = *(*int32)(unsafe.Add(a, uint32(bO+bN)+4))
	base.MemoryCopy(m, bO+nm, bO+91056, ef)
bi:
	if O < 1 {
		goto bj
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[33]))
	bP = 91056
	bQ = nn
	bR = no
bk:
	gJ = *(*int64)(unsafe.Add(a, uint32(bR+bP)))
	if gJ&-8796093022208 != -1618481116086272 {
		eg = bR
		goto bl
	}
	np = Fn2080(m, base.I32_wrap_i64(gJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(np)
	gK = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gK
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gK
	wd = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = wd
	Fn2077(m, bN, bQ, q)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, _consts[33]))
	eg = nq
bl:
	eh = bQ + 1
	if O != eh {
		bP = bP + 8
		bQ = eh
		bR = eg
		goto bk
	}
bj:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = base.F64_convert_i32_u(bN)
	gL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gL
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = wg
	Fn1003(m, b+7136, b+2896, 1055520, b+2880)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
bm:
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = wh
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = aR
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aR
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = wm
	Fn1307(m, b+4832, b+2864, b+2848, b+2832, b+2816)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = wq
	Fn244(m, b+7136, l1, b+2800, b+2784)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ws
	ei = b + 2768
	ej = 91032
	ek = 4
	gM = *(*int64)(unsafe.Add(a, uint32(ei)+8))
	if gM&-129 == 67 {
		goto bn
	}
	P = 0
j:
	if P == 0 {
		goto bo
	}
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = wu
	Fn2110(m, b+4800, b+2752, 88280, 1128528)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = wy
	Fn1320(m, b+7136, b+2736, b+2720)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = wA
bp:
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = wU
	goto d
t:
	tF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = tG
	goto s
u:
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = tC
	Fn611(m, b+7136, b+3920, b+3904)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = tE
	goto s
ak:
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	if tx != 1 {
		goto u
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	if ty != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = 1
	yq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	yr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = base.F64_add(yq, yr)
	goto s
v:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dH<<1)+uint32(_consts[29]))))
	bt = dH * 12
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[30])))
	le = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[31])))
	if uint32(le) <= uint32(an) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[30]))) = an + dI
	lf = *(*int32)(unsafe.Add(a, _consts[32]))
	lg = 72
	*(*uint8)(unsafe.Add(a, uint32(lf+int32(uint32(an)>>4)))) = uint8(lg)
	I = an
br:
	li = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[33]))
	ao = dJ + I
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = li
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 4
	dK = I + 16
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	base.MemoryFill(m, dJ+dK, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+I))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = base.F64_convert_i32_u(I)
	sG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = sG
	yl = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = yl
	sH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = sK
	lj = 3
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(dL<<1)+uint32(_consts[29]))))
	bu = dL * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
	lk = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[31])))
	if uint32(lk) <= uint32(ap) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30]))) = ap + dM
	ll = *(*int32)(unsafe.Add(a, _consts[32]))
	lm = 7
	*(*uint8)(unsafe.Add(a, uint32(ll+int32(uint32(ap)>>4)))) = uint8(lm)
	aq = ap
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = base.F64_convert_i32_u(aq)
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[33]))
	ar = lp + aq
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(lj)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(lo)
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 65536
	dN = aq + 16
	dO = 2147483647
	if uint32(dN) < uint32(dO) {
		goto bu
	}
	dP = dO
bv:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dP
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = sM
	ym = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	k = e + base.I32_trunc_sat_f64_u(ym)
	lq = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(lq)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4680034959744827392
	yn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = yn
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(sN)
	yo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = yo
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(sO)
	lr = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(lr)
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[981])))
	if dQ != 0 {
		goto bw
	}
	ls = 0
	lt = m.G0
	l = lt - 32
	m.G0 = l
	lu = *(*int32)(unsafe.Add(a, _consts[33]))
	J = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[982])))
	bv = Fn2071(m, J, J)
	a = m.M
	dR = J << 3
	if dR == ls {
		goto bx
	}
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	lv = *(*int32)(unsafe.Add(a, uint32(bw+bv)+4))
	base.MemoryCopy(m, bw+lv, bw+91152, dR)
bx:
	if J < 1 {
		goto by
	}
	lw = 0
	lx = *(*int32)(unsafe.Add(a, _consts[33]))
	bx = 91152
	by = lw
	bz = lx
bz:
	fM = *(*int64)(unsafe.Add(a, uint32(bz+bx)))
	if fM&-8796093022208 != -1618481116086272 {
		dS = bz
		goto bA
	}
	ly = Fn2080(m, base.I32_wrap_i64(fM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(ly)
	fN = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fN
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fN
	sP = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = sP
	Fn2077(m, bv, by, l)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, _consts[33]))
	dS = lz
bA:
	dT = by + 1
	if J != dT {
		bx = bx + 8
		by = dT
		bz = dS
		goto bz
	}
by:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = base.F64_convert_i32_u(bv)
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fO
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = sS
	Fn1003(m, b+7136, b+2464, 1055592, b+2448)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
bB:
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = sU
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = aP
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aP
	sX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = sY
	Fn1307(m, b+7136, b+2432, b+2416, b+2400, b+2384)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = fQ
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fP
	Fn244(m, b+7136, l1, b+2368, b+2352)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = s2
	Fn2110(m, b+7136, b+2336, 91112, 1128888)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = fR
	s3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = s4
	fT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(fT+-1) {
		goto bC
	}
	hX = *(*float64)(unsafe.Add(a, uint32(l6)))
	hY = float64(0)
	if base.F64_gt(hX, hY)|base.F64_lt(hX, hY) == 1 {
		goto al
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = f
	td = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	yp = *(*float64)(unsafe.Add(a, uint32(d)+936))
	h1 = yp
	cw = td
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = h1
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	tl = *(*int64)(unsafe.Add(a, uint32(l4)))
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = tk
	Fn1303(m, b+7136, b+2208, b+2192, b+2176)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = to
	Fn2110(m, b+7136, b+2160, 91080, 1129248)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f0
	Fn2110(m, b+7136, b+2144, 88704, 1129320)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f2
	tp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	tq = *(*int64)(unsafe.Add(a, uint32(l4)))
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ts
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = tp
	Fn1305(m, b+7136, b+2128, b+2112, b+2096)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = tu
	Fn2110(m, b+7136, b+2080, 88472, 1129392)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f4
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = tw
	Fn1320(m, b+7136, b+2064, b+2048)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto d
aQ:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = px
	Fn2110(m, b+7136, b+1488, 91240, 1130112)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ck
	Fn2110(m, b+4736, b+1472, 72264, 1256256)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e0
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pB
	Fn1300(m, b+7136, b+1456, b+1440, b+1424)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = cm
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = pC
	if 1 < uint64(cm+-1) {
		goto bE
	}
	hH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	hI = float64(0)
	if base.F64_gt(hH, hI)|base.F64_lt(hH, hI) == 1 {
		goto am
	}
an:
	jG = 2
	de = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[29]))))
	bb = de * 12
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	jH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	if uint32(jH) <= uint32(ad) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30]))) = ad + df
	jI = *(*int32)(unsafe.Add(a, _consts[32]))
	jJ = 7
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(ad)>>4)))) = uint8(jJ)
	ae = ad
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = base.F64_convert_i32_u(ae)
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[33]))
	af = jM + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(jG)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(jL)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	dg = ae + 16
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto bH
	}
	di = dh
bI:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = di
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = e7
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pT
	Fn2110(m, b+7136, b+1264, 91240, 1130256)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e9
	pU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	pV = *(*int64)(unsafe.Add(a, uint32(l5)))
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pU
	Fn1303(m, b+7136, b+1248, b+1232, b+1216)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = f
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = fb
	x4 = *(*float64)(unsafe.Add(a, uint32(d)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = x4
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p0
	Fn1303(m, b+7136, b+1200, b+1184, b+1168)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p4
	Fn2110(m, b+7136, b+1152, 85896, 1130328)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = aM
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = aM
	if 1 < uint64(aM+-1) {
		goto bJ
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	hQ = float64(0)
	if base.F64_gt(hP, hQ)|base.F64_lt(hP, hQ) == 1 {
		goto ao
	}
f:
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[29]))))
	bj = dr * 12
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
	kE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	if uint32(kE) <= uint32(ai) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30]))) = ai + ds
	kF = *(*int32)(unsafe.Add(a, _consts[32]))
	kG = 72
	*(*uint8)(unsafe.Add(a, uint32(kF+int32(uint32(ai)>>4)))) = uint8(kG)
	F = ai
bL:
	kI = 0
	dt = *(*int32)(unsafe.Add(a, _consts[33]))
	aj = dt + F
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = kI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	du = F + 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	base.MemoryFill(m, dt+du, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+F))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = base.F64_convert_i32_u(F)
	r5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	yg = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = yg
	r6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = r5
	kJ = 3
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[29]))))
	bk = dv * 12
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[30])))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
	if uint32(kK) <= uint32(ak) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[30]))) = ak + dw
	kL = *(*int32)(unsafe.Add(a, _consts[32]))
	kM = 7
	*(*uint8)(unsafe.Add(a, uint32(kL+int32(uint32(ak)>>4)))) = uint8(kM)
	al = ak
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = base.F64_convert_i32_u(al)
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[33]))
	am = kP + al
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(kJ)
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(kO)
	*(*int64)(unsafe.Add(a, uint32(am)+4)) = 65536
	dx = al + 16
	dy = 2147483647
	if uint32(dx) < uint32(dy) {
		goto bO
	}
	dz = dy
bP:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dz
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = sb
	yh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	i = e + base.I32_trunc_sat_f64_u(yh)
	kQ = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(kQ)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4680034959744827392
	yi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = yi
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(sc)
	yj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = yj
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(sd)
	kR = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(kR)
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[983])))
	if dA != 0 {
		goto bQ
	}
	kS = 0
	kT = m.G0
	j = kT - 32
	m.G0 = j
	kU = *(*int32)(unsafe.Add(a, _consts[33]))
	G = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[984])))
	bl = Fn2071(m, G, G)
	a = m.M
	dB = G << 3
	if dB == kS {
		goto bR
	}
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	kV = *(*int32)(unsafe.Add(a, uint32(bm+bl)+4))
	base.MemoryCopy(m, bm+kV, bm+91280, dB)
bR:
	if G < 1 {
		goto bS
	}
	kW = 0
	kX = *(*int32)(unsafe.Add(a, _consts[33]))
	bn = 91280
	bo = kW
	bp = kX
bT:
	fI = *(*int64)(unsafe.Add(a, uint32(bp+bn)))
	if fI&-8796093022208 != -1618481116086272 {
		dC = bp
		goto bU
	}
	kY = Fn2080(m, base.I32_wrap_i64(fI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(kY)
	fJ = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fJ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fJ
	se = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = se
	Fn2077(m, bl, bo, j)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, _consts[33]))
	dC = kZ
bU:
	dD = bo + 1
	if G != dD {
		bn = bn + 8
		bo = dD
		bp = dC
		goto bT
	}
bS:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = base.F64_convert_i32_u(bl)
	fK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fK
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sh
	Fn1003(m, b+7136, b+336, 1055736, b+320)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
bV:
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = si
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = aO
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sn
	Fn1307(m, l4, b+304, b+288, b+272, b+256)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sr
	Fn244(m, b+7136, l1, b+240, b+224)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = st
	dE = b + 208
	dF = 76832
	dG = 4
	fL = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	if fL&-129 == 67 {
		goto bW
	}
	H = 0
k:
	if H == 0 {
		goto bX
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sv
	Fn2110(m, b+4848, b+192, 88264, 1131048)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sz
	Fn1320(m, b+7136, b+176, b+160)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto d
ac:
	jr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jr == 0 {
		goto bY
	}
	pu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pv
	goto b
aR:
	if ca == 0 {
		goto ad
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pt
	a8 = b + 1936
	cj = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if cj != 1 {
		goto bZ
	}
	hF = *(*float64)(unsafe.Add(a, uint32(a8)))
	hG = float64(0)
	aa = base.F64_gt(hF, hG) | base.F64_lt(hF, hG)
y:
	if aa == 0 {
		goto ad
	}
	goto ac
aO:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = pi
	Fn2110(m, b+7136, b+2560, 91112, 1128816)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cf
	Fn2110(m, b+4736, b+2544, 72264, 1256112)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eW
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = pm
	Fn1300(m, b+7136, b+2528, b+2512, b+2496)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = ch
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = pn
	if 1 < uint64(ch+-1) {
		goto b0
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	hC = float64(0)
	if base.F64_gt(hB, hC)|base.F64_lt(hB, hC) == 1 {
		goto ap
	}
	goto v
aM:
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(eK+-1) {
		goto b1
	}
	hp = *(*float64)(unsafe.Add(a, uint32(l6)))
	hq = float64(0)
	if base.F64_gt(hp, hq)|base.F64_lt(hp, hq) == 1 {
		goto aq
	}
z:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	if 1 < uint64(eR+-1) {
		goto b2
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	hu = float64(0)
	if base.F64_gt(ht, hu)|base.F64_lt(ht, hu) == 1 {
		goto ar
	}
	goto t
aL:
	x0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[920])))
	aU = base.I32_trunc_sat_f64_u(x0)
	if c6 == aU {
		A = 1
		goto g
	}
	iF = 0
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = aV + aU
	iG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if iG != c7 {
		goto b3
	}
	if eF == 195 {
		goto b4
	}
	iH = Fn2091(m, c6, aU, c7)
	a = m.M
	A = iH
	goto g
b3:
	A = iF
	goto g
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[985])))
	iK = *(*int32)(unsafe.Add(a, uint32(aW+5)))
	iL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[986])))
	A = base.B2i32(iI == iJ) & base.B2i32(iK == iL)
	goto g
aN:
	x1 = *(*float64)(unsafe.Add(a, uint32(c8)))
	aX = base.I32_trunc_sat_f64_u(x1)
	if c9 == aX {
		B = 1
		goto h
	}
	iM = 0
	aY = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = aY + aX
	iN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if iN != da {
		goto b5
	}
	if eG == 195 {
		goto b6
	}
	iO = Fn2091(m, c9, aX, da)
	a = m.M
	B = iO
	goto h
b5:
	B = iM
	goto h
b6:
	iP = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	iQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[987])))
	iR = *(*int32)(unsafe.Add(a, uint32(aZ+5)))
	iS = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[988])))
	B = base.B2i32(iP == iQ) & base.B2i32(iR == iS)
	goto h
aP:
	x2 = *(*float64)(unsafe.Add(a, uint32(db)))
	a0 = base.I32_trunc_sat_f64_u(x2)
	if dc == a0 {
		C = 1
		goto i
	}
	iT = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = a1 + a0
	iU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if iU != dd {
		goto b7
	}
	if eH == 195 {
		goto b8
	}
	iV = Fn2091(m, dc, a0, dd)
	a = m.M
	C = iV
	goto i
b7:
	C = iT
	goto i
b8:
	iW = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	iX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[989])))
	iY = *(*int32)(unsafe.Add(a, uint32(a2+6)))
	iZ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[990])))
	C = base.B2i32(iW == iX) & base.B2i32(iY == iZ)
	goto i
aq:
	o0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = o1
	Fn2110(m, b+7136, b+4064, 77144, 1127448)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = eL
	o2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = o3
	Fn2110(m, b+7136, b+4048, 77160, 1127520)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = eN
	o4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = o5
	Fn2110(m, b+7136, b+4032, 76856, 1127592)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = eP
	goto z
b1:
	if eK == 0 {
		goto z
	}
	oY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oZ
	a3 = b + 4080
	cb = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if cb != 1 {
		goto b9
	}
	hr = *(*float64)(unsafe.Add(a, uint32(a3)))
	hs = float64(0)
	W = base.F64_gt(hr, hs) | base.F64_lt(hr, hs)
A:
	if W == 0 {
		goto z
	}
	goto aq
b9:
	cR = *(*float64)(unsafe.Add(a, uint32(a3)))
	if cb&-129 == 67 {
		i3 = 0
		i4 = *(*int32)(unsafe.Add(a, _consts[33]))
		i5 = *(*int32)(unsafe.Add(a, uint32(i4+base.I32_trunc_sat_f64_u(cR))))
		W = base.B2i32(i5 != i3)
		goto A
	}
	if cb == 4 {
		W = base.F64_ne(cR, float64(0))
		goto A
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(cR) != 0)
	goto A
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	if a5 < 6 {
		goto B
	}
	x3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	if base.B2i32(a5 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(x3) == 0) != 0 {
		goto B
	}
	if a5|128 == 195 {
		goto B
	}
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = eS
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = o9
	eT = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eS
	Fn660(m, b+5040, b+4000, b+3984)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
ca:
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = eU
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = pd
	eV = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = eU
	Fn897(m, b+5024, b+3968, b+3952)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = cd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = pe
	if 1 < uint64(cd+-1) {
		goto cb
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[811])))
	hy = float64(0)
	if base.F64_gt(hx, hy)|base.F64_lt(hx, hy) != 1 {
		goto C
	}
	goto ak
b2:
	if eR == 0 {
		goto t
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = o7
	a4 = b + 4016
	cc = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if cc != 1 {
		goto cc
	}
	hv = *(*float64)(unsafe.Add(a, uint32(a4)))
	hw = float64(0)
	X = base.F64_gt(hv, hw) | base.F64_lt(hv, hw)
D:
	if X == 0 {
		goto t
	}
	goto ar
cc:
	cS = *(*float64)(unsafe.Add(a, uint32(a4)))
	if cc&-129 == 67 {
		i9 = 0
		ja = *(*int32)(unsafe.Add(a, _consts[33]))
		jb = *(*int32)(unsafe.Add(a, uint32(ja+base.I32_trunc_sat_f64_u(cS))))
		X = base.B2i32(jb != i9)
		goto D
	}
	if cc == 4 {
		X = base.F64_ne(cS, float64(0))
		goto D
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(cS) != 0)
	goto D
B:
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = pb
	goto ca
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = 0
	goto u
cb:
	if cd == 0 {
		goto C
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = pg
	a6 = b + 3936
	ce = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if ce != 1 {
		goto cd
	}
	hz = *(*float64)(unsafe.Add(a, uint32(a6)))
	hA = float64(0)
	Y = base.F64_gt(hz, hA) | base.F64_lt(hz, hA)
E:
	if Y != 0 {
		goto ak
	}
	goto C
cd:
	cT = *(*float64)(unsafe.Add(a, uint32(a6)))
	if ce&-129 == 67 {
		je = 0
		jf = *(*int32)(unsafe.Add(a, _consts[33]))
		jg = *(*int32)(unsafe.Add(a, uint32(jf+base.I32_trunc_sat_f64_u(cT))))
		Y = base.B2i32(jg != je)
		goto E
	}
	if ce == 4 {
		Y = base.F64_ne(cT, float64(0))
		goto E
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(cT) != 0)
	goto E
ap:
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jn == 0 {
		goto ce
	}
	pq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pr
	goto b
b0:
	if ch == 0 {
		goto v
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pp
	a7 = b + 2480
	ci = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if ci != 1 {
		goto cf
	}
	hD = *(*float64)(unsafe.Add(a, uint32(a7)))
	hE = float64(0)
	Z = base.F64_gt(hD, hE) | base.F64_lt(hD, hE)
F:
	if Z == 0 {
		goto v
	}
	goto ap
cf:
	cU = *(*float64)(unsafe.Add(a, uint32(a7)))
	if ci&-129 == 67 {
		jk = 0
		jl = *(*int32)(unsafe.Add(a, _consts[33]))
		jm = *(*int32)(unsafe.Add(a, uint32(jl+base.I32_trunc_sat_f64_u(cU))))
		Z = base.B2i32(jm != jk)
		goto F
	}
	if ci == 4 {
		Z = base.F64_ne(cU, float64(0))
		goto F
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(cU) != 0)
	goto F
ce:
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	*(*int64)(unsafe.Add(a, uint32(l0))) = eY
	goto b
bZ:
	cV = *(*float64)(unsafe.Add(a, uint32(a8)))
	if cj&-129 == 67 {
		jo = 0
		jp = *(*int32)(unsafe.Add(a, _consts[33]))
		jq = *(*int32)(unsafe.Add(a, uint32(jp+base.I32_trunc_sat_f64_u(cV))))
		aa = base.B2i32(jq != jo)
		goto y
	}
	if cj == 4 {
		aa = base.F64_ne(cV, float64(0))
		goto y
	}
	aa = base.B2i32(base.I32_trunc_sat_f64_u(cV) != 0)
	goto y
bY:
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto b
am:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pG
	Fn2110(m, b+7136, b+1392, 91240, 1130184)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e2
	pH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pI
	Fn1301(m, b+4976, b+1376, b+1360)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e4
	Fn2110(m, b+7136, b+1344, 72264, 1256328)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = co
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = co
	pL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pM
	Fn1300(m, b+7136, b+1328, b+1312, b+1296)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = cq
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = pN
	if 1 < uint64(cq+-1) {
		goto cg
	}
	hL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	hM = float64(0)
	if base.F64_gt(hL, hM)|base.F64_lt(hL, hM) == 1 {
		goto as
	}
	goto x
bE:
	if cm == 0 {
		goto an
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pE
	a9 = b + 1408
	cn = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if cn != 1 {
		goto ch
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(a9)))
	hK = float64(0)
	ab = base.F64_gt(hJ, hK) | base.F64_lt(hJ, hK)
G:
	if ab == 0 {
		goto an
	}
	goto am
ch:
	cW = *(*float64)(unsafe.Add(a, uint32(a9)))
	if cn&-129 == 67 {
		jv = 0
		jw = *(*int32)(unsafe.Add(a, _consts[33]))
		jx = *(*int32)(unsafe.Add(a, uint32(jw+base.I32_trunc_sat_f64_u(cW))))
		ab = base.B2i32(jx != jv)
		goto G
	}
	if cn == 4 {
		ab = base.F64_ne(cW, float64(0))
		goto G
	}
	ab = base.B2i32(base.I32_trunc_sat_f64_u(cW) != 0)
	goto G
as:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jF == 0 {
		goto ci
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pR
	goto b
cg:
	if cq == 0 {
		goto x
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pP
	ba = b + 1280
	cr = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if cr != 1 {
		goto cj
	}
	hN = *(*float64)(unsafe.Add(a, uint32(ba)))
	hO = float64(0)
	ac = base.F64_gt(hN, hO) | base.F64_lt(hN, hO)
H:
	if ac == 0 {
		goto x
	}
	goto as
cj:
	cX = *(*float64)(unsafe.Add(a, uint32(ba)))
	if cr&-129 == 67 {
		jC = 0
		jD = *(*int32)(unsafe.Add(a, _consts[33]))
		jE = *(*int32)(unsafe.Add(a, uint32(jD+base.I32_trunc_sat_f64_u(cX))))
		ac = base.B2i32(jE != jC)
		goto H
	}
	if cr == 4 {
		ac = base.F64_ne(cX, float64(0))
		goto H
	}
	ac = base.B2i32(base.I32_trunc_sat_f64_u(cX) != 0)
	goto H
ci:
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	*(*int64)(unsafe.Add(a, uint32(l0))) = e6
	goto b
bF:
	jK = Fn2003(m, df, 7)
	a = m.M
	ae = jK
	goto bG
bH:
	di = dg
	goto bI
ao:
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p8
	Fn2110(m, b+7136, b+1120, 85912, 1130400)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = fd
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = 0
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = fe
	if fd != fe {
		goto ck
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	if base.F64_gt(x5, float64(0)) == 0 {
		goto f
	}
cl:
	qe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qf
	dj = b + 1072
	dk = 76832
	dl = 4
	ff = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	if ff&-129 == 67 {
		goto cm
	}
	D = 0
l:
	if D == 0 {
		goto f
	}
	qg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ql
	Fn409(m, b+4928, l1, b+1056, b+1040, b+1024)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	if j5 == 0 {
		goto cn
	}
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = fg
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qn
	fh = 4680640240895918080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fg
	Fn671(m, b+4752, b+1008, b+992, 914141616)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	if base.I32_wrap_i64(fi) != 72 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = 1
	x7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(x7))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = base.F64_convert_i32_u(j7)
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = 1
	x8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = base.F64_add(x8, float64(2))
cq:
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	if qt == 1 {
		dm = b + 4752
		goto cr
	}
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qv
	Fn782(m, b+4624, b+928)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dm = b + 4624
cr:
	x9 = *(*float64)(unsafe.Add(a, uint32(dm)))
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	if qw == 1 {
		dn = b + 4720
		goto cs
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qy
	Fn782(m, b+4608, b+912)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	dn = b + 4608
cs:
	ya = *(*float64)(unsafe.Add(a, uint32(dn)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = base.F64_sub(x9, ya)
	fm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = fm
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fm
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qB
	Fn727(m, b+7136, b+896, 85912, b+880, 1130472, 1)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = qD
	yb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	if base.F64_ge(yb, float64(0)) == 0 {
		goto f
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qF
	Fn2110(m, b+7136, b+864, 86200, 1130544)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fn
	Fn2110(m, b+7136, b+848, 76832, 1130616)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = f
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = fr
	yc = *(*float64)(unsafe.Add(a, uint32(d)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fp
	qG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	qH = *(*int64)(unsafe.Add(a, uint32(l4)))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qG
	Fn1303(m, b+7136, b+832, b+816, b+800)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qK
	Fn2110(m, b+7136, b+784, 88264, 1130688)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = aN
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = aN
	if 1 < uint64(aN+-1) {
		goto ct
	}
	hT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	hU = float64(0)
	if base.F64_gt(hT, hU)|base.F64_lt(hT, hU) == 1 {
		goto at
	}
I:
	fE = 4680801869105201152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = fE
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = fF
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fF
	Fn1097(m, b+7136, b+528, b+512, 875467528, 1130904)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = cu
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = rw
	dp = base.I32_wrap_i64(cu)
	switch dp + -58 {
	case 0, 9:
		goto cu
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto au
	default:
	}
	if dp != 195 {
		goto au
	}
cu:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rA
	Fn644(m, b+7136, b+496, b+480)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = rC
av:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	if kx != 58 {
		goto cv
	}
	fG = 4680801869105201152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = fG
	fH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = fH
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fH
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rM
	Fn638(m, b+7136, b+400, b+384, 875467528, b+368, 1)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = rO
cw:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = rW
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	if kA != 58 {
		goto d
	}
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rY
	u = b + 352
	kB = m.G0
	h = kB - 32
	m.G0 = h
	kC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kC != 58 {
		bi = u
		goto cx
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = r2
	dq = h + 16
	Fn2090(m, dq, h)
	a = m.M
	bi = dq
cx:
	r3 = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = r4
	m.G0 = h + 32
	goto d
bJ:
	if aM == 0 {
		goto f
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = p6
	bc = b + 1136
	cs = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	if cs != 1 {
		goto cy
	}
	hR = *(*float64)(unsafe.Add(a, uint32(bc)))
	hS = float64(0)
	ag = base.F64_gt(hR, hS) | base.F64_lt(hR, hS)
J:
	if ag == 0 {
		goto f
	}
	goto ao
cy:
	cY = *(*float64)(unsafe.Add(a, uint32(bc)))
	if cs&-129 == 67 {
		jR = 0
		jS = *(*int32)(unsafe.Add(a, _consts[33]))
		jT = *(*int32)(unsafe.Add(a, uint32(jS+base.I32_trunc_sat_f64_u(cY))))
		ag = base.B2i32(jT != jR)
		goto J
	}
	if cs == 4 {
		ag = base.F64_ne(cY, float64(0))
		goto J
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(cY) != 0)
	goto J
ck:
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qd
	jV = Fn2105(m, b+1104, b+1088)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV != -1 {
		goto f
	}
	goto cl
cm:
	x6 = *(*float64)(unsafe.Add(a, uint32(dj)))
	bd = base.I32_trunc_sat_f64_u(x6)
	if dk == bd {
		D = 1
		goto l
	}
	jX = 0
	be = *(*int32)(unsafe.Add(a, _consts[33]))
	bf = be + bd
	jY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if jY != dl {
		goto cz
	}
	if ff == 195 {
		goto cA
	}
	jZ = Fn2091(m, dk, bd, dl)
	a = m.M
	D = jZ
	goto l
cz:
	D = jX
	goto l
cA:
	j0 = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	j1 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[991])))
	j2 = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	j3 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[991])))
	D = base.B2i32(j0 == j1) & base.B2i32(j2 == j3)
	goto l
cn:
	Fn2001(m, 42, 72808)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = fk
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qs
	fl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fk
	Fn611(m, b+4720, b+960, b+944)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto cq
co:
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qp
	Fn1308(m, b+7136, b+976)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = fj
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = qq
	if fj != 1 {
		goto cB
	}
	goto cp
at:
	ft = 4680801869105201152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = ft
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = fu
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fu
	Fn1097(m, b+7136, b+752, b+736, 875467528, 1130760)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = fv
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = qP
	E = base.I32_wrap_i64(fv)
	switch E + -58 {
	case 0, 9:
		goto cC
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aw
	default:
	}
	if E != 195 {
		goto aw
	}
cC:
	fw = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = fw
	fx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = fx
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fx
	Fn644(m, b+7136, b+720, b+704)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = qT
cD:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	if ko != 58 {
		goto cE
	}
	fC = 4680801869105201152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = fC
	fD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = fD
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fD
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q7
	Fn638(m, b+7136, b+592, b+576, 875467528, b+560, 1)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = q9
cF:
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = rh
	kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	if kr == 58 {
		goto cG
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = rj
cH:
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = rt
	goto I
ct:
	if aN == 0 {
		goto I
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qM
	bg = b + 768
	ct = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	if ct != 1 {
		goto cI
	}
	hV = *(*float64)(unsafe.Add(a, uint32(bg)))
	hW = float64(0)
	ah = base.F64_gt(hV, hW) | base.F64_lt(hV, hW)
K:
	if ah == 0 {
		goto I
	}
	goto at
cI:
	cZ = *(*float64)(unsafe.Add(a, uint32(bg)))
	if ct&-129 == 67 {
		kh = 0
		ki = *(*int32)(unsafe.Add(a, _consts[33]))
		kj = *(*int32)(unsafe.Add(a, uint32(ki+base.I32_trunc_sat_f64_u(cZ))))
		ah = base.B2i32(kj != kh)
		goto K
	}
	if ct == 4 {
		ah = base.F64_ne(cZ, float64(0))
		goto K
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(cZ) != 0)
	goto K
aw:
	if E < 6 {
		goto L
	}
	if E != 7 {
		goto cJ
	}
	yd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	if base.I32_trunc_sat_f64_u(yd) == 0 {
		goto L
	}
cJ:
	if E|128 == 195 {
		goto L
	}
	fy = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = fy
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = fz
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fz
	Fn660(m, b+7136, b+688, b+672)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = qX
cK:
	fA = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = fA
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = fB
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fB
	Fn897(m, b+7136, b+656, b+640)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = q3
	goto cD
L:
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = qZ
	goto cK
cE:
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rd
	Fn727(m, b+7136, b+624, 88264, b+608, 1130832, 1)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = rf
	goto cF
cG:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rl
	t = b + 544
	ks = m.G0
	g = ks - 32
	m.G0 = g
	kt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kt != 58 {
		bh = t
		goto cL
	}
	rm = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = rp
	do = g + 16
	Fn2090(m, do, g)
	a = m.M
	bh = do
cL:
	rq = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = rr
	m.G0 = g + 32
	goto cH
au:
	if cu != 1 {
		goto cM
	}
	if fi == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = 1
		ye = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
		yf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = base.F64_add(ye, yf)
		goto av
	}
cM:
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rG
	Fn611(m, b+7136, b+464, b+448)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = rI
	goto av
cv:
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rS
	Fn727(m, b+7136, b+432, 88264, b+416, 1130976, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = rU
	goto cw
bK:
	kH = Fn2003(m, ds, 72)
	a = m.M
	F = kH
	goto bL
bM:
	kN = Fn2003(m, dw, 7)
	a = m.M
	al = kN
	goto bN
bO:
	dz = dx
	goto bP
bQ:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(dA)
	goto bV
bX:
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sB
	Fn2110(m, b+4848, b+144, 88472, 1131120)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sF
	Fn1320(m, b+7136, b+128, b+112)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto d
bW:
	yk = *(*float64)(unsafe.Add(a, uint32(dE)))
	bq = base.I32_trunc_sat_f64_u(yk)
	if dF == bq {
		H = 1
		goto k
	}
	k3 = 0
	br = *(*int32)(unsafe.Add(a, _consts[33]))
	bs = br + bq
	k4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if k4 != dG {
		goto cN
	}
	if fL == 195 {
		goto cO
	}
	k5 = Fn2091(m, dF, bq, dG)
	a = m.M
	H = k5
	goto k
cN:
	H = k3
	goto k
cO:
	k6 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	k7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[991])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	k9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[991])))
	H = base.B2i32(k6 == k7) & base.B2i32(k8 == k9)
	goto k
bq:
	lh = Fn2003(m, dI, 72)
	a = m.M
	I = lh
	goto br
bs:
	ln = Fn2003(m, dM, 7)
	a = m.M
	aq = ln
	goto bt
bu:
	dP = dN
	goto bv
bw:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(dQ)
	goto bB
ax:
	lJ = 2
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[947])))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[29]))))
	bB = dU * 12
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[30])))
	lK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31])))
	if uint32(lK) <= uint32(at) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[30]))) = at + dV
	lL = *(*int32)(unsafe.Add(a, _consts[32]))
	lM = 72
	*(*uint8)(unsafe.Add(a, uint32(lL+int32(uint32(at)>>4)))) = uint8(lM)
	v = at
cQ:
	dW = 0
	lO = *(*int32)(unsafe.Add(a, _consts[33]))
	au = lO + v
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = lJ
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(au))) = dW
	te = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = tf
	Fn2110(m, b+7136, b+2272, 76752, 1129104)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fW
	Fn2077(m, v, 0, b+2256)
	a = m.M
	tg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = th
	Fn2110(m, b+7136, b+2240, 76840, 1129176)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fY
	Fn2077(m, v, 1, b+2224)
	a = m.M
	h1 = base.F64_convert_i32_u(v)
	cw = 72
	goto bD
al:
	s7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = s8
	Fn2110(m, b+7136, b+2304, 76752, 1128960)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = fU
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = s9
	if fU&4294967167 == 67 {
		goto ax
	}
	ta = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = tb
	Fn2110(m, b+7136, b+2288, 76840, 1129032)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = fV
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = tc
	if fV&4294967167 == 67 {
		goto ax
	}
	goto w
bC:
	if fT == 0 {
		goto w
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = s6
	bA = b + 2320
	cv = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if cv != 1 {
		goto cR
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(bA)))
	h0 = float64(0)
	as = base.F64_gt(hZ, h0) | base.F64_lt(hZ, h0)
M:
	if as == 0 {
		goto w
	}
	goto al
cR:
	c0 = *(*float64)(unsafe.Add(a, uint32(bA)))
	if cv&-129 == 67 {
		lE = 0
		lF = *(*int32)(unsafe.Add(a, _consts[33]))
		lG = *(*int32)(unsafe.Add(a, uint32(lF+base.I32_trunc_sat_f64_u(c0))))
		as = base.B2i32(lG != lE)
		goto M
	}
	if cv == 4 {
		as = base.F64_ne(c0, float64(0))
		goto M
	}
	as = base.B2i32(base.I32_trunc_sat_f64_u(c0) != 0)
	goto M
cP:
	lN = Fn2003(m, dV, 72)
	a = m.M
	v = lN
	goto cQ
af:
	mb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mb == 0 {
		goto cS
	}
	tS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tT
	goto b
a7:
	if cz == 0 {
		goto ag
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = tR
	bC = b + 3808
	cA = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	if cA != 1 {
		goto cT
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(bC)))
	h5 = float64(0)
	av = base.F64_gt(h4, h5) | base.F64_lt(h4, h5)
N:
	if av == 0 {
		goto ag
	}
	goto af
cT:
	c1 = *(*float64)(unsafe.Add(a, uint32(bC)))
	if cA&-129 == 67 {
		l8 = 0
		l9 = *(*int32)(unsafe.Add(a, _consts[33]))
		ma = *(*int32)(unsafe.Add(a, uint32(l9+base.I32_trunc_sat_f64_u(c1))))
		av = base.B2i32(ma != l8)
		goto N
	}
	if cA == 4 {
		av = base.F64_ne(c1, float64(0))
		goto N
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(c1) != 0)
	goto N
cS:
	f8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	goto b
ah:
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = t4
	Fn2110(m, b+7136, b+3696, 85912, 1127880)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = gd
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = 0
	ge = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = ge
	if gd != ge {
		goto cU
	}
	yt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	if base.F64_gt(yt, float64(0)) == 0 {
		goto e
	}
cV:
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	if ua&4294967167 == 67 {
		goto e
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = uc
	dX = b + 3648
	dY = 91032
	dZ = 4
	gf = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	if gf&-129 == 67 {
		goto cW
	}
	K = 0
m:
	if K == 0 {
		goto e
	}
	ud = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ui
	Fn409(m, b+4896, l1, b+3632, b+3616, b+3600)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	if mt == 0 {
		goto cX
	}
	gg = 4680640240895918080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = gg
	gh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = gh
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = uk
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = gh
	Fn671(m, b+7136, b+3584, b+3568, 914141616)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = um
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820])))
	if base.I32_wrap_i64(gi) != 72 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = 1
	yv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[819])))
	mv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(yv))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = base.F64_convert_i32_u(mv)
cZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = 1
	yw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = base.F64_add(yw, float64(2))
c0:
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	if us == 1 {
		d0 = b + 5024
		goto c1
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = uu
	Fn782(m, b+4624, b+3504)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	d0 = b + 4624
c1:
	yx = *(*float64)(unsafe.Add(a, uint32(d0)))
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	if uv == 1 {
		d1 = b + 4880
		goto c2
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ux
	Fn782(m, b+4608, b+3488)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	d1 = b + 4608
c2:
	yy = *(*float64)(unsafe.Add(a, uint32(d1)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = base.F64_sub(yx, yy)
	gm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = gm
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gm
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = uA
	Fn727(m, b+7136, b+3472, 85912, b+3456, 1127952, 1)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = uC
	yz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	if base.F64_ge(yz, float64(0)) == 0 {
		goto e
	}
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = uE
	Fn2110(m, b+7136, b+3440, 86200, 1128024)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = gn
	Fn2110(m, b+7136, b+3424, 90984, 1128096)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = f
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	yA = *(*float64)(unsafe.Add(a, uint32(d)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = gq
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gs
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = uH
	Fn1303(m, b+7136, b+3408, b+3392, b+3376)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = uJ
	Fn2110(m, b+4864, b+3360, 88280, 1128168)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = cC
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = uK
	if 1 < uint64(cC+-1) {
		goto c3
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	ib = float64(0)
	if base.F64_gt(ia, ib)|base.F64_lt(ia, ib) == 1 {
		goto ay
	}
O:
	gD = 4680802968616828928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = gD
	gE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = gE
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gE
	Fn1097(m, b+7136, b+3104, b+3088, -1680793981, 1128384)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = cE
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = vp
	d3 = base.I32_wrap_i64(cE)
	switch d3 + -58 {
	case 0, 9:
		goto c4
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto az
	default:
	}
	if d3 != 195 {
		goto az
	}
c4:
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = vt
	Fn644(m, b+7136, b+3072, b+3056)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = vv
aA:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	if mV != 58 {
		goto c5
	}
	gF = 4680802968616828928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = gF
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = gG
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gG
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = vF
	Fn638(m, b+7136, b+2976, b+2960, -1680793981, b+2944, 1)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = vH
c6:
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = vP
	mY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	if mY == 58 {
		goto c7
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = vR
c8:
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = v1
	goto d
a8:
	if aQ == 0 {
		goto e
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = t2
	bD = b + 3712
	cB = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	if cB != 1 {
		goto c9
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(bD)))
	h9 = float64(0)
	aw = base.F64_gt(h8, h9) | base.F64_lt(h8, h9)
P:
	if aw == 0 {
		goto e
	}
	goto ah
c9:
	c2 = *(*float64)(unsafe.Add(a, uint32(bD)))
	if cB&-129 == 67 {
		mf = 0
		mg = *(*int32)(unsafe.Add(a, _consts[33]))
		mh = *(*int32)(unsafe.Add(a, uint32(mg+base.I32_trunc_sat_f64_u(c2))))
		aw = base.B2i32(mh != mf)
		goto P
	}
	if cB == 4 {
		aw = base.F64_ne(c2, float64(0))
		goto P
	}
	aw = base.B2i32(base.I32_trunc_sat_f64_u(c2) != 0)
	goto P
cU:
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = t9
	mj = Fn2105(m, b+3680, b+3664)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj != -1 {
		goto e
	}
	goto cV
cW:
	yu = *(*float64)(unsafe.Add(a, uint32(dX)))
	bE = base.I32_trunc_sat_f64_u(yu)
	if dY == bE {
		K = 1
		goto m
	}
	ml = 0
	bF = *(*int32)(unsafe.Add(a, _consts[33]))
	bG = bF + bE
	mm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if mm != dZ {
		goto da
	}
	if gf == 195 {
		goto db
	}
	mn = Fn2091(m, dY, bE, dZ)
	a = m.M
	K = mn
	goto m
da:
	K = ml
	goto m
db:
	mo = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	mp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[992])))
	mq = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	mr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[992])))
	K = base.B2i32(mo == mp) & base.B2i32(mq == mr)
	goto m
cX:
	Fn2001(m, 42, 72808)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = gk
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ur
	gl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gk
	Fn611(m, b+4880, b+3536, b+3520)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto c0
cY:
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = uo
	Fn1308(m, b+7136, b+3552)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = gj
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = up
	if gj != 1 {
		goto dc
	}
	goto cZ
ay:
	gt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = gt
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = uO
	gu = 4680802968616828928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = gt
	Fn1097(m, b+4816, b+3328, b+3312, -1680793981, 1128240)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	switch L + -58 {
	case 0, 9:
		goto dd
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aB
	default:
	}
	if L != 195 {
		goto aB
	}
dd:
	gv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = gv
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = uQ
	gw = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gv
	Fn644(m, b+4800, b+3296, b+3280)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
de:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	if mM != 58 {
		goto df
	}
	gB = 4680802968616828928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = gB
	gC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = gC
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gC
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = u0
	Fn638(m, b+7136, b+3168, b+3152, -1680793981, b+3136, 1)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = u2
dg:
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = va
	mP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	if mP == 58 {
		goto dh
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = vc
di:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = vm
	goto O
c3:
	if cC == 0 {
		goto O
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = uM
	bH = b + 3344
	cD = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if cD != 1 {
		goto dj
	}
	ic = *(*float64)(unsafe.Add(a, uint32(bH)))
	id = float64(0)
	ax = base.F64_gt(ic, id) | base.F64_lt(ic, id)
Q:
	if ax == 0 {
		goto O
	}
	goto ay
dj:
	c3 = *(*float64)(unsafe.Add(a, uint32(bH)))
	if cD&-129 == 67 {
		mF = 0
		mG = *(*int32)(unsafe.Add(a, _consts[33]))
		mH = *(*int32)(unsafe.Add(a, uint32(mG+base.I32_trunc_sat_f64_u(c3))))
		ax = base.B2i32(mH != mF)
		goto Q
	}
	if cD == 4 {
		ax = base.F64_ne(c3, float64(0))
		goto Q
	}
	ax = base.B2i32(base.I32_trunc_sat_f64_u(c3) != 0)
	goto Q
aB:
	if L < 6 {
		goto R
	}
	if L != 7 {
		goto dk
	}
	yB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	if base.I32_trunc_sat_f64_u(yB) == 0 {
		goto R
	}
dk:
	if L|128 == 195 {
		goto R
	}
	gx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = gx
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = uS
	gy = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gx
	Fn660(m, b+4784, b+3264, b+3248)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
dl:
	gz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = gz
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = uW
	gA = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gz
	Fn897(m, b+4800, b+3232, b+3216)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto de
R:
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = uU
	goto dl
df:
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = u6
	Fn727(m, b+7136, b+3200, 88280, b+3184, 1128312, 1)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = u8
	goto dg
dh:
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ve
	w = b + 3120
	mQ = m.G0
	n = mQ - 32
	m.G0 = n
	mR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mR != 58 {
		bI = w
		goto dm
	}
	vf = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = vi
	d2 = n + 16
	Fn2090(m, d2, n)
	a = m.M
	bI = d2
dm:
	vj = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = vk
	m.G0 = n + 32
	goto di
az:
	if cE != 1 {
		goto dn
	}
	if gi == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = 1
		yC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
		yD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[819])))
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = base.F64_add(yC, yD)
		goto aA
	}
dn:
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = vz
	Fn611(m, b+7136, b+3040, b+3024)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = vB
	goto aA
c5:
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = vL
	Fn727(m, b+7136, b+3008, 88280, b+2992, 1128456, 1)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = vN
	goto c6
c7:
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = vT
	x = b + 2928
	mZ = m.G0
	o = mZ - 32
	m.G0 = o
	m0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if m0 != 58 {
		bJ = x
		goto do
	}
	vU = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(o))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vX
	d4 = o + 16
	Fn2090(m, d4, o)
	a = m.M
	bJ = d4
do:
	vY = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = vZ
	m.G0 = o + 32
	goto c8
a9:
	m5 = Fn2003(m, d6, 72)
	a = m.M
	N = m5
	goto ba
ai:
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = gI
	goto bc
bb:
	if gH == 0 {
		goto aj
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = v4
	bL = b + 2912
	cF = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	if cF != 1 {
		goto dp
	}
	ih = *(*float64)(unsafe.Add(a, uint32(bL)))
	ii = float64(0)
	aA = base.F64_gt(ih, ii) | base.F64_lt(ih, ii)
S:
	if aA == 0 {
		goto aj
	}
	goto ai
dp:
	c4 = *(*float64)(unsafe.Add(a, uint32(bL)))
	if cF&-129 == 67 {
		m7 = 0
		m8 = *(*int32)(unsafe.Add(a, _consts[33]))
		m9 = *(*int32)(unsafe.Add(a, uint32(m8+base.I32_trunc_sat_f64_u(c4))))
		aA = base.B2i32(m9 != m7)
		goto S
	}
	if cF == 4 {
		aA = base.F64_ne(c4, float64(0))
		goto S
	}
	aA = base.B2i32(base.I32_trunc_sat_f64_u(c4) != 0)
	goto S
bd:
	ne = Fn2003(m, ea, 7)
	a = m.M
	aC = ne
	goto be
bf:
	ed = eb
	goto bg
bh:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ee)
	goto bm
bo:
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = wC
	Fn2110(m, b+4800, b+2704, 88472, 1128600)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = wG
	Fn1320(m, b+7136, b+2688, b+2672)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = wI
	Fn2110(m, b+4784, b+2656, 91080, 1128672)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = wK
	Fn2110(m, b+4768, b+2640, 91096, 1128744)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = wQ
	Fn1305(m, b+7136, b+2624, b+2608, b+2592)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = wS
	goto bp
bn:
	yI = *(*float64)(unsafe.Add(a, uint32(ei)))
	bS = base.I32_trunc_sat_f64_u(yI)
	if ej == bS {
		P = 1
		goto j
	}
	nu = 0
	bT = *(*int32)(unsafe.Add(a, _consts[33]))
	bU = bT + bS
	nv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if nv != ek {
		goto dq
	}
	if gM == 195 {
		goto dr
	}
	nw = Fn2091(m, ej, bS, ek)
	a = m.M
	P = nw
	goto j
dq:
	P = nu
	goto j
dr:
	nx = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[992])))
	nz = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	nA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[992])))
	P = base.B2i32(nx == ny) & base.B2i32(nz == nA)
	goto j
aS:
	nL = Fn2003(m, em, 72)
	a = m.M
	Q = nL
	goto aT
aU:
	nW = Fn2003(m, eq, 7)
	a = m.M
	aH = nW
	goto aV
aW:
	et = er
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(eu)
	goto a3
aC:
	oi = 2
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[947])))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[29]))))
	b3 = ey * 12
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[30])))
	oj = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[31])))
	if uint32(oj) <= uint32(aK) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[30]))) = aK + ez
	ok = *(*int32)(unsafe.Add(a, _consts[32]))
	ol = 72
	*(*uint8)(unsafe.Add(a, uint32(ok+int32(uint32(aK)>>4)))) = uint8(ol)
	y = aK
dt:
	eA = 0
	on = *(*int32)(unsafe.Add(a, _consts[33]))
	aL = on + y
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = oi
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	xD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = xE
	Fn2110(m, b+7136, b+1600, 76752, 1129968)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g3
	Fn2077(m, y, 0, b+1584)
	a = m.M
	xF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xG
	Fn2110(m, b+7136, b+1568, 76840, 1130040)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g5
	Fn2077(m, y, 1, b+1552)
	a = m.M
	in = base.F64_convert_i32_u(y)
	cH = 72
	goto a5
ae:
	xw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = xx
	Fn2110(m, b+7136, b+1632, 76752, 1129824)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = g1
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = xy
	if g1&4294967167 == 67 {
		goto aC
	}
	xz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = xA
	Fn2110(m, b+7136, b+1616, 76840, 1129896)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = g2
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = xB
	if g2&4294967167 == 67 {
		goto aC
	}
	goto q
a4:
	if g0 == 0 {
		goto q
	}
	xu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = xv
	b2 = b + 1648
	cG = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	if cG != 1 {
		goto du
	}
	il = *(*float64)(unsafe.Add(a, uint32(b2)))
	im = float64(0)
	aJ = base.F64_gt(il, im) | base.F64_lt(il, im)
T:
	if aJ == 0 {
		goto q
	}
	goto ae
du:
	c5 = *(*float64)(unsafe.Add(a, uint32(b2)))
	if cG&-129 == 67 {
		od = 0
		oe = *(*int32)(unsafe.Add(a, _consts[33]))
		of = *(*int32)(unsafe.Add(a, uint32(oe+base.I32_trunc_sat_f64_u(c5))))
		aJ = base.B2i32(of != od)
		goto T
	}
	if cG == 4 {
		aJ = base.F64_ne(c5, float64(0))
		goto T
	}
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(c5) != 0)
	goto T
ds:
	om = Fn2003(m, ez, 72)
	a = m.M
	y = om
	goto dt
aF:
	g8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g8
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto b
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	var h float64
	var i, j, k, l int64
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == d) == d {
		goto b
	}
a:
	Fn2001(m, 42, 31136)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn948(m, l0, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
